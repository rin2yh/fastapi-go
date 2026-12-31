//go:build !arm64 && !amd64

package p91

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p90"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, b, ay, dJ, az, aA, be, aB, bf, aC, bg, aD, bh, aE, dK, dL int32
	var bi, dM, bj, dN, bk, aF, bl, dO, X, bm, aG, bn, dP, bo, dQ, bp int32
	var aH, dR, Y, dS, dT, dU, Z, bq, br, B, aa, bs, bt, ab, bu, bv int32
	var bw, ac, bx, aI, aJ, aK, aL, by, dV, bz, dW, bA, aM, dX, ad, bB int32
	var aN, dY, bC, dZ, bD, ae, C, t, D, bE, d0, d1, bF, u, E, d2 int32
	var bG, bH, bI, d3, d4, d5, af, bJ, bK, ag, bL, bM, ah, bN, bO, bP int32
	var bQ, d6, d7, c, bR, bS, bT, d8, d9, ea, eb, bU, bV, I, bW, g int32
	var bX, ec, ed, bY, bZ, b0, b1, ai, aj, ak, ee, b2, aO, al, e, b3 int32
	var z, h, i, ef, eg, b4, eh, aP, b5, aQ, b6, aR, b7, aS, b8, b9 int32
	var ei, ej, ek, ca, cb, cc, cd, ce, cf, cg, d, ch, ci, el, em, cj int32
	var ck, am, cl, en, cm, aT, cn, co, J, eo, ep, eq, er, aU, cp, cq int32
	var es, et, eu, an, cr, aV, cs, ct, cu, aW, K, L, cv, cw, f, cx int32
	var cy, ev, aX, A, N, cz, ew, ex, cA, cB, cC, cD, cE, j, v, cF int32
	var cG, cH, cI, cJ, ey, aY, ez, O, cK, cL, eA, eB, eC, cM, k, eD int32
	var eE, aZ, a0, cN, cO, cP, cQ, cR, P, F, cS, a1, cT, cU, cV, cW int32
	var a2, l, cX, eF, a3, eG, a4, cY, cZ, ao, a5, c0, c1, a6, a7, c2 int32
	var c3, c4, c5, eH, c6, c7, eI, eJ, eK, c8, c9, da, ap, db, aq, ar int32
	var as, at, a8, a9, Q, ba, bb, bc, dc, dd, R, S, T, U, V, de int32
	var df, n, o, p, q, r, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, w, s, ds, dt, bd, du, G, H, dv, dw, x, y, dx, dy int32
	var au, dz, dA, av, dB, dC, aw, dD, dE, ax, dF, dG, W int32
	var dH, eL, eM int64
	_, _, _, _, _, _ = dU, d2, d5, er, eu, eK
	dI = m.G0
	b = dI - 160
	m.G0 = b
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
	ay = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dJ
	eL = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	if l3 == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto k
	}
	if az == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 21245
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto al
	}
	bG = E + 7696
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	if l2 < 1 {
		goto an
	}
	bH = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bH
	if l2 < 1 {
		goto ap
	}
	bI = E + 29060
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	d3 = m.G16
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, E+106516, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bO
	if bO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	bP = m.G1
	Fn2591(m, bP+21223, 689, bP+2886)
	a = m.M
	W = 0
e:
	m.G0 = b + 160
	return W
b:
	if y == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dz {
		goto p
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dA
	if dA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		W = x
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		W = x
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		W = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	W = x
	goto e
f:
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		x = G
		y = H
		goto b
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		x = G
		y = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	x = G
	y = H
	goto b
I:
	G = du
	H = c
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(bd))) = dt + 1
	du = bd
	goto I
a:
	ds = m.G1
	Fn2591(m, ds+21223, w, ds+2886)
	a = m.M
	if u != 0 {
		G = bE
		H = s
		goto f
	}
	x = bE
	y = s
	goto b
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	c = m.Env.PyObject_VectorcallMethod(m, d7, b+112, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if c != 0 {
		goto at
	}
	w = 703
	s = 0
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bE = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[4])))
	bF = b + 116
	u = Fn2583(m, d1, bF, -2147483648)
	a = m.M
	if u != 0 {
		goto ar
	}
	w = 702
	s = 0
	goto a
D:
	B = 0
	switch l2 + -1 {
	case 0:
		aI = B
		aJ = B
		aK = B
		goto L
	case 1:
		bv = B
		bw = B
		goto M
	case 2:
		bt = B
		goto N
	case 3:
		goto au
	default:
		goto ak
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if Z == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
E:
	aE = 0
	dK = m.G1
	dL = Fn2694(m, l3, l1+l2<<2, b+112, aE, b+144, l2, az, dK+21245, aE)
	a = m.M
	if dL < aE {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bi != 0 {
		aF = bi
		goto av
	}
	dM = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < bj {
		goto aw
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = bj + 1
aw:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	aF = bk
av:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bl != 0 {
		aG = bl
		goto ax
	}
	dO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[5])))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	aG = X
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		aH = bn
		goto az
	}
	dP = m.G26
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	aH = bp
az:
	if l2 != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dR != 0 {
		ae = aG
		C = aF
		t = aH
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 21245
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y + 107136
	dS = m.G16
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, Y+106516, b+80)
	a = m.M
	goto k
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	goto E
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	goto F
H:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	goto G
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = be + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	goto H
L:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = by + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	if aJ != 0 {
		aM = aJ
		goto aG
	}
	dV = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bz {
		goto aH
	}
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(dW))) = bz + 1
aH:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	aM = bA
aG:
	if aI != 0 {
		aN = aI
		goto aI
	}
	dX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[5])))
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bB + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ad
	aN = ad
aI:
	if aK != 0 {
		ae = aN
		C = aM
		t = aK
		goto g
	}
	dY = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bC {
		goto aK
	}
	dZ = m.G26
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bC + 1
aK:
	bD = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	ae = aN
	C = aM
	t = bD
	goto g
M:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	aI = bw
	aJ = ac
	aK = bv
	goto L
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bu + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	bv = bt
	bw = ab
	goto M
au:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	bt = aa
	goto N
al:
	bG = E + 8377
	goto am
an:
	bH = 1
	goto ao
ap:
	bI = E + 107136
	goto aq
at:
	if c != u {
		goto aO
	}
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= bT {
		du = C
		goto I
	}
	dt = bT
	bd = C
	goto J
aO:
	d8 = m.G26
	if t == d8 {
		goto O
	}
	d9 = m.G14
	if t == d9 {
		goto O
	}
	ea = m.G5
	if t != ea {
		goto aP
	}
O:
	eb = m.G26
	bV = base.B2i32(t == eb)
aQ:
	if bV == 0 {
		goto aR
	}
	I = 707
	bW = 0
	g = m.Env.PyList_New(m, bW)
	a = m.M
	if g == bW {
		w = I
		s = c
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G11
	if bX == ec {
		goto aS
	}
	ed = m.G13
	if bX != ed {
		goto aT
	}
aS:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		aO = bY
		al = bY
		e = c
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
	b0 = 0
	aO = b0
	al = b0
	e = c
P:
	b3 = 0
	z = aO
	h = b3
	i = b3
aU:
	if al != 0 {
		goto aV
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G11
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ef != eg {
		goto aW
	}
	if b4 <= z {
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eh+z<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto Q
	}
	aS = aP
R:
	d = aS
	ch = z + 1
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G13
	if ci == el {
		goto aY
	}
	em = m.G11
	if ci != em {
		goto aZ
	}
	cj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cj != 2 {
		J = cj
		goto S
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cl {
		cm = ck
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cl + 1
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = en
a0:
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cn <= 1073741823 {
		ct = cn
		cu = am
		aW = aT
		goto T
	}
	K = am
	L = aT
U:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		j = K
		v = L
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw == 0 {
		cC = d
		cD = K
		cE = L
		goto V
	}
	j = K
	v = L
i:
	if h == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto t
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cJ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[7])))
	ez = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ey, aY, ez)
	a = m.M
	if O == 0 {
		goto a1
	}
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cK {
		k = O
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cK + 1
	k = O
W:
	eD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eE = m.G32
	if eD == eE {
		goto a2
	}
	cR = -2147483647
	P = k
	F = 0
	cS = bF
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	a1 = Fn2583(m, P, cS, cR)
	a = m.M
	if F == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	cV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	a2 = 0
	if a1 != 0 {
		goto a4
	}
	a6 = 0
	a7 = a2
Y:
	c2 = 0
	a8 = a6
	a9 = c2
	Q = j
	ba = a7
	bb = c2
	bc = v
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		goto aa
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dd
	if dd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	R = a8
	S = a9
	T = bc
	U = ba
	V = bb
a5:
	if T == 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		n = R
		o = S
		p = e
		q = U
		r = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = R
	o = S
	p = e
	q = U
	r = V
c:
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if p == 0 {
		goto v
	}
	di = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < di {
		goto v
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dj
	if dj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if n == 0 {
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if q == 0 {
		w = I
		s = c
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dq {
		w = I
		s = c
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dr
	if dr != 0 {
		w = I
		s = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = I
	s = c
	goto a
aP:
	bU = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto aQ
	}
	w = 706
	s = c
	goto a
z:
	if h == 0 {
		R = aq
		S = ar
		T = i
		U = as
		V = at
		goto a5
	}
	a8 = aq
	a9 = ar
	Q = h
	ba = as
	bb = at
	bc = i
	goto Z
j:
	db = 0
	aq = d
	ar = ap
	as = db
	at = db
	goto z
ac:
	da = 0
	aq = da
	ar = c8
	as = da
	at = c9
	goto z
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	eH = Fn2729(m)
	a = m.M
	if eH != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	c6 = m.G1
	if A != 0 {
		goto a7
	}
	c7 = 29060
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6 + c7
	eI = m.G34
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, c6+55638, b+64)
	a = m.M
a6:
	c8 = A
	c9 = 0
	goto ac
af:
	c1 = 0
	a6 = c1
	a7 = c1
	goto Y
aR:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 < 1073741824 {
		dt = c0
		bd = c
		goto J
	}
	G = c
	H = c
	goto f
aT:
	b1 = 0
	ai = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if ai == 0 {
		aj = 0
		n = b1
		o = aj
		p = aj
		q = aj
		r = aj
		goto c
	}
	ak = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ee)+112))
	if b2 == ak {
		n = b1
		o = ak
		p = ai
		q = ak
		r = ak
		goto c
	}
	aO = -1
	al = b2
	e = ai
	goto P
h:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	if h == 0 {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto A
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto B
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if u != 0 {
		G = g
		H = c
		goto f
	}
	x = g
	y = c
	goto b
aV:
	b8 = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b8 != 0 {
		d = b8
		ch = z
		goto aX
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto h
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = Fn2615(m, b9, ej)
	a = m.M
	if ek != 0 {
		goto a9
	}
	ca = 0
	c8 = ca
	c9 = ca
	goto ac
Q:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto R
aW:
	if b4 <= z {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+16+z<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto R
	}
	aR = aQ
	b7 = b6
	goto Q
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
V:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	j = cD
	v = cE
	goto i
aZ:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto ba
	}
	ap = 0
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ct + 1
	K = cu
	L = aW
	goto U
bb:
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cr {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cr + 1
bc:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741824 <= cs {
		K = an
		L = aV
		goto U
	}
	ct = cs
	cu = an
	aW = aV
	goto T
S:
	if J < 3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eo = m.G1
	ep = m.G34
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, eo+106600, b+32)
	a = m.M
	ap = 0
	goto j
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co == 2 {
		goto bb
	}
	J = co
	goto S
bd:
	aU = 0
	if J < aU {
		ap = aU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	cp = m.G1
	if J == 1 {
		goto be
	}
	cq = 29060
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp + cq
	es = m.G34
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, cp+55638, b+48)
	a = m.M
	ap = aU
	goto j
be:
	cq = 107136
	goto bf
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto ah
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	ev = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	A = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if A == 0 {
		c3 = 0
		goto ad
	}
	N = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if N == 0 {
		c3 = 1
		goto ad
	}
	cz = 0
	ew = m.T0[aX].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ex = Fn2728(m, ew, 2)
	a = m.M
	if !(cz <= ex) {
		aq = cz
		ar = A
		as = f
		at = N
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		j = A
		v = N
		goto i
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		j = A
		v = N
		goto i
	}
	cC = f
	cD = A
	cE = N
	goto V
a1:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto bg
	}
	eA = m.G20
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_GivenExceptionMatches(m, cL, eB)
	a = m.M
	if eC == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cM = Fn2594(m, aY)
	a = m.M
	if cM == 0 {
		goto af
	}
	k = cM
	goto W
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto ai
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	cR = 2
	P = aZ
	F = a0
	cS = b + 112
	goto a3
a4:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l == 0 {
		a6 = a1
		a7 = a2
		goto Y
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cX + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	eF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eF <= a3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3 + 1
	eG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eG+a3<<2))) = l
	ao = 0
C:
	a5 = 0
	if ao == a5 {
		z = ch
		h = j
		i = v
		goto aU
	}
	a8 = a5
	a9 = l
	Q = j
	ba = a2
	bb = a5
	bc = v
	goto Z
bk:
	a4 = m.Env.PyList_Append(m, g, l)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cY {
		ao = a4
		goto C
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cZ
	if cZ != 0 {
		ao = a4
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = a4
	goto C
a7:
	c7 = 107136
	goto a8
}
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, df, b, aR, au, av, aS, aw, aT, ax, aU, dg, dh, w, di, aV int32
	var dj, aW, Y, aX, dk, aY, dl, aZ, Z, a0, dm, a1, dn, aa, a2, a3 int32
	var ab, a4, ay, az, H, a5, do, a6, dp, a7, a8, a9, dq, ba, dr, bb int32
	var ac, aA, ad, ds, bc, dt, I, du, bd, be, dv, dw, dx, bf, bg, ae int32
	var bh, bi, af, bj, bk, bl, ag, ah, bm, x, d, q, bn, bo, dy, bp int32
	var dz, aB, dA, J, bq, br, dB, dC, dD, dE, dF, bs, g, dG, bt, dH int32
	var bu, dI, dJ, h, dK, aC, bv, bw, dL, dM, aD, aE, bx, by, bz, bA int32
	var K, y, bB, bC, bD, bE, bF, bG, bH, bI, dN, dO, bJ, dP, bK, dQ int32
	var f, bL, dR, aF, dS, L, bM, bN, dT, dU, dV, bO, i, dW, bP, dX int32
	var bQ, dY, dZ, e, bR, bS, bT, bU, d0, aG, d1, N, bV, bW, d2, d3 int32
	var d4, bX, j, d5, bY, d6, bZ, d7, d8, k, b0, b1, d9, b2, ea, b3 int32
	var eb, ec, z, b4, b5, ed, ee, c, b6, b7, b8, b9, ca, cb, ef, eg int32
	var eh, ei, cc, ai, cd, ce, cf, cg, ch, ej, ek, aj, ci, cj, ck, cl int32
	var el, cm, em, cn, en, co, cp, eo, ep, eq, er, cq, cr, cs, es, et int32
	var r, ct, eu, ev, ak, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, n int32
	var o, cE, ew, aH, ex, O, cF, cG, ey, ez, eA, cH, l, eB, eC, aI int32
	var aJ, cI, cJ, cK, cL, cM, P, A, cN, cO, cP, cQ, cR, cS, aK, aL int32
	var aM, aN, aO, al, am, an, cT, cU, B, C, D, E, F, G, cV, cW int32
	var s, Q, R, t, ao, cX, cY, cZ, c0, c1, aP, S, T, U, V, c2 int32
	var c3, aQ, ap, aq, c4, p, u, v, c5, c6, c7, c8, ar, c9, da, as int32
	var db, dc, at, dd, de, W int32
	var eD, eE int64
	_, _ = du, dx
	X = 0
	df = m.G0
	b = df - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aR = m.G1
	eD = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	if l3 == X {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au <= -1 {
		goto b
	}
	if au == 0 {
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
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 63509
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 29060
	du = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto al
	}
	bd = I + 7696
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 0 {
		goto an
	}
	be = 3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dv = m.G16
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, I+106516, b)
	a = m.M
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	bl = m.G1
	Fn3061(m, bl+63497, 239, bl+1860)
	a = m.M
	W = 0
c:
	m.G0 = b + 64
	return W
j:
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aq:
	dy = m.G5
	if x != dy {
		f = x
		goto y
	}
	bp = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	aB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	dA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aB, dA)
	a = m.M
	if J == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		g = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
	g = J
z:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[12])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto as
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	h = dI
at:
	dK = m.G5
	if h != 0 {
		goto au
	}
	aC = 0
	B = aC
	C = g
	D = dK
	E = aC
	F = aC
	G = 258
k:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	Q = D
	R = E
	t = F
	ao = G
l:
	if s == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	c1 = m.G1
	Fn3061(m, c1+63497, ao, c1+1860)
	a = m.M
	aP = 0
	if R == aP {
		p = aP
		u = Q
		v = d
		goto d
	}
	S = aP
	T = Q
	U = d
	V = R
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		p = S
		u = T
		v = U
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		p = S
		u = T
		v = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = S
	u = T
	v = U
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ar == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		W = p
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		W = p
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		W = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = p
	goto c
e:
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	x = ag
	d = bm
	q = ah
	goto j
av:
	if w == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto aw
	case 1:
		ay = X
		az = 0
		goto D
	case 2:
		a3 = X
		goto E
	case 3:
		goto ax
	default:
		goto ak
	}
v:
	dg = m.G1
	dh = Fn3150(m, l3, l1+l2<<2, b+32, b+48, l2, au, dg+63509)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh < 0 {
		goto av
	}
	if w != 0 {
		Y = w
		goto ay
	}
	di = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aV {
		goto az
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aV + 1
az:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	Y = aW
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX != 0 {
		Z = aX
		goto aA
	}
	dk = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aY {
		goto aB
	}
	dl = m.G14
	*(*int32)(unsafe.Add(a, uint32(dl))) = aY + 1
aB:
	aZ = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	Z = aZ
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		x = Y
		d = a0
		q = Z
		goto j
	}
	dm = m.G14
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a1 {
		ag = Y
		ah = Z
		goto e
	}
	dn = m.G14
	*(*int32)(unsafe.Add(a, uint32(dn))) = a1 + 1
	ag = Y
	ah = Z
	goto e
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	goto v
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	goto w
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	goto x
F:
	if aA != 0 {
		x = ac
		d = aA
		q = ad
		goto j
	}
	ds = m.G14
	bc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bc {
		ag = ac
		ah = ad
		goto e
	}
	dt = m.G14
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc + 1
	ag = ac
	ah = ad
	goto e
G:
	dq = m.G14
	ba = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ba {
		goto aF
	}
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(dr))) = ba + 1
aF:
	bb = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	ac = a8
	aA = a9
	ad = bb
	goto F
aw:
	do = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a6 {
		goto aG
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6 + 1
aG:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = a7
	a9 = 0
	goto G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if az == 0 {
		a8 = H
		a9 = ay
		goto G
	}
	ac = H
	aA = ay
	ad = az
	goto F
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ay = a3
	az = ab
	goto D
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a3 = aa
	goto E
al:
	bd = I + 8377
	goto am
an:
	be = 0
	goto ao
f:
	c4 = m.G1
	Fn3061(m, c4+63497, ap, c4+1860)
	a = m.M
	p = 0
	u = aq
	v = d
	goto d
q:
	ap = 258
	aq = aQ
	goto f
y:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[10])))
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[11])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if L == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		i = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bM + 1
	i = L
