//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p19"
	"unsafe"
)

func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 42250
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 21106
	d5 = m.G13
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, an+104387, b+80)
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
	Fn702(m, d0+42236, 22, d0+1578)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT + 42250
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT + 21106
	eQ = m.G13
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aT+104387, b+112)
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
	eg = m.G22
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
	e = Fn701(m, y, ap, ao, bJ)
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
	Fn702(m, bO+42236, 28, bO+1578)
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
	d9 = Fn785(m, l3, bt, b+136, a1, b+152, l2, am, d8+42250, a1)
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
	d4 = Fn785(m, l3, bt, b+136, aY, b+152, l2, am, d3+42250, aY)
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
	eh = m.G32
	if bP == eh {
		goto aw
	}
	ei = m.G37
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
	cf = Fn787(m, i, q)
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
	Fn702(m, c6+42236, aC, c6+1578)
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
	Fn702(m, dJ+42236, C, dJ+1578)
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
	du = 104795
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt + du
	eN = m.G26
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, dt+41674, b+32)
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
	eM = Fn788(m)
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
	el = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+104471, b+48)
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
	bY = 21106
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX + bY
	eo = m.G26
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, bX+41674, b+64)
	a = m.M
	bp = a8
	bq = bW
	goto s
aJ:
	bY = 104795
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
	et = Fn786(m, es)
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
	ex = m.G22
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
	f = Fn701(m, A, av, au, cv)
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
	Fn702(m, cg+42236, 29, cg+1578)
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
	eL = Fn788(m)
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
	ey = m.G32
	if cA == ey {
		goto a0
	}
	ez = m.G37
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
	c1 = Fn787(m, c, B)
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
	eC = m.G26
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, eB+104471, b)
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
	cJ = 21106
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI + cJ
	eF = m.G26
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cI+41674, b+16)
	a = m.M
	ay = cH
	goto i