H:
	dW = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[11])))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bQ == 0 {
		goto aL
	}
	dY = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	e = dY
aM:
	if e == 0 {
		ai = i
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
aN:
	bU = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[10])))
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[11])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aG, d1)
	a = m.M
	if N == 0 {
		goto aO
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		j = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
	j = N
K:
	d5 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[13])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bZ == 0 {
		goto aP
	}
	d7 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	k = d7
aQ:
	if k == 0 {
		ai = j
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	d9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[14])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if b3 == 0 {
		goto aR
	}
	eb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, b2)
	a = m.M
	z = eb
aS:
	if z != 0 {
		goto aT
	}
	B = e
	C = e
	D = f
	E = 0
	F = k
	G = 259
	goto k
ar:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	dB = m.G20
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.G5
	dE = m.Env.PyErr_GivenExceptionMatches(m, br, dC)
	a = m.M
	if dE == 0 {
		aQ = dD
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	dF = m.G5
	bs = Fn3064(m, aB)
	a = m.M
	if bs == 0 {
		aQ = dF
		goto q
	}
	g = bs
	goto z
as:
	dJ = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	h = dJ
	goto at
au:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dM = m.G32
	if dL == dM {
		goto aV
	}
	K = h
	y = 0
	bB = b + 36
	bC = -2147483648
aW:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	bE = Fn3059(m, K, bB, bC)
	a = m.M
	if y == bD {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	dN = m.G5
	if bE == 0 {
		aQ = dN
		goto q
	}
	dO = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bJ {
		goto O
	}
	dP = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = bK
	if bK != 0 {
		goto O
	}
	dQ = m.G5
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
O:
	f = bE
	goto y
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bx + 1
aX:
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	K = aD
	y = aE
	bB = b + 32
	bC = 1
	goto aW
aK:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto Q
	}
	dT = m.G20
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aZ
	}
	ap = 259
	aq = f
	goto f
Q:
	bO = Fn3064(m, aF)
	a = m.M
	if bO != 0 {
		i = bO
		goto H
	}
	ap = 259
	aq = f
	goto f
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aL:
	dZ = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	e = dZ
	goto aM
R:
	cU = 0
	B = e
	C = e
	D = f
	E = cU
	F = cU
	G = 259
	goto k
g:
	cT = m.G1
	Fn3061(m, cT+63497, al, cT+1860)
	a = m.M
	S = 0
	T = f
	U = am
	V = an
	goto A
s:
	al = 266
	am = o
	an = n
	goto g
S:
	aO = 0
	if aL == aO {
		s = aK
		Q = f
		R = aM
		t = aO
		ao = aN
		goto l
	}
	B = aK
	C = aL
	D = f
	E = aM
	F = aO
	G = aN
	goto k
T:
	if cf == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ek, b+32, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if aj != 0 {
		goto a2
	}
	al = 262
	am = d
	an = c
	goto g
I:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	aK = e
	aL = e
	aM = 0
	aN = 259
	goto S
aO:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bW, d3)
	a = m.M
	if d4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn3064(m, aG)
	a = m.M
	if bX == 0 {
		goto R
	}
	j = bX
	goto K
aP:
	d8 = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	k = d8
	goto aQ
aR:
	ec = m.Env.PyObject_GetAttr(m, k, b2)
	a = m.M
	z = ec
	goto aS
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ee, b+32, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if c == 0 {
		ap = 259
		aq = f
		goto f
	}
	ef = m.G26
	if q == ef {
		goto aa
	}
	eg = m.G14
	if q == eg {
		goto aa
	}
	eh = m.G5
	if q != eh {
		goto a4
	}
aa:
	ei = m.G26
	cf = base.B2i32(q == ei)
	goto T
a4:
	cc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cc {
		cf = cc
		goto T
	}
	al = 261
	am = d
	an = c
	goto g
a:
	cE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[10])))
	aH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[17])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if O == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		l = O
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cF + 1
	l = O
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G32
	if eB == eC {
		goto a6
	}
	cM = b + 36
	P = l
	A = 0
	cN = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	cO = Fn3059(m, P, cM, cN)
	a = m.M
	if A == 0 {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	if cO == 0 {
		goto s
	}
	S = cO
	T = f
	U = o
	V = n
	goto A
ad:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	n = cB
	o = cD
	goto a
a0:
	eo = m.G26
	if d == eo {
		goto ae
	}
	ep = m.G14
	if d == ep {
		goto ae
	}
	eq = m.G5
	if d != eq {
		goto a8
	}
ae:
	er = m.G26
	cr = base.B2i32(d == er)
a9:
	if cr == 0 {
		goto ba
	}
	n = c
	o = d
	goto a
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	el = m.G14
	cm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cm {
		goto bb
	}
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(em))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	en = m.G14
	if 1073741823 < cn {
		n = aj
		o = en
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	cp = m.G14
	if co == 0 {
		cB = aj
		cC = d
		cD = cp
		goto ad
	}
	n = aj
	o = cp
	goto a
a8:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto a9
	}
	al = 264
	am = d
	an = c
	goto g
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
bc:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	et = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[18])))
	if r == 0 {
		cy = c
		goto bd
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ct + 1
be:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[19])))
	ak = m.Env.PyObject_VectorcallMethod(m, ev, b+32, int32(-2147483647), r)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto ah
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if ak != 0 {
		goto bf
	}
	cy = 0
bd:
	aK = 0
	aL = cy
	aM = c
	aN = 265
	goto S
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cz <= 1073741823) {
		n = ak
		o = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		n = ak
		o = d
		goto a
	}
	cB = ak
	cC = c
	cD = d
	goto ad
a5:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bg
	}
	ey = m.G20
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cG, ez)
	a = m.M
	if eA == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cH = Fn3064(m, aH)
	a = m.M
	if cH == 0 {
		goto s
	}
	l = cH
	goto ab
a6:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cM = b + 32
	P = aI
	A = aJ
	cN = 3
	goto a7
}
func Fn3534(m *base.Module) int32 {
	a := m.M
	var aI, b, S, c, F, aJ, aK, aL, aM, aN, T, G, aO, aP, aQ, aR int32
	var aS, U, n, aT, aU, aV, aW, aX, aY, aZ, a0, V, o, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, W, p, a9, ba, bb, bc, bd, be, bf, bg, X int32
	var z, bh, bi, bj, bk, bl, bm, Y, A, bn, bo, bp, bq, br, bs, Z int32
	var B, bt, bu, bv, bw, bx, by, aa, H, bz, bA, bB, bC, bD, ab, q int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, ac, I, bM, bN, bO, bP, bQ, ad int32
	var l, bR, bS, bT, bU, bV, bW, bX, bY, ae, e, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, af, g, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, ag, J, co, cp, cq, cr, cs, ah, v, ct int32
	var cu, O, cv, cw, cx, cy, ai, C, cz, cA, cB, cC, cD, cE, aj, h int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, ak, d, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, P, al, am, c4, c5 int32
	var c6, c7, an, D, c8, c9, da, db, dc, dd, ao, i, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, ap, r, dp, dq, dr, ds, dt, du, dv int32
	var aq, E, dw, dx, dy, dz, dA, dB, ar, s, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, as, f, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, at, j, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, au, K, d7 int32
	var d8, d9, ea, eb, av, L, ec, ed, ee, ef, eg, aw, k, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, ax, w, er, es, et, eu, ev, ew, ex int32
	var ay, t, ey, ez, eA, eB, eC, eD, eE, eF, az, x, eG, eH, eI, eJ int32
	var eK, eL, eM, aA, y, eN, eO, eP, eQ, eR, eS, eT, aB, u, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, aC, aD, aE, Q, aF, R, aG, aH, N int32
	var e2, e3, e4, e5 int64
	aI = m.G0
	b = aI - 256
	m.G0 = b
	S = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		N = S
		goto b
	}
	F = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	T = Fn3553(m, b+140, b+144, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25]))) = T
	if T == 0 {
		goto a
	}
	G = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	aR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	aS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	U = Fn3553(m, b+136, b+144, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29]))) = U
	if U == 0 {
		goto a
	}
	n = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	V = Fn3553(m, b+132, b+144, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = V
	if V == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	W = Fn3553(m, b+128, b+144, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45]))) = W
	if W == 0 {
		goto a
	}
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	X = Fn3553(m, b+124, b+144, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51]))) = X
	if X == 0 {
		goto a
	}
	z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	Y = Fn3553(m, b+120, b+144, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))) = Y
	if Y == 0 {
		goto a
	}
	A = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	br = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	Z = Fn3553(m, b+116, b+144, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61]))) = Z
	if Z == 0 {
		goto a
	}
	B = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	aa = Fn3553(m, b+112, b+144, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66]))) = aa
	if aa == 0 {
		goto a
	}
	H = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	bD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	ab = Fn3553(m, b+108, b+144, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70]))) = ab
	if ab == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	ac = Fn3553(m, b+104, b+144, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77]))) = ac
	if ac == 0 {
		goto a
	}
	I = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	bP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	ad = Fn3553(m, b+100, b+144, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81]))) = ad
	if ad == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e2
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	ae = Fn3553(m, b+96, b+144, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88]))) = ae
	if ae == 0 {
		goto a
	}
	e = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	af = Fn3553(m, b+92, b+144, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = af
	if af == 0 {
		goto a
	}
	g = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	ag = Fn3553(m, b+88, b+144, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	cr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	cs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	ah = Fn3553(m, b+84, b+144, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cu
	O = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	cx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[111])))
	cy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	ai = Fn3553(m, b+80, b+144, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113]))) = ai
	if ai == 0 {
		goto a
	}
	C = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	cD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	cE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[118])))
	aj = Fn3553(m, b+76, b+144, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119]))) = aj
	if aj == 0 {
		goto a
	}
	h = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	ak = Fn3553(m, b+72, b+144, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cW
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = e3
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	e4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e4
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = P
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = P
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = am
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	an = Fn3553(m, b+68, b+144, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	db = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	dc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[151])))
	ao = Fn3553(m, b+64, b+144, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152]))) = ao
	if ao == 0 {
		goto a
	}
	i = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	ap = Fn3553(m, b+60, b+144, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160]))) = ap
	if ap == 0 {
		goto a
	}
	r = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	e5 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = base.I64_rotl(e5, int64(32))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	du = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	dv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	aq = Fn3553(m, b+56, b+144, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[169])))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	ar = Fn3553(m, b+52, b+144, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[171]))) = ar
	if ar == 0 {
		goto a
	}
	s = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	as = Fn3553(m, b+48, b+144, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	dW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	at = Fn3553(m, b+44, b+144, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	au = Fn3553(m, b+40, b+144, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193]))) = au
	if au == 0 {
		goto a
	}
	K = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	ea = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	eb = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[196])))
	av = Fn3553(m, b+36, b+144, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[197]))) = av
	if av == 0 {
		goto a
	}
	L = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	ef = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	eg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[200])))
	aw = Fn3553(m, b+32, b+144, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	ep = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	eq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	ax = Fn3553(m, b+28, b+144, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209]))) = ax
	if ax == 0 {
		goto a
	}
	w = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = er
	es = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = es
	et = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	ay = Fn3553(m, b+24, b+144, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213]))) = ay
	if ay == 0 {
		goto a
	}
	t = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	eE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	eF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	az = Fn3553(m, b+20, b+144, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	eL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	aA = Fn3553(m, b+16, b+144, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223]))) = aA
	if aA == 0 {
		goto a
	}
	y = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	eS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	eT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	aB = Fn3553(m, b+12, b+144, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227]))) = aB
	if aB == 0 {
		goto a
	}
	u = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	aC = Fn3553(m, b+8, b+144, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[235]))) = aC
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		N = 0
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	Q = 0
	if aE == Q {
		aH = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 256
	return N
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aH
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		N = S
		goto b
	}
	R = -1
	aG = aF + R
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		N = R
		goto b
	}
	aH = R
	goto c
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, by, b, bz, e, t, u, V, v, W, w, X, x, bA, bB, bC int32
	var y, Y, bD, bE, Z, bF, bG, bH, bI, aa, bJ, bK, bL, bM, ab, bN int32
	var bO, bP, bQ, ac, bR, bS, bT, bU, ad, bV, bW, bX, bY, z, ae, bZ int32
	var b0, af, b1, b2, b3, b4, ag, b5, b6, b7, b8, ah, b9, ca, cb, cc int32
	var ai, cd, ce, cf, cg, aj, ch, ci, cj, ck, ak, cl, cm, cn, co, al int32
	var cp, cq, cr, cs, am, ct, cu, cv, cw, an, cx, cy, cz, cA, ao, cB int32
	var cC, cD, cE, ap, cF, cG, cH, A, aq, cI, cJ, ar, cK, cL, cM, cN int32
	var as, cO, cP, at, l, au, i, av, cQ, aw, cR, ax, j, ay, cS, az int32
	var cT, aA, k, cU, B, cV, C, cW, D, aB, E, aC, F, aD, cX, G int32
	var aE, cY, cZ, aF, c0, c1, c2, c3, aG, c4, c5, c6, c7, aH, c8, c9 int32
	var da, db, aI, dc, dd, de, df, aJ, dg, dh, di, dj, H, aK, dk, dl int32
	var aL, dm, dn, do, dp, aM, dq, dr, ds, dt, aN, du, dv, dw, dx, aO int32
	var dy, dz, dA, dB, aP, dC, dD, dE, dF, aQ, dG, dH, dI, dJ, aR, dK int32
	var dL, dM, dN, aS, dO, dP, dQ, dR, aT, dS, dT, dU, dV, aU, dW, dX int32
	var dY, dZ, aV, d0, d1, d2, I, aW, d3, d4, aX, d5, d6, d7, d8, aY int32
	var d9, ea, aZ, n, a0, J, a1, eb, a2, ec, a3, K, a4, ed, a5, ee int32
	var a6, o, ef, eg, eh, f, g, h, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var a7, L, eG, a8, eH, eI, c, N, a9, O, eJ, d, ba, eK, eL, p int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, P, bm, bn, bo, bp int32
	var Q, R, q, bq, br, bs, S, r, eM, eN, eO, T, s, bt, bu, bv int32
	var bw, bx int32
	_, _ = eh, eO
	U = 0
	by = m.G0
	b = by - 288
	m.G0 = b
	base.MemoryFill(m, b+176, U, int32(108))
	bz = m.G1
	base.MemoryCopy(m, b+64, bz+763264, int32(112))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == U {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 62104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29060
	ef = m.G16
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, o+106516, b)
	a = m.M
c:
	T = 0
r:
	s = *(*int32)(unsafe.Add(a, uint32(b+176+T)))
	if s == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	bv = T + 4
	if bv != 108 {
		T = bv
		goto r
	}
	bw = m.G1
	Fn3811(m, bw+62075, 1239, bw+1634)
	a = m.M
	bx = 0
s:
	m.G0 = b + 288
	return bx
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 62104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29060
	eM = m.G16
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, r+106516, b+32)
	a = m.M
	goto c
a:
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+264))
	el = *(*int32)(unsafe.Add(a, uint32(b)+260))
	em = *(*int32)(unsafe.Add(a, uint32(b)+256))
	en = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	er = *(*int32)(unsafe.Add(a, uint32(b)+236))
	es = *(*int32)(unsafe.Add(a, uint32(b)+232))
	et = *(*int32)(unsafe.Add(a, uint32(b)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+204))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a7 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[237])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	eG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if a8 == 0 {
		goto t
	}
	eH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, L, a7)
	a = m.M
	c = eH
u:
	if c == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto v
	}
	a9 = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	O = a9
v:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eJ = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[238])))
	if d == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
x:
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[239])))
	p = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), d)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if p == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		Q = bj
		goto o
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	Q = bl
o:
	R = 0