a7:
	cJ = 104795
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
	eK = Fn786(m, eJ)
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
	du = 21106
	goto aC
}
func Fn2792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, FB, b, nS, FC, iI, FD, dX, nT, nU, FE, FF, FG, nV, iJ, f6 int32
	var FH, FI, iK, dY, nW, nX, iL, iM, iN, nY, nZ, bx, f7, f8, n0, FJ int32
	var T, n1, n2, iO, n3, n4, n5, iP, E, n6, n7, FK, iQ, FL, dZ, n8 int32
	var n9, FM, FN, FO, oa, at, FP, ob, FQ, oc, FR, FS, iR, f9, od, iS int32
	var FT, FU, iT, iU, oe, of, iV, iW, iX, og, oh, ga, gb, FV, FW, O int32
	var gc, oi, oj, d0, iY, ok, ol, FX, om, FY, on, FZ, F0, bT, by, oo int32
	var F1, op, F2, bU, oq, F3, F4, am, gd, or, os, ot, ou, iZ, ov, ow int32
	var ox, F5, oy, oz, bV, F6, oA, oB, oC, U, F7, oD, oE, bW, oF, oG int32
	var oH, ge, F8, i0, oI, F9, i1, d1, oJ, oK, i2, i3, i4, oL, oM, bz int32
	var gf, gg, oN, Ga, Gb, oO, oP, i5, oQ, oR, oS, oT, oU, oV, af, bA int32
	var d2, Gc, i6, bX, Gd, oW, i7, oX, i8, oY, Ge, d3, bB, bC, bD, oZ int32
	var Gf, o0, Gg, o1, Gh, o2, Gi, Gj, aI, o3, i9, o4, o5, Gk, Gl, Gm int32
	var o6, o7, ja, o8, o9, C, e, d4, Gn, Go, Gp, jb, pa, pb, jc, pc int32
	var pd, pe, Gq, Gr, pf, Gs, Gt, Gu, gh, pg, ph, Gv, Gw, pi, jd, pj int32
	var pk, pl, Gx, pm, Gy, pn, Gz, GA, aJ, po, pp, GB, pq, je, GC, GD int32
	var GE, GF, pr, ps, pt, pu, pv, an, GG, GH, d5, GI, GJ, jf, d6, pw int32
	var px, jg, jh, ji, py, pz, d7, gi, gj, GK, GL, jj, pA, pB, jk, au int32
	var GM, GN, GO, GP, pC, pD, GQ, GR, pE, gk, GS, pF, GT, pG, GU, GV int32
	var bY, jl, GW, GX, jm, d8, pH, pI, jn, jo, jp, pJ, pK, aK, gl, gm int32
	var GY, GZ, d9, pL, G2, pM, G3, G6, pN, pO, jq, pP, pQ, pR, jr, pS int32
	var pT, pU, ah, pV, G7, pW, G8, pX, G9, Ha, bZ, ea, pY, Hb, pZ, gn int32
	var Hc, Hd, He, Hf, js, p0, p1, p2, p3, Hg, Hh, Y, eb, Hi, Hj, Hk int32
	var bE, Hl, Hm, jt, ju, p4, p5, p6, p7, ec, p8, p9, qa, Hn, Ho, Hp int32
	var qb, qc, gp, qd, qe, jv, qf, qg, qh, ed, Hq, qi, Hr, qj, Hs, Ht int32
	var aL, qk, Hu, ql, jw, Hv, Hw, Hx, Hy, qm, qn, qo, Hz, HA, ai, ee int32
	var HB, HC, HD, ef, HE, HF, jx, jy, qp, qq, jz, jA, jB, qr, qs, gq int32
	var gr, qt, HG, HH, gs, HI, jC, qu, qv, qw, qx, qy, jD, qz, qA, qB int32
	var eg, HJ, qC, HK, qD, HL, HM, ao, qE, qF, HN, qG, HO, qH, HP, HQ int32
	var gt, HR, b0, qI, HS, HT, HU, qJ, qK, jE, qL, qM, qN, qO, jF, qP int32
	var qQ, qR, g, jG, qS, qT, V, qU, HV, qV, HW, qW, HX, HY, aM, qX int32
	var HZ, H0, H1, H2, qY, qZ, gu, H3, gv, q0, q1, q2, q3, jH, q4, H4 int32
	var H5, q5, jI, q6, q7, jJ, q8, H6, H7, H8, jK, Z, H9, q9, Ia, ra int32
	var Ib, Ic, gw, rb, rc, Id, Ie, rd, eh, jL, re, rf, gx, ei, gy, If int32
	var Ig, ap, Ih, rg, Ii, rh, Ij, Ik, jM, Il, ri, Im, rj, In, Io, bF int32
	var Ip, gz, rk, Iq, Ir, Is, rl, gA, It, Iu, rm, b1, Iv, rn, Iw, ro int32
	var Ix, Iy, av, rp, Iz, rq, IA, rr, IB, IC, jN, ID, IE, aN, IF, IG int32
	var gB, jO, rs, rt, ru, rv, ej, jP, rw, rx, IH, ry, rz, rA, II, jQ int32
	var IJ, IK, jR, ek, rB, rC, jS, jT, jU, rD, rE, cv, gC, gD, IL, IM int32
	var IN, bG, rF, IO, IP, rG, rH, jV, rI, rJ, jW, rK, rL, rM, rN, rO int32
	var jX, rP, rQ, jY, aO, rR, IQ, IR, rS, rT, jZ, rU, IS, rV, gE, rW int32
	var rX, el, IT, IU, IV, IW, j0, rY, rZ, IX, IY, IZ, j1, r0, em, r1 int32
	var en, j2, r2, r3, r4, j3, r5, r6, j4, r7, I0, j5, j6, I1, eo, r8 int32
	var j7, r9, sa, j8, I2, sb, sc, I3, I4, I5, j9, I6, I7, I8, ka, sd int32
	var se, sf, sg, sh, si, sj, sk, ep, eq, er, I9, Ja, Jb, Jc, sl, h int32
	var f, sm, Jd, sn, Je, so, Jf, Jg, c, aa, sp, Jh, sq, Ji, sr, Jj int32
	var Jk, i, ad, ss, Jl, st, Jm, su, Jn, Jo, aP, es, Jp, Jq, Jr, Js int32
	var sv, sw, Jt, gF, sx, sy, sz, kb, Ju, sA, Jv, sB, Jw, Jx, aQ, Jy int32
	var Jz, JA, JB, sC, sD, JC, gG, sE, sF, sG, sH, JD, sI, JE, sJ, JF int32
	var JG, aR, JH, JI, JJ, JK, sK, sL, JL, gH, sM, sN, sO, JM, JN, sP int32
	var JO, JP, sQ, sR, JQ, sS, JR, sT, JS, JT, aj, sU, gI, JU, JV, cw int32
	var sV, kc, sW, sX, sY, sZ, JW, s0, JX, s1, JY, JZ, aq, s2, gJ, J0 int32
	var J1, cx, s3, kd, s4, s5, s6, J2, s7, J3, s8, J4, J5, ar, s9, ke int32
	var J6, J7, et, ta, kf, tb, tc, td, kg, J8, J9, kh, eu, te, tf, ki int32
	var kj, kk, tg, th, ev, gK, gL, Ka, Kb, ti, tj, tk, tl, tm, tn, kl int32
	var to, tp, km, Kc, tq, b2, Kd, Ke, b3, cy, Kf, Kg, Kh, Ki, Kj, tr int32
	var ts, tt, tu, cz, Kk, Kl, b4, Km, Kn, Ko, Kp, Kq, tv, Kr, Ks, tw int32
	var tx, kn, Kt, Ku, cA, ko, ty, tz, kp, kq, kr, tA, tB, ew, gM, gN int32
	var Kv, Kw, Kx, Ky, ks, tC, tD, kt, tE, tF, ku, tG, tH, tI, gO, tJ int32
	var tK, tL, Kz, tM, KA, tN, KB, KC, b5, tO, tP, KD, tQ, gP, KE, KF int32
	var KG, KH, kv, tR, tS, tT, D, KI, gQ, KJ, KK, tU, KL, tV, tW, KM int32
	var gR, KN, KO, KP, tX, KQ, tY, tZ, KR, KS, t0, KT, t1, kw, t2, t3 int32
	var t4, gS, kx, ky, KU, gT, KV, KW, t5, KX, kz, KY, t6, KZ, t7, K0 int32
	var K1, kA, K2, kB, K3, K4, kC, kD, t8, t9, kE, kF, kG, ua, ub, gU int32
	var gV, K5, K6, K7, K8, K9, kH, uc, ud, kI, ue, uf, ug, ex, La, ey int32
	var gW, Lb, uh, Lc, Ld, ez, Le, kJ, Lf, Lg, kK, kL, ui, uj, kM, kN int32
	var kO, uk, ul, gX, gY, Lh, Li, Lj, Lk, Ll, Lm, um, kP, un, uo, up int32
	var uq, Ln, gZ, kQ, ur, us, Lo, ut, Lp, uu, Lq, uv, Lr, Ls, g0, Lt int32
	var Lu, Lv, Lw, Lx, eA, uw, Ly, ux, Lz, LA, LB, LC, kR, uy, uz, kS int32
	var uA, uB, aS, LD, LE, uC, LF, LG, uD, uE, kT, uF, LH, uG, kU, uH int32
	var uI, eB, LI, LJ, LK, LL, LM, LN, kV, LO, LP, uJ, uK, uL, LQ, LR int32
	var LS, LT, LU, kW, uM, kX, uN, kY, uO, uP, LV, LW, g1, uQ, kZ, uR int32
	var uS, k0, uT, LX, k1, k2, LY, uU, uV, k3, uW, uX, k4, LZ, L0, L7 int32
	var uY, uZ, L9, Ma, Mb, Mc, Md, u0, Me, Mf, Mg, Mh, Mi, eC, k5, u1 int32
	var u2, u3, u4, u5, u6, u7, eD, g2, aw, Mj, Mk, ax, u8, k6, Ml, Mm int32
	var Mn, Mo, u9, va, Mp, b6, Mq, vb, Mr, vc, Ms, bH, vd, Mt, Mu, eE int32
	var Mv, Mw, g3, Mx, ve, My, vf, Mz, MA, k7, MB, MC, k8, vg, vh, k9 int32
	var MD, ME, la, lb, vi, vj, lc, ld, le, vk, vl, g4, g5, MF, MG, MH int32
	var MI, lf, vm, vn, lg, b7, MJ, MK, ML, MM, MN, MO, vo, vp, MP, MQ int32
	var MR, g6, vq, vr, vs, vt, MS, MT, vu, lh, MU, MV, MW, MX, vv, MY int32
	var MZ, b8, M0, vw, M1, vx, M2, M3, P, Q, R, K, L, li, vy, M4 int32
	var M5, vz, lj, vA, vB, g7, vC, M6, vD, vE, M7, M8, vF, M9, Na, lk int32
	var vG, vH, ll, ab, vI, Nb, vJ, Nc, vK, Nd, Ne, aT, vL, Nf, Ng, Nh int32
	var Ni, vM, vN, Nj, g8, vO, vP, vQ, lm, vR, vS, Nk, Nl, vT, Nm, Nn int32
	var No, g9, aU, Np, vU, Nq, eF, Nr, Ns, Nt, ln, vV, vW, vX, aV, vY int32
	var Nu, Nv, vZ, v0, lo, v1, Nw, v2, lp, v3, v4, eG, Nx, Ny, Nz, NA int32
	var lq, v5, v6, NB, NC, ND, lr, v7, ls, v8, lt, v9, wa, lu, wb, wc int32
	var lv, wd, NE, lw, lx, NF, we, wf, ly, wg, wh, lz, NG, wi, wj, NH int32
	var NI, NJ, wk, NK, NL, NM, lA, wl, wm, wn, wo, wp, wq, wr, eH, ha int32
	var cB, aW, NN, ws, NO, wt, NP, NQ, aX, eI, NR, NS, NT, NU, wu, wv int32
	var NV, hb, ww, wx, wy, wz, wA, cC, NW, wB, NX, NY, lB, NZ, N0, wC int32
	var wD, wE, eJ, wF, N1, wG, wH, N2, lC, N3, N4, N5, lD, wI, wJ, wK int32
	var b9, N6, N7, N8, N9, wL, wM, Oa, hc, wN, wO, wP, cD, wQ, Ob, Oc int32
	var wR, wS, wT, Od, Oe, bI, Of, wU, Og, wV, Oh, Oi, ay, wW, wX, Oj int32
	var wY, Ok, wZ, Ol, Om, hd, On, Oo, lE, lF, w0, w1, w2, w3, eK, lG int32
	var w4, w5, Op, lH, w6, w7, w8, w9, xa, xb, Oq, xc, eL, Or, Os, lI int32
	var xd, xe, lJ, Ot, Ou, lK, lL, xf, xg, lM, lN, lO, xh, xi, he, hf int32
	var Ov, Ow, eM, xj, Ox, xk, Oy, Oz, OA, xl, xm, lP, xn, xo, lQ, xp int32
	var xq, hg, xr, xs, xt, OB, OC, eN, xu, hh, OD, OE, lR, lS, xv, xw int32
	var lT, lU, lV, xx, xy, hi, hj, OF, OG, OH, OI, OJ, OK, xz, lW, xA int32
	var xB, xC, hk, xD, xE, hl, OL, OM, eO, lX, ON, xF, OO, xG, OP, OQ int32
	var az, lY, xH, xI, xJ, OR, OS, OT, xK, OU, OV, OW, xL, OX, OY, lZ int32
	var cE, xM, xN, l2, l3, xO, xP, ca, hm, hn, OZ, O0, O1, O2, O3, cb int32
	var xQ, O4, O5, l4, xR, xS, l5, xT, xU, xV, xW, xX, xY, xZ, x0, ho int32
	var x1, x2, O6, O7, bJ, l6, l7, x3, O8, x4, O9, x5, Pa, Pb, l8, x6 int32
	var x7, hp, ae, l9, Pc, x8, Pd, Pe, Pf, ma, Pg, Ph, x9, Pi, ya, mb int32
	var Pj, hq, yb, hr, Pk, Pl, hs, mc, yc, Pm, Pn, md, cF, Po, Pp, yd int32
	var ye, Pq, me, yf, yg, cc, yh, yi, yj, Pr, yk, Ps, Pt, Pu, yl, Pv int32
	var Pw, ym, yn, Px, eP, ht, Py, hu, yo, Pz, PA, eQ, yp, PB, yq, PC int32
	var yr, PD, PE, cG, PF, PG, PH, ys, yt, yu, PI, PJ, yv, yw, PK, yx int32
	var PL, yy, PM, PN, cd, yz, mf, PO, PP, cH, mg, yA, yB, mh, mi, mj int32
	var yC, yD, hv, eR, hw, PQ, PR, eS, yE, PS, yF, PT, PU, yG, yH, mk int32
	var yI, yJ, yK, yL, ml, yM, yN, yO, mm, yP, yQ, cI, yR, eT, PV, PW int32
	var yS, PX, yT, PY, yU, PZ, P0, aY, yV, P1, yW, hx, P2, P3, cJ, P4 int32
	var yX, yY, mn, P5, P6, mo, mp, yZ, y0, mq, mr, ms, y1, y2, hy, hz int32
	var P7, P8, P9, Qa, y3, y4, mt, y5, y6, mu, cK, hA, Qb, Qc, aZ, Qd int32
	var Qe, mv, cL, y7, y8, mw, mx, y9, za, hB, ce, hC, Qf, Qg, Qh, Qi int32
	var Qj, zb, zc, zd, ze, hD, zf, zg, hE, Qk, Ql, eU, my, Qm, zh, Qn int32
	var zi, Qo, Qp, mz, mA, zj, zk, mB, Qq, Qr, Qs, zl, Qt, Qu, Qv, cM int32
	var mC, Qw, Qx, cN, mD, zm, zn, mE, mF, mG, zo, zp, hF, eV, hG, Qy int32
	var Qz, QA, eW, zq, QB, zr, QC, QD, mH, zs, zt, zu, zv, mI, zw, zx int32
	var zy, mJ, zz, zA, zB, hH, hI, zC, bK, a0, bL, bM, zD, QE, zE, QF int32
	var zF, QG, QH, a1, zG, mK, zH, zI, QI, QJ, QK, zJ, zK, mL, zL, zM int32
	var mM, zN, QL, mN, QM, QN, QO, QP, mO, zO, zP, zQ, cO, zR, zS, hJ int32
	var QQ, QR, eX, QS, QT, mP, mQ, zT, zU, mR, mS, mT, zV, zW, hK, hL int32
	var QU, QV, QW, QX, QY, QZ, zX, mU, zY, zZ, z0, cP, z1, z2, z3, Q0 int32
	var z4, Q1, z5, Q2, Q3, cf, mV, z6, Q4, z7, mW, Q5, Q6, Q7, Q8, mX int32
	var z8, z9, hM, Aa, Ab, Ac, Ad, Q9, Ra, Rb, Rc, Rd, eY, Ae, Af, Ag int32
	var Ah, mY, Re, Rf, Rg, Rh, Ri, eZ, Ai, Aj, Ak, Al, hN, Am, An, Ao int32
	var mZ, Ap, Aq, Ar, As, At, W, Rj, Rk, Au, Av, Rl, Rm, m0, Aw, Ax int32
	var m1, m2, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, hO, hP int32
	var AK, AL, AM, AN, AO, e0, e1, AP, AQ, AR, AS, AT, AU, e2, cg, ch int32
	var AV, AW, AX, AY, AZ, m3, m4, m5, m6, A0, A1, bN, bO, m7, m8, m9 int32
	var a2, a3, a4, a5, A2, A3, A4, A5, A6, na, hQ, e3, e4, e5, e6, e7 int32
	var e8, e9, hR, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, nb, Bi int32
	var Bj, Bk, Bl, ci, cj, ck, cl, hS, hT, hU, hV, hW, hX, Bm, Bn, Bo int32
	var Bp, nc, Bq, Br, Bs, Bt, hY, nd, ne, nf, Bu, Bv, Bw, Bx, By, Bz int32
	var ng, BA, BB, BC, nh, BD, BE, BF, BG, fa, BH, BI, BJ, BK, ni, nj int32
	var BL, fb, fc, fd, fe, BM, ff, BN, hZ, h0, BO, fg, fh, fi, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, a6, nk, aA, aB, as, Rn, cm int32
	var Ro, Rp, Rq, Rr, Rs, Rt, Ru, B0, cn, B1, nl, Rv, Rw, bP, Rx, B2 int32
	var Ry, B3, Rz, RA, a7, B4, B5, RB, RC, nm, fj, B6, B7, nn, no, B8 int32
	var B9, co, h1, h2, RD, RE, RF, Ca, Cb, Cc, Cd, np, nq, Ce, Cf, h3 int32
	var h4, fk, RG, RH, Cg, Ch, RI, RJ, RK, RL, RM, RN, cQ, Ci, RO, RP int32
	var RQ, Cj, Ck, nr, Cl, RR, RS, RT, Cm, Cn, cR, ns, Co, Cp, RU, RV int32
	var nt, fl, Cq, Cr, nu, nv, Cs, Ct, bQ, h5, h6, RW, RX, RY, fm, Cu int32
	var RZ, Cv, R0, R1, nw, Cw, Cx, Cy, Cz, nx, CA, CB, CC, CD, CE, CF int32
	var h7, ny, CG, CH, CI, h8, h9, CJ, nz, CK, cp, cq, cr, cs, CL, CM int32
	var CN, CO, CP, CQ, CR, CS, CT, CU, CV, CW, CX, CY, ak, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, F, G, H int32
	var I, A, R2, bR, R3, R4, R5, R6, R7, CZ, R8, R9, Sa, nA, aC, C0 int32
	var C1, nB, C2, C3, C4, Sb, Sc, Sd, Se, Sf, nC, C5, C6, C7, Sg, Sh int32
	var Si, Sj, nD, Sk, Sl, Sm, Sn, cS, So, Sp, Sq, Sr, Ss, St, Su, Sv int32
	var Sw, Sx, fn, C8, C9, Da, Db, Dc, Dd, De, Df, ag, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, aD, Sy, Sz int32
	var SA, SB, SC, SD, Dg, Dh, SE, SF, SG, nE, a8, Di, Dj, nF, Dk, Dl int32
	var Dm, SH, SI, SJ, SK, SL, nG, Dn, Do, SM, SN, SO, SP, nH, SQ, SR int32
	var SS, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, DC, DD int32
	var DE, DF, DG, DH, ST, nI, SU, SV, SW, SX, SY, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, SZ, S0, is, DI int32
	var DJ, S1, nJ, DK, DL, it, DM, S2, DN, S3, DO, S4, S5, a9, DP, DQ int32
	var S6, DR, nK, S7, S8, S9, Ta, DS, DT, DU, DV, DW, DX, DY, ac, DZ int32
	var D0, D1, ct, cu, aE, aF, aG, aH, X, d, cT, cU, cV, fF, cW, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var fG, bS, iu, D2, D3, D4, D5, D6, iv, D7, D8, D9, iw, Ea, Eb, Ec int32
	var ix, Ed, Ee, Ef, iy, Eg, Eh, Ei, iz, Ej, Ek, El, Em, Tb, Tc, Td int32
	var nL, ba, En, Eo, nM, Ep, Eq, Er, Te, Tf, Tg, Th, Ti, nN, Es, Et int32
	var Tj, Tk, Tl, Tm, nO, Tn, To, nP, Tp, Tq, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var nQ, Eu, nR, S, f3, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, Ev, iA, Ew, Ex, Ey, Ez, EA, EB int32
	var Tr, Ts, iB, EC, ED, EE, EF, dx, N, f4, f5, J, al, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, iC, EG, EH, iD, EI, EJ, iE, EK, EL, iF, EM, EN int32
	var iG, EO, EP, iH, EQ, ER, ES, dV, dW, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, ET int32
	var EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8, E9 int32
	var Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp int32
	var Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA int32
	_, _, _, _, _, _, _, _, _, _, _ = IW, IZ, I5, LL, LS, Mb, NA, ND, NJ, Pf, Pu
	B = 0
	FB = m.G0
	b = FB - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = B
	nS = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[2])))
	iI = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[3])))
	FD = *(*int32)(unsafe.Add(a, uint32(iI)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, FC, iI, FD)
	a = m.M
	if dX == B {
		goto eU
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < nT {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = nT + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dX
	f6 = dX
eW:
	FH = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	FI = m.G22
	if FH == FI {
		goto eX
	}
	bx = 0
	f7 = b + 180
	f8 = -2147483648
E:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	T = Fn2447(m, FJ, f7, f8)
	a = m.M
	if bx == n0 {
		goto F
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < n1 {
		goto F
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = n2
	if n2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
F:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+332))
	n3 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < n3 {
		goto bd
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = n4
	if n4 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
bd:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n5
	if T != 0 {
		goto eY
	}
	iP = n5
be:
	E = 0
	al = b
	dy = iP
	dz = E
	dA = E
	dB = E
	dC = 886
	dD = E
	dE = E
	dF = E
	dG = E
	dH = E
	dI = E
	dJ = E
	dK = E
	dL = E
	dM = E
	dN = E
	dO = E
	dP = E
	dQ = E
	dR = E
	dS = E
	dT = E
	dU = E
k:
	iC = *(*int32)(unsafe.Add(a, uint32(al)+332))
	if iC == 0 {
		goto G
	}
	EG = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < EG {
		goto G
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = EH
	if EH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
G:
	iD = *(*int32)(unsafe.Add(a, uint32(al)+328))
	if iD == 0 {
		goto H
	}
	EI = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < EI {
		goto H
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = EJ
	if EJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
H:
	iE = *(*int32)(unsafe.Add(a, uint32(al)+324))
	if iE == 0 {
		goto I
	}
	EK = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < EK {
		goto I
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = EL
	if EL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
I:
	iF = *(*int32)(unsafe.Add(a, uint32(al)+296))
	if iF == 0 {
		goto J
	}
	EM = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < EM {
		goto J
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = EN
	if EN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
J:
	iG = *(*int32)(unsafe.Add(a, uint32(al)+276))
	if iG == 0 {
		goto K
	}
	EO = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < EO {
		goto K
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = EP
	if EP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
K:
	iH = *(*int32)(unsafe.Add(a, uint32(al)+244))
	if iH == 0 {
		goto L
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < EQ {
		goto L
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = ER
	if ER != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
L:
	ES = m.G1
	Fn2460(m, ES+65925, dC, ES+2690)
	a = m.M
	dV = 0
	dW = al
	bb = dy
	bc = dz
	bd = dA
	be = dB
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	bo = dM
	bp = dN
	bq = dO
	br = dP
	bs = dQ
	bt = dR
	bu = dS
	bv = dT
	bw = dU
l:
	if bc == 0 {
		goto M
	}
	ET = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ET {
		goto M
	}
	EU = ET + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = EU
	if EU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if bd == 0 {
		goto N
	}
	EV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < EV {
		goto N
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = EW
	if EW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
N:
	if be == 0 {
		goto O
	}
	EX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < EX {
		goto O
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = EY
	if EY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
O:
	if bw == 0 {
		goto P
	}
	EZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < EZ {
		goto P
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = E0
	if E0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
P:
	if bv == 0 {
		goto Q
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < E1 {
		goto Q
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = E2
	if E2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Q:
	if bu == 0 {
		goto R
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < E3 {
		goto R
	}
	E4 = E3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = E4
	if E4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	if bt == 0 {
		goto S
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < E5 {
		goto S
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = E6
	if E6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	if bs == 0 {
		goto T
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < E7 {
		goto T
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = E8
	if E8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
T:
	if br == 0 {
		goto U
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < E9 {
		goto U
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Fa
	if Fa != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
U:
	if bq == 0 {
		goto V
	}
	Fb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Fb {
		goto V
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Fc
	if Fc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if bp == 0 {
		goto W
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Fd {
		goto W
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Fe
	if Fe != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	if bo == 0 {
		goto X
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Ff {
		goto X
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Fg
	if Fg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
X:
	if bn == 0 {
		goto Y
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Fh {
		goto Y
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Fi
	if Fi != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Y:
	if bm == 0 {
		goto Z
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Fj {
		goto Z
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Fk
	if Fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	if bl == 0 {
		goto aa
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Fl {
		goto aa
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Fm
	if Fm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	if bk == 0 {
		goto ab
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Fn {
		goto ab
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Fo
	if Fo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ab:
	if bj == 0 {
		goto ac
	}
	Fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Fp {
		goto ac
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Fq
	if Fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ac:
	if bi == 0 {
		goto ad
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Fr {
		goto ad
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Fs
	if Fs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ad:
	if bh == 0 {
		goto ae
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Ft {
		goto ae
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Fu
	if Fu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ae:
	if bg == 0 {
		goto af
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Fv {
		goto af
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Fw
	if Fw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	if bf == 0 {
		goto ag
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Fx {
		goto ag
	}
	Fy = Fx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Fy
	if Fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ag:
	if bb == 0 {
		goto ah
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Fz {
		goto ah
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = FA
	if FA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ah:
	m.G0 = dW + 336
	return dV
eY:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n6
	n7 = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[2])))
	iQ = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[4])))
	FL = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	dZ = m.Env.X_PyDict_GetItem_KnownHash(m, FK, iQ, FL)
	a = m.M
	if dZ == n6 {
		goto eZ
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < n8 {
		at = dZ
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = n8 + 1
	at = dZ
bf:
	FP = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[5])))
	FQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(FQ)+72))
	if oc == 0 {
		goto e0
	}
	FR = m.T0[oc].(func(*base.Module, int32, int32) int32)(m, at, ob)
	a = m.M
	iR = FR
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iR
	f9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if iR == 0 {
		goto e2
	}
	if 1073741823 < f9 {
		goto bg
	}
	od = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = od
	if od != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bg:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+328))
	FT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	FU = m.G22
	if FT == FU {
		goto e3
	}
	ga = b + 180
	gb = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	FV = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = FV
	FW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	O = Fn2447(m, FW, ga, gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if gc == 0 {
		goto aj
	}
	oi = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oi {
		goto aj
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = oj
	if oj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
aj:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ok = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < ok {
		goto bh
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = ol
	if ol != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if O != 0 {
		goto e4
	}
	f4 = d0
	f5 = 888
u:
	J = 0
	al = b
	dy = f4
	dz = T
	dA = J
	dB = J
	dC = f5
	dD = J
	dE = J
	dF = J
	dG = J
	dH = J
	dI = J
	dJ = J
	dK = J
	dL = J
	dM = J
	dN = J
	dO = J
	dP = J
	dQ = J
	dR = J
	dS = J
	dT = J
	dU = J
	goto k
eU:
	nU = m.Env.PyErr_Occurred(m)
	a = m.M
	if nU == 0 {
		goto bi
	}
	FE = m.G17
	FF = *(*int32)(unsafe.Add(a, uint32(FE)))
	FG = m.Env.PyErr_GivenExceptionMatches(m, nU, FF)
	a = m.M
	if FG != 0 {
		goto e5
	}
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nV
	iP = nV
	goto be
bi:
	iJ = Fn2463(m, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iJ
	if iJ != 0 {
		f6 = iJ
		goto eW
	}
	iP = 0
	goto be
e5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
eX:
	iK = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	nW = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < nW {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = nW + 1
e6:
	nX = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < nX {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = nX + 1
e7:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iK
	iM = 1
	iN = b + 176
	nY = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < nY {
		bx = dY
		f7 = iN
		f8 = iM
		goto E
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = nZ
	if nZ != 0 {
		bx = dY
		f7 = iN
		f8 = iM
		goto E
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
	bx = dY
	f7 = iN
	f8 = iM
	goto E
bj:
	f4 = 0
	f5 = 888
	goto u
eZ:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto e8
	}
	FM = m.G17
	FN = *(*int32)(unsafe.Add(a, uint32(FM)))
	FO = m.Env.PyErr_GivenExceptionMatches(m, n9, FN)
	a = m.M
	if FO == 0 {
		goto bj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	oa = Fn2463(m, iQ)
	a = m.M
	if oa == 0 {
		goto bj
	}
	at = oa
	goto bf
e0:
	FS = m.Env.PyObject_GetAttr(m, at, ob)
	a = m.M
	iR = FS
	goto e1
j:
	N = 0
	al = b
	dy = dx
	dz = T
	dA = O
	dB = N
	dC = by
	dD = N
	dE = N
	dF = N
	dG = N
	dH = N
	dI = N
	dJ = N
	dK = N
	dL = N
	dM = N
	dN = N
	dO = N
	dP = N
	dQ = N
	dR = N
	dS = N
	dT = N
	dU = N
	goto k
ak:
	Ev = *(*int32)(unsafe.Add(a, uint32(d2)+92))
	iA = *(*int32)(unsafe.Add(a, uint32(Ev)))
	*(*int32)(unsafe.Add(a, uint32(Ev))) = d3
	if iA == 0 {
		goto al
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < Ew {
		goto al
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = Ex
	if Ex != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
al:
	if bB == 0 {
		goto am
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Ey {
		goto am
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Ez
	if Ez != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
am:
	if bC == 0 {
		goto an
	}
	EA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < EA {
		goto an
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = EB
	if EB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
an:
	Tr = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[6])))
	iB = Fn2496(m, U, Ts)
	a = m.M
	EC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < EC {
		goto bk
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ED
	if ED != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	if iB != 0 {
		goto e9
	}
	al = b
	dy = de
	dz = T
	dA = O
	dB = bD
	dC = by
	dD = df
	dE = dg
	dF = dw
	dG = dh
	dH = di
	dI = dj
	dJ = dk
	dK = dl
	dL = dm
	dM = dn
	dN = do
	dO = dp
	dP = dq
	dQ = dr
	dR = ds
	dS = dt
	dT = du
	dU = dv
	goto k
bl:
	S = 0
	f3 = bD
	de = oZ
	df = S
	dg = S
	dh = S
	di = S
	dj = S
	dk = S
	dl = S
	dm = S
	dn = S
	do = S
	dp = S
	dq = S
	dr = S
	ds = S
	dt = S
	du = S
	dv = S
	dw = S
	goto ak
v:
	nQ = m.G5
	Eu = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if Eu <= 1073741823 {
		goto fa
	}
	dV = nQ
	dW = fH
	bb = fI
	bc = fJ
	bd = fK
	be = nQ
	bf = fL
	bg = fM
	bh = fN
	bi = fO
	bj = fP
	bk = fQ
	bl = fR
	bm = fS
	bn = fT
	bo = fU
	bp = fV
	bq = fW
	br = fX
	bs = fY
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	goto l
m:
	iu = *(*int32)(unsafe.Add(a, uint32(d)+324))
	if iu == 0 {
		goto ao
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < D2 {
		goto ao
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = D3
	if D3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
ao:
	D4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = D4
	if bS == D4 {
		goto ap
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < D5 {
		goto ap
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = D6
	if D6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ap:
	iv = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if iv == 0 {
		goto aq
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < D7 {
		goto aq
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = D8
	if D8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
aq:
	D9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = D9
	iw = *(*int32)(unsafe.Add(a, uint32(d)+332))
	if iw == D9 {
		goto ar
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < Ea {
		goto ar
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = Eb
	if Eb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
ar:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Ec
	ix = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if ix == Ec {
		goto as
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < Ed {
		goto as
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = Ee
	if Ee != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
as:
	Ef = 0
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = Ef
	iy = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if iy == Ef {
		goto at
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < Eg {
		goto at
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = Eh
	if Eh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
at:
	Ei = 0
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = Ei
	iz = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if iz == Ei {
		goto au
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Ej {
		goto au
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Ek
	if Ek != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
au:
	El = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = El
	Em = m.G1
	Fn2460(m, Em+65925, fG, Em+2690)
	a = m.M
	Fn2770(m, d2, d+296, d+324, d+328)
	a = m.M
	Tb = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = Tb
	Tc = *(*int32)(unsafe.Add(a, uint32(d)+324))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = Tc
	Td = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = Td
	nL = m.Env.PyTuple_FromArray(m, d+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = nL
	if nL == El {
		goto av
	}
	ba = Fn2496(m, U, nL)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < En {
		goto bm
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Eo
	if Eo != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bm:
	nM = *(*int32)(unsafe.Add(a, uint32(d)+332))
	Ep = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < Ep {
		goto bn
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = Eq
	if Eq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
bn:
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = Er
	if ba == Er {
		goto av
	}
	Te = m.G12
	if ba == Te {
		goto bo
	}
	Tf = m.G11
	if ba == Tf {
		goto bo
	}
	Tg = m.G5
	if ba != Tg {
		goto fb
	}
bo:
	Th = m.G12
	nN = base.B2i32(ba == Th)
fc:
	Es = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Es {
		goto bp
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Et
	if Et != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	if nN < 0 {
		goto av
	}
	if nN != 0 {
		goto fd
	}
	Tj = m.Env.PyThreadState_Get(m)
	a = m.M
	Tk = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Tl = *(*int32)(unsafe.Add(a, uint32(d)+324))
	Tm = *(*int32)(unsafe.Add(a, uint32(d)+328))
	Fn2485(m, Tj, Tk, Tl, Tm)
	a = m.M
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = nO
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = nO
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = nO
av:
	Fn2774(m, d2, bB, d3, bC)
	a = m.M
	Tn = m.G5
	al = d
	dy = cT
	dz = cU
	dA = cV
	dB = Tn
	dC = fF
	dD = cW
	dE = cX
	dF = cY
	dG = cZ
	dH = c0
	dI = c1
	dJ = c2
	dK = c3
	dL = c4
	dM = c5
	dN = c6
	dO = c7
	dP = c8
	dQ = c9
	dR = da
	dS = db
	dT = dc
	dU = dd
	goto k
b:
	X = 0
	d = b
	cT = X
	cU = T
	cV = O
	fF = by
	cW = X
	cX = X
	cY = X
	cZ = X
	c0 = X
	c1 = X
	c2 = X
	c3 = X
	c4 = X
	c5 = X
	c6 = X
	c7 = X
	c8 = X
	c9 = X
	da = X
	db = aE
	dc = aF
	dd = aG
	fG = aH
	bS = X
	goto m
f:
	aE = 0
	aF = ct
	aG = e
	aH = cu
	goto b
bq:
	D1 = 0
	aE = D1
	aF = D1
	aG = e
	aH = D0
	goto b
br:
	aE = DZ
	aF = 0
	aG = an
	aH = 897
	goto b
bs:
	if DM == 0 {
		goto fe
	}
	S2 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[7])))
	S3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	DO = *(*int32)(unsafe.Add(a, uint32(S3)+72))
	if DO == 0 {
		goto ff
	}
	S4 = m.T0[DO].(func(*base.Module, int32, int32) int32)(m, l0, DN)
	a = m.M
	a9 = S4
fg:
	DP = 899
	if a9 != 0 {
		goto fh
	}
	aE = 0
	aF = au
	aG = an
	aH = DP
	goto b
w:
	aE = ah
	aF = it
	aG = e
	aH = ea
	goto b
bt:
	Fn2410(m, bB)
	a = m.M
	Fn2410(m, d3)
	a = m.M
	Fn2410(m, bC)
	a = m.M
	SZ = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[6])))
	is = Fn2496(m, U, S0)
	a = m.M
	DI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < DI {
		goto bu
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = DJ
	if DJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bu:
	S1 = m.G5
	if is != 0 {
		goto fi
	}
	al = b
	dy = fo
	dz = T
	dA = O
	dB = S1
	dC = by
	dD = fp
	dE = fq
	dF = fr
	dG = fs
	dH = ft
	dI = fu
	dJ = fv
	dK = fw
	dL = fx
	dM = fy
	dN = fz
	dO = fA
	dP = fB
	dQ = fC
	dR = fD
	dS = ah
	dT = 0
	dU = fE
	goto k
fj:
	ST = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, ST)
	a = m.M
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nI
	SU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, SU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nI
	SV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn2410(m, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nI
	SW = *(*int32)(unsafe.Add(a, uint32(b)+320))
	SX = *(*int32)(unsafe.Add(a, uint32(b)+316))
	SY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn2774(m, ed, SW, SX, SY)
	a = m.M
	fo = ia
	fp = ib
	fq = ic
	fr = id
	fs = ie
	ft = ig
	fu = ih
	fv = ii
	fw = ij
	fx = ik
	fy = il
	fz = im
	fA = in
	fB = io
	fC = ip
	fD = iq
	fE = ir
	goto bt
bv:
	d = b
	cT = Dp
	cU = T
	cV = O
	fF = by
	cW = Dq
	cX = Dr
	cY = Ds
	cZ = Dt
	c0 = Du
	c1 = Dv
	c2 = Dw
	c3 = Dx
	c4 = Dy
	c5 = Dz
	c6 = DA
	c7 = DB
	c8 = DC
	c9 = DD
	da = DE
	db = ah
	dc = DF
	dd = DH
	fG = DG
	bS = 0
	goto m
aw:
	aD = 0
	Fn2410(m, aD)
	a = m.M
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, Sy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
	Fn2410(m, aD)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn2410(m, Sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
	SA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, SA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aD
	SB = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn2410(m, SB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aD
	SC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, SC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aD
	Fn2410(m, aD)
	a = m.M
	SD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, SD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aD
	Dg = 905
	Dh = m.G1
	Fn2460(m, Dh+65925, Dg, Dh+2690)
	a = m.M
	Fn2770(m, ed, b+328, b+324, b+296)
	a = m.M
	SE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = SE
	SF = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = SF
	SG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = SG
	nE = m.Env.PyTuple_FromArray(m, b+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nE
	if nE == aD {
		goto ax
	}
	a8 = Fn2496(m, Y, nE)
	a = m.M
	Di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Di {
		goto bw
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Dj
	if Dj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bw:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Dk = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Dk {
		goto bx
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Dl
	if Dl != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
bx:
	Dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Dm
	if a8 == Dm {
		goto ax
	}
	SH = m.G12
	if a8 == SH {
		goto by
	}
	SI = m.G11
	if a8 == SI {
		goto by
	}
	SJ = m.G5
	if a8 != SJ {
		goto fk
	}
by:
	SK = m.G12
	nG = base.B2i32(a8 == SK)
fl:
	Dn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Dn {
		goto bz
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Do
	if Do != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bz:
	if nG < 0 {
		goto ax
	}
	if nG != 0 {
		goto fj
	}
	SM = m.Env.PyThreadState_Get(m)
	a = m.M
	SN = *(*int32)(unsafe.Add(a, uint32(b)+328))
	SO = *(*int32)(unsafe.Add(a, uint32(b)+324))
	SP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn2485(m, SM, SN, SO, SP)
	a = m.M
	nH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nH
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nH
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nH
ax:
	SQ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	SR = *(*int32)(unsafe.Add(a, uint32(b)+316))
	SS = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn2774(m, ed, SQ, SR, SS)
	a = m.M
	Dp = ia
	Dq = ib
	Dr = ic
	Ds = id
	Dt = ie
	Du = ig
	Dv = ih
	Dw = ii
	Dx = ij
	Dy = ik
	Dz = il
	DA = im
	DB = in
	DC = io
	DD = ip
	DE = iq
	DF = 0
	DG = Dg
	DH = ir
	goto bv
bA:
	ag = 0
	ia = Dd
	ib = De
	ic = Df
	id = ag
	ie = ag
	ig = ag
	ih = ag
	ii = ag
	ij = ag
	ik = ag
	il = ag
	im = ag
	in = ag
	io = ag
	ip = ag
	iq = ag
	ir = e
	goto aw
bB:
	Dc = 0
	Dd = Dc
	De = Dc
	Df = jw
	goto bA
a:
	Fn2410(m, H)
	a = m.M
	R2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, R2)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bR
	Fn2410(m, F)
	a = m.M
	R3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn2410(m, R3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bR
	R4 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, R4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bR
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn2410(m, R5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bR
	R6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, R6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	Fn2410(m, I)
	a = m.M
	Fn2410(m, bR)
	a = m.M
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	CZ = m.G1
	Fn2460(m, CZ+65925, G, CZ+2690)
	a = m.M
	Fn2770(m, eg, b+296, b+324, b+328)
	a = m.M
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = R8
	R9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = R9
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Sa
	nA = m.Env.PyTuple_FromArray(m, b+228, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nA
	if nA == bR {
		goto ay
	}
	aC = Fn2496(m, ai, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	C0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < C0 {
		goto bC
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = C1
	if C1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bC:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	C2 = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < C2 {
		goto bD
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = C3
	if C3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
bD:
	C4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C4
	if aC == C4 {
		goto ay
	}
	Sb = m.G12
	if aC == Sb {
		goto bE
	}
	Sc = m.G11
	if aC == Sc {
		goto bE
	}
	Sd = m.G5
	if aC != Sd {
		goto fm
	}
bE:
	Se = m.G12
	nC = base.B2i32(aC == Se)
fn:
	C5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < C5 {
		goto bF
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = C6
	if C6 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bF:
	C7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = C7
	if nC < C7 {
		goto ay
	}
	if nC != 0 {
		goto fo
	}
	Sg = m.Env.PyThreadState_Get(m)
	a = m.M
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Si = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Sj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2485(m, Sg, Sh, Si, Sj)
	a = m.M
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nD
ay:
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn2774(m, eg, Sk, Sl, Sm)
	a = m.M
	ia = j
	ib = k
	ic = l
	id = n
	ie = o
	ig = p
	ih = q
	ii = r
	ij = s
	ik = t
	il = u
	im = v
	in = w
	io = x
	ip = y
	iq = z
	ir = A
	goto aw
bG:
	ak = 0
	j = CS
	k = CT
	l = CU
	n = ak
	o = ak
	p = ak
	q = ak
	r = ak
	s = ak
	t = ak
	u = ak
	v = ak
	w = ak
	x = ak
	y = ak
	z = g
	F = CV
	G = CW
	H = CX
	I = CY
	A = e
	goto a
bH:
	CS = CM
	CT = CN
	CU = 0
	CV = CO
	CW = CP
	CX = CQ
	CY = CR
	goto bG
g:
	CL = 0
	CM = CL
	CN = CL
	CO = cp
	CP = cq
	CQ = cr
	CR = cs
	goto bH
az:
	CK = 0
	cp = q3
	cq = nz
	cr = CK
	cs = CK
	goto g
x:
	CJ = 0
	cp = CJ
	cq = h8
	cr = CJ
	cs = h9
	goto g
bI:
	cp = 0
	cq = CI
	cr = ap
	cs = ei
	goto g
bJ:
	CI = 925
	goto bI
bK:
	Cj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Cj {
		goto bL
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ck
	if Ck != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bL:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nr
	Cl = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RR
	RS = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = RS
	RT = *(*int32)(unsafe.Add(a, uint32(nr)+8))
	Cm = RT + 21
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = Cm
	Cn = *(*int32)(unsafe.Add(a, uint32(nr)+16))
	cR = Fn2671(m, b+176, 3, Cm, Cn<<25>>31+int32(uint32(Cn)>>2)&7)
	a = m.M
	if cR == 0 {
		goto bJ
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Co = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < Co {
		goto bM
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = Cp
	if Cp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	RU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	RV = m.G22
	if RU == RV {
		goto fp
	}
	bQ = ap
	h5 = -2147483648
	h6 = b + 232
aA:
	RW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = RW
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cR
	RX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = RX
	RY = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	if fm != 0 {
		goto fq
	}
	cp = cR
	cq = gy
	cr = bQ
	cs = 0
	goto g
c:
	Fn2410(m, aB)
	a = m.M
	Rn = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, Rn)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cm
	Fn2410(m, aA)
	a = m.M
	Ro = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn2410(m, Ro)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	Rp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cm
	Rq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn2410(m, Rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cm
	Rr = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, Rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cm
	Rs = m.G14
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)))
	Ru = Fn2772(m, gA, Rt)
	a = m.M
	if Ru == cm {
		Ci = as
		goto fr
	}
	B0 = m.G1
	Fn2460(m, B0+65925, as, B0+2690)
	a = m.M
	Fn2770(m, gA, b+332, b+276, b+296)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+276))
	B1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < B1 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = B1 + 1
fs:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nl
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[11])))
	bP = Fn2441(m, Rw)
	a = m.M
	if bP == nl {
		h3 = nl
		goto aB
	}
	Rx = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(Rx)+uint32(_consts[12])))
	Ry = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(Ry)+72))
	if B3 == 0 {
		goto ft
	}
	Rz = m.T0[B3].(func(*base.Module, int32, int32) int32)(m, bP, B2)
	a = m.M
	a7 = Rz
fu:
	if a7 != 0 {
		goto fv
	}
	h3 = bP
aB:
	h4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fk
	Fn2410(m, fk)
	a = m.M
	RG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, RG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fk
	Fn2410(m, h3)
	a = m.M
	RH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, RH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fk
	Fn2773(m, h4, b+256, b+252, b+248)
	a = m.M
	Fn2770(m, h4, b+268, b+264, b+260)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fk
	Cg = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Cg {
		goto bN
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Ch
	if Ch != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bN:
	RI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	RJ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	RK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn2774(m, h4, RI, RJ, RK)
	a = m.M
	RL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	RM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	RN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn2485(m, h4, RL, RM, RN)
	a = m.M
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cQ
	Ci = 935
fr:
	RO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	RP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	RQ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn2774(m, gA, RO, RP, RQ)
	a = m.M
	h8 = Ci
	h9 = cm
	goto x
aC:
	aA = nk
	aB = 0
	as = b1
	goto c
bO:
	a6 = 0
	j = BU
	k = BV
	l = a6
	n = a6
	o = a6
	p = a6
	q = a6
	r = a6
	s = a6
	t = a6
	u = a6
	v = i
	w = c
	x = h
	y = f
	z = g
	F = BW
	G = BX
	H = BY
	I = BZ
	A = e
	goto a
bP:
	BT = 0
	BU = BT
	BV = BT
	BW = BP
	BX = BQ
	BY = BR
	BZ = BS
	goto bO
n:
	BP = fg
	BQ = fh
	BR = 0
	BS = fi
	goto bP
bQ:
	BO = 0
	fg = BO
	fh = es
	fi = BO
	goto n
y:
	fg = hZ
	fh = h0
	fi = 0
	goto n
o:
	BN = 0
	BP = BN
	BQ = ff
	BR = kb
	BS = BN
	goto bP
p:
	BM = 0
	BU = BM
	BV = fb
	BW = fc
	BX = fd
	BY = BM
	BZ = fe
	goto bO
aD:
	BL = 0
	fb = ni
	fc = BL
	fd = nj
	fe = BL
	goto p
bR:
	fb = BJ
	fc = cw
	fd = BK
	fe = 0
	goto p
bS:
	BJ = BI
	BK = 943
	goto bR
bT:
	BJ = BH
	BK = 944
	goto bR
bU:
	fa = 0
	j = BA
	k = BB
	l = BC
	n = fa
	o = fa
	p = fa
	q = fa
	r = fa
	s = nh
	t = nh
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = BD
	G = BE
	H = BF
	I = BG
	A = e
	goto a
bV:
	ng = 0
	BA = ng
	BB = ng
	BC = ng
	nh = Bv
	BD = Bw
	BE = Bx
	BF = By
	BG = Bz
	goto bU
aE:
	Bu = 0
	Bv = nd
	Bw = ne
	Bx = nf
	By = Bu
	Bz = Bu
	goto bV
bW:
	hY = 0
	j = Bm
	k = Bn
	l = Bo
	n = hY
	o = hY
	p = hY
	q = hY
	r = Bp
	s = nc
	t = nc
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Bq
	G = Br
	H = Bs
	I = Bt
	A = e
	goto a
z:
	hX = 0
	Bm = hX
	Bn = hX
	Bo = hX
	Bp = hS
	nc = hT
	Bq = hU
	Br = hV
	Bs = hX
	Bt = hW
	goto bW
h:
	hS = ci
	hT = cj
	hU = 0
	hV = ck
	hW = cl
	goto z
bX:
	hS = Bi
	hT = Bj
	hU = Bk
	hV = Bl
	hW = 0
	goto z
bY:
	nb = 0
	j = A7
	k = A8
	l = nb
	n = nb
	o = nb
	p = A9
	q = Ba
	r = Bb
	s = Bc
	t = Bd
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Be
	G = Bf
	H = Bg
	I = Bh
	A = e
	goto a
q:
	hR = 0
	A7 = hR
	A8 = hR
	A9 = e3
	Ba = e4
	Bb = e5
	Bc = e6
	Bd = e7
	Be = hR
	Bf = e8
	Bg = e9
	Bh = hR
	goto bY
bZ:
	hQ = 0
	A7 = hQ
	A8 = t4
	A9 = P
	Ba = Q
	Bb = R
	Bc = K
	Bd = L
	Be = hQ
	Bf = vy
	Bg = hQ
	Bh = hQ
	goto bY
b0:
	na = 0
	j = A2
	k = na
	l = na
	n = na
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = A3
	G = A4
	H = A5
	I = A6
	A = e
	goto a
d:
	A2 = 0
	A3 = a2
	A4 = a3
	A5 = a4
	A6 = a5
	goto b0
aF:
	a2 = m7
	a3 = m8
	a4 = 0
	a5 = m9
	goto d
e:
	m7 = bN
	m8 = bO
	m9 = 0
	goto aF
b1:
	bN = 0
	bO = A1
	goto e
aG:
	A0 = 0
	j = A0
	k = A0
	l = aW
	n = cB
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = m3
	G = m4
	H = m5
	I = m6
	A = e
	goto a
b2:
	m3 = AX
	m4 = AY
	m5 = 0
	m6 = AZ
	goto aG
b3:
	AW = 0
	AX = AW
	AY = eI
	AZ = AW
	goto b2
i:
	AV = 0
	m3 = AV
	m4 = cg
	m5 = ch
	m6 = AV
	goto aG
r:
	cg = 981
	ch = e2
	goto i
b4:
	AU = 0
	j = AU
	k = AU
	l = aW
	n = hk
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AQ
	G = AR
	H = AS
	I = AT
	A = e
	goto a
b5:
	AP = 0
	AQ = AP
	AR = lX
	AS = hl
	AT = AP
	goto b4
s:
	Fn2410(m, e1)
	a = m.M
	Fn2410(m, e0)
	a = m.M
	m7 = ae
	m8 = 998
	m9 = hp
	goto aF
b6:
	e0 = mc
	e1 = hs
	goto s
b7:
	Fn2410(m, AM)
	a = m.M
	a2 = ae
	a3 = AN
	a4 = cc
	a5 = AO
	goto d
b8:
	AM = yj
	AN = AL
	AO = 0
	goto b7
A:
	AK = 0
	A2 = cI
	A3 = AK
	A4 = 1007
	A5 = hP
	A6 = AK
	goto b0
b9:
	hO = 0
	j = cI
	k = hO
	l = hO
	n = cK
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = hO
	G = 1008
	H = AJ
	I = hO
	A = e
	goto a
ca:
	AI = 0
	j = cI
	k = AI
	l = AI
	n = hD
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AE
	G = AF
	H = AG
	I = AH
	A = e
	goto a
cb:
	AD = 0
	AE = AD
	AF = my
	AG = hE
	AH = AD
	goto ca
cc:
	AC = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AC
	G = zG
	H = AB
	I = AC
	A = e
	goto a
cd:
	AA = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = AA
	G = 1022
	H = Az
	I = AA
	A = cO
	goto a
e2:
	m1 = 0
	m2 = 888
	if 1073741823 < f9 {
		f4 = m1
		f5 = m2
		goto u
	}
	Ay = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ay
	if Ay != 0 {
		f4 = m1
		f5 = m2
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	f4 = m1
	f5 = m2
	goto u
e3:
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	oe = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < oe {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(iT))) = oe + 1
fw:
	of = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < of {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = of + 1
fx:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iU
	iW = 2
	iX = b + 176
	og = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < og {
		ga = iX
		gb = iW
		goto ai
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = oh
	if oh != 0 {
		ga = iX
		gb = iW
		goto ai
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	ga = iX
	gb = iW
	goto ai
e4:
	FX = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[7])))
	FY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	on = *(*int32)(unsafe.Add(a, uint32(FY)+72))
	if on == 0 {
		goto fy
	}
	FZ = m.T0[on].(func(*base.Module, int32, int32) int32)(m, l0, om)
	a = m.M
	bT = FZ
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bT
	by = 889
	if bT == 0 {
		dx = d0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bT
	oo = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oo {
		op = bT
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = oo + 1
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	op = F1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = op
	F2 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[13])))
	if bU == 0 {
		dx = d0
		goto j
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < oq {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = oq + 1
fB:
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[14])))
	am = m.Env.PyObject_VectorcallMethod(m, F4, b+176, int32(-2147483647), bU)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if gd == 0 {
		goto aH
	}
	or = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < or {
		goto aH
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = os
	if os != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	ot = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ot {
		goto ce
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ou
	if ou != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ce:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ov = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < ov {
		goto cf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = ow
	if ow != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
cf:
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ox
	if am == ox {
		dx = d0
		goto j
	}
	F5 = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[15])))
	bV = m.Env.X_PyType_Lookup(m, oy, oz)
	a = m.M
	if bV == 0 {
		goto fC
	}
	F6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	oA = *(*int32)(unsafe.Add(a, uint32(F6)+136))
	if oA != 0 {
		goto fD
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oB {
		U = bV
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = oB + 1
	U = bV
cg:
	F7 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(am)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[16])))
	bW = m.Env.X_PyType_Lookup(m, oD, oE)
	a = m.M
	if bW == 0 {
		goto fE
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+136))
	if oG != 0 {
		goto fF
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oH {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oH + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bW
	i0 = bW
	oI = oF
fH:
	F9 = m.G22
	if oI == F9 {
		goto fI
	}
	bz = 0
	gf = b + 180
	gg = -2147483648
aI:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Gb = Fn2447(m, Ga, gf, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Gb
	if bz == oN {
		goto aJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < oO {
		goto aJ
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = oP
	if oP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aJ:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oQ = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < oQ {
		goto ch
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = oR
	if oR != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
ch:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if oT == oS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oU {
		goto ci
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oV
	if oV != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ci:
	af = b + 180
	bA = b + 176 | 4
	d2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, uint32(d2)+92))
	i6 = Gc
fJ:
	bX = *(*int32)(unsafe.Add(a, uint32(i6)))
	if bX == 0 {
		goto fK
	}
	Gd = m.G5
	if bX != Gd {
		goto fL
	}
fK:
	oW = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	if oW != 0 {
		i6 = oW
		goto fJ
	}
	i7 = 0
	d3 = i7
	bB = i7
	bC = i7
fM:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = oZ
	Gf = m.G5
	if bD == Gf {
		goto fN
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < o0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = o0 + 1
	goto bl
fy:
	F0 = m.Env.PyObject_GetAttr(m, l0, om)
	a = m.M
	bT = F0
	goto fz
t:
	m0 = 0
	Aw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Aw {
		dx = m0
		goto j
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Ax
	if Ax != 0 {
		dx = m0
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dx = m0
	goto j
fC:
	Rl = m.G4
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	m.Env.PyErr_SetObject(m, Rm, oz)
	a = m.M
	goto t
fD:
	oC = m.T0[oA].(func(*base.Module, int32, int32, int32) int32)(m, bV, am, oy)
	a = m.M
	if oC == 0 {
		goto t
	}
	U = oC
	goto cg
aK:
	Au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Au {
		goto t
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Av
	if Av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto t
fE:
	Rj = m.G4
	Rk = *(*int32)(unsafe.Add(a, uint32(Rj)))
	m.Env.PyErr_SetObject(m, Rk, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	goto aK
fF:
	ge = m.T0[oG].(func(*base.Module, int32, int32, int32) int32)(m, bW, am, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ge
	if ge == 0 {
		goto aK
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(ge)+4))
	i0 = ge
	oI = F8
	goto fH
fI:
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oJ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = oJ + 1
fO:
	oK = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < oK {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = oK + 1
fP:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = i1
	i3 = 1
	i4 = b + 176
	oL = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < oL {
		bz = d1
		gf = i4
		gg = i3
		goto aI
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = oM
	if oM != 0 {
		bz = d1
		gf = i4
		gg = i3
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	bz = d1
	gf = i4
	gg = i3
	goto aI
fL:
	oX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oX {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oX + 1
fQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < oY {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = oY + 1
fR:
	Ge = m.Env.PyException_GetTraceback(m, bX)
	a = m.M
	d3 = bX
	bB = i8
	bC = Ge
	goto fM
fN:
	Gg = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[17])))
	Gh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o2 = *(*int32)(unsafe.Add(a, uint32(Gh)+72))
	if o2 == 0 {
		goto fS
	}
	Gi = m.T0[o2].(func(*base.Module, int32, int32) int32)(m, l1, o1)
	a = m.M
	aI = Gi
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aI
	o3 = 893
	if aI != 0 {
		goto fU
	}
	i9 = 0
	aE = i9
	aF = i9
	aG = i9
	aH = o3
	goto b
fS:
	Gj = m.Env.PyObject_GetAttr(m, l1, o1)
	a = m.M
	aI = Gj
	goto fT
fU:
	o4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o4 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = o4 + 1
fV:
	o5 = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Gk
	Gl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	Gm = m.Env.PyObject_VectorcallMethod(m, Gl, b+176, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Gm
	o6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < o6 {
		goto cj
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = o7
	if o7 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cj:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+332))
	o8 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < o8 {
		goto ck
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = o9
	if o9 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
ck:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = C
	e = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if e == C {
		d = b
		cT = C
		cU = T
		cV = O
		fF = by
		cW = C
		cX = C
		cY = C
		cZ = C
		c0 = C
		c1 = C
		c2 = C
		c3 = C
		c4 = C
		c5 = C
		c6 = C
		c7 = C
		c8 = C
		c9 = C
		da = C
		db = C
		dc = C
		dd = C
		fG = o3
		bS = C
		goto m
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d4
	Gn = m.G5
	if e == Gn {
		goto cl
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[20])))
	jb = Fn2441(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jb
	pa = 894
	if jb == 0 {
		ct = d4
		cu = pa
		goto f
	}
	pb = m.Env.PyObject_IsInstance(m, e, jb)
	a = m.M
	if pb == -1 {
		ct = d4
		cu = pa
		goto f
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pc = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < pc {
		goto cm
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = pd
	if pd != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	if pb != 0 {
		goto cl
	}
	pe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Gq = m.G10
	Gr = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[21])))
	if pe == Gq {
		goto fW
	}
	Gs = m.G38
	if pe != Gs {
		goto fX
	}
fW:
	Gt = Fn2446(m, e, pf)
	a = m.M
	gh = Gt
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gh
	pg = 895
	if gh == 0 {
		D0 = pg
		goto bq
	}
	ph = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[22])))
	pi = Fn2674(m, gh, Gw)
	a = m.M
	if pi < ph {
		ct = ph
		cu = pg
		goto f
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	pj = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < pj {
		goto cn
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = pk
	if pk != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cn:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = pl
	if pi != 0 {
		goto fZ
	}
	an = e
f0:
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[23])))
	d5 = Fn2441(m, GH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d5
	if d5 == 0 {
		DZ = pl
		goto br
	}
	GI = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	GJ = m.G22
	if GI == GJ {
		goto f1
	}
	d7 = 0
	gi = -2147483647
	gj = af
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d7
	GK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	GL = Fn2447(m, GK, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = GL
	Fn2410(m, d7)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pA = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < pA {
		goto co
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = pB
	if pB != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
co:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jk
	au = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if au == jk {
		DZ = jk
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	GM = m.G12
	if au == GM {
		goto cp
	}
	GN = m.G11
	if au == GN {
		goto cp
	}
	GO = m.G5
	if au != GO {
		goto f2
	}
cp:
	GP = m.G12
	DM = base.B2i32(au == GP)
	goto bs
cl:
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[24])))
	pE = Fn2441(m, GR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = pE
	gk = 903
	if pE == 0 {
		ct = d4
		cu = gk
		goto f
	}
	GS = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[25])))
	GT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if pG == 0 {
		goto f3
	}
	GU = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, l1, pF)
	a = m.M
	bY = GU
f4:
	if bY == 0 {
		ct = d4
		cu = gk
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+332))
	GW = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	GX = m.G22
	if GW == GX {
		goto f5
	}
	aK = 0
	gl = -2147483647
	gm = af
aM:
	GY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = GY
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	GZ = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d9
	if d9 == 0 {
		goto f6
	}
	pL = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pL {
		pM = d9
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = pL + 1
	G2 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	pM = G2
f7:
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	G6 = m.Env.PyObject_Vectorcall(m, G3, gm, gl, pM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = G6
	Fn2410(m, aK)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pN {
		goto cq
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pO
	if pO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cq:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	pP = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < pP {
		goto cr
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = pQ
	if pQ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
cr:
	pR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = pR
	jr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pS = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < pS {
		goto cs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = pT
	if pT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
cs:
	pU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = pU
	ah = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if ah == pU {
		ct = pR
		cu = gk
		goto f
	}
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = pV
	G7 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(G7)+uint32(_consts[27])))
	G8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pX = *(*int32)(unsafe.Add(a, uint32(G8)+72))
	if pX == pV {
		goto f8
	}
	G9 = m.T0[pX].(func(*base.Module, int32, int32) int32)(m, l0, pW)
	a = m.M
	bZ = G9
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bZ
	ea = 905
	if bZ != 0 {
		goto ga
	}
	aE = ah
	aF = 0
	aG = e
	aH = ea
	goto b
fX:
	Gu = m.Env.PyObject_GetItem(m, e, pf)
	a = m.M
	gh = Gu
	goto fY
fZ:
	Gx = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[7])))
	Gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(Gy)+72))
	if pn == 0 {
		goto gb
	}
	Gz = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, l0, pm)
	a = m.M
	aJ = Gz
gc:
	po = 896
	if aJ == 0 {
		D0 = po
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aJ
	pp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pp {
		pq = aJ
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pp + 1
	GB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pq = GB
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pq
	je = 0
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[28])))
	GE = m.Env.PyObject_VectorcallMethod(m, GD, b+176, int32(-2147483646), je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = GE
	GF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = je
	pr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pr {
		goto ct
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ps
	if ps != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ct:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if pt == 0 {
		ct = je
		cu = po
		goto f
	}
	pu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pu {
		goto cu
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pv
	if pv != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	an = pt
	goto f0
gb:
	GA = m.Env.PyObject_GetAttr(m, l0, pm)
	a = m.M
	aJ = GA
	goto gc
f1:
	jf = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pw {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = pw + 1
ge:
	px = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < px {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = px + 1
gf:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jf
	jh = 2
	ji = b + 176
	py = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < py {
		d7 = d6
		gi = jh
		gj = ji
		goto aL
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = pz
	if pz != 0 {
		d7 = d6
		gi = jh
		gj = ji
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	d7 = d6
	gi = jh
	gj = ji
	goto aL
f2:
	pC = 0
	pD = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if pC <= pD {
		DM = pD
		goto bs
	}
	aE = pC
	aF = au
	aG = an
	aH = 898
	goto b
f3:
	GV = m.Env.PyObject_GetAttr(m, l1, pF)
	a = m.M
	bY = GV
	goto f4
f5:
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	pH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pH {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = pH + 1
gg:
	pI = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < pI {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = pI + 1
gh:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jm
	jo = 2
	jp = b + 176
	pJ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < pJ {
		aK = d8
		gl = jo
		gm = jp
		goto aM
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = pK
	if pK != 0 {
		aK = d8
		gl = jo
		gm = jp
		goto aM
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
	aK = d8
	gl = jo
	gm = jp
	goto aM
f6:
	Ar = 0
	if aK == Ar {
		goto aN
	}
	As = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < As {
		goto aN
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = At
	if At != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	W = 0
	d = b
	cT = W
	cU = T
	cV = O
	fF = by
	cW = W
	cX = W
	cY = W
	cZ = W
	c0 = W
	c1 = W
	c2 = W
	c3 = W
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
	da = W
	db = W
	dc = Ar
	dd = e
	fG = gk
	bS = bY
	goto m
f8:
	Ha = m.Env.PyObject_GetAttr(m, l0, pW)
	a = m.M
	bZ = Ha
	goto f9
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bZ
	pY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pY {
		pZ = bZ
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pY + 1
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	pZ = Hb
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pZ
	gn = 0
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[29])))
	He = m.Env.PyObject_VectorcallMethod(m, Hd, b+176, int32(-2147483646), gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = He
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gn
	js = *(*int32)(unsafe.Add(a, uint32(b)+324))
	p0 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < p0 {
		goto cv
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = p1
	if p1 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
cv:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if p3 == p2 {
		it = gn
		goto w
	}
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[15])))
	Y = Fn2780(m, p3, Hh)
	a = m.M
	if Y == 0 {
		it = gn
		goto w
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eb
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Hk = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[16])))
	bE = Fn2780(m, Hj, Hk)
	a = m.M
	if bE == eb {
		goto cw
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	Hm = m.G22
	if Hl == Hm {
		goto gj
	}
	ec = bE
	p8 = -2147483648
	p9 = af
gk:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qa
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Hn
	Ho = Fn2447(m, ec, p9, p8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ho
	Hp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qb {
		goto cx
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qc
	if qc != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
cx:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if gp == 0 {
		goto cw
	}
	qd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < qd {
		goto cy
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = qe
	if qe != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	qf = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < qf {
		goto cz
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = qg
	if qg != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cz:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qh
	ed = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, ed, b+320, b+316, b+312)
	a = m.M
	Hq = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[30])))
	Hr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(Hr)+72))
	if qj == qh {
		goto gl
	}
	Hs = m.T0[qj].(func(*base.Module, int32, int32) int32)(m, l0, qi)
	a = m.M
	aL = Hs
gm:
	if aL != 0 {
		goto gn
	}
	hN = 0
aO:
	Am = 0
	Dd = hN
	De = Am
	Df = Am
	goto bA
cw:
	Ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Ap {
		it = eb
		goto w
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Aq
	if Aq != 0 {
		it = eb
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aE = ah
	aF = eb
	aG = e
	aH = ea
	goto b
gj:
	jt = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	p4 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < p4 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = p4 + 1
gp:
	p5 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < p5 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = p5 + 1
gq:
	p6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < p6 {
		goto cA
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = p7
	if p7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cA:
	ec = ju
	p8 = 1
	p9 = b + 176
	goto gk
gl:
	Ht = m.Env.PyObject_GetAttr(m, l0, qi)
	a = m.M
	aL = Ht
	goto gm
gr:
	An = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < An {
		goto cB
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Ao
	if Ao != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cB:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mZ
	f3 = hM
	de = bK
	df = a0
	dg = bL
	dh = ab
	di = P
	dj = Q
	dk = R
	dl = K
	dm = L
	dn = D
	do = i
	dp = c
	dq = h
	dr = f
	ds = g
	dt = ah
	du = mZ
	dv = cP
	dw = bM
	goto ak
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aL
	qk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qk {
		ql = aL
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = qk + 1
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ql = Hu
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ql
	jw = 0
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[29])))
	Hx = m.Env.PyObject_VectorcallMethod(m, Hw, b+176, int32(-2147483646), jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, Hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jw
	qm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qm {
		goto cC
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qn
	if qn != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cC:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if qo == 0 {
		goto bB
	}
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[15])))
	ai = Fn2780(m, qo, HA)
	a = m.M
	if ai == 0 {
		goto bB
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ee
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	HD = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[16])))
	ef = Fn2780(m, HC, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ef
	if ef == ee {
		goto cD
	}
	HE = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	HF = m.G22
	if HE == HF {
		goto gt
	}
	gq = -2147483648
	gr = af
aP:
	qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qt
	HG = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = HG
	HH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	gs = Fn2447(m, HH, gr, gq)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, HI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = qt
	jC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qu = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < qu {
		goto cE
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = qv
	if qv != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
cE:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qw
	if gs == qw {
		goto cD
	}
	qx = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < qx {
		goto cF
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = qy
	if qy != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cF:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	qz = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < qz {
		goto cG
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = qA
	if qA != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
cG:
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qB
	eg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, eg, b+308, b+304, b+300)
	a = m.M
	HJ = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[31])))
	HK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(HK)+72))
	if qD == qB {
		goto gu
	}
	HL = m.T0[qD].(func(*base.Module, int32, int32) int32)(m, l0, qC)
	a = m.M
	ao = HL
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ao
	if ao != 0 {
		goto gw
	}
	qE = 0
	qS = qE
	qT = qE
gx:
	V = 0
	j = V
	k = V
	l = V
	n = V
	o = V
	p = V
	q = V
	r = V
	s = V
	t = V
	u = V
	v = V
	w = V
	x = V
	y = V
	z = V
	F = qS
	G = 906
	H = V
	I = qT
	A = e
	goto a
cD:
	Ak = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ak {
		hN = ee
		goto aO
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Al
	if Al != 0 {
		hN = ee
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	hN = ee
	goto aO
gt:
	jx = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < qp {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = qp + 1
gy:
	qq = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < qq {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = qq + 1
gz:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jy
	jA = 1
	jB = b + 176
	qr = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < qr {
		gq = jA
		gr = jB
		goto aP
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = qs
	if qs != 0 {
		gq = jA
		gr = jB
		goto aP
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
	gq = jA
	gr = jB
	goto aP
gu:
	HM = m.Env.PyObject_GetAttr(m, l0, qC)
	a = m.M
	ao = HM
	goto gv
gA:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = qU
	HV = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[32])))
	HW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(HW)+72))
	if qW == qU {
		goto gB
	}
	HX = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, l1, qV)
	a = m.M
	aM = HX
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aM
	qX = 908
	if aM != 0 {
		goto gD
	}
	h8 = qX
	h9 = 0
	goto x
gw:
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qF + 1
gE:
	HN = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[33])))
	HO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(HO)+72))
	if qH == 0 {
		goto gF
	}
	HP = m.T0[qH].(func(*base.Module, int32, int32) int32)(m, l1, qG)
	a = m.M
	gt = HP
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gt
	if gt == 0 {
		jG = ao
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ao
	HR = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[34])))
	if b0 == 0 {
		jG = ao
		goto cH
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qI {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = qI + 1
gH:
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[35])))
	HU = m.Env.PyObject_VectorcallMethod(m, HT, b+176, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = HU
	qJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qJ {
		goto cI
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qK
	if qK != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cI:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	qL = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < qL {
		goto cJ
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = qM
	if qM != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	qN = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qN {
		goto cK
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qO
	if qO != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cK:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	qP = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < qP {
		goto cL
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = qQ
	if qQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
cL:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = qR
	g = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if g != 0 {
		goto gA
	}
	jG = qR
cH:
	qS = jG
	qT = 0
	goto gx
gF:
	HQ = m.Env.PyObject_GetAttr(m, l1, qG)
	a = m.M
	gt = HQ
	goto gG
gB:
	HY = m.Env.PyObject_GetAttr(m, l1, qV)
	a = m.M
	aM = HY
	goto gC
gD:
	HZ = m.G12
	if aM == HZ {
		goto cM
	}
	H0 = m.G11
	if aM == H0 {
		goto cM
	}
	H1 = m.G5
	if aM != H1 {
		goto gI
	}
cM:
	H2 = m.G12
	gv = aM
	q0 = base.B2i32(aM != H2)
gJ:
	q1 = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < q1 {
		goto cN
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = q2
	if q2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cN:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = q3
	if q0&base.B2i32(l1 != T) != 0 {
		goto gK
	}
	jH = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jH
	q4 = 909
	if jH == 0 {
		nz = q4
		goto az
	}
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[36])))
	q5 = Fn2683(m, l1, H5, jH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q5
	if q5 == 0 {
		nz = q4
		goto az
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+328))
	q6 = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < q6 {
		goto cO
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = q7
	if q7 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
cO:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = jJ
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jJ
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[37])))
	H8 = m.G5
	jK = Fn2683(m, l1, H7, H8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = jK
	if jK != 0 {
		sl = b + 332
		h = jK
		f = q8
		goto cP
	}
	Z = 0
	j = Z
	k = Z
	l = Z
	n = Z
	o = Z
	p = Z
	q = Z
	r = Z
	s = Z
	t = Z
	u = Z
	v = Z
	w = Z
	x = Z
	y = q8
	z = g
	F = Z
	G = 910
	H = Z
	I = jJ
	A = e
	goto a
gI:
	qY = 0
	qZ = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if !(qY <= qZ) {
		gu = 0
		CM = gu
		CN = qY
		CO = gu
		CP = qX
		CQ = gu
		CR = gu
		goto bH
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	gv = H3
	q0 = base.B2i32(qZ == 0)
	goto gJ
cP:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(sl))) = sm
	Jd = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[38])))
	Je = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	so = *(*int32)(unsafe.Add(a, uint32(Je)+72))
	if so == sm {
		goto gL
	}
	Jf = m.T0[so].(func(*base.Module, int32, int32) int32)(m, l1, sn)
	a = m.M
	c = Jf
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c
	if c != 0 {
		goto gN
	}
	aa = 0
	j = aa
	k = aa
	l = aa
	n = aa
	o = aa
	p = aa
	q = aa
	r = aa
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	x = h
	y = f
	z = g
	F = aa
	G = 937
	H = aa
	I = aa
	A = e
	goto a
gK:
	H9 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[17])))
	Ia = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(Ia)+72))
	if ra == 0 {
		goto gO
	}
	Ib = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, l1, q9)
	a = m.M
	gw = Ib
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gw
	rb = 912
	if gw == 0 {
		nz = rb
		goto az
	}
	rc = 0
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[36])))
	rd = m.Env.PySequence_Contains(m, gw, Ie)
	a = m.M
	if rc <= rd {
		goto gQ
	}
	eh = 0
	CS = eh
	CT = eh
	CU = rc
	CV = eh
	CW = rb
	CX = eh
	CY = eh
	goto bG
gO:
	Ic = m.Env.PyObject_GetAttr(m, l1, q9)
	a = m.M
	gw = Ic
	goto gP
gQ:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	re = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < re {
		goto cQ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = rf
	if rf != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
cQ:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gx
	if rd != 0 {
		goto gR
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ei
	gy = 923
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[11])))
	ap = Fn2441(m, Ig)
	a = m.M
	if ap == ei {
		h8 = gy
		h9 = ei
		goto x
	}
	Ih = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[33])))
	Ii = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(Ii)+72))
	if rh == 0 {
		goto gS
	}
	Ij = m.T0[rh].(func(*base.Module, int32, int32) int32)(m, l1, rg)
	a = m.M
	jM = Ij
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jM
	if jM != 0 {
		goto gU
	}
	CI = 924
	goto bI
gR:
	gA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, gA, b+288, b+284, b+280)
	a = m.M
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[39])))
	rm = Fn2441(m, Iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rm
	b1 = 928
	if rm == 0 {
		rp = b1
		goto gV
	}
	Iv = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[31])))
	Iw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(Iw)+72))
	if ro == 0 {
		goto gW
	}
	Ix = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, l0, rn)
	a = m.M
	av = Ix
gX:
	if av != 0 {
		goto gY
	}
	rp = 930
gV:
	aA = 0
	aB = gx
	as = rp
	goto c
gS:
	Ik = m.Env.PyObject_GetAttr(m, l1, rg)
	a = m.M
	jM = Ik
	goto gT
gU:
	Il = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[33])))
	Im = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(Im)+72))
	if rj == 0 {
		goto gZ
	}
	In = m.T0[rj].(func(*base.Module, int32, int32) int32)(m, l1, ri)
	a = m.M
	bF = In
g0:
	if bF == 0 {
		goto bJ
	}
	Ip = m.G1
	gz = m.Env.PyObject_Repr(m, bF)
	a = m.M
	if gz != 0 {
		goto g1
	}
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rk
	cp = bF
	cq = 925
	cr = ap
	cs = rk
	goto g
gZ:
	Io = m.Env.PyObject_GetAttr(m, l1, ri)
	a = m.M
	bF = Io
	goto g0
g1:
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[40])))
	Ir = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	Is = m.G25
	if Ir == Is {
		*(*int32)(unsafe.Add(a, uint32(b)+296)) = gz
		goto bK
	}
	rl = Fn2783(m, gz, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rl
	if rl != 0 {
		goto bK
	}
	cp = bF
	cq = 925
	cr = ap
	cs = ei
	goto g
gY:
	Iz = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[30])))
	IA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(IA)+72))
	if rr == 0 {
		goto g2
	}
	IB = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, l0, rq)
	a = m.M
	jN = IB
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = jN
	if jN != 0 {
		goto g4
	}
	aA = av
	aB = gx
	as = 931
	goto c
gW:
	Iy = m.Env.PyObject_GetAttr(m, l0, rn)
	a = m.M
	av = Iy
	goto gX
g2:
	IC = m.Env.PyObject_GetAttr(m, l0, rq)
	a = m.M
	jN = IC
	goto g3
g4:
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[41])))
	aN = Fn2441(m, IE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	if aN == 0 {
		aA = av
		aB = gx
		as = 932
		goto c
	}
	IF = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	IG = m.G22
	if IF == IG {
		goto g5
	}
	ej = aN
	jP = 0
	rw = -2147483647
	rx = af
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jP
	IH = Fn2447(m, ej, rx, rw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = IH
	Fn2410(m, jP)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ry {
		goto cR
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rz
	if rz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cR:
	rA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rA
	II = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if II != 0 {
		goto g7
	}
	aA = av
	aB = rA
	as = 932
	goto c
g5:
	gB = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	rs = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < rs {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = rs + 1
g8:
	rt = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < rt {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = rt + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gB
	ru = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ru {
		goto cS
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rv
	if rv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cS:
	ej = gB
	jP = jO
	rw = 2
	rx = b + 176
	goto g6
g7:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IJ = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	IK = m.G22
	if IJ == IK {
		goto ha
	}
	cv = 0
	gC = -2147483647
	gD = bA
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	IL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IL
	IM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = IM
	IN = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bG
	if bG == 0 {
		aA = av
		aB = cv
		as = b1
		goto c
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rF {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = rF + 1
hb:
	IO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IP = m.Env.PyObject_Vectorcall(m, IO, gD, gC, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = IP
	Fn2410(m, cv)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rG {
		goto cT
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rH
	if rH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cT:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+324))
	rI = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < rI {
		goto cU
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = rJ
	if rJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b)+328))
	rK = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < rK {
		goto cV
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = rL
	if rL != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rM {
		goto cW
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rN
	if rN != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cW:
	rO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = rO
	jX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	rP = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < rP {
		goto cX
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = rQ
	if rQ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cX:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jY
	aO = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aO == jY {
		aA = rO
		aB = jY
		as = b1
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	IQ = m.G32
	if rR == IQ {
		goto hc
	}
	IR = m.G37
	if rR != IR {
		goto hd
	}
	rS = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if rS != 2 {
		el = rS
		goto cY
	}
	rT = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < rU {
		rV = rT
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = rU + 1
	IS = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	rV = IS
he:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jZ
	gE = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	rW = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < rW {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = rW + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gE
	en = gE
cZ:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	r2 = *(*int32)(unsafe.Add(a, uint32(j2)))
	if r2 <= 1073741823 {
		goto hg
	}
	ep = b + 332
	eq = en
B:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(ep))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = er
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+288))
	Fn2410(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = er
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2410(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = er
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn2410(m, Jc)
	a = m.M
	sl = b + 280
	h = eq
	f = I9
	goto cP
ha:
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	rB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rB {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = rB + 1
hh:
	rC = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < rC {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = rC + 1
hi:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = jR
	jT = 2
	jU = b + 176
	rD = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < rD {
		cv = ek
		gC = jT
		gD = jU
		goto aQ
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = rE
	if rE != 0 {
		cv = ek
		gC = jT
		gD = jU
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	cv = ek
	gC = jT
	gD = jU
	goto aQ
c0:
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
	ep = si
	eq = sj
	goto B
hg:
	sg = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = sg
	sh = b + 332
	if sg != 0 {
		ep = sh
		eq = en
		goto B
	}
	si = sh
	sj = en
	sk = j2
	goto c0
hj:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	r5 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < r5 {
		goto c1
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = r6
	if r6 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
c1:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = j4
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	I0 = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(I0)+112))
	j6 = m.T0[j5].(func(*base.Module, int32) int32)(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j6
	if j6 == j4 {
		r8 = j4
		goto hk
	}
	I1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	eo = m.T0[j5].(func(*base.Module, int32) int32)(m, I1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eo
	if eo != 0 {
		goto hl
	}
	r8 = 1
hk:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	r9 = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < r9 {
		goto c2
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = sa
	if sa != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
c2:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = j8
	I2 = Fn2678(m)
	a = m.M
	if I2 != 0 {
		nk = j8
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r8
	sb = m.G1
	if j6 != 0 {
		goto hm
	}
	sc = 21106
hn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sb + sc
	I3 = m.G26
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)))
	I5 = m.Env.PyErr_Format(m, I4, sb+41674, b+160)
	a = m.M
	aA = j8
	aB = 0
	as = b1
	goto c
c3:
	r4 = 0
	aA = r4
	aB = r4
	as = b1
	goto c
hd:
	r3 = m.Env.PyObject_GetIter(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r3
	if r3 != 0 {
		goto hj
	}
	goto c3
ho:
	j1 = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = j1
	r0 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < r0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = r0 + 1
hp:
	em = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	r1 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < r1 {
		en = em
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = r1 + 1
	en = em
	goto cZ
cY:
	if el < 3 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	IT = m.G1
	IU = m.G26
	IV = *(*int32)(unsafe.Add(a, uint32(IU)))
	IW = m.Env.PyErr_Format(m, IV, IT+104471, b+128)
	a = m.M
	goto c3
hc:
	rX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if rX == 2 {
		goto ho
	}
	el = rX
	goto cY
hq:
	j0 = 0
	if el < j0 {
		nk = j0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	rY = m.G1
	if el == 1 {
		goto hr
	}
	rZ = 21106
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rY + rZ
	IX = m.G26
	IY = *(*int32)(unsafe.Add(a, uint32(IX)))
	IZ = m.Env.PyErr_Format(m, IY, rY+41674, b+144)
	a = m.M
	nk = j0
	goto aC
hr:
	rZ = 104795
	goto hs
hl:
	j9 = 0
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	I7 = m.T0[j5].(func(*base.Module, int32) int32)(m, I6)
	a = m.M
	I8 = Fn2681(m, I7, 2)
	a = m.M
	if I8 < j9 {
		aA = j9
		aB = j9
		as = b1
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+328))
	sd = *(*int32)(unsafe.Add(a, uint32(ka)))
	if sd <= 1073741823 {
		goto ht
	}
	ep = b + 328
	eq = eo
	goto B
hm:
	sc = 104795
	goto hn
ht:
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = se
	sf = b + 328
	if se == 0 {
		si = sf
		sj = eo
		sk = ka
		goto c0
	}
	ep = sf
	eq = eo
	goto B
gL:
	Jg = m.Env.PyObject_GetAttr(m, l1, sn)
	a = m.M
	c = Jg
	goto gM
gN:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sp
	Jh = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[43])))
	Ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sr = *(*int32)(unsafe.Add(a, uint32(Ji)+72))
	if sr == sp {
		goto hu
	}
	Jj = m.T0[sr].(func(*base.Module, int32, int32) int32)(m, c, sq)
	a = m.M
	i = Jj
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	if i != 0 {
		goto hw
	}
	ad = 0
	j = ad
	k = ad
	l = ad
	n = ad
	o = ad
	p = ad
	q = ad
	r = ad
	s = ad
	t = ad
	u = ad
	v = ad
	w = c
	x = h
	y = f
	z = g
	F = ad
	G = 938
	H = ad
	I = ad
	A = e
	goto a
hu:
	Jk = m.Env.PyObject_GetAttr(m, c, sq)
	a = m.M
	i = Jk
	goto hv
hw:
	ss = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ss
	Jl = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[44])))
	Jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Jm)+72))
	if su == ss {
		goto hx
	}
	Jn = m.T0[su].(func(*base.Module, int32, int32) int32)(m, c, st)
	a = m.M
	aP = Jn
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aP
	es = 939
	if aP == 0 {
		goto bQ
	}
	Jp = m.G12
	if aP == Jp {
		goto c4
	}
	Jq = m.G11
	if aP == Jq {
		goto c4
	}
	Jr = m.G5
	if aP != Jr {
		goto hz
	}
c4:
	Js = m.G12
	gF = aP
	sx = base.B2i32(aP != Js)
hA:
	sy = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sy {
		goto c5
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = sz
	if sz != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
c5:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = kb
	if sx == kb {
		goto c6
	}
	Ju = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[45])))
	Jv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Jv)+72))
	if sB == 0 {
		goto hB
	}
	Jw = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, c, sA)
	a = m.M
	aQ = Jw
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aQ
	if aQ == 0 {
		ff = es
		goto o
	}
	Jy = m.G12
	if aQ == Jy {
		goto c7
	}
	Jz = m.G11
	if aQ == Jz {
		goto c7
	}
	JA = m.G5
	if aQ != JA {
		goto hD
	}
c7:
	JB = m.G12
	gG = aQ
	sE = base.B2i32(aQ != JB)
hE:
	sF = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < sF {
		goto c8
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = sG
	if sG != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
c8:
	sH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sH
	if sE == sH {
		goto c6
	}
	JD = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[46])))
	JE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(JE)+72))
	if sJ == 0 {
		goto hF
	}
	JF = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, c, sI)
	a = m.M
	aR = JF
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aR
	if aR == 0 {
		goto bQ
	}
	JH = m.G12
	if aR == JH {
		goto c9
	}
	JI = m.G11
	if aR == JI {
		goto c9
	}
	JJ = m.G5
	if aR != JJ {
		goto hH
	}
c9:
	JK = m.G12
	gH = aR
	sM = base.B2i32(aR != JK)
hI:
	sN = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < sN {
		goto da
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = sO
	if sO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	if sM != 0 {
		goto db
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[47])))
	sP = Fn2441(m, JN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = sP
	if sP != 0 {
		goto hJ
	}
	ff = 940
	goto o
hx:
	Jo = m.Env.PyObject_GetAttr(m, c, st)
	a = m.M
	aP = Jo
	goto hy
hz:
	sv = 0
	sw = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if sw < sv {
		hZ = sv
		h0 = es
		goto y
	}
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gF = Jt
	sx = base.B2i32(sw == 0)
	goto hA
db:
	Kz = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[48])))
	KA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(KA)+72))
	if tN == 0 {
		goto hK
	}
	KB = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, c, tM)
	a = m.M
	b5 = KB
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b5
	tO = 949
	if b5 == 0 {
		ff = tO
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b5
	tP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < tP {
		tQ = b5
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = tP + 1
	KD = *(*int32)(unsafe.Add(a, uint32(b)+332))
	tQ = KD
hM:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tQ
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[49])))
	KG = m.Env.PyObject_VectorcallMethod(m, KF, b+176, int32(-2147483647), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = KG
	KH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, KH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gP
	kv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tR = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < tR {
		goto dc
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = tS
	if tS != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
dc:
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = tT
	D = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if D == tT {
		ni = gP
		nj = tO
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	KI = m.G5
	gQ = *(*int32)(unsafe.Add(a, uint32(KI)))
	if 1073741823 < gQ {
		goto dd
	}
	KJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(KJ))) = gQ + 1
	if gQ == 1073741823 {
		goto dd
	}
	KK = m.G5
	*(*int32)(unsafe.Add(a, uint32(KK))) = gQ + 2
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g
	tU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tU {
		tV = g
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = tU + 1
	KL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tV = KL
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = tV
	tW = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = KM
	gR = 0
	KN = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[19])))
	KO = m.Env.PyObject_VectorcallMethod(m, KN, b+176, int32(-2147483646), gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = KO
	KP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, KP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gR
	tX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	KQ = m.G5
	tY = 953
	if tX == gR {
		nd = KQ
		ne = gR
		nf = tY
		goto aE
	}
	tZ = 0
	KR = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[51])))
	t0 = Fn2674(m, tX, KS)
	a = m.M
	KT = m.G5
	if tZ <= t0 {
		goto hO
	}
	t1 = 0
	Bv = KT
	Bw = t1
	Bx = tY
	By = tZ
	Bz = t1
	goto bV