y:
	q = *(*int32)(unsafe.Add(a, uint32(b+176+R)))
	if q == 0 {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bs = R + 4
	if bs != 108 {
		R = bs
		goto y
	}
	bx = Q
	goto s
g:
	if l2 != 3 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aB + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aC {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aC + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aD {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = F
	cX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cX != 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aE + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
C:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cY != 0 {
		goto E
	}
	cZ = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aF {
		goto F
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aF + 1
F:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c1
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if c2 != 0 {
		goto G
	}
	c3 = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aG {
		goto H
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aG + 1
H:
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c5
G:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c6 != 0 {
		goto I
	}
	c7 = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aH {
		goto J
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aH + 1
J:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c9
I:
	da = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if da != 0 {
		goto K
	}
	db = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < aI {
		goto L
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = aI + 1
L:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
K:
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if de != 0 {
		goto M
	}
	df = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aJ {
		goto N
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aJ + 1
N:
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
M:
	di = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if di != 0 {
		goto O
	}
	dj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[236])))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = H
O:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dk != 0 {
		goto Q
	}
	dl = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aL {
		goto R
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aL + 1
R:
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dn
Q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if do != 0 {
		goto S
	}
	dp = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aM {
		goto T
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aM + 1
T:
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
S:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ds != 0 {
		goto U
	}
	dt = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < aN {
		goto V
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = aN + 1
V:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dv
U:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dw != 0 {
		goto W
	}
	dx = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < aO {
		goto X
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = aO + 1
X:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
W:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dA != 0 {
		goto Y
	}
	dB = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < aP {
		goto Z
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = aP + 1
Z:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dD
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dE != 0 {
		goto aa
	}
	dF = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < aQ {
		goto ab
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = aQ + 1
ab:
	dH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dH
aa:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dI != 0 {
		goto ac
	}
	dJ = m.G26
	aR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < aR {
		goto ad
	}
	dK = m.G26
	*(*int32)(unsafe.Add(a, uint32(dK))) = aR + 1
ad:
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dL
ac:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM != 0 {
		goto ae
	}
	dN = m.G14
	aS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < aS {
		goto af
	}
	dO = m.G14
	*(*int32)(unsafe.Add(a, uint32(dO))) = aS + 1
af:
	dP = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dP
ae:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dQ != 0 {
		goto ag
	}
	dR = m.G14
	aT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aT {
		goto ah
	}
	dS = m.G14
	*(*int32)(unsafe.Add(a, uint32(dS))) = aT + 1
ah:
	dT = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dT
ag:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dU != 0 {
		goto ai
	}
	dV = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < aU {
		goto aj
	}
	dW = m.G14
	*(*int32)(unsafe.Add(a, uint32(dW))) = aU + 1
aj:
	dX = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dX
ai:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dY != 0 {
		goto ak
	}
	dZ = m.G26
	aV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aV {
		goto al
	}
	d0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(d0))) = aV + 1
al:
	d1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d1
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if d2 != 0 {
		goto am
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if d3 != 0 {
		goto ao
	}
	d4 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < aX {
		goto ap
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = aX + 1
ap:
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d6
ao:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d7 != 0 {
		goto aq
	}
	d8 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < aY {
		goto ar
	}
	d9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d9))) = aY + 1
ar:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ea
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if aZ != 0 {
		J = aZ
		goto as
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = n
	J = n
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if a1 != 0 {
		K = a1
		goto au
	}
	eb = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < a2 {
		goto av
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = a2 + 1
av:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a3
	K = a3
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a4 != 0 {
		f = K
		g = J
		h = a4
		goto a
	}
	ed = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < a5 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5 + 1
aw:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	f = K
	g = J
	h = a6
	goto a
h:
	x = 0
	bA = m.G1
	bB = Fn3972(m, l3, l1+l2<<2, b+64, x, b+176, l2, t, bA+62104, x)
	a = m.M
	if bB < x {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bC != 0 {
		goto ax
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bD != 0 {
		goto az
	}
	bE = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Z {
		goto aA
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = Z + 1
aA:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bG
az:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bH != 0 {
		goto aB
	}
	bI = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aa {
		goto aC
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aa + 1
aC:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bL != 0 {
		goto aD
	}
	bM = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ab {
		goto aE
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = ab + 1
aE:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bO
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bP != 0 {
		goto aF
	}
	bQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ac {
		goto aG
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ac + 1
aG:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bS
aF:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bT != 0 {
		goto aH
	}
	bU = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ad {
		goto aI
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = ad + 1
aI:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bW
aH:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bX != 0 {
		goto aJ
	}
	bY = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[236])))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
aJ:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bZ != 0 {
		goto aL
	}
	b0 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < af {
		goto aM
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = af + 1
aM:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b2
aL:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if b3 != 0 {
		goto aN
	}
	b4 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ag {
		goto aO
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = ag + 1
aO:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b6
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b7 != 0 {
		goto aP
	}
	b8 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ah {
		goto aQ
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ah + 1
aQ:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ca
aP:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cb != 0 {
		goto aR
	}
	cc = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ai {
		goto aS
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai + 1
aS:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ce
aR:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cf != 0 {
		goto aT
	}
	cg = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aj {
		goto aU
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aj + 1
aU:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ci
aT:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cj != 0 {
		goto aV
	}
	ck = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ak {
		goto aW
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ak + 1
aW:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cm
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cn != 0 {
		goto aX
	}
	co = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < al {
		goto aY
	}
	cp = m.G26
	*(*int32)(unsafe.Add(a, uint32(cp))) = al + 1
aY:
	cq = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cq
aX:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aZ
	}
	cs = m.G14
	am = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < am {
		goto a0
	}
	ct = m.G14
	*(*int32)(unsafe.Add(a, uint32(ct))) = am + 1
a0:
	cu = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
aZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cv != 0 {
		goto a1
	}
	cw = m.G14
	an = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < an {
		goto a2
	}
	cx = m.G14
	*(*int32)(unsafe.Add(a, uint32(cx))) = an + 1
a2:
	cy = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
a1:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cz != 0 {
		goto a3
	}
	cA = m.G14
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ao {
		goto a4
	}
	cB = m.G14
	*(*int32)(unsafe.Add(a, uint32(cB))) = ao + 1
a4:
	cC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cC
a3:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cD != 0 {
		goto a5
	}
	cE = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ap {
		goto a6
	}
	cF = m.G26
	*(*int32)(unsafe.Add(a, uint32(cF))) = ap + 1
a6:
	cG = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cG
a5:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cH != 0 {
		goto a7
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = A
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cI != 0 {
		goto a9
	}
	cJ = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ar {
		goto ba
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = ar + 1
ba:
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cL
a9:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto bb
	}
	cN = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < as {
		goto bc
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = as + 1
bc:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cP
bb:
	at = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if at != 0 {
		i = at
		goto bd
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l
	i = l
bd:
	av = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if av != 0 {
		j = av
		goto bf
	}
	cQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aw {
		goto bg
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aw + 1
bg:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ax
	j = ax
bf:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ay != 0 {
		k = ay
		goto bh
	}
	cS = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < az {
		goto bi
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = az + 1
bi:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aA
	k = aA
bh:
	if 2 < uint32(l2) {
		f = j
		g = i
		h = k
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+176+l2<<2)))
	if cU != 0 {
		goto bj
	}
	S = l2
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = v
	goto i
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	goto j
bj:
	B = l2 + 1
	if B == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+176+B<<2)))
	if cV == 0 {
		S = B
		goto e
	}
	C = l2 + 2
	if C == 3 {
		f = j
		g = i
		h = k
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b+176+C<<2)))
	if cW == 0 {
		S = C
		goto e
	}
	f = j
	g = i
	h = k
	goto a
t:
	eI = m.Env.PyObject_GetAttr(m, L, a7)
	a = m.M
	c = eI
	goto u
b:
	bp = m.G1
	Fn3811(m, bp+62075, 1293, bp+1634)
	a = m.M
	Q = 0
	goto o
w:
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		bn = P
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm
bn:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn6903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, db, b, e, dc, dd, aV, de, df, dg, aW, dh, au, di, N, aX int32
	var aY, dj, dk, dl, aZ, a0, k, dm, a1, av, dn, a2, do, dp, E, dq int32
	var dr, aw, ax, a3, a4, a5, a6, O, a7, F, a8, ds, a9, P, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, dt, af, bk, bl, d, bm, du, dv int32
	var bn, bo, ag, bp, dw, bq, ay, br, bs, Q, dx, dy, dz, dA, bt, bu int32
	var bv, dB, dC, dD, ah, bw, az, bx, by, bz, aA, R, S, bA, bB, j int32
	var bC, bD, dE, aB, r, T, dF, dG, bE, bF, bG, bH, bI, U, G, dH int32
	var bJ, dI, aC, dJ, V, bK, bL, dK, dL, dM, bM, q, dN, bN, dO, bO int32
	var dP, dQ, l, bP, bQ, dR, bR, aD, dS, bS, dT, dU, H, bT, dV, dW int32
	var aE, aF, bU, bV, bW, bX, bY, bZ, W, I, b0, n, b1, b2, b3, b4 int32
	var b5, b6, dX, dY, dZ, d0, b7, b8, b9, ca, y, cb, d1, d2, d3, d4 int32
	var d5, z, cc, d6, d7, cd, ce, cf, cg, ch, ci, A, aG, d8, cj, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, X, g, el, ck, aH int32
	var em, cl, en, eo, f, cm, aI, cn, aJ, ep, co, cp, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, ai, eB, aj, aK, cq, h, eC, cr, aL int32
	var eD, cs, eE, eF, B, aM, i, ct, cu, aN, eG, cv, cw, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, ak, eS, aO, al, cx, o, am, eT int32
	var eU, eV, eW, cy, an, eX, eY, eZ, cz, aP, aQ, aR, cA, Y, cB, cC int32
	var cD, cE, cF, cG, cH, e0, e1, Z, cI, cJ, ao, aS, cK, cL, ap, cM int32
	var cN, aq, ar, as, at, cO, cP, cQ, cR, cS, cT, cU, e2, cV, cW, e3 int32
	var e4, e5, J, K, L, aa, C, D, cX, cY, cZ, c0, aT, s, p, t int32
	var u, v, c1, c2, ab, ac, ad, ae, c3, c4, c5, c6, w, x, c7, c8 int32
	var c, e6, c9, e7, da int32
	_, _, _ = dA, dD, e5
	aU = 0
	db = m.G0
	b = db - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dc {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		da = aU
	}
ae:
	m.G0 = b + 80
	return da
q:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	da = e7
	goto ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto q
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e6 == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	c9 = m.G1
	Fn6255(m, c9+65508, c, c9+2714)
	a = m.M
	goto c
d:
	if x == 0 {
		c = w
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		c = w
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = w
	goto a
r:
	if ae == 0 {
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c3 {
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	if c4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	if ab == 0 {
		w = ac
		x = ad
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		w = ac
		x = ad
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c6
	if c6 != 0 {
		w = ac
		x = ad
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	w = ac
	x = ad
	goto d
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ab = s
	ac = t
	ad = v
	ae = u
	goto r
t:
	aT = 0
	s = aT
	p = cZ
	t = c0
	u = aT
	v = aT
	goto b
i:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	du = m.G13
	if bm == du {
		goto af
	}
	dv = m.G11
	if bm != dv {
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn != 2 {
		Q = bn
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		bq = bo
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
	dw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = dw
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if br <= 1073741823 {
		by = ag
		bz = br
		aA = ay
		goto v
	}
	R = ag
	S = ay
w:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		U = R
		G = S
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB == 0 {
		bG = d
		bH = R
		bI = S
		goto x
	}
	U = R
	G = S
g:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	dH = m.G5
	if G == dH {
		goto y
	}
	bJ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[240])))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[243])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aC, dJ)
	a = m.M
	if V == 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		q = V
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bK + 1
	q = V
z:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[244])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bO == 0 {
		goto aj
	}
	dP = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, q, bN)
	a = m.M
	l = dP
ak:
	if l != 0 {
		goto al
	}
	cZ = q
	c0 = 2385
	goto t
j:
	dm = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[242])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if a2 == 0 {
		goto am
	}
	do = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, av, a1)
	a = m.M
	E = do
an:
	if E != 0 {
		goto ao
	}
	cZ = k
	c0 = 2384
	goto t
ad:
	if l2 != 0 {
		goto ap
	}
	c = 2384
	goto a
ac:
	dd = m.G5
	if l2 == dd {
		goto aq
	}
	aV = 2381
	if l2 == 0 {
		c = aV
		goto a
	}
	de = m.G1
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	m.Env.PyErr_SetString(m, dg, de+68209)
	a = m.M
	c = aV
	goto a
aq:
	aW = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[240])))
	au = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[241])))
	di = *(*int32)(unsafe.Add(a, uint32(au)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dh, au, di)
	a = m.M
	if N == 0 {
		goto ar
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		k = N
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aX + 1
	k = N
	goto j
ar:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto A
	}
	dj = m.G20
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, aY, dk)
	a = m.M
	if dl != 0 {
		goto as
	}
	c = 2384
	goto a
A:
	aZ = Fn6258(m, au)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto j
	}
	c = 2384
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ap:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a0 {
		d = l2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0 + 1
	d = l2
	goto i
am:
	dp = m.Env.PyObject_GetAttr(m, av, a1)
	a = m.M
	E = dp
	goto an
ao:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dr = m.G32
	if dq == dr {
		goto at
	}
	O = k
	a7 = -2147483646
	F = 0
	a8 = b + 52
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	ds = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	a9 = 0
	P = Fn6235(m, O, a8, a7, a9)
	a = m.M
	if F == a9 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	bg = 2384
	if P == 0 {
		c = bg
		goto a
	}
	bh = Fn6701(m, l0, P, b+76)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	if bh == 1 {
		goto av
	}
	if bh != 0 {
		c = bg
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = dt
	goto i
at:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
aw:
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	O = aw
	a7 = 3
	F = ax
	a8 = b + 48
	goto au
av:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
e:
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cX {
		c = D
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	if cY != 0 {
		c = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = D
	goto a
f:
	aa = 0
	if J == aa {
		ab = aa
		ac = K
		ad = aa
		ae = L
		goto r
	}
	s = aa
	p = J
	t = K
	u = L
	v = aa
	goto b
F:
	cR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cR {
		goto G
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cS
	if cS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cT = 0
	cU = 2384
	e2 = Fn6738(m)
	a = m.M
	if e2 != 0 {
		J = r
		K = cU
		L = cT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cV = m.G1
	if r != 0 {
		goto ay
	}
	cW = 29060
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV + cW
	e3 = m.G34
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, cV+55638, b+32)
	a = m.M
	J = r
	K = cU
	L = cT
	goto f
H:
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		J = aq
		K = ar
		L = at
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		J = aq
		K = ar
		L = at
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	J = aq
	K = ar
	L = at
	goto f
x:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	U = bH
	G = bI
	goto g
ag:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aA
	}
	C = d
	D = 2384
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
	R = by
	S = aA
	goto w
aB:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
aC:
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bx {
		R = ah
		S = az
		goto w
	}
	by = ah
	bz = bx
	aA = az
	goto v
u:
	if Q < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dx = m.G1
	dy = m.G34
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+106600, b)
	a = m.M
	C = d
	D = 2384
	goto e
af:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bs == 2 {
		goto aB
	}
	Q = bs
	goto u
aD:
	bt = 2384
	if Q < 0 {
		C = d
		D = bt
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	bu = m.G1
	if Q == 1 {
		goto aE
	}
	bv = 29060
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu + bv
	dB = m.G34
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bu+55638, b+16)
	a = m.M
	C = d
	D = bt
	goto e
aE:
	bv = 107136
	goto aF
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	r = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if r == 0 {
		cQ = 0
		goto F
	}
	T = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T == 0 {
		cQ = 1
		goto F
	}
	dF = m.T0[aB].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dG = Fn6741(m, dF, 2)
	a = m.M
	if !(0 <= dG) {
		aq = r
		ar = 2384
		as = j
		at = T
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		U = r
		G = T
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		U = r
		G = T
		goto g
	}
	bG = j
	bH = r
	bI = T
	goto x
aG:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	if ap == 0 {
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
y:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d8 = m.G33
	if aG != d8 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		g = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cj + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = d9
m:
	if X != 0 {
		g = X
		goto J
	}
	c = 2387
	goto a
ai:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto K
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bL, dL)
	a = m.M
	if dM != 0 {
		goto aI
	}
	c = 2385
	goto a
K:
	bM = Fn6258(m, aC)
	a = m.M
	if bM != 0 {
		q = bM
		goto z
	}
	c = 2385
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aj:
	dQ = m.Env.PyObject_GetAttr(m, q, bN)
	a = m.M
	l = dQ
	goto ak
al:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	dR = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[245])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bS == 0 {
		goto aJ
	}
	dT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aD, bR)
	a = m.M
	H = dT
aK:
	if H != 0 {
		goto aL
	}
	bT = 0
	aq = bT
	ar = 2385
	as = l
	at = bT
	goto H
aJ:
	dU = m.Env.PyObject_GetAttr(m, aD, bR)
	a = m.M
	H = dU
	goto aK
aL:
	dV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dW = m.G32
	if dV == dW {
		goto aM
	}
	bY = b + 52
	bZ = -2147483647
	W = l
	I = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	b0 = 0
	n = Fn6235(m, W, bY, bZ, b0)
	a = m.M
	if I == b0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	if n != 0 {
		goto aO
	}
	c = 2385
	goto a
aM:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bV + 1
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bY = b + 48
	bZ = 2
	W = aE
	I = aF
	goto aN
aO:
	dX = m.G26
	if n == dX {
		goto P
	}
	dY = m.G14
	if n == dY {
		goto P
	}
	dZ = m.G5
	if n != dZ {
		goto aR
	}
P:
	d0 = m.G26
	b8 = base.B2i32(n == d0)
aS:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if b8 == 0 {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cb + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	d5 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[246])))
	if z == 0 {
		ci = y
		goto aU
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
aV:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[247])))
	cd = m.Env.PyObject_VectorcallMethod(m, d7, b+48, int32(-2147483644), z)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	if cd != 0 {
		goto aG
	}
	ci = 0
aU:
	w = 2391
	x = ci
	goto d
aR:
	b7 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aS
	}
	C = n
	D = 2385
	goto e
J:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[248])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	em = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto aW
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, aH, ck)
	a = m.M
	f = en
aX:
	cm = 2388
	aI = 0
	if f != 0 {
		goto aY
	}
	cn = 0
	s = cn
	p = g
	t = cm
	u = cn
	v = aI
	goto b
aH:
	ea = m.G27
	if aG == ea {
		eb = m.G27
		ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
		ed = m.T0[ec].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		X = ed
		goto m
	}
	ee = m.G25
	if aG == ee {
		ef = m.G25
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		X = eh
		goto m
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[249])))
	ek = m.Env.PyObject_Format(m, A, ej)
	a = m.M
	X = ek
	goto m
aW:
	eo = m.Env.PyObject_GetAttr(m, aH, ck)
	a = m.M
	f = eo
	goto aX
aY:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ep = m.G33
	if aJ != ep {
		goto aZ
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co <= 1073741823 {
		goto a0
	}
	h = f
o:
	eC = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[250])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eD = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cs == 0 {
		goto a1
	}
	eE = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, aL, cr)
	a = m.M
	B = eE
a2:
	aM = 2389
	if B != 0 {
		goto a3
	}
	s = h
	p = g
	t = aM
	u = 0
	v = aI
	goto b
T:
	if 1073741823 < aK {
		h = aj
		goto o
	}
	cq = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		h = aj
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = aj
	goto o
aZ:
	eq = m.G27
	if aJ != eq {
		goto a4
	}
	er = m.G27
	es = *(*int32)(unsafe.Add(a, uint32(er)+44))
	et = m.T0[es].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ai = et
U:
	if ai != 0 {
		goto a5
	}
	s = 0
	p = g
	t = cm
	u = f
	v = aI
	goto b
a0:
	cp = co + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	aj = f
	aK = cp
	goto T
a4:
	eu = m.G25
	if aJ == eu {
		ev = m.G25
		ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
		ex = m.T0[ew].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ai = ex
		goto U
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[249])))
	eA = m.Env.PyObject_Format(m, f, ez)
	a = m.M
	ai = eA
	goto U
a5:
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = ai
	aK = eB
	goto T
a1:
	eF = m.Env.PyObject_GetAttr(m, aL, cr)
	a = m.M
	B = eF
	goto a2
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	i = Fn6235(m, B, b+48|4, -2147483648, 0)
	a = m.M
	if i == 0 {
		s = h
		p = g
		t = aM
		u = B
		v = 0
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eG = m.G33
	if aN != eG {
		goto a6
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if cv <= 1073741823 {
		goto a7
	}
	o = i
p:
	am = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	an = 7
	eX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = 25
	aQ = 31
	aR = 2
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn6750(m, b+48, an, eX+eY+eZ+89, cz<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cz)>>(uint(aR)%32))&an|(cy<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cy)>>(uint(aR)%32))&an)|(cA<<(uint(aP)%32)>>(uint(aQ)%32)+int32(uint32(cA)>>(uint(aR)%32))&an))
	a = m.M
	if Y != 0 {
		goto a8
	}
	s = h
	p = g
	t = 2387
	u = o
	v = 0
	goto b
W:
	if 1073741823 < aO {
		o = al
		goto p
	}
	cx = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		o = al
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = al
	goto p
a6:
	eH = m.G27
	if aN != eH {
		goto a9
	}
	eI = m.G27
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+44))
	eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ak = eK
X:
	if ak != 0 {
		goto ba
	}
	s = h
	p = g
	t = aM
	u = 0
	v = i
	goto b
a7:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	aO = cw
	al = i
	goto W
a9:
	eL = m.G25
	if aN == eL {
		eM = m.G25
		eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
		eO = m.T0[eN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ak = eO
		goto X
	}
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[249])))
	eR = m.Env.PyObject_Format(m, i, eQ)
	a = m.M
	ak = eR
	goto X
ba:
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = eS
	al = ak
	goto W
a8:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	e0 = m.G6
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	Z = Fn6235(m, e1, b+44, -2147483647, cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	ao = 2386
	if Z == 0 {
		c = ao
		goto a
	}
	aS = 0
	Fn6291(m, Z, aS, aS, aS)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		c = ao
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL != 0 {
		c = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c = ao
	goto a
ay:
	cW = 107136
	goto az
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cN, b, Z, cO, F, aK, aa, aL, ab, aM, ac, aN, ad, aO, ae, cP int32
	var cQ, af, aP, ag, aQ, ah, aR, ai, aS, G, cR, cS, cT, aj, cU, cV int32
	var aT, aU, ak, aV, al, cW, aW, aX, am, p, q, cX, cY, cZ, c0, aY int32
	var aZ, a0, H, an, ao, ap, aq, a1, c1, a2, a3, I, c2, c3, a4, a5 int32
	var a6, a7, a8, c, a9, ba, bb, bc, r, t, c4, c5, c6, c7, bd, c8 int32
	var c9, J, da, db, u, ar, be, bf, dc, dd, bg, bh, de, as, df, v int32
	var bi, bj, dg, dh, di, bk, at, bl, dj, au, bm, dk, dl, bn, dm, av int32
	var bo, dn, do, bp, dp, bq, dq, dr, ds, br, aw, dt, bs, du, dv, ax int32
	var dw, bt, ay, dx, bu, dy, dz, az, bv, dA, aA, dB, w, bw, bx, dC int32
	var dD, dE, by, h, dF, dG, aB, aC, bz, bA, bB, bC, bD, s, x, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, g, aD, bM, dH, bN, bO, aE, bP, dI int32
	var dJ, bQ, y, dK, K, dL, bR, dM, dN, bS, bT, bU, bV, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, bW, bX, dW, z, bY, bZ, dX, dY, dZ, d0, b0 int32
	var aF, A, d1, d2, d3, d4, b1, d5, d6, aG, b2, b3, b4, b5, d7, b6 int32
	var b7, d8, b8, f, b9, B, d9, ea, eb, ec, k, ca, C, ed, ee, ef int32
	var eg, l, eh, cb, ei, cc, ej, ek, cd, el, ce, em, cf, en, eo, cg int32
	var ch, ci, L, N, cj, ep, aH, aI, aJ, ck, O, P, cl, cm, n, o int32
	var cn, co, cp, cq, cr, d, e, cs, j, i, ct, cu, Q, cv, cw, R int32
	var cx, cy, S, cz, cA, T, cB, cC, D, U, eq, er, es, V, cD, cE int32
	var W, cF, cG, X, cH, cI, Y, cJ, cK, cL, E int32
	var cM, et, eu int64
	var ev float64
	_, _, _, _ = cT, c2, dS, es
	cN = m.G0
	b = cN - 128
	m.G0 = b
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cM
	Z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	et = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 41516
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 29060
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, G+106516, b+16)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if W == 0 {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto h
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if X == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Y == 0 {
		goto j
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cK
	if cK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cL = m.G1
	Fn8862(m, cL+41506, 604, cL+1770)
	a = m.M
	E = 0
f:
	m.G0 = b + 128
	return E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if V == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U + 41516
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U + 29060
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, U+106516, b+48)
	a = m.M
	goto d
O:
	D = q + 2
	goto b
P:
	D = q + 3
	goto b
g:
	a0 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[258])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[259])))
	if a1 < 1 {
		goto v
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c1 != 80 {
		goto v
	}
	a2 = m.G1
	a3 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[259]))) = a3
	I = *(*int32)(unsafe.Add(a, uint32(a2+984196+a3<<2)+2724))
	base.MemoryFill(m, I, int32(0), int32(80))
	c2 = m.Env.PyObject_Init(m, I, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, I)
	a = m.M
	c = I
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ap
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ao
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bb + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
U:
	r = *(*int32)(unsafe.Add(a, uint32(c)+76))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 1073741824 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if c5 == 0 {
		goto w
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[260])))
	bg = Fn8850(m, dd, b+84, -2147483648)
	a = m.M
	if bg != 0 {
		goto X
	}
	d = c
	e = 609
a:
	cs = m.G1
	Fn8862(m, cs+41506, e, cs+1770)
	a = m.M
	j = d
	i = 0
c:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		E = i
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		E = i
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		E = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = i
	goto f
y:
	aT = 0
	aU = (aT - l2) & 3
	if aU == aT {
		am = l2
		goto Y
	}
	ak = b + 112 + l2<<2
	aV = aU
	al = l2
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cW == 0 {
		D = al
		goto b
	}
	aW = al + 1
	aX = aV + -1
	if aX != 0 {
		ak = ak + 4
		aV = aX
		al = aW
		goto Z
	}
	am = aW
Y:
	if uint32(l2+-1) < 3 {
		goto g
	}
	p = b + 112 + am<<2
	q = am
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	if cX == 0 {
		D = q
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cY != 0 {
		goto ab
	}
	D = q + 1
	goto b
L:
	aj = 0
	cU = m.G1
	cV = Fn9023(m, l3, aK, b+80, aj, b+112, l2, F, cU+41516, aj)
	a = m.M
	if cV < aj {
		goto d
	}
	goto y
r:
	if l2 != 4 {
		goto N
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto g
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = 0
	cP = m.G1
	cQ = Fn9023(m, l3, aK, b+80, ae, b+112, l2, F, cP+41516, ae)
	a = m.M
	if cQ < ae {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto y
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	goto t
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto u
ab:
	cZ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cZ == 0 {
		goto O
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if c0 == 0 {
		goto P
	}
	aY = 4
	aZ = q + aY
	if aZ != aY {
		p = p + 16
		q = aZ
		goto aa
	}
	goto g
v:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+152))
	a4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if a4 != 0 {
		c = a4
		goto Q
	}
	a5 = 604
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		d = a6
		e = a5
		goto a
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	d = a8
	e = a5
	goto a
w:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9
	J = 606
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	u = Fn8850(m, db, b+84, -2147483647)
	a = m.M
	if u == bd {
		d = c
		e = J
		goto a
	}
	ar = 0
	Fn8895(m, u, ar, ar, ar)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		d = c
		e = J
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = J
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if t == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	if t != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if c7 != 0 {
		goto W
	}
	goto w
X:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bg
	bh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[262])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[263])))
	df = *(*int32)(unsafe.Add(a, uint32(as)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, de, as, df)
	a = m.M
	if v == 0 {
		goto ak
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		at = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
	at = v
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4294967298
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl != 0 {
		goto al
	}
	d = c
	e = 613
	goto a
ak:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto B
	}
	dg = m.G20
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bj, dh)
	a = m.M
	if di != 0 {
		goto am
	}
	d = c
	e = 610
	goto a
B:
	bk = Fn8860(m, as)
	a = m.M
	if bk != 0 {
		at = bk
		goto A
	}
	d = c
	e = 610
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
al:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	dj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[264])))
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bm {
		bn = au
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[264])))
	bn = dl
an:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bn
	dm = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[264])))
	bo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bo {
		bp = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bo + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[264])))
	bp = do
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	dp = m.G14
	bq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < bq {
		goto ap
	}
	dq = m.G14
	*(*int32)(unsafe.Add(a, uint32(dq))) = bq + 1
ap:
	dr = m.G14
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	ds = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[265])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bs == 0 {
		goto aq
	}
	du = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, aw, br)
	a = m.M
	ax = du
ar:
	if ax != 0 {
		goto as
	}
	d = c
	e = 616
	goto a
aq:
	dv = m.Env.PyObject_GetAttr(m, aw, br)
	a = m.M
	ax = dv
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	dw = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[266])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if bu == 0 {
		goto at
	}
	dy = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ay, bt)
	a = m.M
	az = dy
au:
	if az != 0 {
		goto av
	}
	d = c
	e = 617
	goto a
at:
	dz = m.Env.PyObject_GetAttr(m, ay, bt)
	a = m.M
	az = dz
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	bv = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[262])))
	aA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[267])))
	dB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aA, dB)
	a = m.M
	if w == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		h = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bw + 1
	h = w
C:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = m.G32
	if dF == dG {
		goto ax
	}
	bD = b + 84
	s = 0
	x = h
	bE = -2147483648
ay:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	bG = Fn8850(m, x, bD, bE)
	a = m.M
	if s == bF {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto n
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if bG != 0 {
		goto az
	}
	d = c
	e = 618
	goto a
aw:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto E
	}
	dC = m.G20
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bx, dD)
	a = m.M
	if dE != 0 {
		goto aA
	}
	d = c
	e = 618
	goto a
E:
	by = Fn8860(m, aA)
	a = m.M
	if by != 0 {
		h = by
		goto C
	}
	d = c
	e = 618
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto F
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bD = b + 80
	s = aC
	x = aB
	bE = 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bG
	bL = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bL == 0 {
		d = c
		e = 619
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bL
	g = m.Env.PyList_New(m, int32(4))
	a = m.M
	if g == 0 {
		d = c
		e = 620
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bM {
		bN = aD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bN = dH
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN
	aE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bP {
		bQ = aE
		y = bO
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bP + 1
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = dJ
	y = dI
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bQ
	dK = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(dK)))
	if K < 1073741824 {
		goto aF
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
G:
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dN
	bS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+56))
	if bU == 0 {
		goto aG
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV != 0 {
		goto aH
	}
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+10588, b)
	a = m.M
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto H
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cr = m.G1
	Fn8862(m, cr+41506, 620, cr+1770)
	a = m.M
	j = c
	i = 0
	goto c
aF:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = K + 1
	if K == 1073741823 {
		goto G
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = K + 2
	goto G
aH:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[268])))
	dV = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, bS, dU, g)
	a = m.M
	if dV < 0 {
		goto aI
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	dW = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[264])))
	if z == bY {
		goto aJ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dX = m.G27
	if bZ != dX {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aF = dY & 1
J:
	if aF == 0 {
		goto aL
	}
aJ:
	A = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[269])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[262])))
	d4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[271])))
	b1 = Fn8846(m, A+854452, 0, d1, c, d2, d3, d4)
	a = m.M
	if b1 != 0 {
		f = b1
		goto o
	}
	d = c
	e = 624
	goto a
o:
	b9 = 0
	B = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	ea = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[270])))
	eb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[262])))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
	k = Fn8846(m, B+854500, b9, d9, c, ea, eb, ec)
	a = m.M
	if k != 0 {
		goto aM
	}
	L = 0
	N = 718
p:
	cj = m.G1
	Fn8862(m, cj+41506, N, cj+1770)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = L
	aI = b9
	aJ = ep
aN:
	if 1073741823 < aJ {
		goto K
	}
	ck = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if k == 0 {
		n = aH
		o = aI
		goto q
	}
	O = aH
	P = aI
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		n = O
		o = P
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		n = O
		o = P
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = O
	o = P
q:
	if n == 0 {
		j = c
		i = o
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		j = c
		i = o
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		j = c
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = c
	i = o
	goto c
aL:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d6 = m.G5
	aG = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[262])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[270])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[269])))
	if d5 != d6 {
		goto aP
	}
	b5 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[274])))
	b6 = Fn8846(m, b5+854468, 0, b4, c, b3, b2, d7)
	a = m.M
	if b6 != 0 {
		f = b6
		goto o
	}
	d = c
	e = 634
	goto a
aK:
	dZ = m.G25
	if bZ == dZ {
		ev = *(*float64)(unsafe.Add(a, uint32(z)+8))
		aF = base.F64_eq(ev, float64(0))
		goto J
	}
	d0 = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	b0 = Fn9087(m, d0)
	a = m.M
	if 0 <= b0 {
		aF = b0
		goto J
	}
	d = c
	e = 622
	goto a
aP:
	b7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[275])))
	b8 = Fn8846(m, b7+854484, 0, b4, c, b3, b2, d8)
	a = m.M
	if b8 != 0 {
		f = b8
		goto o
	}
	d = c
	e = 650
	goto a
aM:
	ca = 0
	C = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[276])))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	ef = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[262])))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277])))
	l = Fn8846(m, C+854516, ca, ed, c, ee, ef, eg)
	a = m.M
	if l == 0 {
		L = ca
		N = 723
		goto p
	}
	eh = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[278])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if cc == 0 {
		goto aQ
	}
	ej = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, k)
	a = m.M
	cd = ej
aR:
	if 0 <= cd {
		goto aS
	}
	L = l
	N = 733
	goto p
aQ:
	ek = m.Env.PyObject_SetAttr(m, f, cb, k)
	a = m.M
	cd = ek
	goto aR
aS:
	el = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[279])))
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if cf == 0 {
		goto aT
	}
	en = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, f, ce, l)
	a = m.M
	cg = en
aU:
	if 0 <= cg {
		goto aV
	}
	L = l
	N = 734
	goto p
aT:
	eo = m.Env.PyObject_SetAttr(m, f, ce, l)
	a = m.M
	cg = eo
	goto aU
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ch <= 1073741823) {
		O = l
		P = f
		goto aO
	}
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	aH = l
	aI = f
	aJ = ci
	goto aN
}
func Fn9161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, b, ak, c6, O, aO, al, aP, am, aQ, an, aR, ao, aS, ap, c7 int32
	var c8, aq, aT, ar, aU, as, aV, at, aW, P, c9, da, db, au, dc, dd int32
	var aX, aY, av, aZ, aw, de, a0, a1, ax, E, F, df, dg, dh, di, a2 int32
	var a3, dj, a4, a5, ay, k, c, dk, a6, dl, dm, a7, a8, dn, a9, do int32
	var ba, dp, dq, g, dr, bb, ds, bc, dt, du, l, bd, be, dv, bf, dw int32
	var bg, dx, dy, bh, bi, bj, bk, dz, bl, dA, bm, dB, dC, bn, dD, bo int32
	var dE, bp, dF, dG, bq, dH, br, dI, bs, dJ, dK, d, dL, bt, dM, az int32
	var dN, H, bu, bv, dO, dP, dQ, bw, r, bx, by, bz, bA, aA, bB, bC int32
	var aB, bD, bE, bF, bG, dR, h, dS, bH, dT, bI, dU, dV, bJ, bK, bL int32
	var s, dW, aC, t, dX, bM, aD, bN, aE, bO, dY, u, f, i, dZ, bP int32
	var d0, bQ, d1, d2, j, d3, bR, d4, bS, d5, d6, bT, Q, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, I, d7, v, n, d8, b2, d9, ea, eb, ec, ed int32
	var aF, b3, b4, aG, ee, b5, aH, b6, ef, eg, aI, eh, R, b7, S, b8 int32
	var b9, ca, T, cb, cc, cd, ce, cf, cg, G, ei, aJ, w, ej, ch, aK int32
	var ci, aL, cj, ek, x, y, z, el, ck, em, cl, en, eo, o, ep, cm int32
	var eq, cn, er, es, co, cp, cq, cr, cs, ct, cu, cv, cw, et, eu, ev int32
	var U, cx, cy, cz, cA, cB, cC, V, W, X, cD, cE, aM, cF, cG, Y int32
	var Z, aa, cH, cI, A, p, cJ, aN, B, C, D, cK, cL, J, cM, e int32
	var q, ab, cN, cO, ac, cP, cQ, ad, cR, cS, ae, cT, cU, K, af, ew int32
	var ex, ey, ag, cV, cW, ah, cX, cY, ai, cZ, c0, aj, c1, c2, c3, L int32
	var N int32
	var c4, ez, eA int64
	_, _ = db, ey
	c5 = m.G0
	b = c5 - 112
	m.G0 = b
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	ak = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c6
	ez = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto E
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 29060
	c9 = m.G16
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+106516, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ai == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj == 0 {
		goto q
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto q
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	c3 = m.G1
	Fn8862(m, c3+83313, 1055, c3+1770)
	a = m.M
	L = b
	N = 0
f:
	m.G0 = L + 112
	return N
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cV {
		goto e
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cW
	if cW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29060
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, af+106516, b+32)
	a = m.M
	goto d
aa:
	K = F + 2
	goto c
ab:
	K = F + 3
	goto c
g:
	dj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[283])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if a6 == 0 {
		goto ac
	}
	dl = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, k)
	a = m.M
	a7 = dl
ad:
	a8 = 0
	if a8 <= a7 {
		goto ae
	}
	J = 1056
h:
	cM = m.G1
	Fn8862(m, cM+83313, J, cM+1770)
	a = m.M
	e = b
	q = a8
i:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if ab == 0 {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cN {
		goto r
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cO
	if cO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if ac == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if ad == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ae == 0 {
		L = e
		N = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cT {
		L = e
		N = q
		goto f
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cU
	if cU != 0 {
		L = e
		N = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = e
	N = q
	goto f
I:
	aX = 0
	aY = (aX - l2) & 3
	if aY == aX {
		ax = l2
		goto af
	}
	av = b + 96 + l2<<2
	aZ = aY
	aw = l2
ag:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de == 0 {
		K = aw
		goto c
	}
	a0 = aw + 1
	a1 = aZ + -1
	if a1 != 0 {
		av = av + 4
		aZ = a1
		aw = a0
		goto ag
	}
	ax = a0
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	E = b + 96 + ax<<2
	F = ax
ah:
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	if df == 0 {
		K = F
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dg != 0 {
		goto ai
	}
	K = F + 1
	goto c
X:
	au = 0
	dc = m.G1
	dd = Fn9023(m, l3, aO, b+64, au, b+96, l2, O, dc+86993, au)
	a = m.M
	if dd < au {
		goto d
	}
	goto I
E:
	if l2 != 4 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto g
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = 0
	c7 = m.G1
	c8 = Fn9023(m, l3, aO, b+64, ap, b+96, l2, O, c7+86993, ap)
	a = m.M
	if c8 < ap {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto I
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	goto G
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto H
ai:
	dh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if dh == 0 {
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if di == 0 {
		goto ab
	}
	a2 = 4
	a3 = F + a2
	if a3 != a2 {
		E = E + 16
		F = a3
		goto ah
	}
	goto g
ac:
	dm = m.Env.PyObject_SetAttr(m, c, a4, k)
	a = m.M
	a7 = dm
	goto ad
ae:
	dn = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[284])))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if ba == 0 {
		goto ar
	}
	dp = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, k, a9)
	a = m.M
	g = dp
as:
	if g != 0 {
		goto at
	}
	J = 1057
	goto h
ar:
	dq = m.Env.PyObject_GetAttr(m, k, a9)
	a = m.M
	g = dq
	goto as
at:
	dr = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[285])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bc == 0 {
		goto au
	}
	dt = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, g, bb)
	a = m.M
	l = dt
av:
	if l != 0 {
		goto aw
	}
	Y = 1057
	Z = g
	aa = 0
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		A = Y
		p = aa
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		A = Y
		p = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = Y
	p = aa
a:
	cJ = m.G1
	Fn8862(m, cJ+83313, A, cJ+1770)
	a = m.M
	aN = 0
	if p == aN {
		e = b
		q = aN
		goto i
	}
	B = b
	C = aN
	D = p
j:
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		e = B
		q = C
		goto i
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cL
	if cL != 0 {
		e = B
		q = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	e = B
	q = C
	goto i
au:
	du = m.Env.PyObject_GetAttr(m, g, bb)
	a = m.M
	l = du
	goto av
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	dv = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[286])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if bg == 0 {
		goto ay
	}
	dx = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, l)
	a = m.M
	bh = dx
az:
	bi = 0
	if bi <= bh {
		goto aA
	}
	V = 1057
	W = l
	X = bi
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		A = V
		p = X
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		A = V
		p = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	A = V
	p = X
	goto a
ay:
	dy = m.Env.PyObject_SetAttr(m, c, bf, l)
	a = m.M
	bh = dy
	goto az
aC:
	cG = m.G1
	Fn8862(m, cG+83313, 1066, cG+1770)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
k:
	Fn8853(m, s, f, u, i)
	a = m.M
	A = 1069
	p = d
	goto a
u:
	cF = m.G1
	Fn8862(m, cF+83313, aM, cF+1770)
	a = m.M
	B = b
	C = 0
	D = d
	goto j
aD:
	Fn8853(m, G, x, y, z)
	a = m.M
	aM = 1073
	goto u
aA:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dz = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[287])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if bm == 0 {
		goto aE
	}
	dB = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, c, bl, ay)
	a = m.M
	bn = dB
aF:
	if 0 <= bn {
		goto aG
	}
	J = 1058
	goto h
aE:
	dC = m.Env.PyObject_SetAttr(m, c, bl, ay)
	a = m.M
	bn = dC
	goto aF
aG:
	dD = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[288])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if bp == 0 {
		goto aH
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, bo, a5)
	a = m.M
	bq = dF
aI:
	if 0 <= bq {
		goto aJ
	}
	J = 1059
	goto h