hB:
	Jx = m.Env.PyObject_GetAttr(m, c, sA)
	a = m.M
	aQ = Jx
	goto hC
hD:
	sC = 0
	sD = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if sD < sC {
		hZ = sC
		h0 = es
		goto y
	}
	JC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gG = JC
	sE = base.B2i32(sD == 0)
	goto hE
hF:
	JG = m.Env.PyObject_GetAttr(m, c, sI)
	a = m.M
	aR = JG
	goto hG
hH:
	sK = 0
	sL = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if sL < sK {
		ni = sK
		nj = es
		goto aD
	}
	JL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gH = JL
	sM = base.B2i32(sL == 0)
	goto hI
hJ:
	JO = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[52])))
	sQ = Fn2441(m, JP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = sQ
	sR = 941
	if sQ == 0 {
		ff = sR
		goto o
	}
	JQ = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[44])))
	JR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(JR)+72))
	if sT == 0 {
		goto hP
	}
	JS = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, sS)
	a = m.M
	aj = JS
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
	if aj != 0 {
		goto hR
	}
	ff = 942
	goto o
hP:
	JT = m.Env.PyObject_GetAttr(m, c, sS)
	a = m.M
	aj = JT
	goto hQ
hR:
	sU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sU {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = sU + 1
hS:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gI
	JU = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	cw = m.Env.PyObject_VectorcallMethod(m, JV, b+176, int32(-2147483647), gI)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sV {
		goto aR
	}
	kc = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kc
	if kc != 0 {
		sX = kc
		goto hT
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sW {
		goto aR
	}
	sX = sW
hT:
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = sY
	if sY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if cw == 0 {
		sZ = 0
		fb = gI
		fc = sZ
		fd = 942
		fe = sZ
		goto p
	}
	JW = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[45])))
	JX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s1 = *(*int32)(unsafe.Add(a, uint32(JX)+72))
	if s1 == 0 {
		goto hU
	}
	JY = m.T0[s1].(func(*base.Module, int32, int32) int32)(m, c, s0)
	a = m.M
	aq = JY