aH:
	dG = m.Env.PyObject_SetAttr(m, c, bo, a5)
	a = m.M
	bq = dG
	goto aI
aJ:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[289])))
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bs == 0 {
		goto aK
	}
	dJ = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, k, br)
	a = m.M
	d = dJ
aL:
	if d != 0 {
		goto aM
	}
	J = 1062
	goto h
aK:
	dK = m.Env.PyObject_GetAttr(m, k, br)
	a = m.M
	d = dK
	goto aL
aM:
	dL = m.G5
	if ay != dL {
		goto L
	}
	bt = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[262])))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[290])))
	dN = *(*int32)(unsafe.Add(a, uint32(az)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dM, az, dN)
	a = m.M
	if H == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		r = H
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	r = H
M:
	bx = m.Env.PyObject_IsInstance(m, d, r)
	a = m.M
	if bx != -1 {
		goto aO
	}
	Y = 1066
	Z = r
	aa = d
	goto ax
v:
	dS = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[291])))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dT)+76))
	if bI == 0 {
		goto aP
	}
	dU = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, h)
	a = m.M
	bJ = dU
aQ:
	if bJ < 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aC = dW
aS:
	t = *(*int32)(unsafe.Add(a, uint32(aC)))
	if t == 0 {
		goto aT
	}
	dX = m.G5
	if t != dX {
		goto aU
	}
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bM != 0 {
		aC = bM
		goto aS
	}
	aD = 0
	u = aD
	f = aD
	i = aD
aV:
	dZ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[292])))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bQ == 0 {
		goto aW
	}
	d1 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	j = d1
aX:
	if j == 0 {
		goto l
	}
	d3 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[292])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(d4)+76))
	if bS == 0 {
		goto aY
	}
	d5 = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, c, bR, j)
	a = m.M
	bT = d5
aZ:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT < 0 {
		goto a0
	}
	if 1073741823 < Q {
		goto O
	}
	bU = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if f == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bV {
		goto w
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if i == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 == 0 {
		goto P
	}
b:
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aJ = ei
a1:
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if w == 0 {
		goto a2
	}
	ej = m.G5
	if w != ej {
		goto a3
	}
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if ch != 0 {
		aJ = ch
		goto a1
	}
	aK = 0
	x = aK
	y = aK
	z = aK
a4:
	el = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[293])))
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if cl == 0 {
		goto a5
	}
	en = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	o = en
a6:
	if o == 0 {
		goto Q
	}
	ep = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[293])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if cn == 0 {
		goto a7
	}
	er = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, o)
	a = m.M
	co = er
a8:
	if co < 0 {
		goto Q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto R
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if x == 0 {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cr {
		goto y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	if cs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if y == 0 {
		goto z
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if z == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		B = b
		C = cA
		D = d
		goto j
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	B = b
	C = cC
	D = d
	goto j
S:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	h = dR
	goto v
L:
	bC = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[264])))
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bD {
		h = aB
		goto v
	}
	bE = bC + 986756
	bF = aB
	bG = bD
	goto S
aN:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto T
	}
	dO = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bv, dP)
	a = m.M
	if dQ != 0 {
		goto a9
	}
	aM = 1066
	goto u
T:
	bw = Fn8860(m, az)
	a = m.M
	if bw != 0 {
		r = bw
		goto M
	}
	aM = 1066
	goto u
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aO:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if bx == 0 {
		goto L
	}
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[294])))
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741824 <= bB {
		h = aA
		goto v
	}
	bE = bA + 986760
	bF = aA
	bG = bB
	goto S
aP:
	dV = m.Env.PyObject_SetAttr(m, c, bH, h)
	a = m.M
	bJ = dV
	goto aQ
aR:
	if h == 0 {
		goto aC
	}
	V = 1066
	W = h
	X = d
	goto aB
aU:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
ba:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bO {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO + 1
bb:
	dY = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	u = t
	f = aE
	i = dY
	goto aV
aW:
	d2 = m.Env.PyObject_GetAttr(m, d, bP)
	a = m.M
	j = d2
	goto aX
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(s)+88))
	d7 = m.G4
	if I == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d7)))
	if v != n {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	S = I
bd:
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
	ca = *(*int32)(unsafe.Add(a, uint32(s)+92))
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = u
	if T == 0 {
		goto B
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto B
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if i == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto b
	}
	goto P
aY:
	d6 = m.Env.PyObject_SetAttr(m, c, bR, j)
	a = m.M
	bT = d6
	goto aZ
a0:
	if 1073741823 < Q {
		goto l
	}
	b1 = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto l
bc:
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d8)+84))
	if b2&67108864 == 0 {
		goto be
	}
	d9 = Fn8869(m, v, n)
	a = m.M
	aI = d9
V:
	if aI == 0 {
		goto k
	}
	eh = *(*int32)(unsafe.Add(a, uint32(s)+88))
	R = eh
W:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = b7
	if R == b7 {
		goto A
	}
	S = R
	goto bd
be:
	ea = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+84))
	if -1 < eb {
		goto n
	}
	if -1 < b2 {
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if ec&1073741824 == 0 {
		goto n
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if ed&64 == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aF == 0 {
		goto bf
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if b3 < 1 {
		goto k
	}
	b4 = b3
	aG = aF + 16
bg:
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ee == n {
		R = I
		goto W
	}
	b5 = b4 + -1
	if b5 == 0 {
		goto k
	}
	b4 = b5
	aG = aG + 4
	goto bg
n:
	eg = m.Env.PyErr_GivenExceptionMatches(m, v, n)
	a = m.M
	aI = eg
	goto V
bf:
	aH = v
bh:
	if aH == 0 {
		goto bi
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if b6 != n {
		aH = b6
		goto bh
	}
	R = I
	goto W
bi:
	ef = m.G23
	aI = base.B2i32(n == ef)
	goto V
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ci + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cj + 1
bk:
	ek = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = aL
	y = w
	z = ek
	goto a4
a5:
	eo = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	o = eo
	goto a6
Q:
	Fn8821(m, o)
	a = m.M
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn8852(m, G, eu)
	a = m.M
	if ev == 0 {
		goto aD
	}
	U = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cx
	if U == cx {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	Fn8853(m, G, x, y, z)
	a = m.M
	goto m
a7:
	es = m.Env.PyObject_SetAttr(m, c, cm, o)
	a = m.M
	co = es
	goto a8
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dM, c, b, dN, dO, bd, dP, dQ, dR, be, dS, aH, dT, W, bf, bg int32
	var dU, dV, dW, bh, e, aj, ak, al, X, dX, dY, dZ, d0, bi, bj, bk int32
	var bl, am, bm, d1, d2, d3, d4, bn, bo, d5, aI, d6, Y, bp, bq, d7 int32
	var d8, d9, br, i, ea, eb, aJ, aK, bs, bt, bu, bv, Z, K, bw, bx int32
	var ec, ed, by, bz, bA, bB, bC, aL, bD, ee, aM, an, bE, bF, bG, ef int32
	var aN, eg, aa, bH, bI, eh, ei, ej, bJ, j, ek, el, aO, aP, bK, bL int32
	var bM, bN, L, w, bO, bP, em, en, eo, ep, eq, x, bQ, f, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, er, es, b1, b2, b3, b4, b5, ao int32
	var et, b6, eu, aQ, ap, aq, ar, b7, y, k, u, z, ab, N, as, v int32
	var at, au, O, ev, ew, b8, ex, aR, b9, aS, ca, cb, aT, aU, cc, cd int32
	var ey, ez, eA, ce, P, Q, R, S, cf, cg, ch, ci, aV, aW, cj, ck int32
	var cl, av, cm, cn, co, eB, aX, eC, ac, cp, cq, eD, eE, eF, cr, l int32
	var eG, eH, aY, aZ, cs, ct, cu, cv, cw, ad, T, cx, cy, cz, cA, cB int32
	var cC, aw, cD, cE, cF, cG, cH, n, eI, eJ, a0, a1, cI, cJ, cK, cL int32
	var cM, ae, U, cN, eK, A, cO, cP, cQ, cR, cS, eL, eM, cT, cU, ax int32
	var eN, cV, a2, af, d, B, C, eO, eP, cW, eQ, a3, cX, a4, cY, cZ int32
	var a5, a6, c0, c1, eR, eS, eT, c2, c3, c4, c5, c6, a7, c7, ay, c8 int32
	var c9, ag, eU, eV, eW, eX, da, db, dc, dd, eY, a8, eZ, ah, de, df int32
	var e0, e1, e2, dg, o, e3, e4, a9, ba, dh, di, dj, dk, dl, dm, ai int32
	var V, e5, g, dn, do, dp, dq, dr, e6, e7, e8, e9, ds, dt, du, dv int32
	var dw, dx, D, E, F, dy, p, q, r, s, t, az, aA, aB, aC, aD int32
	var dz, dA, G, H, I, J, dB, dC, dD, dE, dF, dG, bb, dH, fa, dI int32
	var aE, dJ, dK, h, bc, fb, dL, aF, aG int32
	var fc, fd int64
	dM = m.G0
	c = dM - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
		aG = 0
	}
j:
	m.G0 = c + 32
	return aG
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9217(m, l0)
	a = m.M
	aG = aF
	goto j
a:
	bc = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fb == bc {
		aF = bc
		goto e
	}
	dL = m.G1
	Fn9374(m)
	a = m.M
	Fn9206(m, dL+40032, h, dL+3054)
	a = m.M
	aF = bc
	goto e
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dH {
		dI = bb
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dH + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dI = fa
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = dI
	goto j
f:
	if G == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if I == 0 {
		h = H
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dF {
		h = H
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	if dG != 0 {
		h = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	goto a
A:
	dz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dz {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dA
	if dA != 0 {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	G = az
	H = aA
	I = aB
	J = aD
	goto f
b:
	if s == 0 {
		G = p
		H = q
		I = r
		J = t
		goto f
	}
	az = p
	aA = q
	aB = r
	aC = s
	aD = t
	goto A
c:
	dy = 0
	p = dy
	q = D
	r = E
	s = F
	t = dy
	goto b
d:
	C = af
an:
	if B != 0 {
		goto ao
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G11
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eO != eP {
		goto ap
	}
	if cW <= C {
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(eQ+C<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cX < 1073741824 {
		cZ = cX
		a5 = a3
		goto B
	}
	a6 = a3
C:
	a7 = C + 1
	c7 = a6
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	if ay == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eU = m.G26
	if ag == eU {
		goto D
	}
	eV = m.G14
	if ag == eV {
		goto D
	}
	eW = m.G5
	if ag != eW {
		goto ar
	}
D:
	eX = m.G26
	dc = base.B2i32(ag == eX)
as:
	if dc != 0 {
		goto z
	}
	dd = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[295])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[296])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a8, eZ)
	a = m.M
	if ah == 0 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		o = ah
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = de + 1
	o = ah
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = m.G32
	if e3 == e4 {
		goto au
	}
	dl = -2147483647
	dm = c + 4
	ai = o
	V = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
	g = Fn9199(m, ai, dm, dl)
	a = m.M
	if V == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	dr = 206
	if g != 0 {
		goto aw
	}
	D = dr
	E = 0
	F = d
	goto c
p:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = m.G32
	if eI == eJ {
		goto ax
	}
	cM = c | 4
	ae = n
	U = 0
	cN = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	fd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(fd, int64(32))
	A = Fn9199(m, ae, cM, cN)
	a = m.M
	if U == 0 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	if A != 0 {
		goto az
	}
	h = 204
	goto a
H:
	D = 208
	E = aj
	F = e
	goto c
I:
	D = 209
	E = aj
	F = e
	goto c
J:
	p = 0
	q = 211
	r = cF
	s = cG
	t = cH
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	if av == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	co = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[295])))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[297])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if ac == 0 {
		goto aA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		l = ac
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cp + 1
	l = ac
L:
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G32
	if eG == eH {
		goto aB
	}
	cw = c + 4
	ad = l
	T = 0
	cx = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	fc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fc
	cy = Fn9199(m, ad, cw, cx)
	a = m.M
	if T == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	if cy == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aG = cy
	goto j
h:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		af = P
		d = R
		B = S
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		af = P
		d = R
		B = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	af = P
	d = R
	B = S
	goto d
aD:
	cc = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cc != 0 {
		ch = y
		ci = cc
		aV = k
		aW = u
		cj = z
		ck = ab
		cl = N
		goto K
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		P = y
		Q = k
		R = u
		S = z
		goto h
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn9230(m, cd, ez)
	a = m.M
	if eA != 0 {
		goto aE
	}
	ce = 0
	p = ce
	q = 209
	r = k
	s = u
	t = ce
	goto b
N:
	ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ew = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ev != ew {
		goto aF
	}
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ex+O<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9 < 1073741824 {
		cb = b9
		aT = aR
		goto O
	}
	aU = aR
P:
	ch = as
	ci = aU
	aV = v
	aW = at
	cj = au
	ck = O + 1
	cl = 0
	goto K
i:
	if N != 0 {
		goto aD
	}
	as = y
	v = k
	at = u
	au = z
	O = ab
	goto N
Q:
	if bn == 0 {
		goto aG
	}
	bo = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[295])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[297])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aI, d6)
	a = m.M
	if Y == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		i = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
	i = Y
R:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eb = m.G32
	if ea == eb {
		goto aI
	}
	Z = i
	K = 0
	bw = c + 4
	bx = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ec = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed
	by = Fn9199(m, Z, bw, bx)
	a = m.M
	if K == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if by != 0 {
		aM = by
		goto w
	}
	D = 208
	E = 0
	F = e
	goto c
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if l2 == am {
		cF = bm
		cG = bl
		cH = am
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = d4
	k = bm
	u = bl
	z = d3
	ab = d2
	N = d1
	goto i
ak:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if l2 != 0 {
		goto aK
	}
	D = 207
	E = aj
	F = e
	goto c
aj:
	dO = m.G5
	if l2 == dO {
		goto aL
	}
	bd = 203
	if l2 == 0 {
		h = bd
		goto a
	}
	dP = m.G1
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+38801)
	a = m.M
	h = bd
	goto a
aL:
	be = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[295])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[298])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if W == 0 {
		goto aM
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		n = W
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + 1
	n = W
	goto p
aM:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW != 0 {
		goto aN
	}
	h = 204
	goto a
T:
	bh = Fn9213(m, aH)
	a = m.M
	if bh != 0 {
		n = bh
		goto p
	}
	h = 204
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aK:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dX = m.G26
	if X == dX {
		goto U
	}
	dY = m.G14
	if X == dY {
		goto U
	}
	dZ = m.G5
	if X != dZ {
		goto aO
	}
U:
	d0 = m.G26
	bn = base.B2i32(X == d0)
	goto Q
aO:
	bi = 0
	bj = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if bi <= bj {
		bn = bj
		goto Q
	}
	bk = 0
	p = bk
	q = 208
	r = bk
	s = e
	t = bi
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if an == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[295])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[299])))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aN, eg)
	a = m.M
	if aa == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		j = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH + 1
	j = aa
V:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	el = m.G32
	if ek == el {
		goto aQ
	}
	L = j
	w = 0
	bO = c | 4
	bP = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	eq = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[300])))
	if x != 0 {
		goto aS
	}
	bY = L
	bZ = w
aT:
	p = 0
	q = 209
	r = bY
	s = e
	t = bZ
	goto b
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		aM = aL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = ee
	goto w
aH:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aU
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bq, d8)
	a = m.M
	if d9 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	br = Fn9213(m, aI)
	a = m.M
	if br == 0 {
		goto H
	}
	i = br
	goto R
aI:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aV:
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bt + 1
aW:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto W
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	Z = aJ
	K = aK
	bw = c
	bx = 3
	goto aJ
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aX
	}
	eh = m.G20
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bI, ei)
	a = m.M
	if ej == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bJ = Fn9213(m, aN)
	a = m.M
	if bJ == 0 {
		goto I
	}
	j = bJ
	goto V
aQ:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
aZ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto X
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	L = aO
	w = aP
	bO = c
	bP = 4
	goto aR
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	er = m.G11
	if b0 == er {
		goto a1
	}
	es = m.G13
	if b0 != es {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1 <= 1073741823 {
		goto a3
	}
	as = al
	v = f
	at = e
	au = ak
	O = 0
	goto N
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
a4:
	f = m.Env.PyObject_Vectorcall(m, L, bO, bP, x)
	a = m.M
	if w == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto Z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	if f != 0 {
		goto a0
	}
	bX = 0
	bY = bX
	bZ = bX
	goto aT
aa:
	if 1073741823 < aQ {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	b7 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = al
	k = ap
	u = e
	z = ak
	ab = aq
	N = ar
	goto i
a2:
	b4 = 0
	b5 = 209
	ao = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ao != 0 {
		goto a5
	}
	p = f
	q = b5
	r = 0
	s = e
	t = b4
	goto b
a3:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	b3 = 0
	aQ = b2
	ap = f
	aq = b3
	ar = b3
	goto aa
a5:
	et = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if b6 == 0 {
		p = f
		q = b5
		r = ao
		s = e
		t = b4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = eu
	ap = ao
	aq = -1
	ar = b6
	goto aa
O:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cb + 1
	aU = aT
	goto P
aF:
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v+O<<2+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		aU = aS
		goto P
	}
	cb = ca
	aT = aS
	goto O
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	P = y
	Q = k
	R = u
	S = z
	goto h
t:
	cF = aV
	cG = aW
	cH = 0
	goto J
aA:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cq, eE)
	a = m.M
	if eF == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn9213(m, aX)
	a = m.M
	if cr == 0 {
		goto t
	}
	l = cr
	goto L
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cw = c
	ad = aY
	T = aZ
	cx = 3
	goto aC
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cM = c
	ae = a0
	U = a1
	cN = 4
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	cS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = m.G11
	if cS == eL {
		goto bb
	}
	eM = m.G13
	if cS != eM {
		goto bc
	}
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		cU = 0
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cT + 1
	cU = 0
bd:
	af = 0
	d = A
	B = cU
	goto d
bc:
	ax = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if ax == 0 {
		h = 205
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cV != 0 {
		af = -1
		d = ax
		B = cV
		goto d
	}
	a2 = 0
	az = a2
	aA = 205
	aB = a2
	aC = ax
	aD = a2
	goto A
ad:
	D = 206
	E = dx
	F = d
	goto c
be:
	dx = 0
	goto ad
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		aF = c4
		goto e
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	aF = c6
	goto e
ao:
	c0 = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c0 != 0 {
		a7 = C
		c7 = c0
		goto aq
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto g
	}
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = Fn9230(m, c1, eS)
	a = m.M
	if eT != 0 {
		goto bf
	}
	D = 205
	E = 0
	F = d
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	a6 = a5
	goto C
ap:
	if cW <= C {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cY {
		a6 = a4
		goto C
	}
	cZ = cY
	a5 = a4
	goto B
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ar:
	da = 0
	db = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if db < da {
		dx = da
		goto ad
	}
	dc = db
	goto as
af:
	goto be
at:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bg
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, df, e1)
	a = m.M
	if e2 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dg = Fn9213(m, a8)
	a = m.M
	if dg == 0 {
		goto af
	}
	o = dg
	goto E
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh + 1
bh:
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
bi:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	dl = 2
	dm = c
	ai = a9
	V = ba
	goto av
aw:
	e6 = m.G26
	if g == e6 {
		goto ah
	}
	e7 = m.G14
	if g == e7 {
		goto ah
	}
	e8 = m.G5
	if g != e8 {
		goto bj
	}
ah:
	e9 = m.G26
	du = base.B2i32(g == e9)
bk:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if du != 0 {
		C = a7
		goto an
	}
	goto z
bj:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ds <= dt {
		du = dt
		goto bk
	}
	p = g
	q = dr
	r = ds
	s = d
	t = 0
	goto b
}
func Fn11155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, de, b, aX, S, aY, aj, aZ, ak, a0, al, a1, df, a2, dg, am int32
	var a3, an, a4, ao, a5, T, dh, di, dj, dk, a6, dl, a7, a8, ap, aq int32
	var dm, ar, as, t, u, dn, do, dp, dq, a9, dr, ba, ds, o, v, dt int32
	var bb, du, dv, d, bc, bd, be, dw, at, dx, z, bf, bg, dy, dz, dA int32
	var bh, l, dB, bi, dC, bj, dD, dE, h, au, bk, bl, bm, av, A, dF int32
	var dG, dH, dI, w, bn, dJ, dK, aw, ax, bo, bp, bq, br, x, q, bs int32
	var bt, bu, dL, r, bv, i, bw, bx, by, bz, bA, bB, bC, bD, ay, bE int32
	var bF, bG, bH, az, dM, dN, j, bI, aA, bJ, bK, bL, bM, aB, dO, dP int32
	var B, bN, aC, bO, bP, bQ, dQ, dR, e, bR, bS, bT, bU, bV, bW, aD int32
	var dS, bX, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, U, f, aE int32
	var d4, bY, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, V, W, g int32
	var eg, bZ, eh, b0, ei, ej, c, b1, aF, ek, b2, b3, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, X, ew, aG, Y, b4, k, b5, ex, b6 int32
	var b7, ey, ez, eA, Z, b8, aH, aI, aJ, b9, ca, cb, aK, eB, n, aa int32
	var cc, cd, eC, ce, cf, cg, y, aL, C, D, aM, ch, eD, ci, cj, ck int32
	var eE, cl, cm, cn, co, cp, cq, cr, cs, eF, eG, eH, ct, cu, E, F int32
	var G, cv, cw, cx, s, aN, aO, cy, cz, cA, cB, cC, aP, aQ, aR, aS int32
	var aT, cD, cE, cF, cG, cH, cI, cJ, ab, cK, cL, H, I, J, K, cM int32
	var L, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aU, aV, cY, p int32
	var N, O, cZ, c0, ac, c1, c2, ad, c3, c4, ae, c5, c6, P, af, eI int32
	var eJ, eK, ag, c7, c8, ah, c9, da, ai, db, dc, dd, Q, R int32
	var eL, eM int64
	_, _ = dj, eK
	aW = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aX = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == aW {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto x
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 75832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29060
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, T+106516, b)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	dd = m.G1
	Fn11110(m, dd+75584, 10, dd+1381)
	a = m.M
	Q = b
	R = 0
d:
	m.G0 = Q + 96
	return R
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto c
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 75832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 29060
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, af+106516, b+32)
	a = m.M
	goto b