hV:
	if aq == 0 {
		BI = gI
		goto bS
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s2 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = s2 + 1
hW:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gJ
	J0 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	cx = m.Env.PyObject_VectorcallMethod(m, J1, b+176, int32(-2147483647), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	s3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s3 {
		goto aS
	}
	kd = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kd
	if kd != 0 {
		s5 = kd
		goto hX
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < s4 {
		goto aS
	}
	s5 = s4
hX:
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = s6
	if s6 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	if cx == 0 {
		BI = gJ
		goto bS
	}
	J2 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[46])))
	J3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(J3)+72))
	if s8 == 0 {
		goto hY
	}
	J4 = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, c, s7)
	a = m.M
	ar = J4
hZ:
	if ar == 0 {
		BH = gJ
		goto bT
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < s9 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = s9 + 1
h0:
	ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ke
	J6 = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	et = m.Env.PyObject_VectorcallMethod(m, J7, b+176, int32(-2147483647), ke)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ta {
		goto aT
	}
	kf = ta + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kf
	if kf != 0 {
		tc = kf
		goto h1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	tb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tb {
		goto aT
	}
	tc = tb
h1:
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = td
	if td != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aT:
	if et == 0 {
		BH = ke
		goto bT
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+324))
	J8 = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	J9 = m.G22
	if J8 == J9 {
		goto h2
	}
	ev = 0
	gK = -2147483645
	gL = bA
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Kb = Fn2447(m, Ka, gL, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Kb
	Fn2410(m, ev)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ti {
		goto de
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = tj
	if tj != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
de:
	tk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < tk {
		goto df
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = tl
	if tl != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	tm = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < tm {
		goto dg
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = tn
	if tn != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dg:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+324))
	to = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < to {
		goto dh
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = tp
	if tp != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
dh:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = km
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if Kc == km {
		ni = km
		nj = sR
		goto aD
	}
	tq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < tq {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = tq + 1
h3:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[53])))
	b3 = m.Env.PyObject_VectorcallMethod(m, Ke, b+176, int32(-2147483647), b2)
	a = m.M
	Fn2410(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b2
	cy = 946
	if b3 == b2 {
		hZ = b2
		h0 = cy
		goto y
	}
	Kf = m.G5
	if b3 != Kf {
		goto h4
	}
	Kg = m.G1
	Kh = m.G13
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)))
	m.Env.PyErr_SetString(m, Ki, Kg+49949)
	a = m.M
	Kj = m.G5
	fg = b2
	fh = cy
	fi = Kj
	goto n
hU:
	JZ = m.Env.PyObject_GetAttr(m, c, s0)
	a = m.M
	aq = JZ
	goto hV
hY:
	J5 = m.Env.PyObject_GetAttr(m, c, s7)
	a = m.M
	ar = J5
	goto hZ
h2:
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	te = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < te {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = te + 1
h5:
	tf = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < tf {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = tf + 1
h6:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kh
	kj = 4
	kk = b + 176
	tg = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < tg {
		ev = eu
		gK = kj
		gL = kk
		goto aU
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = th
	if th != 0 {
		ev = eu
		gK = kj
		gL = kk
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
	ev = eu
	gK = kj
	gL = kk
	goto aU
h4:
	tr = m.Env.PySet_New(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = tr
	if tr == 0 {
		fg = b2
		fh = cy
		fi = b3
		goto n
	}
	ts = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ts {
		goto di
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = tt
	if tt != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
di:
	tu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tu {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = tu + 1
h7:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = i
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[53])))
	b4 = m.Env.PyObject_VectorcallMethod(m, Kl, b+176, int32(-2147483647), cz)
	a = m.M
	Fn2410(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cz
	if b4 == cz {
		hZ = cz
		h0 = cy
		goto y
	}
	Km = m.G5
	if b4 == Km {
		Kn = m.G1
		Ko = m.G13
		Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
		m.Env.PyErr_SetString(m, Kp, Kn+49949)
		a = m.M
		Kq = m.G5
		fg = cz
		fh = cy
		fi = Kq
		goto n
	}
	tv = 0
	Kr = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Ks = Fn2793(m, Kr, b4)
	a = m.M
	if !(tv <= Ks) {
		fb = tv
		fc = 0
		fd = cy
		fe = b4
		goto p
	}
	tw = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < tw {
		goto dj
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = tx
	if tx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dj:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Kt = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	Ku = m.G22
	if Kt != Ku {
		ew = 0
		gM = -2147483646
		gN = af
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(kn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cA
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ty {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ty + 1
h8:
	tz = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < tz {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(ko))) = tz + 1
h9:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ko
	kq = 3
	kr = b + 176
	tA = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < tA {
		ew = cA
		gM = kq
		gN = kr
		goto aV
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = tB
	if tB != 0 {
		ew = cA
		gM = kq
		gN = kr
		goto aV
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
	ew = cA
	gM = kq
	gN = kr
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Kv
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Kw
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Ky = Fn2447(m, Kx, gN, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Ky
	Fn2410(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(b)+328))
	tC = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < tC {
		goto dk
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = tD
	if tD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(b)+324))
	tE = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < tE {
		goto dl
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = tF
	if tF != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+332))
	tG = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < tG {
		goto dm
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = tH
	if tH != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
dm:
	tI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = tI
	gO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if gO == 0 {
		tJ = 0
		fb = tI
		fc = tJ
		fd = 940
		fe = tJ
		goto p
	}
	tK = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tK {
		goto dn
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tL
	if tL != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto db
hK:
	KC = m.Env.PyObject_GetAttr(m, c, tM)
	a = m.M
	b5 = KC
	goto hL
hO:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	t2 = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < t2 {
		goto do
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = t3
	if t3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
do:
	t4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t4
	gS = m.G5
	if t0 != 0 {
		goto ia
	}
	kx = 0
	P = kx
	Q = kx
	R = kx
	K = gS
	L = gS
aW:
	li = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = li
	vy = 970
	if li == 0 {
		goto bZ
	}
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[54])))
	vz = Fn2683(m, l1, M5, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = vz
	if vz == 0 {
		goto bZ
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	vA = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < vA {
		goto dp
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = vB
	if vB != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g7
	vC = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < vC {
		vD = g7
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = vC + 1
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vD = M6
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vD
	vE = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = M7
	M8 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[19])))
	vF = 0
	M9 = m.Env.PyObject_VectorcallMethod(m, M8, b+176, int32(-2147483646), vF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = M9
	Na = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, Na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = vF
	lk = *(*int32)(unsafe.Add(a, uint32(b)+324))
	vG = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < vG {
		goto dq
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = vH
	if vH != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
dq:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ll
	ab = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ab == ll {
		e3 = P
		e4 = Q
		e5 = R
		e6 = K
		e7 = L
		e8 = vy
		e9 = ll
		goto q
	}
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vI
	Nb = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[56])))
	Nc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(Nc)+72))
	if vK == vI {
		goto ic
	}
	Nd = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, l1, vJ)
	a = m.M
	aT = Nd
id:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aT
	vL = 972
	if aT == 0 {
		A1 = vL
		goto b1
	}
	Nf = m.G12
	if aT == Nf {
		goto dr
	}
	Ng = m.G11
	if aT == Ng {
		goto dr
	}
	Nh = m.G5
	if aT != Nh {
		goto ie
	}
dr:
	Ni = m.G12
	g8 = aT
	vO = base.B2i32(aT != Ni)
ig:
	vP = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vP {
		goto ds
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = vQ
	if vQ != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ds:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lm
	if vO != 0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = l0
	vR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vR {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vR + 1
ii:
	vS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Nk = m.G10
	Nl = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[57])))
	if vS == Nk {
		goto ij
	}
	Nm = m.G38
	if vS != Nm {
		goto ik
	}
ij:
	Nn = Fn2446(m, f, vT)
	a = m.M
	g9 = Nn
il:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = g9
	aU = 973
	if g9 == 0 {
		A1 = aU
		goto b1
	}
	Np = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Np
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g9
	vU = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Nq
	eF = 0
	Nr = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[58])))
	Ns = m.Env.PyObject_VectorcallMethod(m, Nr, b+176, int32(-2147483644), eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Ns
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, Nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eF
	ln = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vV = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < vV {
		goto dt
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = vW
	if vW != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
dt:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = vX
	aV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aV == vX {
		bN = eF
		bO = aU
		goto e
	}
	vY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Nu = m.G32
	if vY == Nu {
		goto im
	}
	Nv = m.G37
	if vY != Nv {
		goto in
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if vZ != 2 {
		eG = vZ
		goto du
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(v0)))
	v1 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < v1 {
		v2 = v0
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = v1 + 1
	Nw = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	v2 = Nw
io:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(v2)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < v3 {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = v3 + 1
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lp
dv:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	v9 = *(*int32)(unsafe.Add(a, uint32(lt)))
	if v9 <= 1073741823 {
		goto iq
	}
	eH = b + 296
C:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(eH))) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ha
	aW = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ha
	NN = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[59])))
	NO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(NO)+72))
	if wt == ha {
		goto ir
	}
	NP = m.T0[wt].(func(*base.Module, int32, int32) int32)(m, l1, ws)
	a = m.M
	aX = NP
is:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aX
	eI = 974
	if aX == 0 {
		goto b3
	}
	NR = m.G12
	if aX == NR {
		goto dw
	}
	NS = m.G11
	if aX == NS {
		goto dw
	}
	NT = m.G5
	if aX != NT {
		goto it
	}
dw:
	NU = m.G12
	hb = aX
	ww = base.B2i32(aX != NU)
iu:
	wx = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < wx {
		goto dx
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = wy
	if wy != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
dx:
	wz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = wz
	if ww != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aW
	wA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wA {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = wA + 1
iv:
	cC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cC
	if cC == 0 {
		goto b3
	}
	NW = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = NW
	wB = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = NX
	NY = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	lB = 0
	NZ = m.Env.PyObject_VectorcallMethod(m, NY, b+176, int32(-2147483645), lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = NZ
	N0 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, N0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lB
	wC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < wC {
		goto dy
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = wD
	if wD != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dy:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wE
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if eJ == wE {
		cg = eI
		ch = lB
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eJ
	wF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < wF {
		wG = eJ
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = wF + 1
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	wG = N1
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = wG
	wH = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N2
	lC = 0
	N3 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[19])))
	N4 = m.Env.PyObject_VectorcallMethod(m, N3, b+176, int32(-2147483646), lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = N4
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, N5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(b)+328))
	wI = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < wI {
		goto dz
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = wJ
	if wJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
dz:
	wK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = wK
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b9 == wK {
		cg = eI
		ch = lC
		goto i
	}
	N6 = m.G12
	if b9 == N6 {
		goto dA
	}
	N7 = m.G11
	if b9 == N7 {
		goto dA
	}
	N8 = m.G5
	if b9 != N8 {
		goto ix
	}
dA:
	N9 = m.G12
	hc = b9
	wN = base.B2i32(b9 != N9)
iy:
	wO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < wO {
		goto dB
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = wP
	if wP != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
dB:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cD
	if wN != 0 {
		goto aX
	}
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = wQ
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[62])))
	wR = Fn2441(m, Oc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = wR
	wS = 980
	if wR == wQ {
		cg = wS
		ch = cD
		goto i
	}
	wT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wT
	if wT == 0 {
		e2 = cD
		goto r
	}
	Od = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[63])))
	bI = Fn2441(m, Oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bI
	if bI == 0 {
		e2 = cD
		goto r
	}
	Of = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[64])))
	Og = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	wV = *(*int32)(unsafe.Add(a, uint32(Og)+72))
	if wV == 0 {
		goto iz
	}
	Oh = m.T0[wV].(func(*base.Module, int32, int32) int32)(m, bI, wU)
	a = m.M
	ay = Oh
iA:
	if ay == 0 {
		e2 = cD
		goto r
	}
	wW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wW {
		goto dC
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wX
	if wX != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dC:
	Oj = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[59])))
	Ok = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(Ok)+72))
	if wZ == 0 {
		goto iB
	}
	Ol = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, l1, wY)
	a = m.M
	hd = Ol
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hd
	if hd != 0 {
		goto iD
	}
	m3 = ay
	m4 = 981
	m5 = cD
	m6 = 0
	goto aG
ia:
	ky = 0
	KU = m.G5
	if h == KU {
		P = ky
		Q = ky
		R = ky
		K = gS
		L = gS
		goto aW
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gT
	KV = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[65])))
	t5 = Fn2441(m, KW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = t5
	KX = m.G5
	kz = 954
	if t5 == gT {
		nd = KX
		ne = gT
		nf = kz
		goto aE
	}
	KY = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[66])))
	KZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t7 = *(*int32)(unsafe.Add(a, uint32(KZ)+72))
	if t7 == 0 {
		goto iE
	}
	K0 = m.T0[t7].(func(*base.Module, int32, int32) int32)(m, h, t6)
	a = m.M
	kA = K0
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kA
	K2 = m.G5
	if kA == 0 {
		nd = K2
		ne = gT
		nf = kz
		goto aE
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	K3 = *(*int32)(unsafe.Add(a, uint32(kB)+4))
	K4 = m.G22
	if K3 != K4 {
		gU = -2147483647
		gV = af
		goto aY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < t8 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = t8 + 1
iG:
	t9 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < t9 {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = t9 + 1
iH:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kD
	kF = 2
	kG = b + 176
	ua = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < ua {
		gU = kF
		gV = kG
		goto aY
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ub
	if ub != 0 {
		gU = kF
		gV = kG
		goto aY
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	gU = kF
	gV = kG
aY:
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K5
	K6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K6
	K7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	K8 = Fn2447(m, K7, gV, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K8
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, K9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uc = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < uc {
		goto dD
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = ud
	if ud != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ue = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < ue {
		goto dE
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = uf
	if uf != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
dE:
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ug
	ex = *(*int32)(unsafe.Add(a, uint32(b)+296))
	La = m.G5
	if ex != 0 {
		goto iI
	}
	ey = 0
	BA = ey
	BB = ey
	BC = ug
	nh = La
	BD = ey
	BE = kz
	BF = ey
	BG = ey
	goto bU
iE:
	K1 = m.Env.PyObject_GetAttr(m, h, t6)
	a = m.M
	kA = K1
	goto iF
iI:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gW
	Lb = m.G10
	if ex == Lb {
		goto iJ
	}
	uh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uh
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[67])))
	ez = Fn2441(m, Ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	Le = m.G5
	kJ = 956
	if ez == uh {
		ci = ex
		cj = Le
		ck = kJ
		cl = gW
		goto h
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	Lg = m.G22
	if Lf != Lg {
		gX = -2147483647
		gY = af
		goto aZ
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	ui = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < ui {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = ui + 1
iK:
	uj = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < uj {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = uj + 1
iL:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = kL
	kN = 2
	kO = b + 176
	uk = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < uk {
		gX = kN
		gY = kO
		goto aZ
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = ul
	if ul != 0 {
		gX = kN
		gY = kO
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
	gX = kN
	gY = kO
aZ:
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Lh
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Lj
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Ll = Fn2447(m, Lk, gY, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Lm)
	a = m.M
	um = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = um
	kP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	un = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < un {
		goto dF
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = uo
	if uo != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
dF:
	up = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ln = m.G5
	if uq == up {
		Bi = ex
		Bj = Ln
		Bk = um
		Bl = kJ
		goto bX
	}
	gZ = 0
	Fn2495(m, uq, gZ, gZ, gZ)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ur = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < ur {
		goto dG
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = us
	if us != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Lo = m.G5
	ci = ex
	cj = Lo
	ck = kJ
	cl = gZ
	goto h
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	ut = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ut {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ut + 1
iM:
	Lp = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[66])))
	Lq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(Lq)+72))
	if uv == 0 {
		goto iN
	}
	Lr = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, h, uu)
	a = m.M
	g0 = Lr
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = g0
	Lt = m.G5
	Lu = m.G10
	if g0 != 0 {
		goto iP
	}
	ci = Lu
	cj = Lt
	ck = 962
	cl = gW
	goto h
iN:
	Ls = m.Env.PyObject_GetAttr(m, h, uu)
	a = m.M
	g0 = Ls
	goto iO
iP:
	Lv = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Lv
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g0
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Lw
	Lx = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eA
	if eA == 0 {
		goto iQ
	}
	uw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < uw {
		ux = eA
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = uw + 1
	Ly = *(*int32)(unsafe.Add(a, uint32(b)+324))
	ux = Ly
iR:
	Lz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[70])))
	LB = m.Env.PyObject_VectorcallMethod(m, LA, b+176, int32(-2147483646), ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = LB
	LC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, LC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(b)+332))
	uy = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < uy {
		goto dH
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = uz
	if uz != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	kS = *(*int32)(unsafe.Add(a, uint32(b)+324))
	uA = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < uA {
		goto dI
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = uB
	if uB != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aS != 0 {
		goto iS
	}
iQ:
	LD = m.G5
	LE = m.G10
	ci = LE
	cj = LD
	ck = 961
	cl = gW
	goto h
iS:
	uC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	LF = m.G32
	if uC == LF {
		goto iT
	}
	LG = m.G37
	if uC != LG {
		goto iU
	}
	uD = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uD != 2 {
		eB = uD
		goto dJ
	}
	uE = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(uE)))
	uF = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < uF {
		uG = uE
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = uF + 1
	LH = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	uG = LH
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(uG)+4))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < uH {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = uH + 1
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kU
dK:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uO = *(*int32)(unsafe.Add(a, uint32(kY)))
	if uO <= 1073741823 {
		goto iX
	}
	eD = b + 296
D:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(eD))) = g2
	aw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = g2
	Mj = m.G25
	Mk = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if aw == Mj {
		bH = Mk
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u8 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u8 + 1
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	k6 = 0
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[71])))
	Mn = m.Env.PyObject_VectorcallMethod(m, Mm, b+176, int32(-2147483646), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Mn
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k6
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	va = m.G5
	Mp = m.G10
	if u9 != 0 {
		goto iZ
	}
	b6 = 0
	j = b6
	k = b6
	l = b6
	n = b6
	o = b6
	p = ax
	q = aw
	r = Mp
	s = va
	t = va
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = k6
	G = 966
	H = b6
	I = b6
	A = e
	goto a
dM:
	m.Env.X_Py_Dealloc(m, u7)
	a = m.M
	eD = u6
	goto D
iX:
	u4 = uO + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = u4
	u5 = b + 296
	if u4 != 0 {
		eD = u5
		goto D
	}
	u6 = u5
	u7 = kY
	goto dM
iU:
	uP = m.Env.PyObject_GetIter(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = uP
	LV = m.G5
	LW = m.G10
	g1 = 961
	if uP != 0 {
		goto i0
	}
	uQ = 0
	hS = LW
	hT = LV
	hU = uQ
	hV = g1
	hW = uQ
	goto z
i1:
	kW = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = kW
	uM = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < uM {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = uM + 1
i2:
	kX = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = kX
	uN = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < uN {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(kX))) = uN + 1
	goto dK
dJ:
	if eB < 3 {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	LI = m.G1
	LJ = m.G26
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)))
	LL = m.Env.PyErr_Format(m, LK, LI+104471, b+80)
	a = m.M
	LM = m.G5
	LN = m.G10
	ci = LN
	cj = LM
	ck = 961
	cl = 0
	goto h
iT:
	uI = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uI == 2 {
		goto i1
	}
	eB = uI
	goto dJ
i3:
	kV = 0
	LO = m.G5
	LP = m.G10
	uJ = 961
	if eB < kV {
		ci = LP
		cj = LO
		ck = uJ
		cl = kV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	uK = m.G1
	if eB == 1 {
		goto i4
	}
	uL = 21106
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = uK + uL
	LQ = m.G26
	LR = *(*int32)(unsafe.Add(a, uint32(LQ)))
	LS = m.Env.PyErr_Format(m, LR, uK+41674, b+96)
	a = m.M
	LT = m.G5
	LU = m.G10
	ci = LU
	cj = LT
	ck = uJ
	cl = kV
	goto h
i4:
	uL = 104795
	goto i5
i0:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	uR = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < uR {
		goto dN
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = uS
	if uS != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
dN:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = k0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+328))
	LX = *(*int32)(unsafe.Add(a, uint32(uT)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(LX)+112))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = k2
	if k2 == k0 {
		uV = k0
		goto i6
	}
	LY = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uU = m.T0[k1].(func(*base.Module, int32) int32)(m, LY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = uU
	if uU != 0 {
		goto i7
	}
	uV = 1
i6:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	uW = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < uW {
		goto dO
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = uX
	if uX != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
dO:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k4
	LZ = m.G5
	L0 = m.G10
	L7 = Fn2678(m)
	a = m.M
	if L7 != 0 {
		Bi = L0
		Bj = LZ
		Bk = k4
		Bl = g1
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = uV
	uY = m.G1
	if k2 != 0 {
		goto i8
	}
	uZ = 21106
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = uY + uZ
	L9 = m.G26
	Ma = *(*int32)(unsafe.Add(a, uint32(L9)))
	Mb = m.Env.PyErr_Format(m, Ma, uY+41674, b+112)
	a = m.M
	Mc = m.G5
	Md = m.G10
	hS = Md
	hT = Mc
	hU = k4
	hV = g1
	hW = 0
	goto z
i7:
	u0 = 0
	Me = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Mf = m.T0[k1].(func(*base.Module, int32) int32)(m, Me)
	a = m.M
	Mg = Fn2681(m, Mf, 2)
	a = m.M
	Mh = m.G5
	Mi = m.G10
	if u0 <= Mg {
		goto ja
	}
	eC = 0
	Bm = eC
	Bn = eC
	Bo = u0
	Bp = Mi
	nc = Mh
	Bq = eC
	Br = g1
	Bs = eC
	Bt = eC
	goto bW
i8:
	uZ = 104795
	goto i9
ja:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	u1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if !(u1 <= 1073741823) {
		eD = b + 328
		goto D
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = u2
	u3 = b + 328
	if u2 == 0 {
		u6 = u3
		u7 = k5
		goto dM
	}
	eD = u3
	goto D
dL:
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = vd
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[72])))
	eE = Fn2441(m, Mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eE
	Mv = m.G5
	Mw = m.G10
	g3 = 967
	if eE == vd {
		e3 = ax
		e4 = aw
		e5 = Mw
		e6 = bH
		e7 = Mv
		e8 = g3
		e9 = g2
		goto q
	}
	Mx = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[73])))
	My = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(My)+72))
	if vf == 0 {
		goto jb
	}
	Mz = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, eE, ve)
	a = m.M
	k7 = Mz
jc:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = k7
	MB = m.G5
	MC = m.G10
	if k7 == 0 {
		e3 = ax
		e4 = aw
		e5 = MC
		e6 = bH
		e7 = MB
		e8 = g3
		e9 = g2
		goto q
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	vg = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < vg {
		goto dP
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = vh
	if vh != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	MD = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	ME = m.G22
	if MD != ME {
		g4 = -2147483647
		g5 = af
		goto a0
	}
	la = *(*int32)(unsafe.Add(a, uint32(k9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(k9)+8))
	vi = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < vi {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = vi + 1
jd:
	vj = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < vj {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(lb))) = vj + 1
je:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lb
	ld = 2
	le = b + 176
	vk = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < vk {
		g4 = ld
		g5 = le
		goto a0
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = vl
	if vl != 0 {
		g4 = ld
		g5 = le
		goto a0
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
	g4 = ld
	g5 = le
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	MF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = MF
	MG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	MH = Fn2447(m, MG, g5, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MH
	MI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, MI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	vm = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < vm {
		goto dQ
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = vn
	if vn != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
dQ:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lg
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MJ = m.G5
	MK = m.G10
	if b7 == lg {
		e3 = ax
		e4 = aw
		e5 = MK
		e6 = bH
		e7 = MJ
		e8 = g3
		e9 = lg
		goto q
	}
	ML = m.G12
	if b7 == ML {
		goto dR
	}
	MM = m.G11
	if b7 == MM {
		goto dR
	}
	MN = m.G5
	if b7 != MN {
		goto jf
	}
dR:
	MO = m.G12
	g6 = b7
	vq = base.B2i32(b7 != MO)
jg:
	vr = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < vr {
		goto dS
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = vs
	if vs != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
dS:
	vt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vt
	MS = m.G5
	MT = m.G10
	if vq == vt {
		P = ax
		Q = aw
		R = MT
		K = bH
		L = MS
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	vu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vu {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vu + 1
jh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	lh = 0
	MU = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[71])))
	MW = m.Env.PyObject_VectorcallMethod(m, MV, b+176, int32(-2147483646), lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MW
	MX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, MX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lh
	vv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MY = m.G5
	MZ = m.G10
	if vv != 0 {
		goto ji
	}
	b8 = 0
	j = b8
	k = b8
	l = b8
	n = b8
	o = b8
	p = ax
	q = aw
	r = MZ
	s = bH
	t = MY
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = lh
	G = 968
	H = b8
	I = b8
	A = e
	goto a
iZ:
	Mq = m.G5
	vb = *(*int32)(unsafe.Add(a, uint32(Mq)))
	if 1073741823 < vb {
		goto dT
	}
	Mr = m.G5
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(Mr))) = vc
	if vc != 0 {
		goto dT
	}
	Ms = m.G5
	m.Env.X_Py_Dealloc(m, Ms)
	a = m.M
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bH = u9
	goto dL
jb:
	MA = m.Env.PyObject_GetAttr(m, eE, ve)
	a = m.M
	k7 = MA
	goto jc
jf:
	vo = 0
	vp = m.Env.PyObject_IsTrue(m, b7)
	a = m.M
	MP = m.G5
	MQ = m.G10
	if vp < vo {
		e3 = ax
		e4 = aw
		e5 = MQ
		e6 = bH
		e7 = MP
		e8 = g3
		e9 = vo
		goto q
	}
	MR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g6 = MR
	vq = base.B2i32(vp == 0)
	goto jg
ji:
	M0 = m.G5
	vw = *(*int32)(unsafe.Add(a, uint32(M0)))
	if 1073741823 < vw {
		goto dU
	}
	M1 = m.G5
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(M1))) = vx
	if vx != 0 {
		goto dU
	}
	M2 = m.G5
	m.Env.X_Py_Dealloc(m, M2)
	a = m.M
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	M3 = m.G10
	P = ax
	Q = aw
	R = M3
	K = bH
	L = vv
	goto aW
ic:
	Ne = m.Env.PyObject_GetAttr(m, l1, vJ)
	a = m.M
	aT = Ne
	goto id
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l0
	zD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < zD {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = zD + 1
jj:
	QE = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[74])))
	QF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zF = *(*int32)(unsafe.Add(a, uint32(QF)+72))
	if zF == 0 {
		goto jk
	}
	QG = m.T0[zF].(func(*base.Module, int32, int32) int32)(m, c, zE)
	a = m.M
	a1 = QG
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a1
	zG = 1021
	if a1 != 0 {
		goto jm
	}
	mK = 0
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = mK
	G = zG
	H = mK
	I = mK
	A = e
	goto a
jn:
	O8 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[75])))
	O9 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(O9)+72))
	if x5 == 0 {
		goto jo
	}
	Pa = m.T0[x5].(func(*base.Module, int32, int32) int32)(m, bJ, x4)
	a = m.M
	l8 = Pa
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = l8
	if l8 != 0 {
		goto jq
	}
	a2 = bJ
	a3 = x2
	a4 = lm
	a5 = 0
	goto d