ae:
	P = u + 2
	goto a
af:
	P = u + 3
	goto a
ag:
	P = l2 + aq
	goto a
e:
	dr = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[303])))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bb == 0 {
		goto ah
	}
	du = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, v, ba)
	a = m.M
	d = du
ai:
	bc = 0
	if d == bc {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
aj:
	be = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[304])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[305])))
	dx = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dw, at, dx)
	a = m.M
	if z == 0 {
		goto ak
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		l = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	l = z
B:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[306])))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto al
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dD
am:
	au = 13
	if h != 0 {
		goto an
	}
	bk = 0
	cz = l
	cA = bk
	cB = au
	cC = bk
ao:
	aP = cz
	aQ = 0
	aR = cA
	aS = cB
	aT = cC
C:
	cD = aP
	cE = d
	cF = aQ
	cG = aR
	cH = aS
	cI = aT
	cJ = 0
	ab = d
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	H = cD
	I = cE
	J = cG
	K = cF
	cM = cH
	L = cI
	cN = cJ
aq:
	if I == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if L == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	aU = cM
	aV = cN
E:
	cY = m.G1
	Fn11110(m, cY+75584, aU, cY+1381)
	a = m.M
	p = b
	N = bc
	O = aV
ar:
	if O == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if ac == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if ad == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ae == 0 {
		Q = p
		R = N
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		Q = p
		R = N
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		Q = p
		R = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	Q = p
	R = N
	goto d
F:
	a7 = 3
	a8 = l2 & a7
	if a8 == a7 {
		as = l2
		goto as
	}
	ap = b + 64 + l2<<2
	aq = 0
at:
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dm == 0 {
		goto ag
	}
	ar = aq + 1
	if a8^ar != 3 {
		ap = ap + 4
		aq = ar
		goto at
	}
	as = l2 + ar
as:
	if uint32(l2) < 3 {
		goto e
	}
	t = b + 64 + as<<2
	u = as
au:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if dn == 0 {
		P = u
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if do != 0 {
		goto av
	}
	P = u + 1
	goto a
ab:
	dk = m.G1
	a6 = 0
	dl = Fn11156(m, l3, aY, b+80, b+64, l2, S, dk+75832, a6)
	a = m.M
	if dl < a6 {
		goto b
	}
	goto F
x:
	if l2 != 3 {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	df = m.G1
	a2 = 0
	dg = Fn11156(m, l3, aY, b+80, b+64, l2, S, df+75832, a2)
	a = m.M
	if dg < a2 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto F
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto y
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto z
av:
	dp = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if dp == 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if dq == 0 {
		goto af
	}
	a9 = u + 4
	if a9 != 3 {
		t = t + 16
		u = a9
		goto au
	}
	goto e
ah:
	dv = m.Env.PyObject_GetAttr(m, v, ba)
	a = m.M
	d = dv
	goto ai
q:
	cy = 0
	cz = cy
	cA = cy
	cB = aN
	cC = aO
	goto ao
G:
	aN = 12
	aO = 0
	goto q
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dS = m.G33
	if aD != dS {
		goto aD
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		f = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bX + 1
	f = o
H:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = m.G33
	if aE != d4 {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		g = e
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bY + 1
	g = e
I:
	eg = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[303])))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b0 == 0 {
		goto aF
	}
	ei = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, v, bZ)
	a = m.M
	c = ei
aG:
	b1 = 0
	if c != 0 {
		goto aH
	}
	E = g
	F = b1
	G = 0
r:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto J
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cx = 17
	s = 0
	if G == s {
		H = s
		I = E
		J = s
		K = s
		cM = cx
		L = F
		cN = e
		goto aq
	}
	cD = s
	cE = E
	cF = s
	cG = s
	cH = cx
	cI = F
	cJ = e
	ab = G
	goto ap
A:
	aU = 11
	aV = 0
	goto E
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aI
	}
	dy = m.G20
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bg, dz)
	a = m.M
	if dA == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bh = Fn11112(m, at)
	a = m.M
	if bh == 0 {
		goto G
	}
	l = bh
	goto B
al:
	dE = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dE
	goto am
an:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	av = 0
	A = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[307])))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[308])))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[304])))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[309])))
	w = Fn11104(m, A+885456, av, dF, av, dG, dH, dI)
	a = m.M
	if w == 0 {
		bn = 0
		aP = bn
		aQ = h
		aR = bn
		aS = au
		aT = av
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = m.G32
	if dJ == dK {
		goto aJ
	}
	x = h
	q = 0
	bs = b + 80 | 4
	bt = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	r = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[311])))
	if r == 0 {
		bE = w
		bF = x
		bG = q
		goto aL
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aM:
	i = m.Env.PyObject_Vectorcall(m, x, bs, bt, r)
	a = m.M
	if q == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if i != 0 {
		goto aN
	}
	ay = 0
	bE = ay
	bF = ay
	bG = ay
aL:
	aP = bE
	aQ = bF
	aR = bG
	aS = au
	aT = 0
	goto C
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bo {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	x = aw
	q = ax
	bs = b + 80
	bt = 2
	goto aK
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
aQ:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483647), az)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto t
	}
	aA = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		bK = aA
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ
aR:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j == 0 {
		aN = 14
		aO = az
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aS:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	B = m.Env.PyObject_VectorcallMethod(m, dP, b+80, int32(-2147483647), aB)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto u
	}
	aC = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		bP = aC
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aT:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if B == 0 {
		aN = 15
		aO = aB
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dR, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if e != 0 {
		goto aC
	}
	goto A
aD:
	dT = m.G27
	if aD != dT {
		goto aU
	}
	dU = m.G27
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	U = dW
S:
	if U != 0 {
		f = U
		goto H
	}
	aU = 17
	aV = e
	goto E
aU:
	dX = m.G25
	if aD == dX {
		dY = m.G25
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		U = d0
		goto S
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[315])))
	d3 = m.Env.PyObject_Format(m, o, d2)
	a = m.M
	U = d3
	goto S
aE:
	d5 = m.G27
	if aE != d5 {
		goto aV
	}
	d6 = m.G27
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = d8
T:
	W = 0
	if V == W {
		E = W
		F = W
		G = W
		goto r
	}
	g = V
	goto I
aV:
	d9 = m.G25
	if aE == d9 {
		ea = m.G25
		eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
		ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = ec
		goto T
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[315])))
	ef = m.Env.PyObject_Format(m, e, ee)
	a = m.M
	V = ef
	goto T
aF:
	ej = m.Env.PyObject_GetAttr(m, v, bZ)
	a = m.M
	c = ej
	goto aG
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G33
	if aF != ek {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 <= 1073741823 {
		goto aX
	}
	k = c
v:
	b5 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = 2
	b8 = ey + ez + eA + Z
	aH = 25
	aI = 31
	aJ = 7
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = b7<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b7)>>(uint(Z)%32))&aJ | (b6<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b6)>>(uint(Z)%32))&aJ) | (b9<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b9)>>(uint(Z)%32))&aJ)
	cb = 4
	if ca < cb {
		goto aY
	}
	aK = cb
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(b5+627728+aK<<2)))
	n = m.Env.PyUnicode_New(m, b8, eB)
	a = m.M
	if n == 0 {
		goto f
	}
	aa = aK >> 1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cc&32 == 0 {
		goto a0
	}
	if cc&64 != 0 {
		goto a1
	}
	cd = 28
a2:
	ce = n + cd
a3:
	cf = int32(base.Ui32(int32(2147483647)) >> (uint(aa) % 32))
	if cf < b8 {
		goto U
	}
	cg = 0
	y = cg
	aL = cg
a4:
	C = *(*int32)(unsafe.Add(a, uint32(b+80+aL)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		cl = y
		goto a5
	}
	if cf-D < y {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aM&32 == 0 {
		goto a6
	}
	if aM&64 != 0 {
		goto a7
	}
	ch = 28
a8:
	ci = C + ch
a9:
	if int32(uint32(aM)>>2)&7 != int32(1)<<(uint(aa)%32) {
		goto ba
	}
	cj = D << (uint(aa) % 32)
	if cj == 0 {
		goto w
	}
	base.MemoryCopy(m, int32(int64(ce)+int64(y<<(uint(aa)%32))), ci, cj)
w:
	cl = D + y
a5:
	cm = aL + 4
	if cm != 16 {
		y = cl
		aL = cm
		goto a4
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	p = b
	N = n
	O = e
	goto ar
Y:
	if 1073741823 < aG {
		k = Y
		goto v
	}
	b4 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		k = Y
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = Y
	goto v
aW:
	el = m.G27
	if aF != el {
		goto bb
	}
	em = m.G27
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = eo
Z:
	if X != 0 {
		goto bc
	}
	E = g
	F = c
	G = 0
	goto r
aX:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aG = b3
	Y = c
	goto Y
bb:
	ep = m.G25
	if aF == ep {
		eq = m.G25
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		X = es
		goto Z
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[315])))
	ev = m.Env.PyObject_Format(m, c, eu)
	a = m.M
	X = ev
	goto Z
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = ew
	Y = X
	goto Y
f:
	E = g
	F = b1
	G = k
	goto r
aY:
	aK = ca
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = eC
	goto a3
a1:
	cd = 20
	goto a2
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
U:
	eF = m.G1
	eG = m.G40
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+58795)
	a = m.M
	goto aa
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ci = eD
	goto a9
a7:
	ch = 20
	goto a8
ba:
	ck = 0
	eE = m.Env.PyUnicode_CopyCharacters(m, n, y, C, ck, D)
	a = m.M
	if eE < ck {
		goto aa
	}
	goto w
	goto w
}
func Fn11750(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, e, cL, aM, cM, cN, cO, aN, aO, T, ai, aP, aQ, aR, aS, aT int32
	var aU, aj, cP, cQ, cR, cS, ak, aV, al, aW, cT, aX, am, cU, aY, cV int32
	var aZ, a0, a1, a2, an, a3, a4, ao, U, ap, aq, a5, cW, a6, a7, V int32
	var cX, W, cY, a8, f, g, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, ar, dQ, dR, dS, dT int32
	var as, dU, dV, a9, dW, dX, C, dY, dZ, D, ba, d0, d1, d2, bb, bc int32
	var E, d3, d4, F, bd, d5, d6, d7, be, bf, at, d8, j, d9, ea, t int32
	var bg, eb, bh, G, ec, ed, ee, bi, bj, bk, bl, u, ef, eg, n, eh int32
	var bm, ei, bn, ej, ek, k, bo, bp, el, em, o, en, bq, eo, br, ep int32
	var eq, v, bs, bt, er, es, L, H, bu, bv, bw, bx, by, bz, bA, bB int32
	var et, eu, ev, bC, bD, I, bE, bF, ew, ex, ey, bG, bH, X, bI, bJ int32
	var N, bK, bL, bM, bN, bO, bP, p, w, q, bQ, bR, Y, bS, bT, bU int32
	var c, b, ez, eA, eB, eC, eD, O, P, eE, Z, bV, eF, aa, au, Q int32
	var av, aw, ax, eG, eH, eI, eJ, eK, bW, bX, ay, bY, eL, ab, bZ, l int32
	var az, x, b0, i, b1, b2, aA, b3, b4, b5, b6, b7, b8, eM, eN, b9 int32
	var ca, cb, J, d, K, ac, cc, cd, ce, cf, cg, ch, eO, y, ad, ci int32
	var cj, eP, r, ck, eQ, ae, aB, R, aC, aD, aE, eR, cl, cm, S, aF int32
	var eS, aG, cn, co, cp, z, eT, eU, cq, aH, aI, eV, s, af, aJ, ag int32
	var cr, cs, aK, A, ct, cu, cv, cw, cx, eW, eX, cy, eY, cz, cA, h int32
	var eZ, e0, cB, B, e1, cC, cD, cE, cF, cG, e2, ah, e3, cH, cI, e4 int32
	var e5, cJ, aL int32
	var e6, e7, e8, e9, fa int64
	_, _, _ = cT, eN, e1
	cK = m.G0
	e = cK - 240
	m.G0 = e
	cL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[317])))
	if aM == 0 {
		goto L
	}
	if aM != l0 {
		goto M
	}
	aL = 0
m:
	m.G0 = e + 240
	return aL
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aN {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aN + 1
N:
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[317]))) = l0
	T = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[318]))) = T
	ai = 0
	if T != 0 {
		goto O
	}
	c = ai
	b = 1
a:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[317])))
	if eA == 0 {
		goto P
	}
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[318])))
	if c^1|base.B2i32(eC == 0) != 0 {
		goto c
	}
	eD = m.G1
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[319])))
	if P == 0 {
		goto g
	}
	eE = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[320])))
	if Z < 1 {
		goto n
	}
	bV = Z + -1
	eF = *(*int32)(unsafe.Add(a, uint32(P+bV<<3)+4))
	if eF < b {
		goto g
	}
	if Z == 1 {
		goto n
	}
	aa = 0
	au = bV
Q:
	Q = int32(uint32(au-aa)>>1) + aa
	av = *(*int32)(unsafe.Add(a, uint32(P+Q<<3)+4))
	if b < av {
		aw = aa
		ax = Q
		goto R
	}
	if b <= av {
		ay = Q
		goto S
	}
	aw = Q + 1
	ax = au
R:
	if aw < ax {
		aa = aw
		au = ax
		goto Q
	}
	bW = Q
	bX = av
T:
	ay = bW + base.B2i32(bX < b)
S:
	if Z <= ay {
		goto g
	}
	bY = P + ay<<3
	eL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eL != b {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bZ {
		h = ab
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ + 1
	h = ab
b:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[318])))
	cB = 0
	B = m.Env.PyFrame_New(m, O, h, e0, cB)
	a = m.M
	if B == cB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = b
	e1 = m.Env.PyTraceBack_Here(m, B)
	a = m.M
U:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if B == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto c
	}
	cG = B
V:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[317])))
	if ah == 0 {
		goto d
	}
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[317]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
d:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[317])))
	if e5 != 0 {
		goto W
	}
	cJ = -1
X:
	aL = cJ
	goto m
M:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+104841)
	a = m.M
	aL = -1
	goto m
O:
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
Y:
	aQ = m.G1
	aR = m.Env.PyImport_AddModuleRef(m, aQ+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[321]))) = aR
	if aR == 0 {
		c = ai
		b = 1
		goto a
	}
	aS = m.G1
	aT = m.Env.PyImport_AddModuleRef(m, aS+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[322]))) = aT
	if aT == 0 {
		c = ai
		b = 1
		goto a
	}
	aU = 0
	aj = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[317])))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[321])))
	cR = m.Env.PyObject_SetAttrString(m, cP, aj+88284, cQ)
	a = m.M
	if !(aU <= cR) {
		c = aU
		b = 1
		goto a
	}
	cS = m.G7
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ak&-65536 == 51314688 {
		goto Z
	}
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(e+aV))) = int32(uint32(ak) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(ak)>>(uint(aV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al + 58904
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = al + 57881
	aW = e + 32
	cT = m.Env.PyOS_snprintf(m, aW, int32(200), al+79303, e)
	a = m.M
	aX = 1
	am = 0
	cU = m.Env.PyErr_WarnEx(m, am, aW, aX)
	a = m.M
	if cU < am {
		c = am
		b = aX
		goto a
	}
Z:
	aY = 0
	cV = m.G1
	aZ = m.Env.PyTuple_New(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[323]))) = aZ
	if aZ == 0 {
		c = aY
		b = 1
		goto a
	}
	a0 = 0
	a1 = m.G1
	a2 = m.Env.PyBytes_FromStringAndSize(m, a1+107136, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[324]))) = a2
	if a2 == 0 {
		c = a0
		b = 1
		goto a
	}
	an = 0
	a3 = m.G1
	a4 = m.Env.PyUnicode_FromStringAndSize(m, a3+107136, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[325]))) = a4
	if a4 == an {
		c = an
		b = 1
		goto a
	}
	ao = 0
	U = ao
	ap = ao
	aq = ao
aa:
	a5 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a5+642736+U))))
	a6 = cW & 31
	a7 = 0
	V = m.Env.PyUnicode_DecodeUTF8(m, a5+642816+ap, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = V
	if V == a7 {
		W = V
		goto p
	}
	if uint32(aq) < 3 {
		W = V
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)+32))
	W = cX