a1:
	x3 = 0
	a2 = x3
	a3 = l6
	a4 = l7
	a5 = x3
	goto d
ie:
	vM = 0
	vN = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if vN < vM {
		l6 = vL
		l7 = vM
		goto a1
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g8 = Nj
	vO = base.B2i32(vN == 0)
	goto ig
ih:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	x2 = 997
	O6 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[76])))
	bJ = Fn2441(m, O7)
	a = m.M
	if bJ != 0 {
		goto jn
	}
	l6 = x2
	l7 = lm
	goto a1
ik:
	No = m.Env.PyObject_GetItem(m, f, vT)
	a = m.M
	g9 = No
	goto il
dW:
	m.Env.X_Py_Dealloc(m, wr)
	a = m.M
	eH = wq
	goto C
iq:
	wo = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = wo
	wp = b + 296
	if wo != 0 {
		eH = wp
		goto C
	}
	wq = wp
	wr = lt
	goto dW
in:
	wa = m.Env.PyObject_GetIter(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = wa
	if wa == 0 {
		bN = eF
		bO = aU
		goto e
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	wb = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < wb {
		goto dX
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = wc
	if wc != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
dX:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lv
	wd = *(*int32)(unsafe.Add(a, uint32(b)+332))
	NE = *(*int32)(unsafe.Add(a, uint32(wd)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(NE)+112))
	lx = m.T0[lw].(func(*base.Module, int32) int32)(m, wd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lx
	if lx == lv {
		wf = lv
		goto jr
	}
	NF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	we = m.T0[lw].(func(*base.Module, int32) int32)(m, NF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = we
	if we != 0 {
		goto js
	}
	wf = 1
jr:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+332))
	wg = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < wg {
		goto dY
	}
	wh = wg + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = wh
	if wh != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
dY:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lz
	NG = Fn2678(m)
	a = m.M
	if NG != 0 {
		bN = lz
		bO = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wf
	wi = m.G1
	if lx != 0 {
		goto jt
	}
	wj = 21106
ju:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wi + wj
	NH = m.G26
	NI = *(*int32)(unsafe.Add(a, uint32(NH)))
	NJ = m.Env.PyErr_Format(m, NI, wi+41674, b+64)
	a = m.M
	bN = lz
	bO = aU
	goto e
jv:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lr
	v7 = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < v7 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = v7 + 1
jw:
	ls = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ls
	v8 = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < v8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = v8 + 1
	goto dv
du:
	if eG < 3 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	Nx = m.G1
	Ny = m.G26
	Nz = *(*int32)(unsafe.Add(a, uint32(Ny)))
	NA = m.Env.PyErr_Format(m, Nz, Nx+104471, b+32)
	a = m.M
	bN = eF
	bO = aU
	goto e
im:
	v4 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if v4 == 2 {
		goto jv
	}
	eG = v4
	goto du
jx:
	lq = 0
	if eG < lq {
		bN = lq
		bO = aU
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	v5 = m.G1
	if eG == 1 {
		goto jy
	}
	v6 = 21106
jz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v5 + v6
	NB = m.G26
	NC = *(*int32)(unsafe.Add(a, uint32(NB)))
	ND = m.Env.PyErr_Format(m, NC, v5+41674, b+48)
	a = m.M
	bN = lq
	bO = aU
	goto e
jy:
	v6 = 104795
	goto jz
js:
	wk = 0
	NK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	NL = m.T0[lw].(func(*base.Module, int32) int32)(m, NK)
	a = m.M
	NM = Fn2681(m, NL, 2)
	a = m.M
	if NM < wk {
		l6 = aU
		l7 = wk
		goto a1
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	wl = *(*int32)(unsafe.Add(a, uint32(lA)))
	if wl <= 1073741823 {
		goto jA
	}
	eH = b + 332
	goto C
jt:
	wj = 104795
	goto ju
jA:
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = wm
	wn = b + 332
	if wm == 0 {
		wq = wn
		wr = lA
		goto dW
	}
	eH = wn
	goto C
ir:
	NQ = m.Env.PyObject_GetAttr(m, l1, ws)
	a = m.M
	aX = NQ
	goto is
it:
	wu = 0
	wv = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if wv < wu {
		cg = eI
		ch = wu
		goto i
	}
	NV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hb = NV
	ww = base.B2i32(wv == 0)
	goto iu
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	OB = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[77])))
	eN = Fn2441(m, OC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eN
	xu = 984
	if eN != 0 {
		goto jB
	}
	hh = 0
	j = hh
	k = wz
	l = aW
	n = cB
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = hh
	G = xu
	H = hh
	I = hh
	A = e
	goto a
ix:
	wL = 0
	wM = m.Env.PyObject_IsTrue(m, b9)
	a = m.M
	if wM < wL {
		cg = eI
		ch = wL
		goto i
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hc = Oa
	wN = base.B2i32(wM == 0)
	goto iy
iz:
	Oi = m.Env.PyObject_GetAttr(m, bI, wU)
	a = m.M
	ay = Oi
	goto iA
iB:
	Om = m.Env.PyObject_GetAttr(m, l1, wY)
	a = m.M
	hd = Om
	goto iC
iD:
	On = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Oo = m.G22
	if On == Oo {
		goto jC
	}
	eK = ay
	lG = 0
	w4 = af
	w5 = -2147483647
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lG
	Op = Fn2447(m, eK, w4, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = Op
	Fn2410(m, lG)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	w6 = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < w6 {
		goto dZ
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = w7
	if w7 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
dZ:
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = w8
	w9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < w9 {
		goto d0
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = xa
	if xa != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d0:
	xb = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if xb == 0 {
		e2 = w8
		goto r
	}
	Oq = m.G1
	xc = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Or = *(*int32)(unsafe.Add(a, uint32(Oq)+uint32(_consts[61])))
	Os = m.Env.PyDict_SetItem(m, eL, Or, xb)
	a = m.M
	if Os < xc {
		e2 = xc
		goto r
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xd = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < xd {
		goto d1
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = xe
	if xe != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Ot = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	Ou = m.G22
	if Ot != Ou {
		he = -2147483647
		hf = af
		goto a2
	}
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(lJ)+8))
	xf = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < xf {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = xf + 1
jE:
	xg = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < xg {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = xg + 1
jF:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lL
	lN = 2
	lO = b + 176
	xh = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < xh {
		he = lN
		hf = lO
		goto a2
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = xi
	if xi != 0 {
		he = lN
		hf = lO
		goto a2
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
	he = lN
	hf = lO
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	Ov = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Ov
	Ow = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eM
	if eM == 0 {
		goto jG
	}
	xj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < xj {
		xk = eM
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = xj + 1
	Ox = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xk = Ox
jH:
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Oz = m.Env.PyObject_Vectorcall(m, Oy, hf, he, xk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Oz
	OA = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, OA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xl = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < xl {
		goto d2
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = xm
	if xm != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	lP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xn = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < xn {
		goto d3
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = xo
	if xo != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xp = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < xp {
		goto d4
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = xq
	if xq != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hg != 0 {
		goto jI
	}
jG:
	xr = 0
	AX = xr
	AY = wS
	AZ = xr
	goto b2
jC:
	lE = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	lF = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	w0 = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < w0 {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = w0 + 1
jJ:
	w1 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < w1 {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(lE))) = w1 + 1
jK:
	w2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < w2 {
		goto d5
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = w3
	if w3 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
d5:
	eK = lE
	lG = lF
	w4 = b + 176
	w5 = 2
	goto jD
jI:
	xs = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < xs {
		goto d6
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = xt
	if xt != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto aX
jB:
	OD = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	OE = m.G22
	if OD != OE {
		hi = -2147483645
		hj = bA
		goto a3
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	xv = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < xv {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(lR))) = xv + 1
jL:
	xw = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < xw {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(lS))) = xw + 1
jM:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lS
	lU = 4
	lV = b + 176
	xx = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < xx {
		hi = lU
		hj = lV
		goto a3
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = xy
	if xy != 0 {
		hi = lU
		hj = lV
		goto a3
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
	hi = lU
	hj = lV
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	OF = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = OF
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = OH
	OI = *(*int32)(unsafe.Add(a, uint32(b)+332))
	OJ = Fn2447(m, OI, hj, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = OJ
	OK = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, OK)
	a = m.M
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xz
	lW = *(*int32)(unsafe.Add(a, uint32(b)+332))
	xA = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < xA {
		goto d7
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = xB
	if xB != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
d7:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = xC
	hk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hk == xC {
		cg = xu
		ch = xz
		goto i
	}
	xD = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < xD {
		goto d8
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = xE
	if xE != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
d8:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hl
	OL = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[76])))
	eO = Fn2441(m, OM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eO
	lX = 985
	if eO == hl {
		goto b5
	}
	ON = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[80])))
	OO = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	xG = *(*int32)(unsafe.Add(a, uint32(OO)+72))
	if xG == 0 {
		goto jN
	}
	OP = m.T0[xG].(func(*base.Module, int32, int32) int32)(m, eO, xF)
	a = m.M
	az = OP
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = az
	if az == 0 {
		goto b5
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xH = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < xH {
		goto d9
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = xI
	if xI != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
d9:
	xJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xJ
	OR = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(OR)+uint32(_consts[81])))
	OT = m.G5
	xK = Fn2683(m, l1, OS, OT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = xK
	if xK != 0 {
		goto jP
	}
	ho = 989
a4:
	x1 = 0
	AQ = x1
	AR = ho
	AS = x1
	AT = xJ
	goto b4
jN:
	OQ = m.Env.PyObject_GetAttr(m, eO, xF)
	a = m.M
	az = OQ
	goto jO
jP:
	OU = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[82])))
	OW = m.G5
	xL = Fn2683(m, l1, OV, OW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = xL
	if xL == 0 {
		ho = 991
		goto a4
	}
	OX = *(*int32)(unsafe.Add(a, uint32(az)+4))
	OY = m.G22
	if OX == OY {
		goto jQ
	}
	ca = az
	hm = -2147483646
	hn = bA
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	OZ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = OZ
	O0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = O0
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = O1
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O2
	O3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[83])))
	if cb == 0 {
		ho = lX
		goto a4
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < xQ {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = xQ + 1
jR:
	O4 = m.Env.PyObject_Vectorcall(m, ca, hn, hm, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = O4
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, O5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	xR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < xR {
		goto ea
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = xS
	if xS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	xT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < xT {
		goto eb
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = xU
	if xU != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	xV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < xV {
		goto ec
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = xW
	if xW != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ec:
	xX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < xX {
		goto ed
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = xY
	if xY != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ed:
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if x0 != 0 {
		bK = xZ
		a0 = x0
		bL = aW
		bM = hk
		goto dV
	}
	ho = lX
	goto a4
jQ:
	lZ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = lZ
	cE = *(*int32)(unsafe.Add(a, uint32(az)+8))
	xM = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < xM {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(lZ))) = xM + 1
jS:
	xN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xN {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = xN + 1
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	l2 = 3
	l3 = b + 176
	xO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xO {
		ca = cE
		hm = l2
		hn = l3
		goto a5
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xP
	if xP != 0 {
		ca = cE
		hm = l2
		hn = l3
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ca = cE
	hm = l2
	hn = l3
	goto a5
jo:
	Pb = m.Env.PyObject_GetAttr(m, bJ, x4)
	a = m.M
	l8 = Pb
	goto jp
jq:
	x6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < x6 {
		goto ee
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = x7
	if x7 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ee:
	hp = 0
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == hp {
		e0 = hp
		e1 = hp
		goto s
	}
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l9
	Pc = m.G5
	if f == Pc {
		x8 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = x8 + 14935
		Pd = m.G4
		Pe = *(*int32)(unsafe.Add(a, uint32(Pd)))
		Pf = m.Env.PyErr_Format(m, Pe, x8+104551, b)
		a = m.M
		e0 = l9
		e1 = 0
		goto s
	}
	ma = 0
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[84])))
	x9 = Fn2676(m, f, ma, Ph, b+240, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = x9
	if x9 == ma {
		e0 = l9
		e1 = ma
		goto s
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, Pi)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ya
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mb
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hq = mb
	yb = ya
	hr = mb
jU:
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Pl = Fn2677(m, yb, Pk, b+292, b+332, b+244, Pj)
	a = m.M
	switch Pl + 1 {
	case 0:
		e0 = hq
		e1 = hr
		goto s
	case 1:
		goto jV
	default:
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = l0
	yc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yc {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yc + 1
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[85])))
	md = 0
	cF = m.Env.PyObject_VectorcallMethod(m, Pn, b+176, int32(-2147483644), md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cF
	Po = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = md
	if cF == md {
		goto b6
	}
	Pp = m.Env.PyDict_SetItem(m, ae, hs, cF)
	a = m.M
	if Pp != 0 {
		goto b6
	}
	yd = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < yd {
		goto ef
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ye
	if ye != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	Pq = *(*int32)(unsafe.Add(a, uint32(b)+324))
	hq = mc
	yb = Pq
	hr = hs
	goto jU
jV:
	me = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yf = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < yf {
		goto eg
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = yg
	if yg != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
eg:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cc
	Fn2410(m, hr)
	a = m.M
	Fn2410(m, hq)
	a = m.M
	yh = m.Env.PyList_New(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = yh
	if yh == 0 {
		yi = 0
		Fn2410(m, yi)
		a = m.M
		a2 = ae
		a3 = 999
		a4 = cc
		a5 = yi
		goto d
	}
	yj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = yj
	Pr = m.G5
	if i == Pr {
		yk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = yk + 17717
		Ps = m.G4
		Pt = *(*int32)(unsafe.Add(a, uint32(Ps)))
		Pu = m.Env.PyErr_Format(m, Pt, yk+104551, b+16)
		a = m.M
		AL = 1001
		goto b8
	}
	yl = 0
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[49])))
	ym = Fn2676(m, i, yl, Pw, b+292, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ym
	yn = 1001
	if ym == yl {
		AL = yn
		goto b8
	}
	Px = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2410(m, Px)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eP
	ht = 0
	Py = *(*int32)(unsafe.Add(a, uint32(b)+272))
	hu = ht
jX:
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yo
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	PA = Fn2677(m, eP, Pz, b+240, yo, b+332, Py)
	a = m.M
	switch PA + 1 {
	case 0:
		AM = hu
		AN = yn
		AO = ht
		goto b7
	case 1:
		goto jY
	default:
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yp {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yp + 1
jZ:
	PB = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[45])))
	PC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(PC)+72))
	if yr == 0 {
		goto j0
	}
	PD = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, c, yq)
	a = m.M
	cG = PD
j1:
	if cG != 0 {
		goto j2
	}
	Fn2410(m, eQ)
	a = m.M
	a2 = ae
	a3 = 1000
	a4 = cc
	a5 = l0
	goto d
jY:
	yv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < yv {
		goto eh
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = yw
	if yw != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
eh:
	Fn2410(m, hu)
	a = m.M
	PK = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[33])))
	PL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	yy = *(*int32)(unsafe.Add(a, uint32(PL)+72))
	if yy == 0 {
		goto j3
	}
	PM = m.T0[yy].(func(*base.Module, int32, int32) int32)(m, l1, yx)
	a = m.M
	cd = PM
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cd
	if cd != 0 {
		goto j5
	}
	yz = 0
	a2 = ae
	a3 = 1005
	a4 = yz
	a5 = yz
	goto d
j6:
	Fn2410(m, eQ)
	a = m.M
	a2 = ae
	a3 = 999
	a4 = cc
	a5 = ht
	goto d
j0:
	PE = m.Env.PyObject_GetAttr(m, c, yq)
	a = m.M
	cG = PE
	goto j1
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	PF = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cG
	PH = m.Env.PyObject_VectorcallMethod(m, PG, b+176, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = PH
	Fn2410(m, l0)
	a = m.M
	ys = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ys {
		goto ei
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = yt
	if yt != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ei:
	yu = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if yu == 0 {
		Fn2410(m, eQ)
		a = m.M
		a2 = ae
		a3 = 1000
		a4 = cc
		a5 = ht
		goto d
	}
	PI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	PJ = Fn2794(m, PI, yu)
	a = m.M
	if PJ == 0 {
		hu = eQ
		goto jX
	}
	goto j6
j3:
	PN = m.Env.PyObject_GetAttr(m, l1, yx)
	a = m.M
	cd = PN
	goto j4
j5:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	PO = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	PP = m.G22
	if PO == PP {
		goto j7
	}
	hv = -2147483647
	eR = 0
	hw = bA
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	PQ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = PQ
	PR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eS
	if eS == 0 {
		yR = ae
		goto j8
	}
	yE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < yE {
		yF = eS
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = yE + 1
	PS = *(*int32)(unsafe.Add(a, uint32(b)+332))
	yF = PS
j9:
	PT = *(*int32)(unsafe.Add(a, uint32(b)+328))
	PU = m.Env.PyObject_Vectorcall(m, PT, hw, hv, yF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = PU
	Fn2410(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	yG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < yG {
		goto ej
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = yH
	if yH != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ej:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yI = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < yI {
		goto ek
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = yJ
	if yJ != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	yK = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < yK {
		goto el
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = yL
	if yL != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(b)+332))
	yM = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < yM {
		goto em
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = yN
	if yN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
em:
	yO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yO
	mm = *(*int32)(unsafe.Add(a, uint32(b)+328))
	yP = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < yP {
		goto en
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = yQ
	if yQ != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cI != 0 {
		goto ka
	}
	yR = yO
j8:
	m7 = yR
	m8 = 997
	m9 = 0
	goto aF
j7:
	cH = *(*int32)(unsafe.Add(a, uint32(mf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cH
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	yA = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < yA {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = yA + 1
kb:
	yB = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < yB {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = yB + 1
kc:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mg
	mi = 2
	mj = b + 176
	yC = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < yC {
		hv = mi
		eR = cH
		hw = mj
		goto a6
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = yD
	if yD != 0 {
		hv = mi
		eR = cH
		hw = mj
		goto a6
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
	hv = mi
	eR = cH
	hw = mj
	goto a6
ka:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eT
	PV = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[88])))
	yS = Fn2441(m, PW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = yS
	if yS == eT {
		hP = eT
		goto A
	}
	PX = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[89])))
	PY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yU = *(*int32)(unsafe.Add(a, uint32(PY)+72))
	if yU == 0 {
		goto kd
	}
	PZ = m.T0[yU].(func(*base.Module, int32, int32) int32)(m, c, yT)
	a = m.M
	aY = PZ
ke:
	if aY == 0 {
		hP = eT
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aY
	yV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yV {
		yW = aY
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = yV + 1
	P1 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	yW = P1
kf:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = yW
	P2 = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[49])))
	cJ = m.Env.PyObject_VectorcallMethod(m, P3, b+176, int32(-2147483647), hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cJ
	P4 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, P4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hx
	yX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yX {
		goto eo
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = yY
	if yY != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
eo:
	if cJ == 0 {
		hP = hx
		goto A
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+332))
	P5 = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	P6 = m.G22
	if P5 != P6 {
		hy = -2147483646
		hz = af
		goto a7
	}
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	yZ = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < yZ {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(mo))) = yZ + 1
kg:
	y0 = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < y0 {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(mp))) = y0 + 1
kh:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mp
	mr = 3
	ms = b + 176
	y1 = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < y1 {
		hy = mr
		hz = ms
		goto a7
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = y2
	if y2 != 0 {
		hy = mr
		hz = ms
		goto a7
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
	hy = mr
	hz = ms
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	P7 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P7
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	P8 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	P9 = Fn2447(m, P8, hz, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = P9
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, Qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	y3 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < y3 {
		goto ep
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y4
	if y4 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	y5 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < y5 {
		goto eq
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = y6
	if y6 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
eq:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mu
	cK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cK == mu {
		hP = mu
		goto A
	}
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hA
	Qb = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[77])))
	aZ = Fn2441(m, Qc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	if aZ == hA {
		AJ = hA
		goto b9
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Qe = m.G22
	if Qd == Qe {
		goto ki
	}
	hB = -2147483645
	ce = aZ
	hC = bA
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	Qf = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Qf
	Qg = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qh
	Qi = Fn2447(m, ce, hC, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Qi
	Qj = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Qj)
	a = m.M
	zb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < zc {
		goto er
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = zd
	if zd != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
er:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ze
	hD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hD == ze {
		AJ = zb
		goto b9
	}
	zf = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < zf {
		goto es
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = zg
	if zg != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
es:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hE
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[76])))
	eU = Fn2441(m, Ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eU
	my = 1010
	if eU == hE {
		goto cb
	}
	Qm = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[80])))
	Qn = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(Qn)+72))
	if zi == 0 {
		goto kj
	}
	Qo = m.T0[zi].(func(*base.Module, int32, int32) int32)(m, eU, zh)
	a = m.M
	mz = Qo
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mz
	if mz == 0 {
		goto cb
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zj = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < zj {
		goto et
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = zk
	if zk != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
et:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mB
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[81])))
	Qs = m.G5
	zl = Fn2683(m, l1, Qr, Qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = zl
	if zl != 0 {
		goto kl
	}
	hH = mB
	hI = 1014
a9:
	zC = 0
	AE = hH
	AF = hI
	AG = zC
	AH = zC
	goto ca
kd:
	P0 = m.Env.PyObject_GetAttr(m, c, yT)
	a = m.M
	aY = P0
	goto ke
ki:
	mv = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mv
	cL = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	y7 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < y7 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(mv))) = y7 + 1
km:
	y8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < y8 {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = y8 + 1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	mw = 4
	mx = b + 176
	y9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < y9 {
		hB = mw
		ce = cL
		hC = mx
		goto a8
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = za
	if za != 0 {
		hB = mw
		ce = cL
		hC = mx
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	hB = mw
	ce = cL
	hC = mx
	goto a8
kj:
	Qp = m.Env.PyObject_GetAttr(m, eU, zh)
	a = m.M
	mz = Qp
	goto kk
ko:
	bK = cI
	a0 = zB
	bL = 0
	bM = hD
	goto dV
kl:
	Qt = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[82])))
	Qv = m.G5
	cM = Fn2683(m, l1, Qu, Qv)
	a = m.M
	if cM == 0 {
		hH = mB
		hI = 1016
		goto a9
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Qw = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	Qx = m.G22
	if Qw == Qx {
		goto kp
	}
	hF = -2147483646
	eV = 0
	hG = bA
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cM
	Qy = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Qy
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Qz
	QA = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eW
	if eW != 0 {
		goto kq
	}
	hH = cM
	hI = my
	goto a9
kp:
	cN = *(*int32)(unsafe.Add(a, uint32(mC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < zm {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = zm + 1
kr:
	zn = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < zn {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = zn + 1
ks:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mD
	mF = 3
	mG = b + 176
	zo = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < zo {
		hF = mF
		eV = cN
		hG = mG
		goto ba
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = zp
	if zp != 0 {
		hF = mF
		eV = cN
		hG = mG
		goto ba
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
	hF = mF
	eV = cN
	hG = mG
	goto ba
kq:
	zq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < zq {
		zr = eW
		goto kt
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = zq + 1
	QB = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zr = QB
kt:
	QC = *(*int32)(unsafe.Add(a, uint32(b)+328))
	QD = m.Env.PyObject_Vectorcall(m, QC, hG, hF, zr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QD
	Fn2410(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zs = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < zs {
		goto eu
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = zt
	if zt != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	zu = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < zu {
		goto ev
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = zv
	if zv != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zw = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < zw {
		goto ew
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(mI))) = zx
	if zx != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mI)
	a = m.M
ew:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zy
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	zz = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < zz {
		goto ex
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(mJ))) = zA
	if zA != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mJ)
	a = m.M
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	zB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if zB != 0 {
		goto ko
	}
	hH = zy
	hI = my
	goto a9
jk:
	QH = m.Env.PyObject_GetAttr(m, c, zE)
	a = m.M
	a1 = QH
	goto jl
jm:
	zH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zH {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = zH + 1
ku:
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = zI
	QI = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	QK = m.Env.PyObject_VectorcallMethod(m, QJ, b+176, int32(-2147483647), zI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = QK
	zJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zJ {
		goto ey
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zK
	if zK != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ey:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	zL = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < zL {
		goto ez
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = zM
	if zM != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
ez:
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mM
	zN = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if zN == mM {
		AB = mM
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = zN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	QL = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = QL
	mN = 0
	QM = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[91])))
	QO = m.Env.PyObject_VectorcallMethod(m, QN, b+176, int32(-2147483645), mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QO
	QP = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, QP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(b)+324))
	zO = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < zO {
		goto eA
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = zP
	if zP != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
eA:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zQ
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO == zQ {
		AB = mN
		goto cc
	}
	zR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < zR {
		goto eB
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = zS
	if zS != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eB:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hJ
	QQ = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[77])))
	eX = Fn2441(m, QR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eX
	if eX == hJ {
		Az = hJ
		goto cd
	}
	QS = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	QT = m.G22
	if QS != QT {
		hK = -2147483645
		hL = bA
		goto bb
	}
	mP = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	zT = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < zT {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = zT + 1
kv:
	zU = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < zU {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = zU + 1
kw:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mQ
	mS = 4
	mT = b + 176
	zV = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < zV {
		hK = mS
		hL = mT
		goto bb
	}
	zW = zV + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = zW
	if zW != 0 {
		hK = mS
		hL = mT
		goto bb
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
	hK = mS
	hL = mT
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	QU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = QU
	QV = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = QW
	QX = *(*int32)(unsafe.Add(a, uint32(b)+328))
	QY = Fn2447(m, QX, hL, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = QY
	QZ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, QZ)
	a = m.M
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = zX
	mU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	zY = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < zY {
		goto eC
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(mU))) = zZ
	if zZ != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, mU)
	a = m.M
eC:
	z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = z0
	cP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cP == z0 {
		Az = zX
		goto cd
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < z1 {
		goto eD
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = z2
	if z2 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
eD:
	z3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = z3
	Q0 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[7])))
	Q1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Q1)+72))
	if z5 == z3 {
		goto kx
	}
	Q2 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, l0, z4)
	a = m.M
	cf = Q2
ky:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cf
	if cf != 0 {
		goto kz
	}
	mV = 0
	Ab = mV
	Ac = mV
	Ad = mV
kA:
	j = bK
	k = a0
	l = bL
	n = bM
	o = ab
	p = P
	q = Q
	r = R
	s = K
	t = L
	u = D
	v = i
	w = c
	x = h
	y = f
	z = g
	F = Ab
	G = 1023
	H = Ac
	I = Ad
	A = cP
	goto a
kx:
	Q3 = m.Env.PyObject_GetAttr(m, l0, z4)
	a = m.M
	cf = Q3
	goto ky
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Q9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Ra = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Rb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn2774(m, eg, Q9, Ra, Rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hM
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[6])))
	eY = Fn2496(m, ai, Rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eY
	Ae = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ae {
		goto eE
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Af
	if Af != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
eE:
	if eY != 0 {
		goto kC
	}
	ia = bK
	ib = a0
	ic = bL
	id = bM
	ie = ab
	ig = P
	ih = Q
	ii = R
	ij = K
	ik = L
	il = D
	im = i
	in = c
	io = h
	ip = f
	iq = g
	ir = cP
	goto aw
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cf
	z6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < z6 {
		z7 = cf
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = z6 + 1
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	z7 = Q4
kD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = z7
	mW = 0
	Q5 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[93])))
	Q7 = m.Env.PyObject_VectorcallMethod(m, Q6, b+176, int32(-2147483646), mW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Q7
	Q8 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, Q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	z8 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < z8 {
		goto eF
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = z9
	if z9 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if hM != 0 {
		goto kB
	}
	Aa = 0
	Ab = Aa
	Ac = mW
	Ad = Aa
	goto kA
kC:
	Ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Ag {
		goto eG
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Ah
	if Ah != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
eG:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mY
	Re = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Rf = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn2774(m, ed, Re, Rf, Rg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hM
	Rh = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[6])))
	eZ = Fn2496(m, Y, Ri)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eZ
	Ai = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= Ai {
		goto eH
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Aj
	if Aj != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eH:
	if eZ != 0 {
		goto gr
	}
	d = b
	cT = bK
	cU = T
	cV = O
	fF = by
	cW = a0
	cX = bL
	cY = bM
	cZ = ab
	c0 = P
	c1 = Q
	c2 = R
	c3 = K
	c4 = L
	c5 = D
	c6 = i
	c7 = c
	c8 = h
	c9 = f
	da = g
	db = ah
	dc = mY
	dd = cP
	fG = ea
	bS = 0
	goto m
ft:
	RA = m.Env.PyObject_GetAttr(m, bP, B2)
	a = m.M
	a7 = RA
	goto fu
fv:
	B4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < B4 {
		goto eI
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = B5
	if B5 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
eI:
	RB = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	RC = m.G22
	if RB == RC {
		goto kE
	}
	co = a7
	h1 = -2147483647
	h2 = af
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn
	RD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = RD
	RE = Fn2447(m, co, h2, h1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = RE
	RF = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, RF)
	a = m.M
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Cb {
		goto eJ
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Cc
	if Cc != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
eJ:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if Cd == 0 {
		h3 = Ca
		goto aB
	}
	np = 0
	Fn2495(m, Cd, np, np, cn)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Ce = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < Ce {
		goto eK
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = Cf
	if Cf != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	h3 = np
	goto aB
kE:
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = nm
	fj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	B6 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < B6 {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(nm))) = B6 + 1
kF:
	B7 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < B7 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = B7 + 1
kG:
	nn = 2
	no = b + 176
	B8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < B8 {
		co = fj
		h1 = nn
		h2 = no
		goto bc
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = B9
	if B9 != 0 {
		co = fj
		h1 = nn
		h2 = no
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	co = fj
	h1 = nn
	h2 = no
	goto bc
fp:
	nt = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = nt
	fl = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < Cq {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = Cq + 1
kH:
	Cr = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Cr {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = Cr + 1
kI:
	nu = 1
	nv = b + 228
	Cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Cs {
		bQ = fl
		h5 = nu
		h6 = nv
		goto aA
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Ct
	if Ct != 0 {
		bQ = fl
		h5 = nu
		h6 = nv
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bQ = fl
	h5 = nu
	h6 = nv
	goto aA
fq:
	Cu = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Cu {
		Cv = fm
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = Cu + 1
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Cv = RZ
kJ:
	R0 = m.Env.PyObject_Vectorcall(m, bQ, h6, h5, Cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R0
	R1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, R1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 0
	nw = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Cw = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < Cw {
		goto eL
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(nw))) = Cx
	if Cx != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 0
	Cy = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Cy {
		goto eM
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Cz
	if Cz != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eM:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	CA = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < CA {
		goto eN
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = CB
	if CB != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
eN:
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < CD {
		goto eO
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = CE
	if CE != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eO:
	CF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if CF == 0 {
		cp = CC
		cq = gy
		cr = 0
		cs = 0
		goto g
	}
	h7 = 0
	Fn2495(m, CF, h7, h7, h7)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(b)+332))
	CG = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < CG {
		goto eP
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = CH
	if CH != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 0
	h8 = gy
	h9 = h7
	goto x
fo:
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn2410(m, Sn)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	So = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn2410(m, So)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cS
	Sp = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn2410(m, Sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cS
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Sr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn2774(m, eg, Sq, Sr, Ss)
	a = m.M
	St = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn2410(m, St)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cS
	Su = *(*int32)(unsafe.Add(a, uint32(b)+316))
	Fn2410(m, Su)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cS
	Sv = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn2410(m, Sv)
	a = m.M
	Sw = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[6])))
	fn = Fn2496(m, Y, Sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	C8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < C8 {
		goto eQ
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = C9
	if C9 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eQ:
	if fn == 0 {
		Dp = j
		Dq = k
		Dr = l
		Ds = n
		Dt = o
		Du = p
		Dv = q
		Dw = r
		Dx = s
		Dy = t
		Dz = u
		DA = v
		DB = w
		DC = x
		DD = y
		DE = z
		DF = cS
		DG = ea
		DH = A
		goto bv
	}
	Da = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Da {
		goto eR
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Db
	if Db != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	fo = j
	fp = k
	fq = l
	fr = n
	fs = o
	ft = p
	fu = q
	fv = r
	fw = s
	fx = t
	fy = u
	fz = v
	fA = w
	fB = x
	fC = y
	fD = z
	fE = A
	goto bt
fm:
	Sf = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	nC = Sf
	goto fn
fk:
	SL = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	nG = SL
	goto fl
fi:
	nJ = 0
	DK = *(*int32)(unsafe.Add(a, uint32(is)))
	if !(DK <= 1073741823) {
		fH = b
		fI = fo
		fJ = T
		fK = O
		fL = fp
		fM = fq
		fN = fr
		fO = fs
		fP = ft
		fQ = fu
		fR = fv
		fS = fw
		fT = fx
		fU = fy
		fV = fz
		fW = fA
		fX = fB
		fY = fC
		fZ = fD
		f0 = ah
		f1 = nJ
		f2 = fE
		goto v
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = DL
	if DL != 0 {
		fH = b
		fI = fo
		fJ = T
		fK = O
		fL = fp
		fM = fq
		fN = fr
		fO = fs
		fP = ft
		fQ = fu
		fR = fv
		fS = fw
		fT = fx
		fU = fy
		fV = fz
		fW = fA
		fX = fB
		fY = fC
		fZ = fD
		f0 = ah
		f1 = nJ
		f2 = fE
		goto v
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	fH = b
	fI = fo
	fJ = T
	fK = O
	fL = fp
	fM = fq
	fN = fr
	fO = fs
	fP = ft
	fQ = fu
	fR = fv
	fS = fw
	fT = fx
	fU = fy
	fV = fz
	fW = fA
	fX = fB
	fY = fC
	fZ = fD
	f0 = ah
	f1 = nJ
	f2 = fE
	goto v
eS:
	ac = 0
	f3 = DX
	de = DY
	df = ac
	dg = ac
	dh = ac
	di = ac
	dj = ac
	dk = ac
	dl = ac
	dm = ac
	dn = ac
	do = ac
	dp = ac
	dq = ac
	dr = ac
	ds = ac
	dt = ac
	du = au
	dv = an
	dw = ac
	goto ak
fe:
	DW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < DW {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = DW + 1
kK:
	DX = an
	DY = 0
	goto eS
ff:
	S5 = m.Env.PyObject_GetAttr(m, l0, DN)
	a = m.M
	a9 = S5
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = a9
	DQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < DQ {
		DR = a9
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = DQ + 1
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	DR = S6
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = DR
	nK = 0
	S7 = m.G1
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)+uint32(_consts[93])))
	S9 = m.Env.PyObject_VectorcallMethod(m, S8, b+176, int32(-2147483646), nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = S9
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn2410(m, Ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = nK
	DS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < DS {
		goto eT
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = DT
	if DT != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
eT:
	DU = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if DU == 0 {
		aE = nK
		aF = au
		aG = an
		aH = DP
		goto b
	}
	DV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = DV
	DX = DU
	DY = DV
	goto eS
fd:
	To = *(*int32)(unsafe.Add(a, uint32(d)+296))
	Fn2410(m, To)
	a = m.M
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = nP
	Tp = *(*int32)(unsafe.Add(a, uint32(d)+324))
	Fn2410(m, Tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = nP
	Tq = *(*int32)(unsafe.Add(a, uint32(d)+328))
	Fn2410(m, Tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = nP
	Fn2774(m, d2, bB, d3, bC)
	a = m.M
	fH = d
	fI = cT
	fJ = cU
	fK = cV
	fL = cW
	fM = cX
	fN = cY
	fO = cZ
	fP = c0
	fQ = c1
	fR = c2
	fS = c3
	fT = c4
	fU = c5
	fV = c6
	fW = c7
	fX = c8
	fY = c9
	fZ = da
	f0 = db
	f1 = dc
	f2 = dd
	goto v
fb:
	Ti = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	nN = Ti
	goto fc
fa:
	nR = m.G5
	*(*int32)(unsafe.Add(a, uint32(nR))) = Eu + 1
	dV = nR
	dW = fH
	bb = fI
	bc = fJ
	bd = fK
	be = nR
	bf = fL
	bg = fM
	bh = fN
	bi = fO
	bj = fP
	bk = fQ
	bl = fR
	bm = fS
	bn = fT
	bo = fU
	bp = fV
	bq = fW
	br = fX
	bs = fY
	bt = fZ
	bu = f0
	bv = f1
	bw = f2
	goto l
e9:
	EE = *(*int32)(unsafe.Add(a, uint32(iB)))
	if !(EE <= 1073741823) {
		dV = f3
		dW = b
		bb = de
		bc = T
		bd = O
		be = bD
		bf = df
		bg = dg
		bh = dw
		bi = dh
		bj = di
		bk = dj
		bl = dk
		bm = dl
		bn = dm
		bo = dn
		bp = do
		bq = dp
		br = dq
		bs = dr
		bt = ds
		bu = dt
		bv = du
		bw = dv
		goto l
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = EF
	if EF != 0 {
		dV = f3
		dW = b
		bb = de
		bc = T
		bd = O
		be = bD
		bf = df
		bg = dg
		bh = dw
		bi = dh
		bj = di
		bk = dj
		bl = dk
		bm = dl
		bn = dm
		bo = dn
		bp = do
		bq = dp
		br = dq
		bs = dr
		bt = ds
		bu = dt
		bv = du
		bw = dv
		goto l
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	dV = f3
	dW = b
	bb = de
	bc = T
	bd = O
	be = bD
	bf = df
	bg = dg
	bh = dw
	bi = dh
	bj = di
	bk = dj
	bl = dk
	bm = dl
	bn = dm
	bo = dn
	bp = do
	bq = dp
	br = dq
	bs = dr
	bt = ds
	bu = dt
	bv = du
	bw = dv
	goto l
}
func Fn8825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, rX, b, gV, rY, gW, rZ, gX, r0, r1, aP, ch, gY, gZ, g0, g1 int32
	var g2, r2, ej, r3, ci, g3, g4, r4, r5, r6, ek, cj, g5, g6, g7, g8 int32
	var g9, ha, r7, el, r8, ck, hb, hc, r9, sa, sb, hd, em, sc, he, sd int32
	var hf, se, sf, ah, cl, aQ, sg, hg, sh, hh, si, sj, en, hi, hj, hk int32
	var sk, eo, sl, cm, hl, hm, sm, sn, so, ep, aR, sp, hn, sq, ho, sr int32
	var ss, eq, hp, hq, st, df, hr, hs, er, ht, hu, su, hv, sv, hw, sw int32
	var sx, aS, hx, hy, hz, hA, hB, sy, hC, sz, hD, sA, sB, ai, bx, aj int32
	var sC, hE, sD, hF, sE, sF, y, hG, hH, es, sG, et, hI, hJ, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, cn, sS, aT, eu, hK, ev, sT int32
	var hL, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, co, aU, hM, hN int32
	var s5, s6, s7, ew, hO, hP, hQ, hR, hS, hT, by, hU, hV, hW, hX, ex int32
	var s8, s9, ta, tb, tc, hY, hZ, ey, h0, bz, ez, h1, h2, td, h3, te int32
	var h4, tf, tg, ak, eA, bA, th, h5, ti, h6, tj, tk, S, h7, h8, tl int32
	var tm, tn, to, h9, ia, ib, ic, id, tp, ie, tq, ig, tr, ts, al, eB int32
	var tt, ih, tu, ii, tv, tw, eC, ij, ik, tx, ay, ty, tz, tA, il, im int32
	var in, io, ip, iq, ir, tB, is, tC, it, tD, tE, am, eD, az, tF, iu int32
	var tG, iv, tH, tI, B, iw, ix, eE, tJ, iy, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, dg, iz, iA, eF, iB, tV, tW, tX, iC, iD, bB int32
	var eG, iE, iF, cp, tY, tZ, iG, iH, iI, t0, eH, iJ, bC, eI, iK, iL int32
	var t1, iM, t2, iN, t3, t4, aV, bD, aW, iO, iP, iQ, t5, iR, t6, iS int32
	var t7, t8, Y, iT, iU, iV, iW, t9, ua, ub, uc, Z, iX, iY, ud, iZ int32
	var ue, i0, uf, ug, eJ, i1, i2, uh, aA, ui, uj, uk, i3, i4, i5, i6 int32
	var i7, i8, i9, ul, ja, um, jb, un, uo, an, bE, cq, up, jc, uq, jd int32
	var ur, us, eK, je, jf, T, eL, ut, jg, jh, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, bF, bG, ji, jj, aX, eM, uF, jk, uG, uH, uI int32
	var uJ, uK, uL, uM, uN, uO, uP, uQ, cr, dh, eN, uR, uS, uT, uU, uV int32
	var jl, jm, jn, jo, jp, jq, jr, bH, js, jt, eO, ju, jv, cs, uW, uX int32
	var uY, jw, jx, eP, di, jy, bI, eQ, jz, jA, uZ, jB, u0, jC, u1, u2 int32
	var ao, eR, u3, jD, u4, jE, u5, u6, U, jF, jG, u7, u8, u9, va, jH int32
	var jI, jJ, jK, jL, jM, vb, dj, vc, dk, vd, ve, C, dl, ct, vf, vg int32
	var vh, vi, vj, vk, vl, cu, jN, jO, dm, vm, cv, eS, jP, jQ, aY, dn int32
	var vn, vo, jR, jS, vp, jT, vq, vr, V, jU, jV, vs, vt, jW, jX, eT int32
	var vu, jY, eU, jZ, j0, aZ, j1, o, n, cw, vv, vw, j2, do, vx, eV int32
	var j3, eW, j4, j5, eX, dp, vy, eY, j6, vz, vA, vB, eZ, j7, j8, j9 int32
	var vC, ka, vD, kb, vE, vF, a0, kc, kd, vG, e0, vH, vI, vJ, e1, ke int32
	var kf, kg, e, vK, vL, vM, vN, kh, ki, kj, kk, vO, kl, vP, km, vQ int32
	var vR, bJ, e2, e3, vS, kn, vT, ko, vU, vV, e4, e5, kp, kq, vW, bK int32
	var vX, vY, vZ, kr, ks, v0, dq, kt, ku, kv, e6, kw, v1, kx, v2, ky int32
	var v3, v4, z, dr, cx, e7, v5, e8, kz, kA, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, cy, wh, e9, a1, kB, kC, wi, wj, wk, kD, kE int32
	var kF, bL, kG, kH, ds, wl, wm, wn, wo, wp, kI, kJ, kK, kL, dt, fa int32
	var kM, kN, kO, kP, kQ, wq, kR, wr, kS, ws, wt, cz, kT, wu, kU, wv int32
	var ww, wx, du, wy, wz, a2, fb, kV, kW, cA, wA, wB, aB, aC, wC, bM int32
	var kX, kY, kZ, cB, k0, k1, k2, k3, wD, wE, a3, a4, k4, k5, dv, k6 int32
	var wF, k7, wG, k8, wH, wI, dw, dx, wJ, aD, k9, wK, wL, wM, fc, la int32
	var lb, lc, ld, le, ap, lf, wN, wO, lg, lh, dy, li, wP, lj, fd, lk int32
	var ll, cC, wQ, wR, wS, wT, fe, lm, ln, wU, wV, wW, cD, lo, ff, lp int32
	var cE, fg, lq, O, fh, lr, ls, fi, wX, fj, bN, lt, lu, lv, lw, fk int32
	var wY, lx, ly, wZ, w0, w1, lz, w2, w3, lA, lB, lC, lD, lE, lF, lG int32
	var lH, cF, a5, lI, lJ, lK, aa, w4, w5, w6, w7, lL, lM, lN, cG, w8 int32
	var w9, aq, cH, a6, lO, xa, xb, lP, xc, lQ, xd, xe, a7, xf, xg, fl int32
	var bO, lR, lS, fm, fn, lT, lU, a8, dz, dA, xh, lV, xi, xj, lW, lX int32
	var lY, lZ, l3, l4, l5, l6, l7, dB, fo, l8, l9, ma, xk, h, i, j int32
	var f, mb, mc, xl, md, xm, me, xn, xo, aE, dC, W, mf, xp, xq, mg int32
	var mh, fp, xr, mi, fq, fr, mj, mk, ml, mm, g, mn, mo, mp, k, l int32
	var aF, xs, xt, mq, cI, xu, fs, mr, ft, ms, fu, mt, dD, fv, mu, xv int32
	var xw, xx, mv, mw, mx, xy, my, xz, xA, ar, dE, xB, mz, xC, mA, xD int32
	var xE, fw, xF, xG, fx, bP, mB, mC, fy, fz, mD, mE, a9, dF, dG, xH int32
	var xI, mF, bQ, xJ, fA, mG, mH, mI, mJ, mK, fB, mL, mM, mN, xK, xL int32
	var cJ, mO, xM, xN, fC, cK, mP, mQ, fD, fE, fF, mR, mS, cL, dH, dI int32
	var xO, xP, xQ, mT, cM, fG, mU, mV, mW, mX, mY, as, mZ, xR, xS, m0 int32
	var m1, dJ, m2, xT, m3, fH, m4, m5, cN, xU, xV, xW, xX, m6, m7, xY int32
	var xZ, x0, cO, m8, fI, m9, cP, fJ, na, nb, fK, nc, nd, fL, ne, x1 int32
	var fM, bR, x2, nf, ng, fN, nh, ni, x3, nj, nk, x4, x5, x6, x7, x8 int32
	var x9, fO, nl, nm, nn, no, np, nq, nr, ns, cQ, D, nt, nu, nv, nw int32
	var A, nx, ny, ya, yb, yc, yd, nz, nA, ye, aG, yf, fP, ba, yg, nB int32
	var fQ, nC, fR, nD, yh, cR, cS, cT, nE, yi, nF, yj, nG, yk, yl, fS int32
	var ym, yn, bS, bT, nH, nI, fT, fU, nJ, nK, aH, bb, dK, dL, yo, nL int32
	var yp, nM, nN, fV, nO, nP, nQ, nR, fW, nS, nT, nU, nV, P, yq, yr int32
	var ys, yt, yu, yv, yw, yx, yy, yz, nW, nX, ab, nY, yA, yB, at, yC int32
	var yD, bU, fX, yE, yF, fY, fZ, nZ, n0, n1, n2, n3, dM, bV, n4, yG int32
	var bc, n5, bd, n6, n7, n8, n9, oa, ob, f0, oc, od, oe, yH, of, f1 int32
	var og, oh, oi, oj, yI, f2, yJ, f3, f4, f5, f6, dN, aI, ok, ol, om int32
	var yK, yL, yM, yN, yO, yP, bW, f7, be, bf, ac, on, ad, ae, f8, oo int32
	var op, oq, dO, au, or, os, bX, yQ, f9, bg, yR, ot, ga, ou, gb, ov int32
	var yS, bY, av, aw, ow, yT, ox, yU, oy, yV, yW, bZ, gc, yX, yY, yZ int32
	var b0, gd, oz, oA, ge, gf, gg, oB, oC, dP, aJ, dQ, y0, oD, b1, oE int32
	var oF, oG, oH, gh, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, dR, oV, oW, oX, dS, oY, oZ, o0, dT, o1, o2, o3, o4, y1, dU int32
	var bh, aK, y2, o5, y3, y4, y5, y6, y7, gi, o6, o7, gj, y8, o8, gk int32
	var o9, y9, za, gl, zb, pa, bi, aL, zc, pb, zd, ze, zf, zg, zh, gm int32
	var pc, pd, gn, zi, pe, gp, pf, zj, zk, gq, zl, pg, aM, af, zm, ph int32
	var zn, zo, zp, zq, zr, pi, gr, pj, gs, gt, pk, pl, gu, pm, zs, cU int32
	var pn, zt, gv, po, gw, pp, zu, cV, pq, zv, gx, zw, cW, pr, ps, zx int32
	var zy, zz, pt, Q, pu, zA, gy, zB, cX, pv, pw, zC, zD, zE, px, X int32
	var py, zF, gz, zG, cY, pz, pA, zH, zI, zJ, pB, bj, zK, zL, gA, gB int32
	var pC, pD, pE, pF, b2, pG, bk, pH, zM, bl, pI, gC, pJ, pK, pL, pM int32
	var pN, pO, pP, pQ, gD, pR, pS, pT, bm, gE, zN, zO, pU, zP, pV, zQ int32
	var zR, b3, zS, zT, cZ, c0, pW, pX, gF, gG, pY, pZ, aN, dV, bn, dW int32
	var p0, zU, p1, p2, p3, p4, p5, p6, p7, p8, c1, dX, p9, qa, zV, zW int32
	var bo, qb, qc, zX, qd, qe, b4, b5, b6, b7, b8, b9, ca, cb, cc, qf int32
	var zY, qg, zZ, qh, z0, z1, ag, qi, qj, z2, qk, z3, z4, ql, c2, dY int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, p, q, r, s, t int32
	var u, v, w, x, gH, qx, qy, qz, qA, qB, dZ, bp, bq, br, bs, bt int32
	var c3, bu, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, d0, qM, qN, qO int32
	var ax, z5, gI, z6, qP, qQ, gJ, qR, c4, qS, gK, qT, cd, gL, ce, qU int32
	var qV, qW, d1, qX, qY, qZ, q0, q1, q2, cf, d2, d3, z7, z8, d4, q3 int32
	var q4, q5, q6, q7, q8, cg, c5, q9, d5, ra, rb, rc, rd, re, rf, rg int32
	var d6, c6, aO, bv, d7, z9, Aa, gM, gN, rh, ri, gO, gP, gQ, rj, rk int32
	var d8, d9, Ab, Ac, rl, gR, ea, rm, rn, gS, ro, rp, rq, rr, rs, bw int32
	var c, d, rt, ru, rv, c7, E, F, G, H, I, J, K, L, N, eb int32
	var rw, rx, ec, ry, rz, ed, rA, rB, ee, rC, rD, ef, rE, rF, rG, gT int32
	var gU, c8, c9, da, db, dc, dd, de, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, eg, eh, rV, rW, ei int32
	_, _, _, _, _, _, _, _ = wx, wT, wW, w1, xX, x0, x6, z8
	R = 0
	rX = m.G0
	b = rX - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	gV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gV {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gV + 1
cL:
	rY = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[94])))
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(rZ)+72))
	if gX == 0 {
		goto cM
	}
	r0 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aP = r0
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aP
	ch = 376
	if aP == 0 {
		bw = ch
		goto g
	}
	gY = 0
	gZ = m.Env.PySequence_Contains(m, aP, l1)
	a = m.M
	if gZ < gY {
		c = gY
		d = ch
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if gZ == 1 {
		goto cO
	}
	g2 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[95])))
	ej = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[96])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, r2, ej, r3)
	a = m.M
	if ci == 0 {
		goto cP
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = g3 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	cj = ci
cR:
	g5 = 0
	g6 = m.Env.PySequence_Contains(m, cj, l1)
	a = m.M
	if g6 < g5 {
		c = g5
		d = ch
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < g7 {
		goto aE
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = g8
	if g8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if g6 != 1 {
		goto cS
	}
cO:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g9
	ha = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[95])))
	el = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[97])))
	r8 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, r7, el, r8)
	a = m.M
	if ck == g9 {
		goto cT
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hb {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hb + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	d7 = ck
cV:
	z9 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Aa = m.G22
	if z9 == Aa {
		goto cW
	}
	d8 = b + 160 | 4
	d9 = -2147483645
z:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rl = 0
	gR = Fn8623(m, Ac, d8, d9, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gR
	ea = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ea == rl {
		goto A
	}
	rm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < rm {
		goto A
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = rn
	if rn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ro = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ro {
		goto aF
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = rp
	if rp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aF:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rq
	if gR != 0 {
		goto cX
	}
	c = rq
	d = 377
a:
	rt = c
	ru = d
	rv = 0
cY:
	c7 = 0
	E = l2
	F = rt
	G = c7
	H = ru
	I = c7
	J = rv
	K = c7
	L = c7
	N = c7
c:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if eb == 0 {
		goto B
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rw {
		goto B
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = rx
	if rx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ec == 0 {
		goto C
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ry {
		goto C
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rz
	if rz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ed == 0 {
		goto D
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rA {
		goto D
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rB
	if rB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
D:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ee == 0 {
		goto E
	}
	rC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rC {
		goto E
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rD
	if rD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
E:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef == 0 {
		goto F
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rE {
		goto F
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rF
	if rF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
F:
	rG = m.G1
	Fn8637(m, rG+80087, H, rG+2181)
	a = m.M
	gT = 0
	gU = E
	c8 = F
	c9 = G
	da = I
	db = J
	dc = K
	dd = L
	de = N
cZ:
	if da == 0 {
		goto G
	}
	rH = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rH {
		goto G
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = rI
	if rI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
G:
	if c9 == 0 {
		goto H
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rJ {
		goto H
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rK
	if rK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
H:
	if dc == 0 {
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rL {
		goto I
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = rM
	if rM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
I:
	if de == 0 {
		goto J
	}
	rN = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < rN {
		goto J
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = rO
	if rO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
J:
	if dd == 0 {
		goto K
	}
	rP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < rP {
		goto K
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = rQ
	if rQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
K:
	if db == 0 {
		goto L
	}
	rR = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rR {
		goto L
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rS
	if rS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
L:
	if c8 == 0 {
		goto M
	}
	rT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < rT {
		goto M
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = rU
	if rU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
M:
	if gU == 0 {
		ei = gT
		goto N
	}
	eg = gT
	eh = gU
c0:
	rV = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rV {
		ei = eg
		goto N
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rW
	if rW != 0 {
		ei = eg
		goto N
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	ei = eg
N:
	m.G0 = b + 208
	return ei
cM:
	r1 = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aP = r1
	goto cN
g:
	c = 0
	d = bw
	goto a
aG:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rs
	c = rs
	d = rr
	goto a
cS:
	sc = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[98])))
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(sd)+72))
	if hf == 0 {
		goto c1
	}
	se = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	ah = se
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ah
	cl = 0
	aQ = 379
	if ah == cl {
		c = cl
		d = aQ
		goto a
	}
	sg = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[99])))
	sh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if hh == 0 {
		goto c3
	}
	si = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ah, hg)
	a = m.M
	en = si
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	if en == 0 {
		c = cl
		d = aQ
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hi {
		goto aH
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hj
	if hj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	hk = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[95])))
	eo = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[100])))
	sl = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, sk, eo, sl)
	a = m.M
	if cm == 0 {
		goto c5
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hl {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hl + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cm
	aR = cm
c7:
	sp = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[101])))
	sq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(sq)+72))
	if ho == 0 {
		goto c8
	}
	sr = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aR, hn)
	a = m.M
	eq = sr
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eq
	if eq == 0 {
		c = cl
		d = aQ
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hp {
		goto aI
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hq
	if hq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	st = *(*int32)(unsafe.Add(a, uint32(b)+200))
	df = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hr {
		goto aJ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = hs
	if hs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ht = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aK:
	if df == st {
		goto aL
	}
	su = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[102])))
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if hw == 0 {
		goto da
	}
	sw = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	aS = sw
db:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aS
	if aS == 0 {
		bw = aQ
		goto g
	}
	hx = 0
	hy = m.Env.PySequence_Contains(m, aS, l1)
	a = m.M
	if hy < hx {
		c = hx
		d = aQ
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto aM
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if hy != 0 {
		goto aL
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hB
	sy = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[103])))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(sz)+72))
	if hD == hB {
		goto dc
	}
	sA = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	ai = sA
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	bx = 0
	aj = 380
	if ai == bx {
		c = bx
		d = aj
		goto a
	}
	sC = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[104])))
	sD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if hF == 0 {
		goto de
	}
	sE = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, ai, hE)
	a = m.M
	y = sE
df:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y
	if y == 0 {
		c = bx
		d = aj
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hG {
		goto aN
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hH
	if hH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	es = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sG = m.G25
	if es != sG {
		goto dg
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		hJ = et
		goto dh
	}
	hI = et + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hI
	hJ = hI
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	aT = y
	eu = hJ
di:
	if 1073741823 < eu {
		goto aO
	}
	hK = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sT = m.G25
	if ev != sT {
		goto dj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hL {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hL + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	aU = l1
dl:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hN
	s5 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	s6 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	s7 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ew = 25
	hO = s6 + s7 + ew
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	hQ = 31
	hR = 2
	hS = 7
	hT = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	by = Fn8790(m, b+160, 5, hO, hP<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hP)>>(uint(hR)%32))&hS|(hT<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hT)>>(uint(hR)%32))&hS))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	if by == 0 {
		c = bx
		d = aj
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto aP
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hW {
		goto aQ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hX
	if hX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aQ:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ex
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	s9 = m.G26
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = Fn8623(m, ta, b+120, -2147483647, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8603(m, tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	hY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hY {
		goto aR
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hZ
	if hZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aR:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h0 == ey {
		c = ey
		d = aj
		goto a
	}
	bz = 0
	Fn8672(m, h0, bz, bz, bz)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < h1 {
		aO = bz
		bv = aj
		goto i
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = h2
	if h2 != 0 {
		aO = bz
		bv = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	aO = bz
	bv = aj
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	c = aO
	d = bv
	goto a
cP:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto dm
	}
	r4 = m.G17
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, g4, r5)
	a = m.M
	if r6 == 0 {
		rr = ch
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	ek = Fn8640(m, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ek
	if ek == 0 {
		bw = ch
		goto g
	}
	cj = ek
	goto cR
cT:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aS
	}
	r9 = m.G17
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, hc, sa)
	a = m.M
	if sb != 0 {
		goto dn
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hd
	c = hd
	d = 377
	goto a
aS:
	em = Fn8640(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = em
	if em != 0 {
		d7 = em
		goto cV
	}
	c = 0
	d = 377
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
c1:
	sf = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	ah = sf
	goto c2
c3:
	sj = m.Env.PyObject_GetAttr(m, ah, hg)
	a = m.M
	en = sj
	goto c4
c5:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto do
	}
	sm = m.G17
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_GivenExceptionMatches(m, hm, sn)
	a = m.M
	if so == 0 {
		rr = aQ
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	ep = Fn8640(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ep
	if ep == 0 {
		c = cl
		d = aQ
		goto a
	}
	aR = ep
	goto c7
c8:
	ss = m.Env.PyObject_GetAttr(m, aR, hn)
	a = m.M
	eq = ss
	goto c9
aL:
	td = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[98])))
	te = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(te)+72))
	if h4 == 0 {
		goto dp
	}
	tf = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, l0, h3)
	a = m.M
	ak = tf
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	eA = 0
	bA = 381
	if ak == eA {
		c = eA
		d = bA
		goto a
	}
	th = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[107])))
	ti = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if h6 == 0 {
		goto dr
	}
	tj = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, ak, h5)
	a = m.M
	S = tj
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == 0 {
		c = eA
		d = bA
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h7 {
		goto aT
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h8
	if h8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	tl = m.G12
	if S == tl {
		goto aU
	}
	tm = m.G11
	if S == tm {
		goto aU
	}
	tn = m.G5
	if S != tn {
		goto dt
	}
aU:
	to = m.G12
	ib = base.B2i32(S == to)
du:
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto aV
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = id
	if id != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	if ib == 0 {
		goto dv
	}
	tp = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[98])))
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if ig == 0 {
		goto dw
	}
	tr = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, l0, ie)
	a = m.M
	al = tr
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	eB = 0
	if al == eB {
		c = eB
		d = bA
		goto a
	}
	tt = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[108])))
	tu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if ii == 0 {
		goto dy
	}
	tv = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, al, ih)
	a = m.M
	eC = tv
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eC
	if eC == 0 {
		c = eB
		d = bA
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ij {
		goto aW
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ik
	if ik != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	tx = m.G12
	ay = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tx == ay {
		goto aX
	}
	ty = m.G11
	if ay == ty {
		goto aX
	}
	tz = m.G5
	if ay != tz {
		goto dA
	}
aX:
	tA = m.G12
	in = base.B2i32(ay == tA)
dB:
	io = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < io {
		goto aY
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ip
	if ip != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aY:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iq
	if in == iq {
		goto dC
	}
dv:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ir
	tB = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[103])))
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if it == ir {
		goto dD
	}
	tD = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l0, is)
	a = m.M
	am = tD
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = am
	eD = 0
	az = 382
	if am == eD {
		c = eD
		d = az
		goto a
	}
	tF = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[104])))
	tG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(tG)+72))
	if iv == 0 {
		goto dF
	}
	tH = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, am, iu)
	a = m.M
	B = tH
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = B
	if B == 0 {
		c = eD
		d = az
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iw {
		goto aZ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ix
	if ix != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tJ = m.G25
	if eE != tJ {
		goto dH
	}
	iy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iy {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iy + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
dJ:
	iz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iz {
		goto a0
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iA
	if iA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eF
	iB = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	iC = tX + 52
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	bB = Fn8790(m, b+160, 3, iC, iD<<25>>31+int32(uint32(iD)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bB
	if bB == 0 {
		bw = az
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	iE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < iE {
		goto a1
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = iF
	if iF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a1:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	tY = m.G13
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	iG = Fn8623(m, tZ, b+120, -2147483647, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	iH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iH {
		eH = iG
		goto dK
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iI
	if iI != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dL:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eH = t0
dK:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iJ
	if eH == iJ {
		c = cp
		d = az
		goto a
	}
	bC = 0
	Fn8672(m, eH, bC, bC, bC)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iK = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iK {
		aO = bC
		bv = az
		goto i
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL
	if iL != 0 {
		aO = bC
		bv = az
		goto i
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	c = bC
	d = az
	goto a
da:
	sx = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	aS = sx
	goto db
dc:
	sB = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	ai = sB
	goto dd
de:
	sF = m.Env.PyObject_GetAttr(m, ai, hE)
	a = m.M
	y = sF
	goto df
dg:
	sH = m.G24
	if es != sH {
		goto dM
	}
	sI = m.G24
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+44))
	sK = m.T0[sJ].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cn = sK
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cn
	if cn == 0 {
		c = bx
		d = aj
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = cn
	eu = sS
	goto di
dM:
	sL = m.G23
	if es == sL {
		sM = m.G23
		sN = *(*int32)(unsafe.Add(a, uint32(sM)+44))
		sO = m.T0[sN].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cn = sO
		goto a2
	}
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[110])))
	sR = m.Env.PyObject_Format(m, y, sQ)
	a = m.M
	cn = sR
	goto a2
dj:
	sU = m.G24
	if ev != sU {
		goto dN
	}
	sV = m.G24
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+44))
	sX = m.T0[sW].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	co = sX
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	if co == 0 {
		c = bx
		d = aj
		goto a
	}
	aU = co
	goto dl
dN:
	sY = m.G23
	if ev == sY {
		sZ = m.G23
		s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+44))
		s1 = m.T0[s0].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		co = s1
		goto a3
	}
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[110])))
	s4 = m.Env.PyObject_Format(m, l1, s3)
	a = m.M
	co = s4
	goto a3
dp:
	tg = m.Env.PyObject_GetAttr(m, l0, h3)
	a = m.M
	ak = tg
	goto dq
dr:
	tk = m.Env.PyObject_GetAttr(m, ak, h5)
	a = m.M
	S = tk
	goto ds
dt:
	h9 = 0
	ia = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if ia < h9 {
		c = h9
		d = bA
		goto a
	}
	ib = ia
	goto du
dC:
	t1 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[102])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(t2)+72))
	if iN == 0 {
		goto dO
	}
	t3 = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aV = t3
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	bD = 383
	if aV == 0 {
		bw = bD
		goto g
	}
	aW = 0
	iO = m.Env.PySequence_Contains(m, aV, l1)
	a = m.M
	if iO < aW {
		c = aW
		d = bD
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iP {
		goto a4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iQ
	if iQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	if iO != 1 {
		goto a5
	}
	t5 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[102])))
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if iS == 0 {
		goto dQ
	}
	t7 = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l0, iR)
	a = m.M
	Y = t7
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	if Y == 0 {
		c = aW
		d = bD
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+52))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+56))
	if iV == 0 {
		goto a6
	}
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if iW == 0 {
		goto a6
	}
	t9 = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, Y, l1)
	a = m.M
	Z = t9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	if Z == 0 {
		c = aW
		d = bD
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iX {
		goto a8
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iY
	if iY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	ud = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[111])))
	ue = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if i0 == 0 {
		goto dS
	}
	uf = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, Z, iZ)
	a = m.M
	eJ = uf
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eJ
	if eJ == 0 {
		c = aW
		d = bD
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i1 {
		goto a9
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i2
	if i2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uh = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uh == aA {
		goto ba
	}
	ui = m.G11
	if aA == ui {
		goto ba
	}
	uj = m.G5
	if aA != uj {
		goto dU
	}
ba:
	uk = m.G12
	i5 = base.B2i32(aA == uk)
dV:
	i6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i6 {
		goto bb
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i7
	if i7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i8
	if i5 == i8 {
		goto a5
	}
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i9
	ul = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[103])))
	um = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if jb == i9 {
		goto dW
	}
	un = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	an = un
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bE = 0
	cq = 385
	if an == bE {
		c = bE
		d = cq
		goto a
	}
	up = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[104])))
	uq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if jd == 0 {
		goto dY
	}
	ur = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, an, jc)
	a = m.M
	eK = ur
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eK
	if eK == 0 {
		c = bE
		d = cq
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < je {
		goto bc
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jf
	if jf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bc:
	T = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ut = m.G25
	if eL != ut {
		goto d0
	}
	jg = *(*int32)(unsafe.Add(a, uint32(T)))
	if jg < 1073741824 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	aX = T
d2:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	uF = m.G25
	if eM != uF {
		goto d3
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jk {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jk + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	dh = l1
d5:
	eN = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = uR
	uS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uS
	uT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	uU = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	uV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	jl = uU + uV + 61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	jn = 25
	jo = 31
	jp = 2
	jq = 7
	jr = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	bH = Fn8790(m, b+160, 5, jl, jm<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jm)>>(uint(jp)%32))&jq|(jr<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jr)>>(uint(jp)%32))&jq))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bH
	if bH == 0 {
		c = bE
		d = cq
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < js {
		goto bd
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jt
	if jt != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ju = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ju {
		goto be
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jv
	if jv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
be:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	uW = m.G13
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = Fn8623(m, uX, b+120, -2147483647, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uY
	Fn8603(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	jw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bf:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eP
	di = 384
	jy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jy == eP {
		c = eP
		d = di
		goto a
	}
	bI = 0
	Fn8672(m, jy, bI, bI, bI)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jz = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jz {
		aO = bI
		bv = di
		goto i
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jA
	if jA != 0 {
		aO = bI
		bv = di
		goto i
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	c = bI
	d = di
	goto a
dw:
	ts = m.Env.PyObject_GetAttr(m, l0, ie)
	a = m.M
	al = ts
	goto dx
dy:
	tw = m.Env.PyObject_GetAttr(m, al, ih)
	a = m.M
	eC = tw
	goto dz
dA:
	il = 0
	im = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if im < il {
		c = il
		d = bA
		goto a
	}
	in = im
	goto dB
dD:
	tE = m.Env.PyObject_GetAttr(m, l0, is)
	a = m.M
	am = tE
	goto dE
dF:
	tI = m.Env.PyObject_GetAttr(m, am, iu)
	a = m.M
	B = tI
	goto dG
dH:
	tK = m.G24
	if eE != tK {
		goto d6
	}
	tL = m.G24
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+44))
	tN = m.T0[tM].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	dg = tN
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	if dg == 0 {
		bw = az
		goto g
	}
	goto dJ
d6:
	tO = m.G23
	if eE == tO {
		tP = m.G23
		tQ = *(*int32)(unsafe.Add(a, uint32(tP)+44))
		tR = m.T0[tQ].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		dg = tR
		goto bg
	}
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[110])))
	tU = m.Env.PyObject_Format(m, B, tT)
	a = m.M
	dg = tU
	goto bg
dO:
	t4 = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aV = t4
	goto dP
a5:
	uZ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[98])))
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if jC == 0 {
		goto d7
	}
	u1 = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	ao = u1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	eR = 387
	if ao == 0 {
		c = aW
		d = eR
		goto a
	}
	u3 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[114])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if jE == 0 {
		goto d9
	}
	u5 = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, ao, jD)
	a = m.M
	U = u5
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	if U == 0 {
		c = aW
		d = eR
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jF {
		goto bh
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jG
	if jG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	u7 = m.G12
	if U == u7 {
		goto bi
	}
	u8 = m.G11
	if U == u8 {
		goto bi
	}
	u9 = m.G5
	if U != u9 {
		goto eb
	}
bi:
	va = m.G12
	jJ = base.B2i32(U == va)
ec:
	jK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jK {
		goto bj
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jL
	if jL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jM
	vb = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[115])))
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(vc)+72))
	if jJ == jM {
		goto ed
	}
	if dk == 0 {
		goto ee
	}
	vd = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, l0, dj)
	a = m.M
	C = vd
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	dl = 0
	ct = 388
	if C == dl {
		c = dl
		d = ct
		goto a
	}
	vf = m.G5
	if C != vf {
		goto eg
	}
	vg = m.G1
	vh = m.G13
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	m.Env.PyErr_SetString(m, vi, vg+49899)
	a = m.M
	c = dl
	d = ct
	goto a
dQ:
	t8 = m.Env.PyObject_GetAttr(m, l0, iR)
	a = m.M
	Y = t8
	goto dR
a6:
	if iU == 0 {
		goto eh
	}
	ua = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if ua != 0 {
		ub = Fn8826(m, Y, l1)
		a = m.M
		Z = ub
		goto a7
	}
eh:
	uc = Fn8827(m, Y, l1)
	a = m.M
	Z = uc
	goto a7
dS:
	ug = m.Env.PyObject_GetAttr(m, Z, iZ)
	a = m.M
	eJ = ug
	goto dT
dU:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if i3 <= i4 {
		i5 = i4
		goto dV
	}
	rt = 0
	ru = bD
	rv = i3
	goto cY
dW:
	uo = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	an = uo
	goto dX
dY:
	us = m.Env.PyObject_GetAttr(m, an, jc)
	a = m.M
	eK = us
	goto dZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bF
	if bF == 0 {
		c = bE
		d = cq
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ji {
		goto bk
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jj
	if jj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bk:
	aX = bF
	goto d2
d0:
	uu = m.G24
	if eL != uu {
		goto ei
	}
	uv = m.G24
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+44))
	ux = m.T0[uw].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	bF = ux
	bG = T
	goto n
d1:
	*(*int32)(unsafe.Add(a, uint32(T))) = jg + 1
	jh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bF = jh
	bG = jh
	goto n