p:
	if W == 0 {
		goto ab
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+1025812+U+24))) = W
	a8 = aq + 1
	if a8 != 17 {
		U = U + 4
		ap = ap + a6
		aq = a8
		goto aa
	}
	f = 1
	g = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[326])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = g
		b = f
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[327])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = g
		b = f
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[328])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = g
		b = f
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[329])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = g
		b = f
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[330])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = g
		b = f
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[331])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = g
		b = f
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[332])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = g
		b = f
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[333])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = g
		b = f
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[334])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = g
		b = f
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[335])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = g
		b = f
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[336])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = g
		b = f
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[337])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = g
		b = f
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[338])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = g
		b = f
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[339])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = g
		b = f
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[340])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = g
		b = f
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[341])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = g
		b = f
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[342])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = g
		b = f
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[343])))
	if dP == 0 {
		goto ac
	}
	ar = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[317])))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[332])))
	dS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[330])))
	dT = m.Env.PyObject_SetAttr(m, dQ, dR, dS)
	a = m.M
	if dT < 0 {
		goto e
	}
ac:
	as = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if as == 0 {
		goto e
	}
	dU = m.G1
	dV = m.Env.PyDict_GetItemString(m, as, dU+58904)
	a = m.M
	if dV != 0 {
		goto ad
	}
	a9 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[317])))
	dX = m.Env.PyDict_SetItemString(m, as, a9+58904, dW)
	a = m.M
	if dX < 0 {
		goto e
	}
ad:
	C = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[338])))
	D = Fn11751(m, dZ, C, C, C, C)
	a = m.M
	if D == C {
		goto e
	}
	ba = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[318])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[338])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, D)
	a = m.M
	if d2 < 0 {
		bO = D
		bP = C
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[342])))
	F = Fn11751(m, d4, E, E, E, E)
	a = m.M
	if F != 0 {
		goto ae
	}
	c = 1
	b = 2
	goto a
e:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	Y = 1
	if q == 0 {
		c = Y
		b = p
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		c = Y
		b = p
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		c = Y
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = Y
	b = p
	goto a
q:
	p = 1
	w = bO
	q = bP
	goto f
ab:
	c = 0
	b = 1
	goto a
ae:
	bd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[318])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[342])))
	d7 = m.Env.PyDict_SetItem(m, d5, d6, F)
	a = m.M
	if !(0 <= d7) {
		p = 2
		w = F
		q = E
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto t
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	at = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d8
	j = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[335])))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[328])))
	t = Fn11751(m, d9, e+32, j, ea, j)
	a = m.M
	if t == 0 {
		c = j
		b = 4
		goto a
	}
	bg = 4
	eb = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[329])))
	G = Fn11752(m, t, bh)
	a = m.M
	if G == 0 {
		p = bg
		w = t
		q = E
		goto f
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[318])))
	ee = m.Env.PyDict_SetItem(m, ed, bh, G)
	a = m.M
	if !(0 <= ee) {
		p = bg
		w = t
		q = G
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto u
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	u = 6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[338])))
	n = Fn11753(m, eg)
	a = m.M
	if n == 0 {
		c = j
		b = u
		goto a
	}
	eh = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[340])))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bn == 0 {
		goto af
	}
	ej = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, n, bm)
	a = m.M
	k = ej
ag:
	if k == 0 {
		X = n
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[342])))
	o = Fn11753(m, em)
	a = m.M
	if o == 0 {
		goto y
	}
	en = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[336])))
	eo = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if br == 0 {
		goto ah
	}
	ep = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	v = ep
ai:
	if v == 0 {
		X = o
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[329])))
	L = Fn11753(m, es)
	a = m.M
	if L == 0 {
		N = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	H = Fn11754(m, k, e+36)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if H == 0 {
		c = j
		b = u
		goto a
	}
	bA = 0
	bB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[318])))
	eu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[339])))
	ev = m.Env.PyDict_SetItem(m, et, eu, H)
	a = m.M
	if bA <= ev {
		goto aj
	}
	p = 6
	w = H
	q = bA
	goto f
af:
	ek = m.Env.PyObject_GetAttr(m, n, bm)
	a = m.M
	k = ek
	goto ag
A:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if N == 0 {
		c = j
		b = u
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bM {
		c = j
		b = u
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bN
	if bN != 0 {
		c = j
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = j
	b = u
	goto a
y:
	N = 0
	goto A
w:
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if k == 0 {
		c = j
		b = u
		goto a
	}
	goto y
ah:
	eq = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	v = eq
	goto ai
aj:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto e
	}
	bE = 0
	bF = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[318])))
	ex = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[334])))
	ey = m.Env.PyDict_SetItem(m, ew, ex, I)
	a = m.M
	if ey < bE {
		bO = I
		bP = bE
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
g:
	l = *(*int32)(unsafe.Add(a, uint32(O)+88))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = az
	if l == az {
		goto ak
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b0 + 1
al:
	i = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if i == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b1 + 1
H:
	b2 = m.G1
	aA = m.Env.PyCode_NewEmpty(m, b2+2740, b2+58899, b)
	a = m.M
	if aA != 0 {
		goto am
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto J
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if i == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 == 0 {
		cG = i
		goto V
	}
	goto c
n:
	eK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = 0
	bX = eK
	goto T
P:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG != 0 {
		goto d
	}
	eH = m.G1
	eI = m.G3
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetString(m, eJ, eH+58899)
	a = m.M
	goto d
h:
	ac = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = l
	if ac == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	eO = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[319])))
	if y != 0 {
		goto an
	}
	ad = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ad == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ad))) = d
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[319]))) = ad
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[320]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
	h = d
	goto b
ak:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+2740, ca+58899, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	J = b9
	d = cb
	K = az
	goto h
am:
	eM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if eM == i {
		J = i
		d = aA
		K = x
		goto h
	}
	eN = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
	J = i
	d = aA
	K = x
	goto h
an:
	eP = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[320])))
	if r < 1 {
		goto K
	}
	ck = r + -1
	eQ = *(*int32)(unsafe.Add(a, uint32(y+ck<<3)+4))
	if eQ < b {
		z = r
		goto l
	}
	if r == 1 {
		goto K
	}
	ae = 0
	aB = ck
ao:
	R = int32(uint32(aB-ae)>>1) + ae
	aC = *(*int32)(unsafe.Add(a, uint32(y+R<<3)+4))
	if b < aC {
		aD = ae
		aE = R
		goto ap
	}
	if b <= aC {
		S = R
		goto aq
	}
	aD = R + 1
	aE = aB
ap:
	if aD < aE {
		ae = aD
		aB = aE
		goto ao
	}
	cl = R
	cm = aC
ar:
	S = cl + base.B2i32(cm < b)
aq:
	if r <= S {
		z = S
		goto l
	}
	aF = y + S<<3
	eS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if eS != b {
		z = S
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = d
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
as:
	co = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < co {
		h = d
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cp
	if cp != 0 {
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = d
	goto b
l:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[344])))
	if r != eU {
		s = r
		af = y
		goto at
	}
	cq = r + 64
	aH = m.Env.PyMem_Realloc(m, y, cq<<3)
	a = m.M
	if aH == 0 {
		h = d
		goto b
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[344]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[319]))) = aH
	eV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[320])))
	s = eV
	af = aH
at:
	if s <= z {
		cy = s
		goto au
	}
	aJ = (s - z) & 3
	if aJ == 0 {
		aK = s
		goto av
	}
	ag = s<<3 + af + -8
	cr = aJ
aw:
	e6 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(ag+8))) = e6
	cs = cr + -1
	if cs != 0 {
		ag = ag + -8
		cr = cs
		goto aw
	}
	aK = s - aJ
av:
	if 4294967292 < uint32(z-s) {
		goto ax
	}
	A = aK<<3 + af + -32
	ct = aK
ay:
	cu = A + 24
	e7 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = e7
	cv = A + 16
	e8 = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = A + 8
	e9 = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = e9
	*(*int64)(unsafe.Add(a, uint32(cu))) = e8
	fa = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fa
	cx = ct + -4
	if z < cx {
		A = A + -32
		ct = cx
		goto ay
	}
ax:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[320])))
	cy = eX
au:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[320]))) = cy + 1
	cz = af + z<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = d
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cA + 1
	h = d
	goto b
K:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = 0
	cm = eR
	goto ar
W:
	cJ = 0
	goto X
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29060
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+106516, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn11799(m, dn+86646, 1415, dn+1278)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29060
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+106516, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn11799(m, bf+86646, 1416, bf+1278)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn11985(m, l3, a2, b+112, b+104, l2, aq, dv+86993)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn11985(m, l3, a2, b+112, b+104, l2, aq, dq+86993)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G13
	if bg == dF {
		goto ao
	}
	dG = m.G11
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[348])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[349])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[350])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 1418
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn11799(m, da+86646, R, da+1278)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn12060(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 29060
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G34
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+55638, b+32)
	a = m.M
aw:
	aT = 0
	aU = 1416
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn11799(m, cU+86646, ac, cU+1278)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 1418
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 1416
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G34
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+106600, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 29060
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G34
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+55638, b+16)
	a = m.M
aE:
	v = 1416
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 107136
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn12061(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 1416
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn11806(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn11792(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[348])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[351])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 1419
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 1419
	goto c
P:
	b3 = Fn11806(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 1419
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[352])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 1419
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[353])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 1419
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[353])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 1420
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[354])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 1420
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[354])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 1420
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[353])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 1421
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[355])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 1421
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[355])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 1421
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 107136
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn12210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cU, b, aB, cV, O, aC, ai, aD, aj, aE, cW, cX, ak, aF, al, aG int32
	var P, cY, cZ, c0, c1, c2, aH, am, an, aI, c3, aJ, aK, ao, B, C int32
	var c4, c5, c6, c7, aL, c, g, aM, aN, aO, c8, c9, Q, aP, aQ, aR int32
	var aS, da, aT, db, aU, dc, dd, aV, de, aW, df, aX, dg, dh, di, dj int32
	var aY, aZ, a0, a1, a2, a3, dk, dl, R, a4, a5, a6, a7, dm, a8, dn int32
	var a9, do, dp, ba, u, bb, dq, bc, dr, ds, bd, dt, be, du, dv, bf int32
	var bg, bh, bi, dw, bj, dx, bk, dy, dz, dA, dB, bl, bm, bn, bo, dC int32
	var bp, bq, d, br, dD, dE, bs, dF, dG, i, dH, ap, aq, S, dI, dJ int32
	var dK, bt, D, dL, dM, F, bu, bv, dN, dO, ar, as, bw, bx, by, bz int32
	var bA, at, bB, G, H, bC, bD, bE, bF, T, au, bG, bH, bI, dP, dQ int32
	var e, bJ, bK, bL, dR, dS, bM, bN, U, bO, dT, bP, av, bQ, bR, I int32
	var dU, dV, dW, dX, bS, bT, bU, dY, dZ, d0, V, bV, aw, bW, ax, bX int32
	var bY, J, K, bZ, b0, f, b1, b2, d1, ay, j, v, W, d2, d3, X int32
	var b3, b4, b5, b6, k, l, b7, b8, d4, b9, d5, ca, d6, d7, cb, cc int32
	var cd, ce, d8, d9, w, cf, cg, ea, ch, eb, ci, ec, ed, cj, ck, cl int32
	var cm, cn, co, az, cp, cq, cr, cs, ee, ct, cu, ef, eg, eh, aA, cv int32
	var n, r, s, o, cw, cx, cy, cz, Y, Z, aa, cA, cB, ab, ac, cC int32
	var t, x, E, cD, cE, cF, cG, p, q, cH, y, z, cI, cJ, A, cK int32
	var h, ad, cL, cM, ae, cN, cO, L, af, ei, ej, ek, ag, cP, cQ, ah int32
	var cR, cS, cT, N int32
	var el int64
	_, _, _, _, _ = c0, dX, d0, eh, ek
	cU = m.G0
	b = cU - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aB = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	el = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto h
	}
	if O == 0 {
		goto q
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto r
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 29060
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, P+106516, b+48)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	cT = m.G1
	Fn11799(m, cT+83595, 1921, cT+1278)
	a = m.M
	N = 0
j:
	m.G0 = b + 128
	return N
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 29060
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, af+106516, b+80)
	a = m.M
	goto h
X:
	L = B + 2
	goto f
Y:
	L = B + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if aN&16777216 == 0 {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, c9, b+112, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if Q != 0 {
		goto ab
	}
	A = 1940
d:
	cK = m.G1
	Fn11799(m, cK+83595, A, cK+1278)
	a = m.M
	h = 0
b:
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
		N = h
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		N = h
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		N = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = h
	goto j
t:
	aH = (2 - l2) & 3
	if aH == 0 {
		ao = l2
		goto ac
	}
	am = l2
	an = b + 104 + l2<<2
	aI = aH
ad:
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if c3 == 0 {
		L = am
		goto f
	}
	aJ = am + 1
	aK = aI + -1
	if aK != 0 {
		am = aJ
		an = an + 4
		aI = aK
		goto ad
	}
	ao = aJ
ac:
	if uint32(l2+1) < 3 {
		goto k
	}
	B = ao
	C = b + 104 + ao<<2
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c4 == 0 {
		L = B
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if c5 != 0 {
		goto af
	}
	L = B + 1
	goto f
U:
	c1 = m.G1
	c2 = Fn11985(m, l3, aC, b+112, b+104, l2, O, c1+86993)
	a = m.M
	if c2 < 0 {
		goto h
	}
	goto t
q:
	if l2 != 2 {
		goto W
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aG + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	goto k
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	cW = m.G1
	cX = Fn11985(m, l3, aC, b+112, b+104, l2, O, cW+86993)
	a = m.M
	if cX < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto t
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	goto r
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if c6 == 0 {
		goto X
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if c7 == 0 {
		goto Y
	}
	aL = B + 4
	if aL != 2 {
		B = aL
		C = C + 16
		goto ae
	}
	goto k
Z:
	if aN&134217728 == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a3 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	R = m.Env.PyObject_VectorcallMethod(m, dl, b+112, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if R != 0 {
		goto am
	}
	A = 1947
	goto d
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	da = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[359])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(db)+76))
	if aU == 0 {
		goto an
	}
	dc = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, g)
	a = m.M
	aV = dc
ao:
	if 0 <= aV {
		goto ap
	}
	A = 1941
	goto d
an:
	dd = m.Env.PyObject_SetAttr(m, c, aT, g)
	a = m.M
	aV = dd
	goto ao
ap:
	de = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[360])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if aX == 0 {
		goto aq
	}
	dg = m.G5
	dh = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, dg)
	a = m.M
	aY = dh
ar:
	if 0 <= aY {
		goto as
	}
	A = 1942
	goto d
aq:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, aW, di)
	a = m.M
	aY = dj
	goto ar
as:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto b
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto b
g:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		h = z
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		h = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = z
	goto b
a:
	cH = m.G1
	Fn11799(m, cH+83595, q, cH+1278)
	a = m.M
	y = p
	z = br
	goto g
e:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	cF = m.G1
	Fn11799(m, cF+83595, E, cF+1278)
	a = m.M
	cG = 0
	if x != 0 {
		y = x
		z = cG
		goto g
	}
	h = cG
	goto b
ak:
	dC = m.G33
	if aM != dC {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		d = g
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
	d = g
x:
	br = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[361])))
	bs = m.Env.PySequence_Contains(m, d, dE)
	a = m.M
	if br <= bs {
		goto au
	}
	p = d
	q = 1955
	goto a
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	dm = m.G27
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a8 {
		goto av
	}
	dn = m.G27
	*(*int32)(unsafe.Add(a, uint32(dn))) = a8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	a9 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[363])))
	ba = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	u = m.Env.PyObject_VectorcallMethod(m, dp, b+112, int32(-2147483645), int32(0))
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		goto z
	}
	dq = m.G27
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = bc
	if bc != 0 {
		goto z
	}
	dr = m.G27
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
z:
	if u == 0 {
		A = 1948
		goto d
	}
	ds = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[359])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dt)+76))
	if be == 0 {
		goto aw
	}
	du = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, u)
	a = m.M
	bf = du
ax:
	bg = 0
	if bg <= bf {
		goto ay
	}
	t = u
	x = bg
	E = 1948
	goto e
aw:
	dv = m.Env.PyObject_SetAttr(m, c, bd, u)
	a = m.M
	bf = dv
	goto ax
ay:
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dw = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[360])))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dx)+76))
	if bk == 0 {
		goto az
	}
	dy = m.G5
	dz = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, dy)
	a = m.M
	bl = dz
aA:
	if 0 <= bl {
		goto aB
	}
	A = 1949
	goto d
az:
	dA = m.G5
	dB = m.Env.PyObject_SetAttr(m, c, bj, dA)
	a = m.M
	bl = dB
	goto aA
aB:
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		h = bm
		goto b
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	h = bo
	goto b
at:
	bq = m.Env.PyObject_Str(m, g)
	a = m.M
	if bq != 0 {
		d = bq
		goto x
	}
	A = 1954
	goto d
au:
	if bs != 1 {
		goto aC
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[364])))
	i = Fn11794(m, dG)
	a = m.M
	if i != 0 {
		goto aD
	}
	p = d
	q = 1956
	goto a
l:
	cC = m.G1
	Fn11799(m, cC+83595, ac, cC+1278)
	a = m.M
	y = ab
	z = 0
	goto g
B:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		ab = Y
		ac = Z
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		ab = Y
		ac = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ab = Y
	ac = Z
	goto l
c:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if s == 0 {
		ab = d
		ac = r
		goto l
	}
	Y = d
	Z = r
	aa = s
	goto B
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dQ, b+112, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto D
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if e != 0 {
		goto aF
	}
	p = d
	q = 1957
	goto a
aD:
	dH = m.G1
	ap = 0
	aq = 1956
	S = m.Env.PyObject_Repr(m, g)
	a = m.M
	if S == 0 {
		n = 0
		r = aq
		s = ap
		o = i
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[366])))
	dJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dK = m.G33
	if dJ == dK {
		D = S
		goto E
	}
	bt = Fn11986(m, S, dI)
	a = m.M
	if bt != 0 {
		D = bt
		goto E
	}
	n = 0
	r = aq
	s = ap
	o = i
	goto c
E:
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[367])))
	F = m.Env.PyUnicode_Concat(m, dM, D)
	a = m.M
	if F == 0 {
		n = D
		r = aq
		s = ap
		o = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dO = m.G32
	if dN == dO {
		goto aG
	}
	bA = b + 116
	at = 0
	bB = -2147483647
	G = i
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	H = Fn11792(m, G, bA, bB)
	a = m.M
	Fn11758(m, at)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	T = 1956
	if H == 0 {
		p = d
		q = T
		goto a
	}
	au = 0
	Fn11833(m, H, au, au, au)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		p = d
		q = T
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		p = d
		q = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	p = d
	q = T
	goto a
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bx + 1
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bA = b + 112
	at = as
	bB = 2
	G = ar
	goto aH
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dR = m.G13
	if bL == dR {
		goto aK
	}
	dS = m.G11
	if bL != dS {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bM != 2 {
		I = bM
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		bP = bN
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bO + 1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = dT
aM:
	av = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if bQ <= 1073741823 {
		ax = av
		bX = U
		bY = bQ
		goto K
	}
	J = av
	K = U
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		k = J
		l = K
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 == 0 {
		b4 = e
		b5 = J
		b6 = K
		goto M
	}
	k = J
	l = K
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto N
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	d4 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[360])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	if ca == 0 {
		goto aN
	}
	d6 = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, c, b9, k)
	a = m.M
	cb = d6
aO:
	if 0 <= cb {
		goto aP
	}
	Y = l
	Z = 1957
	aa = k
	goto B
O:
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	ee = Fn12060(m)
	a = m.M
	if ee != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cq
	ct = m.G1
	if j != 0 {
		goto aR
	}
	cu = 29060
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct + cu
	ef = m.G34
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, ct+55638, b+32)
	a = m.M