ei:
	uy = m.G23
	if eL == uy {
		uz = m.G23
		uA = *(*int32)(unsafe.Add(a, uint32(uz)+44))
		uB = m.T0[uA].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		bF = uB
		bG = T
		goto n
	}
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[110])))
	uE = m.Env.PyObject_Format(m, T, uD)
	a = m.M
	bF = uE
	bG = T
	goto n
d3:
	uG = m.G24
	if eM != uG {
		goto ej
	}
	uH = m.G24
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+44))
	uJ = m.T0[uI].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cr = uJ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	if cr == 0 {
		c = bE
		d = cq
		goto a
	}
	dh = cr
	goto d5
ej:
	uK = m.G23
	if eM == uK {
		uL = m.G23
		uM = *(*int32)(unsafe.Add(a, uint32(uL)+44))
		uN = m.T0[uM].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		cr = uN
		goto bl
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[110])))
	uQ = m.Env.PyObject_Format(m, l1, uP)
	a = m.M
	cr = uQ
	goto bl
d7:
	u2 = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	ao = u2
	goto d8
d9:
	u6 = m.Env.PyObject_GetAttr(m, ao, jD)
	a = m.M
	U = u6
	goto ea
eb:
	jH = 0
	jI = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jI < jH {
		c = jH
		d = eR
		goto a
	}
	jJ = jI
	goto ec
O:
	c6 = 0
	E = l2
	F = dn
	G = c6
	H = jU
	I = jS
	J = c6
	K = c6
	L = c6
	N = c6
	goto c
l:
	q9 = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = bY
	if d5 == 0 {
		goto P
	}
	ra = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ra {
		goto P
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = rb
	if rb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
P:
	if av == 0 {
		goto Q
	}
	rc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rc {
		goto Q
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rd
	if rd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	re = 0
	if aw == re {
		goto R
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rf {
		goto R
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rg
	if rg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	d6 = 0
	E = l2
	F = re
	G = au
	H = c5
	I = n
	J = d6
	K = d6
	L = d6
	N = d6
	goto c
o:
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bt == bu {
		goto S
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qC {
		goto S
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qD
	if qD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	if br == 0 {
		goto T
	}
	qE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qE {
		goto T
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qF
	if qF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
T:
	if bs == 0 {
		goto U
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qG {
		goto U
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qH
	if qH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
U:
	if bq == 0 {
		goto V
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qI {
		goto V
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qJ
	if qJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if bp == 0 {
		goto W
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qK {
		goto W
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qL
	if qL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d0 == 0 {
		goto X
	}
	qM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qM {
		goto X
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qN
	if qN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
X:
	qO = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(qO)))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(qO))) = z5
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gI
	if ax == gI {
		goto ek
	}
	z6 = m.G5
	if ax != z6 {
		goto el
	}
ek:
	if ax == 0 {
		goto Y
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qP {
		goto Y
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qQ
	if qQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Y:
	qT = 0
	cd = qT
	gL = gI
	ce = qT
em:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	Fn8809(m, c3, b+144, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qU {
		goto bm
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qV
	if qV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bm:
	qW = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = gL
	if d1 == 0 {
		goto Z
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qX {
		goto Z
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qY
	if qY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
Z:
	if ce == 0 {
		goto aa
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < qZ {
		goto aa
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = q0
	if q0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aa:
	if cd == 0 {
		goto ab
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < q1 {
		goto ab
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = q2
	if q2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d3 == 0 {
		goto bn
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if z7 == cf {
		goto bn
	}
	z8 = m.Env.PyException_SetTraceback(m, d3, cf)
	a = m.M
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	*(*int32)(unsafe.Add(a, uint32(c3)+88)) = d3
	if d4 == 0 {
		goto ac
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q3 {
		goto ac
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = q4
	if q4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ac:
	if d2 == 0 {
		goto ad
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < q5 {
		goto ad
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = q6
	if q6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ad:
	if cf == 0 {
		goto ae
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < q7 {
		goto ae
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = q8
	if q8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ae:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	c5 = 394
	goto l
bo:
	dZ = 0
	bp = qB
	bq = dZ
	br = dZ
	bs = dZ
	bt = dZ
	goto o
af:
	qB = 0
	goto bo
bp:
	qA = 0
	bp = qy
	bq = qz
	br = qA
	bs = qA
	bt = Q
	goto o
bq:
	qx = 0
	qy = qx
	qz = qx
	goto bp
ag:
	qy = 0
	qz = gH
	goto bp
b:
	E = p
	F = q
	G = w
	H = r
	I = x
	J = s
	K = t
	L = u
	N = v
	goto c
p:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qf
	zY = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[116])))
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if qh == qf {
		goto en
	}
	z0 = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, l0, qg)
	a = m.M
	ag = z0
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	qi = 428
	if ag == 0 {
		p = b5
		q = b6
		r = qi
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	qj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qj {
		qk = ag
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = qj + 1
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qk = z2
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qk
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[117])))
	ql = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, z4, b+160, int32(-2147483646), ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c2
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dY == ql {
		goto ah
	}
	qm = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qm {
		goto ah
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = qn
	if qn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	qo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qo {
		goto br
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qp
	if qp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
br:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qq
	if c2 == qq {
		p = b5
		q = b6
		r = qi
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qr {
		goto bs
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qs
	if qs != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	qt = m.G5
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < qu {
		qw = qt
		goto eq
	}
	qv = m.G5
	*(*int32)(unsafe.Add(a, uint32(qv))) = qu + 1
	qw = qv
eq:
	gT = qw
	gU = b5
	c8 = b6
	c9 = cb
	da = cc
	db = b7
	dc = b8
	dd = b9
	de = ca
	goto cZ
ed:
	if dk == 0 {
		goto er
	}
	zV = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, l0, dj)
	a = m.M
	bo = zV
es:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	qb = 426
	if bo == 0 {
		bw = qb
		goto g
	}
	qc = 0
	zX = m.Env.PyObject_SetItem(m, bo, l1, l2)
	a = m.M
	if zX < qc {
		c = qc
		d = qb
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qd {
		goto bt
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qe
	if qe != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bt:
	b4 = 0
	b5 = l2
	b6 = 0
	b7 = b4
	b8 = b4
	b9 = b4
	ca = b4
	cb = b4
	cc = b4
	goto p
ee:
	ve = m.Env.PyObject_GetAttr(m, l0, dj)
	a = m.M
	C = ve
	goto ef
eg:
	vj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	vk = m.G10
	if vj != vk {
		goto et
	}
	vl = *(*int32)(unsafe.Add(a, uint32(C)))
	if vl != 1 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	aY = C
j:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	vn = m.Env.PyDict_SetItem(m, aY, l1, l2)
	a = m.M
	if vn < dn {
		c = dn
		d = ct
		goto a
	}
	vo = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[118])))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if jT == 0 {
		goto ev
	}
	vq = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	V = vq
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = V
	jU = 390
	if V == 0 {
		goto O
	}
	jV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vs = m.G37
	if jV == vs {
		goto ex
	}
	vt = m.G32
	if jV != vt {
		goto ey
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	jW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jW + 1
ez:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jX
	eU = jX
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jZ {
		goto bu
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = j0
	if j0 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	aZ = b + 164
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j1
	o = j1
	n = jS
q:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eU != 0 {
		goto eB
	}
	vv = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	vw = m.G37
	j2 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	do = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if vv != vw {
		goto eC
	}
	if j2 <= do {
		goto r
	}
	vx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(vx+do<<2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if j3 < 1073741824 {
		j5 = j3
		eX = eV
		goto bv
	}
	dp = eV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dp
	vy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vy + 1
	au = dp
eD:
	if o == 0 {
		goto ai
	}
	or = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < or {
		goto ai
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = os
	if os != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yQ = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	f9 = yQ
eE:
	bg = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bg == 0 {
		goto eF
	}
	yR = m.G5
	if bg != yR {
		goto eG
	}
eF:
	ot = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if ot != 0 {
		f9 = ot
		goto eE
	}
	ga = 0
	bY = ga
	av = ga
	aw = ga
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ow {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ow + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = au
	yT = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[103])))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oy == 0 {
		goto eJ
	}
	yV = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, l0, ox)
	a = m.M
	bZ = yV
eK:
	if bZ == 0 {
		goto eL
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yX = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	yY = m.G22
	if yX == yY {
		goto eM
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dP = -2147483646
	aJ = yZ
	dQ = aZ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aJ
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oD = 0
	b1 = Fn8623(m, y0, dQ, dP, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b1
	if aJ == oD {
		goto ak
	}
	oE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oE {
		goto ak
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oF
	if oF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oG {
		goto bx
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oH
	if oH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oI = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oI {
		goto by
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oJ
	if oJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if b1 != 0 {
		goto eN
	}
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oK
s:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o0
	dT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dT == o0 {
		goto al
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < o1 {
		goto al
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = o2
	if o2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
al:
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	y1 = m.G26
	dU = 392
	if o4 == o3 {
		c5 = dU
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o4)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(y1)))
	if bh == aK {
		goto f
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(y2)+84))
	if o5&67108864 == 0 {
		goto eO
	}
	y3 = Fn8819(m, bh, aK)
	a = m.M
	gl = y3
bz:
	if gl != 0 {
		goto f
	}
bA:
	zb = m.G13
	pa = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if pa == 0 {
		c5 = dU
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(pa)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(zb)))
	if bi == aL {
		goto f
	}
	zc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(zc)+84))
	if pb&67108864 == 0 {
		goto eP
	}
	zd = Fn8819(m, bi, aL)
	a = m.M
	gq = zd
bB:
	if gq != 0 {
		goto f
	}
bC:
	zl = m.G52
	pg = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if pg == 0 {
		c5 = dU
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	af = *(*int32)(unsafe.Add(a, uint32(zl)))
	if aM == af {
		goto f
	}
	zm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(zm)+84))
	if ph&67108864 == 0 {
		goto eQ
	}
	zn = Fn8819(m, aM, af)
	a = m.M
	gv = zn
bD:
	if gv == 0 {
		c5 = dU
		goto l
	}
f:
	po = m.G1
	Fn8637(m, po+80087, 392, po+2181)
	a = m.M
	Fn8809(m, bX, b+204, b+196, b+152)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pp = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < pp {
		cV = gw
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = pp + 1
	zu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cV = zu
eR:
	pq = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[95])))
	gx = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[119])))
	zw = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, zv, gx, zw)
	a = m.M
	if cW == 0 {
		goto eS
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pr {
		Q = cW
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = pr + 1
	Q = cW
bE:
	pu = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[95])))
	gy = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[120])))
	zB = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, zA, gy, zB)
	a = m.M
	if cX == 0 {
		goto eT
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pv {
		X = cX
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = pv + 1
	X = cX
bF:
	py = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[95])))
	gz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[121])))
	zG = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, zF, gz, zG)
	a = m.M
	if cY == 0 {
		goto eU
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pz {
		bj = cY
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = pz + 1
	bj = cY
bG:
	zK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	zL = m.G22
	if zK == zL {
		goto eV
	}
	b2 = X
	pG = -2147483647
	bk = 0
	pH = aZ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	zM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[122])))
	if bl == 0 {
		pR = bj
		pS = b2
		pT = bk
		goto eX
	}
	pI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pI {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pI + 1
eY:
	gC = m.Env.PyObject_Vectorcall(m, b2, pH, pG, bl)
	a = m.M
	if bk == 0 {
		goto am
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < pJ {
		goto am
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pK
	if pK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
am:
	pL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pL {
		goto bH
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pM
	if pM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bH:
	pN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pN {
		goto bI
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pO
	if pO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bI:
	pP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pP {
		goto bJ
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pQ
	if pQ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bJ:
	if gC != 0 {
		goto eZ
	}
	gD = 0
	pR = gD
	pS = gD
	pT = gD
eX:
	bp = pR
	bq = pS
	br = 0
	bs = pT
	bt = Q
	goto o
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	vm = m.G10
	cv = Fn8623(m, vm, b+164, -2147483647, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	if cv == dm {
		c = dm
		d = ct
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jP {
		aY = cv
		goto j
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = jQ
	if jQ != 0 {
		aY = cv
		goto j
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aY = cv
	goto j
eu:
	cu = m.Env.PyDict_Copy(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	if cu == 0 {
		c = dl
		d = ct
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(jN <= 1073741823) {
		aY = cu
		goto j
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jO
	if jO != 0 {
		aY = cu
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aY = cu
	goto j
ev:
	vr = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	V = vr
	goto ew
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	eT = m.Env.PyObject_GetIter(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eT
	if eT == 0 {
		goto O
	}
	vu = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(vu)+112))
	if jY == 0 {
		goto O
	}
	eU = jY
	goto eA
eL:
	oU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oU
	dR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dR == oU {
		goto an
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oV {
		goto an
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oW
	if oW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
an:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oX
	dS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dS == oX {
		goto s
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oY {
		goto s
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oZ
	if oZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto s
bK:
	dO = 0
	E = l2
	F = op
	G = o
	H = oq
	I = n
	J = dO
	K = dO
	L = dO
	N = dO
	goto c
bL:
	op = 0
	oq = oo
	goto bK
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < j7 {
		goto bM
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = j8
	if j8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bM:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j9
	vC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[102])))
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if kb == j9 {
		goto e0
	}
	vE = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, l0, ka)
	a = m.M
	a0 = vE
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	kc = 396
	if a0 == 0 {
		oo = kc
		goto bL
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kd {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kd + 1
e2:
	vG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	e0 = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[123])))
	vJ = m.Env.PyObject_VectorcallMethod(m, vI, b+160, int32(-2147483645), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vJ
	Fn8603(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ke = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < ke {
		goto bN
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = kf
	if kf != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bN:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kg
	e = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e == kg {
		op = e0
		oq = kc
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	vK = m.G12
	if e == vK {
		goto bO
	}
	vL = m.G11
	if e == vL {
		goto bO
	}
	vM = m.G5
	if e != vM {
		goto e3
	}
bO:
	vN = m.G12
	kj = base.B2i32(e == vN)
e4:
	if kj != 0 {
		goto e5
	}
	kk = 0
	h = l2
	i = kk
	j = kk
e6:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	if f != 0 {
		goto e7
	}
	mb = 0
	E = h
	F = mb
	G = o
	H = 411
	I = n
	J = mb
	K = e
	L = i
	N = j
	goto c
eB:
	eY = m.T0[eU].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eY
	if eY != 0 {
		au = eY
		goto eD
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 == 0 {
		goto r
	}
	vz = m.G27
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = Fn8661(m, j6, vA)
	a = m.M
	if vB == 0 {
		oo = jU
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bv:
	*(*int32)(unsafe.Add(a, uint32(eX))) = j5 + 1
	dp = eX
	goto bw
eC:
	if j2 <= do {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cw+do<<2+16)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j4 {
		dp = eW
		goto bw
	}
	j5 = j4
	eX = eW
	goto bv
e0:
	vF = m.Env.PyObject_GetAttr(m, l0, ka)
	a = m.M
	a0 = vF
	goto e1
d:
	f8 = 0
	E = l2
	F = ad
	G = o
	H = ae
	I = n
	J = f8
	K = e
	L = f8
	N = f8
	goto c
e3:
	kh = 0
	ki = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if kh <= ki {
		kj = ki
		goto e4
	}
	ad = kh
	ae = 397
	goto d
e:
	on = 0
	E = l2
	F = ac
	G = o
	H = 405
	I = n
	J = on
	K = e
	L = on
	N = dv
	goto c
h:
	E = a5
	F = be
	G = o
	H = bf
	I = n
	J = 0
	K = e
	L = aa
	N = dv
	goto c
ao:
	E = h
	F = D
	G = A
	H = f7
	I = g
	J = f
	K = e
	L = i
	N = j
	goto c
ap:
	dN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn8603(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn8603(m, aI)
	a = m.M
	Fn8603(m, f5)
	a = m.M
	Fn8603(m, f6)
	a = m.M
	Fn8603(m, f4)
	a = m.M
	Fn8822(m, dN, b+136, b+140, b+144)
	a = m.M
	Fn8809(m, dN, b+124, b+128, b+132)
	a = m.M
	ok = 418
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ol {
		goto bP
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = om
	if om != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bP:
	yK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	yL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8823(m, dN, yK, yL, yM)
	a = m.M
	yN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	yO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	yP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8662(m, dN, yN, yO, yP)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	Fn8823(m, aG, cS, cR, cT)
	a = m.M
	f7 = ok
	goto ao
e8:
	be = ma
	bf = 409
	goto h
e5:
	vO = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[124])))
	vP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if km == 0 {
		goto e9
	}
	vQ = m.T0[km].(func(*base.Module, int32, int32) int32)(m, e, kl)
	a = m.M
	bJ = vQ
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bJ
	e2 = 0
	e3 = 402
	if bJ == e2 {
		ad = e2
		ae = e3
		goto d
	}
	vS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[107])))
	vT = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if ko == 0 {
		goto fb
	}
	vU = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, bJ, kn)
	a = m.M
	e4 = vU
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e4
	if e4 == 0 {
		ad = e2
		ae = e3
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kp = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kp {
		goto bQ
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = kq
	if kq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	vW = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if vW == bK {
		goto bR
	}
	vX = m.G11
	if bK == vX {
		goto bR
	}
	vY = m.G5
	if bK != vY {
		goto fd
	}
bR:
	vZ = m.G12
	dq = bK
	kt = base.B2i32(bK != vZ)
fe:
	ku = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ku {
		goto bS
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kv
	if kv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bS:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	if kt == e6 {
		goto ff
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kw
	v1 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[125])))
	v2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(v2)+72))
	if ky == kw {
		goto fg
	}
	v3 = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, e, kx)
	a = m.M
	z = v3
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	dr = 0
	cx = 403
	if z == dr {
		ad = dr
		ae = cx
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v5 = m.G25
	if e7 != v5 {
		goto fi
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e8 {
		kA = e8
		goto fj
	}
	kz = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = kz
	kA = kz
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z
	e9 = kA
	a1 = z
fk:
	if 1073741823 < e9 {
		goto bT
	}
	kB = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kB
	if kB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bT:
	kC = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	wk = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	kD = wk + 57
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	kF = kE<<25>>31 + int32(uint32(kE)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kF
	bL = Fn8790(m, b+160, 3, kD, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	if bL == 0 {
		ad = dr
		ae = cx
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kG {
		goto bU
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kH
	if kH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bU:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	wl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	wm = m.G13
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = Fn8623(m, wn, b+120, -2147483647, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ds
	kI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kI {
		goto bV
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kJ
	if kJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bV:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if kL == kK {
		ad = ds
		ae = cx
		goto d
	}
	dt = 0
	Fn8672(m, kL, dt, dt, dt)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kM = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kM {
		goto bW
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = kN
	if kN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ad = dt
	ae = cx
	goto d
e9:
	vR = m.Env.PyObject_GetAttr(m, e, kl)
	a = m.M
	bJ = vR
	goto fa
fb:
	vV = m.Env.PyObject_GetAttr(m, bJ, kn)
	a = m.M
	e4 = vV
	goto fc
fd:
	kr = 0
	ks = m.Env.PyObject_IsTrue(m, bK)
	a = m.M
	if ks < kr {
		ad = kr
		ae = e3
		goto d
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dq = v0
	kt = base.B2i32(ks == 0)
	goto fe
ff:
	kO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kO
	kP = 0
	if kO == kP {
		a3 = e6
		a4 = kP
		goto k
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kQ
	wq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[115])))
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if kS == kQ {
		goto fl
	}
	ws = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, l0, kR)
	a = m.M
	cz = ws
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cz
	kT = 0
	if cz != 0 {
		goto fn
	}
	a3 = kT
	a4 = 0
k:
	Fn8603(m, a4)
	a = m.M
	Fn8603(m, a3)
	a = m.M
	ad = 0
	ae = 404
	goto d
fg:
	v4 = m.Env.PyObject_GetAttr(m, e, kx)
	a = m.M
	z = v4
	goto fh
fi:
	v6 = m.G24
	if e7 != v6 {
		goto fo
	}
	v7 = m.G24
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+44))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cy = v9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	if cy == 0 {
		ad = dr
		ae = cx
		goto d
	}
	wh = *(*int32)(unsafe.Add(a, uint32(z)))
	e9 = wh
	a1 = cy
	goto fk
fo:
	wa = m.G23
	if e7 == wa {
		wb = m.G23
		wc = *(*int32)(unsafe.Add(a, uint32(wb)+44))
		wd = m.T0[wc].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		cy = wd
		goto bX
	}
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[110])))
	wg = m.Env.PyObject_Format(m, z, wf)
	a = m.M
	cy = wg
	goto bX
fp:
	k4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < k4 {
		goto bY
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = k5
	if k5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bY:
	Fn8603(m, aC)
	a = m.M
	Fn8603(m, aB)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k6 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k6 + 1
fq:
	wF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[103])))
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if k8 == 0 {
		goto fr
	}
	wH = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, l0, k7)
	a = m.M
	dw = wH
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = 0
	if dw == dx {
		ac = dx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	wJ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aD
	if aD == 0 {
		ac = dx
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k9 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = k9 + 1
ft:
	wK = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[128])))
	wM = m.Env.PyObject_VectorcallMethod(m, wL, b+160, int32(-2147483645), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wM
	Fn8603(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	la = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < la {
		goto bZ
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lb
	if lb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lc {
		goto b0
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ld
	if ld != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b0:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = le
	ap = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ap == le {
		ac = dx
		goto e
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	wN = m.G32
	if lf == wN {
		goto fu
	}
	wO = m.G37
	if lf != wO {
		goto fv
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if lg != 2 {
		cC = lg
		goto b1
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < li {
		lj = lh
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = li + 1
	wP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lj = wP
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dy
	fd = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lk {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lk + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fd
	cE = dy
b2:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lq = *(*int32)(unsafe.Add(a, uint32(fg)))
	if lq <= 1073741823 {
		goto fy
	}
	cF = b + 196
	a5 = cE
t:
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lI {
		goto b3
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = lJ
	if lJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b3:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lK
	aa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lK
	w4 = m.G12
	if aa == w4 {
		goto b4
	}
	w5 = m.G11
	if aa == w5 {
		goto b4
	}
	w6 = m.G5
	if aa != w6 {
		goto fz
	}
b4:
	w7 = m.G12
	lN = base.B2i32(aa == w7)
fA:
	if lN == 0 {
		goto fB
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cG
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[119])))
	aq = Fn8622(m, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aq
	cH = 407
	if aq == cG {
		be = cG
		bf = cH
		goto h
	}
	a6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	if a6 == 0 {
		be = cG
		bf = cH
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lO {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lO + 1
fC:
	xa = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(xa))) = aa
	xb = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[103])))
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if lQ == 0 {
		goto fD
	}
	xd = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	a7 = xd
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	if a7 == 0 {
		be = cG
		bf = cH
		goto h
	}
	xf = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	xg = m.G22
	if xf == xg {
		goto fF
	}
	a8 = aq
	dz = -2147483646
	dA = aZ
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	xh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	lV = 0
	xi = Fn8623(m, a8, dA, dz, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xi
	xj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lW {
		goto b5
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lX
	if lX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lY {
		goto b6
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lZ
	if lZ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b6:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < l4 {
		goto b7
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = l5
	if l5 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b7:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if l7 == l6 {
		be = l3
		bf = cH
		goto h
	}
	dB = 0
	Fn8672(m, l7, dB, dB, dB)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	l8 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < l8 {
		goto b8
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = l9
	if l9 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	be = dB
	bf = cH
	goto h
fl:
	wt = m.Env.PyObject_GetAttr(m, l0, kR)
	a = m.M
	cz = wt
	goto fm
fn:
	wu = m.G5
	if cz == wu {
		kU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kU + 14935
		wv = m.G4
		ww = *(*int32)(unsafe.Add(a, uint32(wv)))
		wx = m.Env.PyErr_Format(m, ww, kU+104551, b+48)
		a = m.M
		a3 = kT
		a4 = 0
		goto k
	}
	du = 0
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[129])))
	a2 = Fn8783(m, cz, du, wz, b+116, b+148)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	if a2 == du {
		a3 = du
		a4 = du
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kV = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kV {
		goto b9
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = kW
	if kW != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
b9:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn8603(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	wA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = cA
	aC = cA
ca:
	wC = Fn8780(m, a2, wB, b+156, b+204, b+200, wA)
	a = m.M
	switch wC + 1 {
	case 0:
		a3 = aB
		a4 = aC
		goto k
	case 1:
		goto fp
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aC == 0 {
		goto ar
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto ar
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kZ
	cB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aB == kZ {
		goto as
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k0 {
		goto as
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k1
	if k1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k2
	k3 = Fn8785(m, bM, l1)
	a = m.M
	if k2 <= k3 {
		goto fG
	}
	a3 = cB
	a4 = bM
	goto k
fH:
	a3 = cB
	a4 = bM
	goto k
fG:
	if k3 == 0 {
		aB = cB
		aC = bM
		goto ca
	}
	wD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wE = m.Env.PyDict_SetItem(m, wD, bM, cB)
	a = m.M
	if wE == 0 {
		aB = cB
		aC = bM
		goto ca
	}
	goto fH
fr:
	wI = m.Env.PyObject_GetAttr(m, l0, k7)
	a = m.M
	dw = wI
	goto fs
cb:
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
	cF = lF
	a5 = lH
	goto t
fy:
	lD = lq + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lD
	lE = b + 196
	if lD != 0 {
		cF = lE
		a5 = cE
		goto t
	}
	lF = lE
	lG = fg
	lH = cE
	goto cb
fv:
	O = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if O != 0 {
		goto fI
	}
	ac = 0
	goto e
fJ:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cD
	lo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lo {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = lo + 1
fK:
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ff
	lp = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lp {
		cE = cD
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = lp + 1
	cE = cD
	goto b2
b1:
	if cC < 3 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	wQ = m.G1
	wR = m.G26
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_Format(m, wS, wQ+104471, b+64)
	a = m.M
	ac = 0
	goto e
fu:
	ll = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if ll == 2 {
		goto fJ
	}
	cC = ll
	goto b1
fL:
	fe = 0
	if cC < fe {
		ac = fe
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	lm = m.G1
	if cC == 1 {
		goto fM
	}
	ln = 21106
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lm + ln
	wU = m.G26
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.Env.PyErr_Format(m, wV, lm+41674, b+80)
	a = m.M
	ac = fe
	goto e
fM:
	ln = 104795
	goto fN
fI:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lr {
		goto cc
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ls
	if ls != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
cc:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fi
	wX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(wX)+112))
	bN = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bN
	if bN == fi {
		lu = fi
		goto fO
	}
	lt = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lt
	if lt != 0 {
		goto fP
	}
	lu = 1
fO:
	lv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lv {
		goto cd
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lw
	if lw != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cd:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	wY = Fn8791(m)
	a = m.M
	if wY != 0 {
		ac = fk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lu
	lx = m.G1
	if bN != 0 {
		goto fQ
	}
	ly = 21106
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lx + ly
	wZ = m.G26
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_Format(m, w0, lx+41674, b+96)
	a = m.M
	ac = fk
	goto e
fP:
	lz = 0
	w2 = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	w3 = Fn8792(m, w2, 2)
	a = m.M
	if w3 < lz {
		ac = lz
		goto e
	}
	lA = *(*int32)(unsafe.Add(a, uint32(O)))
	if lA <= 1073741823 {
		goto fS
	}
	cF = b + 152
	a5 = bN
	goto t
fQ:
	ly = 104795
	goto fR
fS:
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lB
	lC = b + 152
	if lB == 0 {
		lF = lC
		lG = O
		lH = bN
		goto cb
	}
	cF = lC
	a5 = bN
	goto t
fz:
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if lL <= lM {
		lN = lM
		goto fA
	}
	be = lL
	bf = 406
	goto h
fB:
	ma = 0
	xk = m.Env.PyObject_SetItem(m, n, l1, a5)
	a = m.M
	if xk < ma {
		goto e8
	}
	h = a5
	i = aa
	j = dv
	goto e6
fD:
	xe = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	a7 = xe
	goto fE
fF:
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fl
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lR {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lR + 1
fT:
	lS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lS {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lS + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bO
	fm = 3
	fn = b + 160
	lT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lT {
		a8 = bO
		dz = fm
		dA = fn
		goto aq
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lU
	if lU != 0 {
		a8 = bO
		dz = fm
		dA = fn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a8 = bO
	dz = fm
	dA = fn
	goto aq
e7:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mc
	xl = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[130])))
	xm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	me = *(*int32)(unsafe.Add(a, uint32(xm)+72))
	if me == mc {
		goto fV
	}
	xn = m.T0[me].(func(*base.Module, int32, int32) int32)(m, l0, md)
	a = m.M
	aE = xn
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aE
	dC = 0
	W = 412
	if aE == dC {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	xp = m.G37
	if mf == xp {
		goto fX
	}
	xq = m.G32
	if mf != xq {
		goto fY
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aE
	mg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mg {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = mg + 1
fZ:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	fq = mh
f0:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mj = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mj {
		goto ce
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mk
	if mk != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
ce:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ml
	mm = o
	g = n
	mn = ml
f1:
	mo = mm
	mp = mn
f2:
	k = mp
	l = mo
f3:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fq != 0 {
		goto f4
	}
	xs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	xt = m.G37
	mq = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if xs != xt {
		goto f5
	}
	if mq <= cI {
		goto u
	}
	xu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(xu+cI<<2)))
	mr = *(*int32)(unsafe.Add(a, uint32(fs)))
	if mr < 1073741824 {
		fu = fs
		mt = mr
		goto cf
	}
	dD = fs
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI + 1
	as = dD
f6:
	mZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	xR = m.G32
	if mZ == xR {
		goto f7
	}
	xS = m.G37
	if mZ != xS {
		goto f8
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m0 != 2 {
		cN = m0
		goto ch
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < m2 {
		m3 = m1
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = m2 + 1
	xT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m3 = xT
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dJ
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m4 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m4 + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fH
	cP = dJ
ci:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	na = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if na <= 1073741823 {
		goto gb
	}
	cQ = b + 196
	D = cP
v:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nt
	if k == nt {
		goto at
	}
	nu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nu {
		goto at
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nv
	if nv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nw
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if l == nw {
		goto au
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nx {
		goto au
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ny
	if ny != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ya = m.G12
	if D == ya {
		goto cj
	}
	yb = m.G11
	if D == yb {
		goto cj
	}
	yc = m.G5
	if D != yc {
		goto gc
	}
cj:
	yd = m.G12
	nA = base.B2i32(D == yd)
gd:
	if nA == 0 {
		goto ge
	}
	ye = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ye != 0 {
		k = D
		l = A
		goto f3
	}
ge:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fP = yf
gf:
	ba = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ba == 0 {
		goto gg
	}
	yg = m.G5
	if ba != yg {
		goto gh
	}
gg:
	nB = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if nB != 0 {
		fP = nB
		goto gf
	}
	fQ = 0
	cR = fQ
	cS = fQ
	cT = fQ
gi:
	nE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nE {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nE + 1
gj:
	yi = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[103])))
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(yj)+72))
	if nG == 0 {
		goto gk
	}
	yk = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, l0, nF)
	a = m.M
	fS = yk
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fS
	if fS == 0 {
		nV = A
		goto ck
	}
	ym = *(*int32)(unsafe.Add(a, uint32(A)+4))
	yn = m.G22
	if ym == yn {
		goto gm
	}
	aH = 0
	bb = A
	dK = aZ
	dL = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	yo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yo
	nL = 0
	yp = Fn8623(m, bb, dK, dL, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yp
	if aH == nL {
		goto aw
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nM {
		goto aw
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nN
	if nN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nO = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nO {
		goto cl
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nP
	if nP != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nQ {
		goto cm
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nR
	if nR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cm:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fW
	nS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if nS == fW {
		nV = fW
		goto ck
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nT {
		goto cn
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nU
	if nU != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	Fn8603(m, cS)
	a = m.M
	Fn8603(m, cR)
	a = m.M
	Fn8603(m, cT)
	a = m.M
	mm = A
	g = nS
	mn = D
	goto f1
fV:
	xo = m.Env.PyObject_GetAttr(m, l0, md)
	a = m.M
	aE = xo
	goto fW
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	fp = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fp
	if fp == 0 {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	xr = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xr)+112))
	if mi == 0 {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	fq = mi
	goto f0
u:
	mv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mv {
		goto co
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mw
	if mw != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
co:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mx
	xy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if xy == mx {
		goto gn
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = my
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[119])))
	ar = Fn8622(m, xA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ar
	dE = 420
	if ar == my {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xB = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[103])))
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if mA == 0 {
		goto gp
	}
	xD = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, l0, mz)
	a = m.M
	fw = xD
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fw
	if fw == 0 {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	xG = m.G22
	if xF == xG {
		goto gr
	}
	a9 = ar
	dF = -2147483646
	dG = aZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	xH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xH
	xI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xI
	mF = 0
	bQ = Fn8623(m, a9, dG, dF, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bQ
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, xJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mF
	fA = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mG {
		goto cp
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mH
	if mH != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	mI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mI {
		goto cq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mJ
	if mJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cq:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mK
	if bQ == mK {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fB = 0
	Fn8672(m, bQ, fB, fB, fB)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mL {
		goto cr
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mM
	if mM != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	p = h
	q = k
	r = dE
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
f4:
	fv = m.T0[fq].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	if fv != 0 {
		as = fv
		goto f6
	}
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto u
	}
	xv = m.G27
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = Fn8661(m, mu, xw)
	a = m.M
	if xx == 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cf:
	*(*int32)(unsafe.Add(a, uint32(fu))) = mt + 1
	dD = fu
	goto cg
f5:
	if mq <= cI {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF+cI<<2+16)))
	ms = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ms {
		dD = ft
		goto cg
	}
	fu = ft
	mt = ms
	goto cf
gn:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mN
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[97])))
	cJ = Fn8622(m, xL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	mO = 424
	if cJ == mN {
		p = h
		q = k
		r = mO
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xM = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	xN = m.G22
	if xM != xN {
		cL = 0
		dH = -2147483645
		dI = b + 160 | 4
		goto ay
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mP {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mP + 1
gs:
	mQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mQ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = mQ + 1
gt:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fC
	fE = 4
	fF = b + 160
	mR = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < mR {
		cL = cK
		dH = fE
		dI = fF
		goto ay
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = mS
	if mS != 0 {
		cL = cK
		dH = fE
		dI = fF
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
	cL = cK
	dH = fE
	dI = fF
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mT = 0
	cM = Fn8623(m, xQ, dI, dH, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cM
	Fn8603(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mT
	fG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mU = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < mU {
		goto cs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mV
	if mV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cs:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mW
	if cM == mW {
		p = h
		q = k
		r = mO
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mX {
		b5 = h
		b6 = k
		b7 = f
		b8 = e
		b9 = i
		ca = j
		cb = l
		cc = g
		goto p
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mY
	if mY != 0 {
		b5 = h
		b6 = k
		b7 = f
		b8 = e
		b9 = i
		ca = j
		cb = l
		cc = g
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	b5 = h
	b6 = k
	b7 = f
	b8 = e
	b9 = i
	ca = j
	cb = l
	cc = g
	goto p
gp:
	xE = m.Env.PyObject_GetAttr(m, l0, mz)
	a = m.M
	fw = xE
	goto gq
gr:
	fx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fx
	bP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mB {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mB + 1
gu:
	mC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mC {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = mC + 1
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bP
	fy = 3
	fz = b + 160
	mD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mD {
		a9 = bP
		dF = fy
		dG = fz
		goto ax
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mE
	if mE != 0 {
		a9 = bP
		dF = fy
		dG = fz
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	a9 = bP
	dF = fy
	dG = fz
	goto ax
ct:
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
	cQ = nq
	D = ns
	goto v
gb:
	no = na + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = no
	np = b + 196
	if no != 0 {
		cQ = np
		D = cP
		goto v
	}
	nq = np
	nr = fJ
	ns = cP
	goto ct
f8:
	nb = m.Env.PyObject_GetIter(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nb
	if nb == 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nc = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nc {
		goto cu
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nd
	if nd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cu:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fL
	ne = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x1 = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(x1)+112))
	bR = m.T0[fM].(func(*base.Module, int32) int32)(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	if bR == fL {
		ng = fL
		goto gw
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nf = m.T0[fM].(func(*base.Module, int32) int32)(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nf
	if nf != 0 {
		goto gx
	}
	ng = 1
gw:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nh = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nh {
		goto cv
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = ni
	if ni != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	x3 = Fn8791(m)
	a = m.M
	if x3 != 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nj = m.G1
	if bR != 0 {
		goto gy
	}
	nk = 21106
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nj + nk
	x4 = m.G26
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = m.Env.PyErr_Format(m, x5, nj+41674, b+32)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
gA:
	cO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	m8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < m8 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = m8 + 1
gB:
	fI = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fI
	m9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < m9 {
		cP = cO
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = m9 + 1
	cP = cO
	goto ci
ch:
	if cN < 3 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	xU = m.G1
	xV = m.G26
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+104471, b)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
f7:
	m5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m5 == 2 {
		goto gA
	}
	cN = m5
	goto ch
gC:
	if cN < 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	m6 = m.G1
	if cN == 1 {
		goto gD
	}
	m7 = 21106
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = m6 + m7
	xY = m.G26
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, m6+41674, b+16)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
gD:
	m7 = 104795
	goto gE
gx:
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x8 = m.T0[fM].(func(*base.Module, int32) int32)(m, x7)
	a = m.M
	x9 = Fn8792(m, x8, 2)
	a = m.M
	if x9 < 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nl = *(*int32)(unsafe.Add(a, uint32(fO)))
	if nl <= 1073741823 {
		goto gF
	}
	cQ = b + 200
	D = bR
	goto v
gy:
	nk = 104795
	goto gz
gF:
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = nm
	nn = b + 200
	if nm == 0 {
		nq = nn
		nr = fO
		ns = bR
		goto ct
	}
	cQ = nn
	D = bR
	goto v
gc:
	nz = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= nz {
		nA = nz
		goto gd
	}
	f7 = 413
	goto ao
gh:
	nC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nC {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = nC + 1
gG:
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nD {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = nD + 1
gH:
	yh = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cR = ba
	cS = fR
	cT = yh
	goto gi
gk:
	yl = m.Env.PyObject_GetAttr(m, l0, nF)
	a = m.M
	fS = yl
	goto gl
ck:
	P = 0
	Fn8603(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	Fn8603(m, P)
	a = m.M
	Fn8603(m, P)
	a = m.M
	Fn8603(m, P)
	a = m.M
	Fn8603(m, P)
	a = m.M
	Fn8603(m, P)
	a = m.M
	Fn8603(m, P)
	a = m.M
	Fn8603(m, P)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	yr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8603(m, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	Fn8603(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = P
	ys = m.G26
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = Fn8821(m, aG, yt)
	a = m.M
	if yu != 0 {
		goto cw
	}
	yv = m.G13
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = Fn8821(m, aG, yw)
	a = m.M
	if yx != 0 {
		goto cw
	}
	yy = m.G52
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	nW = Fn8821(m, aG, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = base.B2i32(nW != 0)
	if nW != 0 {
		goto cx
	}
	Fn8823(m, aG, cS, cR, cT)
	a = m.M
	f7 = 416
	goto ao
gm:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nH {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = nH + 1
gI:
	nI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nI {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = nI + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	fT = 3
	fU = b + 160
	nJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nJ {
		aH = bS
		bb = bT
		dK = fU
		dL = fT
		goto av
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nK
	if nK != 0 {
		aH = bS
		bb = bT
		dK = fU
		dL = fT
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aH = bS
	bb = bT
	dK = fU
	dL = fT
	goto av
cx:
	nX = m.G1
	Fn8637(m, nX+80087, 416, nX+2181)
	a = m.M
	Fn8809(m, aG, b+196, b+192, b+200)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nY {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = nY + 1
gK:
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[120])))
	at = Fn8622(m, yB)
	a = m.M
	if at != 0 {
		goto gL
	}
	of = 0
gM:
	f1 = 0
	f3 = of
	f4 = f1
	f5 = f1
	f6 = f1
	goto ap
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 1
	goto cx
gN:
	og = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < og {
		goto cy
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oh
	if oh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < oi {
		goto cz
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oj
	if oj != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cz:
	yI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8603(m, yI)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	Fn8603(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f2
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn8603(m, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn8823(m, aG, cS, cR, cT)
	a = m.M
	mo = A
	mp = D
	goto f2
gL:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[121])))
	bU = Fn8622(m, yD)
	a = m.M
	if bU == 0 {
		fX = 0
		f3 = fX
		f4 = fX
		f5 = fX
		f6 = at
		goto ap
	}
	yE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	yF = m.G22
	if yE == yF {
		goto gO
	}
	n3 = -2147483647
	dM = 0
	bV = at
	n4 = aZ
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	yG = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[122])))
	if bc == 0 {
		oc = bU
		od = dM
		oe = bV
		goto gQ
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n5 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = n5 + 1
gR:
	bd = m.Env.PyObject_Vectorcall(m, bV, n4, n3, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	Fn8603(m, dM)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n6 {
		goto cA
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = n7
	if n7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cA:
	n8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n8 {
		goto cB
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = n9
	if n9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cB:
	oa = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oa {
		goto cC
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ob
	if ob != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cC:
	if bd != 0 {
		goto gS
	}
	f0 = 0
	oc = f0
	od = f0
	oe = f0
gQ:
	f3 = 0
	f4 = oc
	f5 = od
	f6 = oe
	goto ap
gO:
	fY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nZ {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nZ + 1
gT:
	n0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = n0 + 1
gU:
	n1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < n1 {
		goto cD
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = n2
	if n2 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cD:
	n3 = 2
	dM = fZ
	bV = fY
	n4 = b + 160
	goto gP
gS:
	yH = Fn8828(m, f, bd)
	a = m.M
	if yH != -1 {
		goto gN
	}
	of = bd
	goto gM
eG:
	ou = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ou {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ou + 1
gV:
	gb = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < ov {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = ov + 1
gW:
	yS = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	bY = bg
	av = gb
	aw = yS
	goto eH
eJ:
	yW = m.Env.PyObject_GetAttr(m, l0, ox)
	a = m.M
	bZ = yW
	goto eK
eM:
	b0 = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oz {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = oz + 1
gX:
	oA = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oA {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = oA + 1
gY:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gd
	gf = 3
	gg = b + 160
	oB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < oB {
		dP = gf
		aJ = b0
		dQ = gg
		goto aj
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = oC
	if oC != 0 {
		dP = gf
		aJ = b0
		dQ = gg
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	dP = gf
	aJ = b0
	dQ = gg
	goto aj
eN:
	oL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oL {
		goto cE
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oM
	if oM != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cE:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oN
	if av == oN {
		goto az
	}
	oO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < oO {
		goto az
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = oP
	if oP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if bY == 0 {
		goto aA
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oQ {
		goto aA
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oR
	if oR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aA:
	if aw == 0 {
		o = au
		n = b1
		goto q
	}
	oS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < oS {
		o = au
		n = b1
		goto q
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oT
	if oT != 0 {
		o = au
		n = b1
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	o = au
	n = b1
	goto q
eO:
	y4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+84))
	if -1 < y5 {
		goto w
	}
	if -1 < o5 {
		goto w
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if y6&1073741824 == 0 {
		goto w
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if y7&64 == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bh)+172))
	if gi == 0 {
		goto gZ
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	if o6 < 1 {
		goto bA
	}
	o7 = o6
	gj = gi + 16
g0:
	y8 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if y8 == aK {
		goto f
	}
	o8 = o7 + -1
	if o8 == 0 {
		goto bA
	}
	o7 = o8
	gj = gj + 4
	goto g0
w:
	za = m.Env.PyErr_GivenExceptionMatches(m, bh, aK)
	a = m.M
	gl = za
	goto bz
gZ:
	gk = bh
g1:
	if gk == 0 {
		goto g2
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(gk)+128))
	if o9 != aK {
		gk = o9
		goto g1
	}
	goto f
g2:
	y9 = m.G19
	gl = base.B2i32(aK == y9)
	goto bz
eP:
	ze = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+84))
	if -1 < zf {
		goto x
	}
	if -1 < pb {
		goto x
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if zg&1073741824 == 0 {
		goto x
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if zh&64 == 0 {
		goto x
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bi)+172))
	if gm == 0 {
		goto g3
	}
	pc = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if pc < 1 {
		goto bC
	}
	pd = pc
	gn = gm + 16
g4:
	zi = *(*int32)(unsafe.Add(a, uint32(gn)))
	if zi == aL {
		goto f
	}
	pe = pd + -1
	if pe == 0 {
		goto bC
	}
	pd = pe
	gn = gn + 4
	goto g4
x:
	zk = m.Env.PyErr_GivenExceptionMatches(m, bi, aL)
	a = m.M
	gq = zk
	goto bB
g3:
	gp = bi
g5:
	if gp == 0 {
		goto g6
	}
	pf = *(*int32)(unsafe.Add(a, uint32(gp)+128))
	if pf != aL {
		gp = pf
		goto g5
	}
	goto f
g6:
	zj = m.G19
	gq = base.B2i32(aL == zj)
	goto bB
eQ:
	zo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+84))
	if -1 < zp {
		goto y
	}
	if -1 < ph {
		goto y
	}
	zq = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if zq&1073741824 == 0 {
		goto y
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if zr&64 == 0 {
		goto y
	}
	pi = 1
	if aM == af {
		cU = pi
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	if gr == 0 {
		goto g7
	}
	pj = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	if 1 <= pj {
		goto g8
	}
	pn = 0
g9:
	gv = pn
	goto bD
y:
	zt = m.Env.PyErr_GivenExceptionMatches(m, aM, af)
	a = m.M
	gv = zt
	goto bD
m:
	pn = cU
	goto g9
g7:
	gu = aM
ha:
	if gu == 0 {
		goto hb
	}
	pm = *(*int32)(unsafe.Add(a, uint32(gu)+128))
	if pm != af {
		gu = pm
		goto ha
	}
	cU = pi
	goto m
g8:
	gs = gr + 16
	gt = pj + -1
hc:
	pk = *(*int32)(unsafe.Add(a, uint32(gs)))
	pl = base.B2i32(pk == af)
	if pk == af {
		cU = pl
		goto m
	}
	if gt != 0 {
		gs = gs + 4
		gt = gt + -1
		goto hc
	}
	cU = pl
	goto m
hb:
	zs = m.G19
	cU = base.B2i32(af == zs)
	goto m
eS:
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps == 0 {
		goto hd
	}
	zx = m.G17
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	zz = m.Env.PyErr_GivenExceptionMatches(m, ps, zy)
	a = m.M
	if zz == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hd:
	pt = Fn8640(m, gx)
	a = m.M
	if pt == 0 {
		goto af
	}
	Q = pt
	goto bE
eT:
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw == 0 {
		goto he
	}
	zC = m.G17
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = m.Env.PyErr_GivenExceptionMatches(m, pw, zD)
	a = m.M
	if zE == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
he:
	px = Fn8640(m, gy)
	a = m.M
	if px == 0 {
		goto bq
	}
	X = px
	goto bF
eU:
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA == 0 {
		goto hf
	}
	zH = m.G17
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	zJ = m.Env.PyErr_GivenExceptionMatches(m, pA, zI)
	a = m.M
	if zJ == 0 {
		gH = X
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hf:
	pB = Fn8640(m, gz)
	a = m.M
	if pB == 0 {
		gH = X
		goto ag
	}
	bj = pB
	goto bG
eV:
	gA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(X)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < pC {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = pC + 1
hg:
	pD = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < pD {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = pD + 1
hh:
	pE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pE {
		goto cF
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pF
	if pF != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cF:
	b2 = gA
	pG = 2
	bk = gB
	pH = b + 160
	goto eW
eZ:
	bm = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bm == 0 {
		gE = 0
		bp = gE
		bq = gE
		br = gC
		bs = gE
		bt = Q
		goto o
	}
	zN = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(zN))) = gC
	zO = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[103])))
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if pV == 0 {
		goto hi
	}
	zQ = m.T0[pV].(func(*base.Module, int32, int32) int32)(m, l0, pU)
	a = m.M
	b3 = zQ
hj:
	if b3 == 0 {
		gH = bm
		goto ag
	}
	zS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zT = m.G22
	if zS == zT {
		goto hk
	}
	aN = 0
	dV = -2147483646
	bn = Q
	dW = aZ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	p0 = 0
	zU = Fn8623(m, bn, dW, dV, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zU
	if aN == p0 {
		goto aC
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < p1 {
		goto aC
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p2
	if p2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	p3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < p3 {
		goto cG
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = p4
	if p4 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cG:
	p5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < p5 {
		goto cH
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = p6
	if p6 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cH:
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cI
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cI:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c1 == 0 {
		goto af
	}
	dX = 0
	Fn8672(m, c1, dX, dX, dX)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < p9 {
		goto cJ
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qa
	if qa != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	qB = dX
	goto bo
hi:
	zR = m.Env.PyObject_GetAttr(m, l0, pU)
	a = m.M
	b3 = zR
	goto hj
hk:
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < pW {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = pW + 1
hl:
	pX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pX {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pX + 1
hm:
	gF = 3
	gG = b + 160
	pY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pY {
		aN = c0
		dV = gF
		bn = cZ
		dW = gG
		goto aB
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pZ
	if pZ != 0 {
		aN = c0
		dV = gF
		bn = cZ
		dW = gG
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aN = c0
	dV = gF
	bn = cZ
	dW = gG
	goto aB
er:
	zW = m.Env.PyObject_GetAttr(m, l0, dj)
	a = m.M
	bo = zW
	goto es
en:
	z1 = m.Env.PyObject_GetAttr(m, l0, qg)
	a = m.M
	ag = z1
	goto eo
el:
	gJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qR {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qR + 1
hn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if c4 != 0 {
		goto ho
	}
	gK = 0
cK:
	cd = gK
	gL = ax
	ce = gJ
	goto em
ho:
	qS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qS {
		gK = c4
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = qS + 1
	gK = c4
	goto cK
cW:
	gM = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < rh {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = rh + 1
hp:
	ri = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < ri {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = ri + 1
hq:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gN
	gP = 4
	gQ = b + 160
	rj = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < rj {
		d8 = gQ
		d9 = gP
		goto z
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = rk
	if rk != 0 {
		d8 = gQ
		d9 = gP
		goto z
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	d8 = gQ
	d9 = gP
	goto z
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eg = gR
	eh = l2
	goto c0
}