aQ:
	aA = 0
	cv = 1957
	if j == aA {
		p = d
		q = cv
		goto a
	}
	n = aA
	r = cv
	s = aA
	o = j
	goto c
aT:
	az = 1957
	if 1073741823 < X {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	cp = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		n = W
		r = az
		s = v
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = W
	r = az
	s = v
	o = j
	goto c
M:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	k = b5
	l = b6
	goto m
aL:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aU
	}
	t = e
	x = d
	E = 1957
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bY + 1
	J = ax
	K = bX
	goto L
aV:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
aW:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741824 <= bW {
		J = aw
		K = V
		goto L
	}
	ax = aw
	bX = V
	bY = bW
	goto K
J:
	if I < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dU = m.G1
	dV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+106600, b)
	a = m.M
	t = e
	x = d
	E = 1957
	goto e
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR == 2 {
		goto aV
	}
	I = bR
	goto J
aX:
	bS = 1957
	if I < 0 {
		t = e
		x = d
		E = bS
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bT = m.G1
	if I == 1 {
		goto aY
	}
	bU = 29060
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + bU
	dY = m.G34
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, bT+55638, b+16)
	a = m.M
	t = e
	x = d
	E = bS
	goto e
aY:
	bU = 107136
	goto aZ
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if j == 0 {
		cq = 0
		goto O
	}
	v = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if v == 0 {
		cq = 1
		goto O
	}
	W = 0
	d2 = m.T0[ay].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn12061(m, d2, 2)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if d3 < W {
		goto aT
	}
	if 1073741823 < X {
		k = v
		l = j
		goto m
	}
	b3 = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		k = v
		l = j
		goto m
	}
	b4 = f
	b5 = v
	b6 = j
	goto M
aN:
	d7 = m.Env.PyObject_SetAttr(m, c, b9, k)
	a = m.M
	cb = d7
	goto aO
aP:
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	w = m.Env.PyObject_VectorcallMethod(m, d9, b+112, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if w == 0 {
		p = l
		q = 1959
		goto a
	}
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[359])))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if ci == 0 {
		goto a1
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, ch, w)
	a = m.M
	cj = ec
a2:
	if 0 <= cj {
		goto a3
	}
	t = w
	x = l
	E = 1959
	goto e
a1:
	ed = m.Env.PyObject_SetAttr(m, c, ch, w)
	a = m.M
	cj = ed
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if !(cn <= 1073741823) {
		y = l
		z = cm
		goto g
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	y = l
	z = co
	goto g
aR:
	cu = 107136
	goto aS
}
func Fn12235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 29060
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+106516, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn11799(m, dn+86613, 2209, dn+1278)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 29060
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+106516, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn11799(m, bf+86613, 2210, bf+1278)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn11985(m, l3, a2, b+112, b+104, l2, aq, dv+86993)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn11985(m, l3, a2, b+112, b+104, l2, aq, dq+86993)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G13
	if bg == dF {
		goto ao
	}
	dG = m.G11
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[348])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[369])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[350])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 2212
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn11799(m, da+86613, R, da+1278)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn12060(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 29060
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G34
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+55638, b+32)
	a = m.M
aw:
	aT = 0
	aU = 2210
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn11799(m, cU+86613, ac, cU+1278)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 2212
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 2210
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G34
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+106600, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 29060
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G34
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+55638, b+16)
	a = m.M
aE:
	v = 2210
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 107136
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn12061(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 2210
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn11806(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G32
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn11792(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[348])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[370])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 2213
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G20
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 2213
	goto c
P:
	b3 = Fn11806(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 2213
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G32
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[352])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 2213
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[353])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 2213
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[353])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 2214
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[354])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 2214
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[354])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 2214
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[353])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 2215
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[355])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 2215
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[355])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 2215
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 107136
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn12553(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, b, cO, aQ, cP, cQ, cR, aR, aS, O, P, aT, aU, aV, aW, aX int32
	var aY, ah, cS, cT, cU, cV, ai, aZ, aj, a0, cW, a1, ak, cX, al, cY int32
	var a2, am, a3, a4, an, a5, a6, H, a7, cZ, a8, c0, Q, ao, a9, c1 int32
	var ba, bb, bc, bd, c2, be, ap, c3, c4, c5, bf, c6, c7, aq, c8, c9 int32
	var da, db, h, ar, dc, dd, bg, de, df, R, as, at, au, av, u, S int32
	var bh, bi, bj, bk, bl, dg, dh, di, bm, bn, d, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, C, bo, du, dv, dw, bp, bq, T, dx, dy int32
	var dz, D, br, dA, dB, dC, bs, bt, dD, dE, i, dF, dG, bu, bv, bw int32
	var dH, aw, U, bx, n, dI, by, dJ, bz, dK, dL, v, bA, bB, bC, dM int32
	var dN, dO, bD, bE, dP, dQ, j, dR, dS, bF, bG, bH, dT, ax, V, bI int32
	var o, dU, bJ, dV, bK, dW, dX, w, bL, bM, bN, dY, dZ, d0, bO, bP int32
	var E, bQ, d1, d2, d3, bR, bS, W, X, bT, bU, p, q, bV, bW, bX int32
	var k, f, c, d4, d5, d6, d7, d8, I, J, d9, Y, bY, ea, Z, ay int32
	var K, az, aA, aB, eb, ec, ed, ee, ef, bZ, b0, aC, b1, eg, aa, b2 int32
	var r, aD, x, b3, l, b4, b5, aE, b6, b7, b8, b9, ca, cb, eh, ei int32
	var cc, cd, ce, F, e, G, ab, cf, cg, ch, ci, cj, ck, ej, y, ac int32
	var cl, cm, ek, s, cn, el, ad, aF, L, aG, aH, aI, em, co, cp, N int32
	var aJ, en, aK, cq, cr, cs, z, eo, ep, ct, aL, aM, eq, t, ae, aN int32
	var af, cu, cv, aO, A, cw, cx, cy, cz, cA, er, es, cB, et, cC, cD int32
	var g, eu, ev, cE, B, ew, cF, cG, cH, cI, cJ, ex, ag, ey, cK, cL int32
	var ez, eA, cM, aP int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS int64
	_, _, _ = cW, ei, ew
	cN = m.G0
	b = cN - 240
	m.G0 = b
	cO = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[371])))
	if aQ == 0 {
		goto F
	}
	if aQ != l0 {
		goto G
	}
	aP = 0
p:
	m.G0 = b + 240
	return aP
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR + 1
H:
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[371]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[372]))) = O
	P = 0
	if O == P {
		k = P
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
I:
	aU = m.G1
	aV = m.Env.PyImport_AddModuleRef(m, aU+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[373]))) = aV
	if aV == 0 {
		k = P
		goto b
	}
	aW = m.G1
	aX = m.Env.PyImport_AddModuleRef(m, aW+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[374]))) = aX
	if aX == 0 {
		k = P
		goto b
	}
	aY = 0
	ah = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[371])))
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[373])))
	cU = m.Env.PyObject_SetAttrString(m, cS, ah+88284, cT)
	a = m.M
	if cU < aY {
		k = aY
		goto b
	}
	cV = m.G7
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ai&-65536 == 51314688 {
		goto J
	}
	aZ = 16
	*(*int32)(unsafe.Add(a, uint32(b+aZ))) = int32(uint32(ai) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(ai)>>(uint(aZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 74395
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 57881
	a0 = b + 32
	cW = m.Env.PyOS_snprintf(m, a0, int32(200), aj+79303, b)
	a = m.M
	a1 = 1
	ak = 0
	cX = m.Env.PyErr_WarnEx(m, ak, a0, a1)
	a = m.M
	if cX < ak {
		f = ak
		c = a1
		goto a
	}
J:
	al = 0
	cY = m.G1
	a2 = m.Env.PyTuple_New(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[375]))) = a2
	if a2 == al {
		k = al
		goto b
	}
	am = 0
	a3 = m.G1
	a4 = m.Env.PyBytes_FromStringAndSize(m, a3+107136, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[376]))) = a4
	if a4 == am {
		k = am
		goto b
	}
	an = 0
	a5 = m.G1
	a6 = m.Env.PyUnicode_FromStringAndSize(m, a5+107136, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[377]))) = a6
	if a6 == an {
		f = an
		c = 1
		goto a
	}
	H = 0
	a7 = 1
	cZ = m.G1
	a8 = m.Env.PyUnicode_DecodeUTF8(m, cZ+705360, a7, H)
	a = m.M
	if a8 == H {
		k = H
		goto b
	}
	c0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[378]))) = a8
	Q = 28
	ao = a7
K:
	a9 = m.G1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9+705136+Q+-24))))
	ba = c1 & 31
	bb = 0
	bc = m.Env.PyUnicode_DecodeUTF8(m, a9+705360+ao, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	if bc == bb {
		k = H
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bd == 0 {
		k = H
		goto b
	}
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c2+1032660+Q))) = bd
	be = Q + 4
	if be != 240 {
		Q = be
		ao = ao + ba
		goto K
	}
	ap = 24
L:
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+1032660+ap)))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		goto M
	}
	bf = ap + 4
	if bf == 240 {
		goto N
	}
	ap = bf
	goto L
G:
	cP = m.G1
	cQ = m.G6
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+105404)
	a = m.M
	aP = -1
	goto p
d:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[371])))
	if eA != 0 {
		goto O
	}
	cM = -1
P:
	aP = cM
	goto p
a:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[371])))
	if d5 == 0 {
		goto Q
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[372])))
	if f^1|base.B2i32(d7 == 0) != 0 {
		goto e
	}
	d8 = m.G1
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[379])))
	if J == 0 {
		goto g
	}
	d9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[380])))
	if Y < 1 {
		goto q
	}
	bY = Y + -1
	ea = *(*int32)(unsafe.Add(a, uint32(J+bY<<3)+4))
	if ea < c {
		goto g
	}
	if Y == 1 {
		goto q
	}
	Z = 0
	ay = bY
R:
	K = int32(uint32(ay-Z)>>1) + Z
	az = *(*int32)(unsafe.Add(a, uint32(J+K<<3)+4))
	if c < az {
		aA = Z
		aB = K
		goto S
	}
	if c <= az {
		aC = K
		goto T
	}
	aA = K + 1
	aB = ay
S:
	if aA < aB {
		Z = aA
		ay = aB
		goto R
	}
	bZ = K
	b0 = az
U:
	aC = bZ + base.B2i32(b0 < c)
T:
	if Y <= aC {
		goto g
	}
	b1 = J + aC<<3
	eg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if eg != c {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		g = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b2 + 1
	g = aa
c:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[372])))
	cE = 0
	B = m.Env.PyFrame_New(m, I, g, ev, cE)
	a = m.M
	if B == cE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = c
	ew = m.Env.PyTraceBack_Here(m, B)
	a = m.M
V:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto r
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if B == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto e
	}
	cJ = B
W:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
e:
	ex = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[371])))
	if ag == 0 {
		goto d
	}
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[371]))) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
b:
	f = k
	c = 1
	goto a
N:
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[381])))
	if c7 == 0 {
		goto X
	}
	aq = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[371])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[382])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[383])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if db < 0 {
		goto h
	}
X:
	h = 1
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		k = h
		goto b
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, ar, dc+74395)
	a = m.M
	if dd != 0 {
		goto Y
	}
	bg = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[371])))
	df = m.Env.PyDict_SetItemString(m, ar, bg+74395, de)
	a = m.M
	if df < 0 {
		goto h
	}
Y:
	R = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[384])))
	at = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[385])))
	au = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[386])))
	av = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[387])))
	u = m.Env.PyList_New(m, int32(4))
	a = m.M
	if u != 0 {
		goto Z
	}
	f = h
	c = 16
	goto a
M:
	k = 0
	goto b
h:
	bX = 1
	f = bX
	c = bX
	goto a
Z:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	bh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bi {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bi + 1
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bj + 1
ac:
	bk = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bk + 1
ad:
	bl = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[372])))
	dh = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[388])))
	di = m.Env.PyDict_SetItem(m, dg, dh, u)
	a = m.M
	if 0 <= di {
		goto ae
	}
	p = 16
	q = u
f:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		f = h
		c = p
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		f = h
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = h
	c = p
	goto a
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	d = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	eB = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eE
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	eF = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dm
	eH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eK
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	eL = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eL
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	eM = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = eM
	C = Fn12554(m, b+32, 35)
	a = m.M
	if C == 0 {
		f = h
		c = 18
		goto a
	}
	bo = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[372])))
	dv = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[385])))
	dw = m.Env.PyDict_SetItem(m, du, dv, C)
	a = m.M
	if !(0 <= dw) {
		p = 18
		q = C
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	T = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dy
	eN = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[414])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eN
	dz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	D = Fn12554(m, b+32, 5)
	a = m.M
	if D == 0 {
		f = h
		c = 56
		goto a
	}
	br = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[372])))
	dB = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[384])))
	dC = m.Env.PyDict_SetItem(m, dA, dB, D)
	a = m.M
	if !(0 <= dC) {
		p = 56
		q = D
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[385])))
	i = Fn12555(m, dE)
	a = m.M
	if i == 0 {
		f = h
		c = 64
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G45
	if dF != dG {
		goto af
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if bu <= 1073741823 {
		goto ag
	}
	n = i
i:
	dI = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[416])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bz == 0 {
		goto ah
	}
	dK = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, n, by)
	a = m.M
	v = dK
ai:
	if v != 0 {
		goto aj
	}
	W = 64
	X = n
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		f = h
		c = W
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		f = h
		c = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = h
	c = W
	goto a
v:
	if 1073741823 < aw {
		n = U
		goto i
	}
	bx = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		n = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = U
	goto i
af:
	bw = m.Env.PyFrozenSet_New(m, i)
	a = m.M
	if bw != 0 {
		goto al
	}
	p = 64
	q = i
	goto f
ag:
	bv = bu + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	aw = bv
	U = i
	goto v
al:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = dH
	U = bw
	goto v
ah:
	dL = m.Env.PyObject_GetAttr(m, n, by)
	a = m.M
	v = dL
	goto ai
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[372])))
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[387])))
	dO = m.Env.PyDict_SetItem(m, dM, dN, v)
	a = m.M
	if !(0 <= dO) {
		p = 64
		q = v
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto x
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[384])))
	j = Fn12555(m, dQ)
	a = m.M
	if j == 0 {
		f = h
		c = 65
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dS = m.G45
	if dR != dS {
		goto am
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if bF <= 1073741823 {
		goto an
	}
	o = j
j:
	dU = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[416])))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bK == 0 {
		goto ao
	}
	dW = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, o, bJ)
	a = m.M
	w = dW
ap:
	if w != 0 {
		goto aq
	}
	W = 65
	X = o
	goto ak
y:
	if 1073741823 < ax {
		o = V
		goto j
	}
	bI = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		o = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = V
	goto j
am:
	bH = m.Env.PyFrozenSet_New(m, j)
	a = m.M
	if bH != 0 {
		goto ar
	}
	p = 65
	q = j
	goto f
an:
	bG = bF + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	ax = bG
	V = j
	goto y
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = dT
	V = bH
	goto y
ao:
	dX = m.Env.PyObject_GetAttr(m, o, bJ)
	a = m.M
	w = dX
	goto ap
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	bN = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[372])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[386])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, w)
	a = m.M
	if !(0 <= d0) {
		p = 65
		q = w
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		goto h
	}
	bQ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[372])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[417])))
	d3 = m.Env.PyDict_SetItem(m, d1, d2, E)
	a = m.M
	if !(0 <= d3) {
		p = 1
		q = E
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
g:
	r = *(*int32)(unsafe.Add(a, uint32(I)+88))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aD
	if r == aD {
		goto as
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b3 + 1
at:
	l = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if l == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
B:
	b5 = m.G1
	aE = m.Env.PyCode_NewEmpty(m, b5+2910, b5+74390, c)
	a = m.M
	if aE != 0 {
		goto au
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if l == 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb == 0 {
		cJ = l
		goto W
	}
	goto e
q:
	ef = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = 0
	b0 = ef
	goto U
Q:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto d
	}
	ec = m.G1
	ed = m.G3
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+74390)
	a = m.M
	goto d
k:
	ab = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = r
	if ab == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if G == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	ej = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[379])))
	if y != 0 {
		goto av
	}
	ac = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ac == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ac))) = e
	cl = m.G1
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[379]))) = ac
	*(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[380]))) = 274877906945
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
	g = e
	goto c
as:
	cc = 0
	cd = m.G1
	ce = m.Env.PyCode_NewEmpty(m, cd+2910, cd+74390, c)
	a = m.M
	if ce == cc {
		goto e
	}
	F = cc
	e = ce
	G = aD
	goto k
au:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eh == l {
		F = l
		e = aE
		G = x
		goto k
	}
	ei = m.Env.PyException_SetTraceback(m, r, l)
	a = m.M
	F = l
	e = aE
	G = x
	goto k
av:
	ek = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[380])))
	if s < 1 {
		goto E
	}
	cn = s + -1
	el = *(*int32)(unsafe.Add(a, uint32(y+cn<<3)+4))
	if el < c {
		z = s
		goto o
	}
	if s == 1 {
		goto E
	}
	ad = 0
	aF = cn
aw:
	L = int32(uint32(aF-ad)>>1) + ad
	aG = *(*int32)(unsafe.Add(a, uint32(y+L<<3)+4))
	if c < aG {
		aH = ad
		aI = L
		goto ax
	}
	if c <= aG {
		N = L
		goto ay
	}
	aH = L + 1
	aI = aF
ax:
	if aH < aI {
		ad = aH
		aF = aI
		goto aw
	}
	co = L
	cp = aG
az:
	N = co + base.B2i32(cp < c)
ay:
	if s <= N {
		z = N
		goto o
	}
	aJ = y + N<<3
	en = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if en != c {
		z = N
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
aA:
	cr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cr {
		g = e
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cs
	if cs != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	g = e
	goto c
o:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[418])))
	if s != ep {
		t = s
		ae = y
		goto aB
	}
	ct = s + 64
	aL = m.Env.PyMem_Realloc(m, y, ct<<3)
	a = m.M
	if aL == 0 {
		g = e
		goto c
	}
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[418]))) = ct
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[379]))) = aL
	eq = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[380])))
	t = eq
	ae = aL
aB:
	if t <= z {
		cB = t
		goto aC
	}
	aN = (t - z) & 3
	if aN == 0 {
		aO = t
		goto aD
	}
	af = t<<3 + ae + -8
	cu = aN
aE:
	eO = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(af+8))) = eO
	cv = cu + -1
	if cv != 0 {
		af = af + -8
		cu = cv
		goto aE
	}
	aO = t - aN
aD:
	if 4294967292 < uint32(z-t) {
		goto aF
	}
	A = aO<<3 + ae + -32
	cw = aO
aG:
	cx = A + 24
	eP = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(A+32))) = eP
	cy = A + 16
	eQ = *(*int64)(unsafe.Add(a, uint32(cy)))
	cz = A + 8
	eR = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(cy))) = eR
	*(*int64)(unsafe.Add(a, uint32(cx))) = eQ
	eS = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = eS
	cA = cw + -4
	if z < cA {
		A = A + -32
		cw = cA
		goto aG
	}
aF:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[380])))
	cB = es
aC:
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[380]))) = cB + 1
	cC = ae + z<<3
	*(*int32)(unsafe.Add(a, uint32(cC))) = e
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cD + 1
	g = e
	goto c
E:
	em = *(*int32)(unsafe.Add(a, uint32(y)+4))
	co = 0
	cp = em
	goto az
O:
	cM = 0
	goto P
}
