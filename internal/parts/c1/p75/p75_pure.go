//go:build !arm64 && !amd64

package p75

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p74"
	"unsafe"
)

func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ey, b, bo, ez, am, bp, aK, bq, aL, br, aM, eA, eB, aN, bs, aO int32
	var bt, an, eC, eD, eE, aP, eF, eG, bu, aQ, aR, bv, eH, bw, bx, aS int32
	var H, I, eI, eJ, eK, eL, by, aT, bz, e, aU, c, d, eM, eN, eO int32
	var bA, eP, bB, bC, bD, j, bE, eQ, bF, eR, eS, eT, eU, P, aV, bG int32
	var bH, eV, bI, eW, eX, eY, eZ, e0, bJ, e1, bK, e2, Q, bL, e3, bM int32
	var ao, bN, bO, bP, F, bQ, e4, aW, e5, R, bR, bS, e6, e7, e8, bT int32
	var G, bU, bV, bW, bX, bY, bZ, e9, b0, fa, aX, fb, S, b1, b2, fc int32
	var fd, fe, b3, ff, aY, fg, T, b4, b5, fh, fi, fj, b6, fk, b7, b8 int32
	var b9, ca, cb, cc, fl, aZ, fm, U, cd, ce, fn, fo, fp, cf, l, fq int32
	var cg, fr, ch, a0, fs, ft, a1, ci, fu, fv, fw, fx, cj, ck, o, cl int32
	var cm, fy, fz, cn, ap, co, fA, cp, fB, fC, fD, cq, aq, cr, cs, ct int32
	var cu, cv, fE, a2, fF, V, cw, cx, fG, fH, fI, cy, q, cz, cA, cB int32
	var fJ, fK, fL, fM, fN, fO, fP, W, fQ, fR, a3, a4, cC, cD, cE, cF int32
	var cG, J, X, cH, p, cI, cJ, cK, cL, cM, cN, fS, fT, cO, ar, cP int32
	var fU, cQ, fV, fW, fX, cR, as, cS, cT, cU, cV, cW, cX, cY, u, fY int32
	var fZ, a5, a6, cZ, c0, c1, c2, K, c3, Y, c4, i, c5, c6, c7, c8 int32
	var c9, f0, f1, da, db, at, dc, f2, dd, a7, de, df, Z, f3, f4, f5 int32
	var f6, a8, dg, dh, di, f7, f8, f9, au, dj, a9, dk, ba, dl, dm, aa int32
	var ab, dn, do, n, dp, dq, ga, bb, x, ac, dr, gb, gc, ds, dt, du int32
	var dv, dw, r, k, dx, dy, dz, dA, gd, ge, dB, av, dC, gf, gg, gh int32
	var gi, dD, aw, dE, dF, dG, dH, dI, dJ, gj, dK, dL, gk, gl, gm, s int32
	var bc, ad, gn, gp, bd, be, dM, dN, dO, dP, ae, dQ, L, dR, gq, gr int32
	var t, dS, dT, dU, dV, dW, dX, gs, gt, dY, ax, dZ, gu, d0, gv, gw int32
	var gx, bf, ay, d1, d2, d3, d4, d5, d6, d7, gy, gz, gA, gB, gC, gD int32
	var gE, az, d8, d9, ea, y, z, A, eb, bg, bh, bi, bj, bk, bl, aA int32
	var bm, bn, ec, ed, aB, aC, aD, aE, ee, ef, af, ag, ah, B, v, w int32
	var eg, eh, N, O, ai, aj, ei, ej, f, g, h, ek, C, D, E, el int32
	var em, en, eo, aF, ep, eq, aG, er, es, ak, aH, gF, gG, gH, aI, et int32
	var eu, aJ, ev, ew, ex, al int32
	var gI int64
	_, _, _, _, _, _, _ = eE, fN, f6, f9, gm, gC, gH
	ey = m.G0
	b = ey - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bo = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ez
	gI = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gI
	if l3 == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto g
	}
	if am == 0 {
		goto E
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto F
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 19391
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 29282
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, an+107279, b+80)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	ex = m.G1
	Fn780(m, ex+19364, 2687, ex+2244)
	a = m.M
	al = 0
i:
	m.G0 = b + 160
	return al
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto h
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH + 19391
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH + 29282
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, aH+107279, b+112)
	a = m.M
	goto g
aC:
	ak = H + 2
	goto e
aD:
	ak = H + 3
	goto e
j:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bz + 1
aE:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aU = b + 148
	c = aT
	d = 0
b:
	eM = m.G5
	eN = m.G14
	eO = m.G26
	bA = base.B2i32(c == eO) | (base.B2i32(c == eN) | base.B2i32(c == eM))
	if bA != 1 {
		goto aF
	}
	eP = m.G26
	bC = base.B2i32(c == eP)
aG:
	if bC == 0 {
		goto G
	}
	bD = 0
	j = Fn948(m, c, bD, bD)
	a = m.M
	if j != 0 {
		goto aH
	}
	f = c
	g = 2691
	h = d
a:
	ek = m.G1
	Fn780(m, ek+19364, g, ek+2244)
	a = m.M
	C = f
	D = 0
	E = h
k:
	if E == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aG == 0 {
		al = D
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		al = D
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		al = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	al = D
	goto i
H:
	bu = (2 - l2) & 3
	if bu == 0 {
		aS = l2
		goto aI
	}
	aQ = l2
	aR = b + 136 + l2<<2
	bv = bu
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eH == 0 {
		ak = aQ
		goto e
	}
	bw = aQ + 1
	bx = bv + -1
	if bx != 0 {
		aQ = bw
		aR = aR + 4
		bv = bx
		goto aJ
	}
	aS = bw
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	H = aS
	I = b + 136 + aS<<2
aK:
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if eI == 0 {
		ak = H
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eJ != 0 {
		goto aL
	}
	ak = H + 1
	goto e
az:
	aP = 0
	eF = m.G1
	eG = Fn927(m, l3, bp, b+144, aP, b+136, l2, am, eF+19391, aP)
	a = m.M
	if eG < aP {
		goto g
	}
	goto H
E:
	if l2 != 2 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	goto j
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = 0
	eA = m.G1
	eB = Fn927(m, l3, bp, b+144, aM, b+136, l2, am, eA+19391, aM)
	a = m.M
	if eB < aM {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto H
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	goto F
aL:
	eK = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eK == 0 {
		goto aC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eL == 0 {
		goto aD
	}
	by = H + 4
	if by != 2 {
		H = by
		I = I + 16
		goto aK
	}
	goto j
v:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		f = c
		g = aj
		h = d
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej
	if ej != 0 {
		f = c
		g = aj
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = c
	g = aj
	h = d
	goto a
f:
	if N == 0 {
		f = c
		g = O
		h = d
		goto a
	}
	ai = N
	aj = O
	goto v
d:
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		N = v
		O = w
		goto f
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eh
	if eh != 0 {
		N = v
		O = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	if v == 0 {
		f = c
		g = w
		h = d
		goto a
	}
	ai = v
	aj = w
	goto v
l:
	if af == 0 {
		N = ag
		O = ah
		goto f
	}
	B = af
	v = ag
	w = ah
	goto d
I:
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		af = aB
		ag = aD
		ah = aE
		goto l
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		af = aB
		ag = aD
		ah = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	af = aB
	ag = aD
	ah = aE
	goto l
J:
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	if bl == 0 {
		af = bk
		ag = bm
		ah = bn
		goto l
	}
	aB = bk
	aC = bl
	aD = bm
	aE = bn
	goto I
w:
	bk = bg
	bl = bh
	aA = bi
	bm = 0
	bn = bj
	goto J
L:
	eb = 0
	bg = eb
	bh = eb
	bi = F
	bj = 2692
	goto w
c:
	aB = 0
	aC = y
	aD = z
	aE = A
	goto I
M:
	y = t
	z = ea
	A = 2693
	goto c
aQ:
	f = c
	g = 2694
	h = d
	goto a
aF:
	bB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aG
	}
	f = c
	g = 2691
	h = d
	goto a
x:
	bc = 0
	ad = Fn948(m, c, bc, bc)
	a = m.M
	if ad != 0 {
		goto aR
	}
	B = s
	v = bc
	w = 2693
	goto d
y:
	fY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fZ = m.G32
	if fY == fZ {
		goto aS
	}
	K = 0
	c3 = -2147483647
	Y = u
	c4 = aU
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	i = Fn772(m, Y, c4, c3)
	a = m.M
	if K == 0 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	if i != 0 {
		goto aU
	}
	f = c
	g = 2696
	h = d
	goto a
G:
	if bA == 0 {
		goto aV
	}
	fk = m.G26
	b8 = base.B2i32(c == fk)
aW:
	if b8 != 0 {
		goto aX
	}
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		C = c
		D = b9
		E = d
		goto k
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	C = c
	D = cb
	E = d
	goto k
aH:
	bE = 0
	eQ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[2])))
	if j == bF {
		ao = bE
		goto A
	}
	eR = m.G5
	if j == eR {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eT = m.G33
	if eS != eT {
		goto aY
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eU != 1 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = P & 32
	bG = int32(uint32(P)>>2) & 7
	if bG == 1 {
		goto aZ
	}
	if bG != 2 {
		goto a0
	}
	if aV == 0 {
		goto a1
	}
	if P&64 != 0 {
		goto a2
	}
	bH = 28
a3:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(j+bH))))
	Q = eV
m:
	if Q == 59 {
		ao = bE
		goto A
	}
O:
	ao = 1
A:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if ao == 0 {
		goto G
	}
	bP = 0
	F = Fn948(m, c, bP, bP)
	a = m.M
	if F != 0 {
		goto a4
	}
	f = c
	g = 2692
	h = d
	goto a
aY:
	bL = 0
	e3 = m.Env.PyObject_RichCompare(m, j, bF, int32(3))
	a = m.M
	bM = Fn963(m, e3)
	a = m.M
	if bL <= bM {
		ao = bM
		goto A
	}
	bg = 0
	bh = bL
	bi = j
	bj = 2691
	goto w
a0:
	if aV == 0 {
		goto a5
	}
	if P&64 != 0 {
		goto a6
	}
	bJ = 28
a7:
	bK = j + bJ
a8:
	e2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	Q = e2
	goto m
a1:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	Q = e0
	goto m
aZ:
	if aV == 0 {
		goto a9
	}
	if P&64 != 0 {
		goto ba
	}
	bI = 28
bb:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j+bI))))
	Q = eW
	goto m
a2:
	bH = 20
	goto a3
a9:
	eX = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	Q = eY
	goto m
ba:
	bI = 20
	goto bb
a5:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bK = e1
	goto a8
a6:
	bJ = 20
	goto a7
a4:
	bQ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aW, e5)
	a = m.M
	if R == 0 {
		goto bc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		G = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bR + 1
	G = R
Q:
	bU = 0
	bV = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if bU <= bV {
		goto bd
	}
	bg = bU
	bh = G
	bi = F
	bj = 2692
	goto w
bc:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto be
	}
	e6 = m.G20
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bS, e7)
	a = m.M
	if e8 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bT = Fn783(m, aW)
	a = m.M
	if bT == 0 {
		goto L
	}
	G = bT
	goto Q
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[3])))
	if bV != 1 {
		goto bf
	}
	fa = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[5])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aX, fb)
	a = m.M
	if S == 0 {
		goto bg
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		s = S
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b1 + 1
	s = S
	goto x
bf:
	ff = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[6])))
	fg = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aY, fg)
	a = m.M
	if T == 0 {
		goto bh
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		u = T
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4 + 1
	u = T
	goto y
bg:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto T
	}
	fc = m.G20
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b2, fd)
	a = m.M
	if fe != 0 {
		goto bi
	}
	f = c
	g = 2693
	h = d
	goto a
T:
	b3 = Fn783(m, aX)
	a = m.M
	if b3 != 0 {
		s = b3
		goto x
	}
	f = c
	g = 2693
	h = d
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bh:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto U
	}
	fh = m.G20
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, b5, fi)
	a = m.M
	if fj != 0 {
		goto bj
	}
	f = c
	g = 2696
	h = d
	goto a
U:
	b6 = Fn783(m, aY)
	a = m.M
	if b6 != 0 {
		u = b6
		goto y
	}
	f = c
	g = 2696
	h = d
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	b7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aW
	}
	f = c
	g = 2698
	h = d
	goto a
aX:
	cc = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[3])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[5])))
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aZ, fm)
	a = m.M
	if U == 0 {
		goto bk
	}
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		l = U
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cd + 1
	l = U
V:
	fq = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[7])))
	fr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fr)+64))
	if ch == 0 {
		goto bl
	}
	a0 = 2700
	fs = m.G1
	ft = m.Env.Py_EnterRecursiveCall(m, fs+14230)
	a = m.M
	if ft == 0 {
		goto bm
	}
	y = l
	z = 0
	A = a0
	goto c
bk:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto W
	}
	fn = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, ce, fo)
	a = m.M
	if fp != 0 {
		goto bn
	}
	f = c
	g = 2700
	h = d
	goto a
W:
	cf = Fn783(m, aZ)
	a = m.M
	if cf != 0 {
		l = cf
		goto V
	}
	f = c
	g = 2700
	h = d
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fz = m.G11
	if fy != fz {
		goto bo
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn <= ap {
		goto Z
	}
	if ap <= cn>>1 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = co + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap + 1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+ap<<2))) = o
n:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cv = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[8])))
	fF = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a2, fF)
	a = m.M
	if V == 0 {
		goto bq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		q = V
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cw + 1
	q = V
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+56))
	if cA == 0 {
		goto br
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB != 0 {
		goto bs
	}
br:
	fJ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	fK = m.G1
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+72199, b)
	a = m.M
bt:
	ai = q
	aj = 2701
	goto v
bl:
	cj = 0
	ck = m.Env.PyObject_Call(m, l, cg, cj)
	a = m.M
	if ck != 0 {
		o = ck
		goto X
	}
	y = l
	z = cj
	A = 2700
	goto c
bm:
	a1 = 0
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, l, cg, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ci != 0 {
		o = ci
		goto X
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		y = l
		z = a1
		A = a0
		goto c
	}
	fv = m.G1
	fw = m.G24
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+53532)
	a = m.M
	y = l
	z = a1
	A = a0
	goto c
bo:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	cq = 0
	aq = m.Env.PyObject_VectorcallMethod(m, fD, b+144, int32(-2147483646), cq)
	a = m.M
	if aq != 0 {
		goto bu
	}
	B = o
	v = cq
	w = 2700
	goto d
Z:
	cp = 0
	fB = m.Env.PyList_Append(m, e, o)
	a = m.M
	if cp <= fB {
		goto n
	}
	B = o
	v = cp
	w = 2700
	goto d
bu:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto n
bq:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto ac
	}
	fG = m.G20
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cx, fH)
	a = m.M
	if fI != 0 {
		goto bv
	}
	f = c
	g = 2701
	h = d
	goto a
ac:
	cy = Fn783(m, a2)
	a = m.M
	if cy != 0 {
		q = cy
		goto ab
	}
	f = c
	g = 2701
	h = d
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bs:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[10])))
	W = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	if W == 0 {
		goto bt
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fR = m.G32
	if fQ == fR {
		goto bw
	}
	cG = -2147483647
	J = 0
	X = q
	cH = aU
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	p = Fn772(m, X, cH, cG)
	a = m.M
	if J == 0 {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	if p != 0 {
		goto by
	}
	f = c
	g = 2701
	h = d
	goto a
bw:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cC + 1
bz:
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cD + 1
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cG = 2
	J = a4
	X = a3
	cH = b + 144
	goto bx
by:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G11
	if fS != fT {
		goto bB
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO <= ar {
		goto ag
	}
	if ar <= cO>>1 {
		goto ag
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar + 1
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+ar<<2))) = p
o:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		C = c
		D = cW
		E = d
		goto k
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	C = c
	D = cY
	E = d
	goto k
bB:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	cR = 0
	as = m.Env.PyObject_VectorcallMethod(m, fX, b+144, int32(-2147483646), cR)
	a = m.M
	if as != 0 {
		goto bD
	}
	B = p
	v = cR
	w = 2701
	goto d
ag:
	cQ = 0
	fV = m.Env.PyList_Append(m, e, p)
	a = m.M
	if cQ <= fV {
		goto o
	}
	B = p
	v = cQ
	w = 2701
	goto d
bD:
	cS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cS {
		goto o
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cT
	if cT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto o
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cZ + 1
bE:
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c0 + 1
bF:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	K = a6
	c3 = 2
	Y = a5
	c4 = b + 144
	goto aT
aU:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f0 = m.G13
	if c9 == f0 {
		goto bG
	}
	f1 = m.G11
	if c9 != f1 {
		goto bH
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if da != 2 {
		Z = da
		goto aj
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		dd = db
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dc + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dd = f2
bI:
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	if de <= 1073741823 {
		ba = a7
		dl = de
		dm = at
		goto ak
	}
	aa = a7
	ab = at
al:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		r = aa
		k = ab
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do == 0 {
		du = aa
		dv = i
		dw = ab
		goto am
	}
	r = aa
	k = ab
p:
	if d == 0 {
		goto C
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto C
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto an
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	gd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G11
	if gd != ge {
		goto bJ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB <= av {
		goto ao
	}
	if av <= dB>>1 {
		goto ao
	}
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dC + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av + 1
	gf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gf+av<<2))) = k
	c = r
	d = k
	goto b
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	dJ = 2696
	gj = Fn1035(m)
	a = m.M
	if gj != 0 {
		N = x
		O = dJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
	dK = m.G1
	if x != 0 {
		goto bL
	}
	dL = 29282
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK + dL
	gk = m.G34
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, dK+56102, b+64)
	a = m.M
	N = x
	O = dJ
	goto f
am:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	r = du
	k = dw
	goto p
bN:
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	x = m.T0[bb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if x != 0 {
		goto bO
	}
	dG = 0
	goto ap
as:
	y = i
	z = 0
	A = 2696
	goto c
bH:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n != 0 {
		goto bN
	}
	goto as
ak:
	*(*int32)(unsafe.Add(a, uint32(ba))) = dl + 1
	aa = ba
	ab = dm
	goto al
bP:
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dj + 1
bQ:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= dk {
		aa = a9
		ab = au
		goto al
	}
	ba = a9
	dl = dk
	dm = au
	goto ak
aj:
	if Z < 3 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	f3 = m.G1
	f4 = m.G34
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+107363, b+32)
	a = m.M
	goto as
bG:
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if df == 2 {
		goto bP
	}
	Z = df
	goto aj
bR:
	a8 = 0
	dg = 2696
	if Z < a8 {
		y = i
		z = a8
		A = dg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	dh = m.G1
	if Z == 1 {
		goto bS
	}
	di = 29282
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + di
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, dh+56102, b+48)
	a = m.M
	y = i
	z = a8
	A = dg
	goto c
bS:
	di = 107899
	goto bT
bO:
	ac = m.T0[bb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dG = 1
		goto ap
	}
	dr = 0
	gb = m.T0[bb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gc = Fn1038(m, gb, 2)
	a = m.M
	if !(dr <= gc) {
		bk = ac
		bl = dr
		aA = n
		bm = x
		bn = 2696
		goto J
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		r = ac
		k = x
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		r = ac
		k = x
		goto p
	}
	du = ac
	dv = n
	dw = x
	goto am
at:
	f = r
	g = 2697
	h = k
	goto a
bJ:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	dD = 0
	aw = m.Env.PyObject_VectorcallMethod(m, gi, b+144, int32(-2147483646), dD)
	a = m.M
	if aw == dD {
		goto at
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		c = r
		d = k
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF
	if dF != 0 {
		c = r
		d = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	c = r
	d = k
	goto b
ao:
	gg = m.Env.PyList_Append(m, e, k)
	a = m.M
	if 0 <= gg {
		c = r
		d = k
		goto b
	}
	goto at
bL:
	dL = 107899
	goto bM
aR:
	gn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gp = m.G32
	if gn == gp {
		goto bU
	}
	ae = s
	dQ = -2147483646
	L = 0
	dR = aU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gr
	t = Fn772(m, ae, dR, dQ)
	a = m.M
	if L == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		goto au
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV
	if dV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	dW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
av:
	if t != 0 {
		goto bW
	}
	f = c
	g = 2693
	h = d
	goto a
bU:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dM + 1
bX:
	dN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dN + 1
bY:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	ae = bd
	dQ = 3
	L = be
	dR = b + 144
	goto bV
bW:
	gs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gt = m.G11
	if gs != gt {
		goto bZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dY <= ax {
		goto ax
	}
	if ax <= dY>>1 {
		goto ax
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax + 1
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gu+ax<<2))) = t
q:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+56))
	if d6 == 0 {
		goto b1
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if d7 != 0 {
		goto b2
	}
b1:
	gy = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy
	gz = m.G1
	gA = m.G16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+72199, b+16)
	a = m.M
b3:
	goto aQ
bZ:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	bf = 0
	ay = m.Env.PyObject_VectorcallMethod(m, gx, b+144, int32(-2147483646), bf)
	a = m.M
	if ay == bf {
		ea = bf
		goto M
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto q
ax:
	d0 = 0
	gv = m.Env.PyList_Append(m, e, t)
	a = m.M
	if d0 <= gv {
		goto q
	}
	ea = d0
	goto M
b2:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[10])))
	az = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, gE)
	a = m.M
	if az == 0 {
		goto b3
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		c = az
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		c = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = az
	goto b
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, h, i, K, j, s, L, f, k, t, u, N, l, v, w int32
	var O, e, x, P, y, Q, z, R, S, T, n, b, A, B, U, V int32
	var o, p, C, D, E, F, c, d, G, H, I, J, g int32
	if l2 == 0 {
		goto d
	}
	q = 0
	r = m.Env.PyDict_Size(m, l2)
	a = m.M
	if r < q {
		g = q
		goto a
	}
	if r == 0 {
		goto d
	}
	Fn3350(m, l2)
	a = m.M
	return 0
a:
	return g
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 1073741824
	K = base.B2i32(h < i)
	j = h + K
	s = j + base.B2i32(j < i)
	if h < i {
		goto g
	}
	if 1073741823 < j {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= L {
		goto i
	}
	o = 0
	p = s
j:
	if 1073741823 < p {
		goto e
	}
	C = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
e:
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		c = o
		d = D
		goto b
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	c = o
	d = F
b:
	if c == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		g = d
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if J != 0 {
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	g = d
	goto a
i:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		u = k
		goto k
	}
	t = k + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = t
k:
	N = m.G5
	if f != N {
		n = u
		b = f
		goto l
	}
	l = l1 + 20
	v = 0
m:
	w = v + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O <= w {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
o:
	P = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < y {
		goto f
	}
	Q = m.G5
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = z
	if z != 0 {
		goto f
	}
	R = m.G5
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
f:
	S = m.G5
	if e == S {
		l = l + 4
		v = w
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	n = T
	b = e
l:
	if 1073741823 < n {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A <= 1073741823 {
		goto q
	}
	c = b
	d = b
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = m.G5
	o = V
	p = U
	goto j
q:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if B != 0 {
		c = b
		d = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	c = b
	d = b
	goto b
}
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, eH, b, eI, aM, aN, by, eJ, eK, A, aC, eL, eM, eN, aD, bz int32
	var B, bA, eO, aO, eP, U, bB, aE, eQ, eR, eS, bC, bD, bE, eT, eU int32
	var eV, bF, r, eW, eX, aP, aQ, bG, bH, bI, bJ, bK, J, V, bL, c int32
	var bM, bN, bO, bP, i, bQ, eY, aR, eZ, W, bR, bS, bT, e0, e1, e2 int32
	var aS, e3, aT, X, bU, bV, e4, aU, e5, Y, bW, bX, e6, e7, e8, bY int32
	var j, bZ, e9, aV, fa, Z, b0, b1, fb, fc, fd, b2, s, fe, ff, aW int32
	var aX, b3, b4, b5, b6, b7, aa, K, b8, L, b9, ca, cb, cc, ab, cd int32
	var ce, fg, fh, aY, aZ, cf, cg, ch, ci, cj, N, ck, ac, cl, cm, cn int32
	var co, cp, cq, cr, cs, ad, ct, cu, cv, cw, cx, cy, a0, cz, fi, a1 int32
	var fj, ae, cA, cB, cC, fk, fl, fm, a2, fn, a3, af, cD, cE, fo, a4 int32
	var fp, ag, cF, cG, cH, fq, fr, fs, a5, ft, a6, ah, cI, cJ, fu, a7 int32
	var fv, ai, cK, cL, fw, fx, fy, cM, t, fz, fA, a8, a9, cN, cO, cP int32
	var cQ, aj, O, cR, cS, k, cT, cU, cV, cW, cX, fB, fC, cY, cZ, c0 int32
	var c1, c2, aF, fD, c3, fE, aG, ba, aH, aI, c4, g, aJ, ak, C, x int32
	var fF, fG, c5, fH, bb, c6, bc, c7, c8, bd, be, c9, da, fI, fJ, fK int32
	var db, dc, dd, de, df, dg, y, dh, di, dj, fL, bf, fM, al, dk, dl int32
	var fN, fO, fP, dm, u, fQ, fR, bg, bh, dn, do, dp, dq, am, dr, P int32
	var ds, q, dt, du, dv, dw, fS, fT, fU, fV, dx, dy, dz, dA, fW, dB int32
	var fX, dC, fY, dD, fZ, f0, dE, f1, bi, f2, an, dF, dG, f3, f4, f5 int32
	var dH, v, f6, f7, bj, bk, dI, dJ, dK, dL, ao, Q, dM, dN, h, dO int32
	var dP, dQ, dR, aK, f8, f9, ga, gb, dS, dT, dU, D, dV, dW, gc, bl int32
	var gd, ap, dX, dY, ge, gf, gg, dZ, bm, l, d0, gh, bn, gi, aq, d1 int32
	var d2, gj, gk, gl, d3, w, gm, gn, bo, bp, d4, d5, d6, d7, R, ar int32
	var d8, d9, as, ea, eb, ec, ed, gp, gq, bq, br, ee, ef, eg, eh, at int32
	var S, ei, ej, z, ek, el, em, en, eo, ep, bs, au, eq, er, es, et int32
	var bt, av, aw, T, ax, eu, ev, ay, az, aA, ew, ex, bu, bv, bw, ey int32
	var d, e, f, ez, E, F, G, n, o, p, eA, eB, H, I, eC, eD int32
	var aL, eE, eF, eG, aB int32
	var gr int64
	_, _ = eN, eS
	bx = 0
	eH = m.G0
	b = eH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	eI = m.G1
	gr = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gr
	if l3 == bx {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto c
	}
	if aM == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 74630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 107899
	eQ = m.G16
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aE+107279, b)
	a = m.M
c:
	eG = m.G1
	Fn3396(m, eG+74607, 64, eG+2957)
	a = m.M
	aB = 0
f:
	m.G0 = b + 64
	return aB
g:
	if H == 0 {
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eC {
		goto j
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL == 0 {
		aB = I
		goto f
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		aB = I
		goto f
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eF
	if eF != 0 {
		aB = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aB = I
	goto f
b:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		H = n
		I = o
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		H = n
		I = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	H = n
	I = o
	goto g
d:
	if G == 0 {
		H = E
		I = F
		goto g
	}
	n = E
	o = F
	p = G
	goto b
a:
	ez = m.G1
	Fn3396(m, ez+74607, e, ez+2957)
	a = m.M
	E = d
	F = 0
	G = f
	goto d
G:
	ey = 0
	d = ey
	e = 65
	f = ey
	goto a
k:
	eW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G32
	if eW == eX {
		goto aJ
	}
	bK = b + 60
	J = 0
	V = r
	bL = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	c = Fn3393(m, V, bK, bL)
	a = m.M
	if J == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bO {
		goto H
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bP
	if bP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	i = 0
	if c != 0 {
		goto aL
	}
	d = i
	e = 65
	f = 0
	goto a
aM:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aN
	}
	eT = m.G20
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bE, eU)
	a = m.M
	if eV == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bF = Fn3399(m, aO)
	a = m.M
	if bF == 0 {
		goto G
	}
	r = bF
	goto k
aO:
	if A == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
m:
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[13])))
	aO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	eP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aO, eP)
	a = m.M
	if U == 0 {
		goto aM
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		r = U
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bB + 1
	r = U
	goto k
E:
	if l2 != 1 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bz {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bz + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	B = aD
	goto m
F:
	eJ = m.G1
	eK = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, aM, eJ+74630)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eK < 0 {
		goto aO
	}
	if l2 != 0 {
		B = A
		goto m
	}
	if A != 0 {
		B = A
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 74630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 107899
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aC+107279, b+32)
	a = m.M
	goto c
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = by + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	goto F
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bG + 1
aR:
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aS:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bK = b + 56
	J = aQ
	V = aP
	bL = 2
	goto aK
aL:
	bQ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[13])))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[15])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aR, eZ)
	a = m.M
	if W == 0 {
		goto aT
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if bR < 1073741824 {
		goto aU
	}
	if c == W {
		goto n
	}
J:
	cz = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[13])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[16])))
	fj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fi, a1, fj)
	a = m.M
	if ae == 0 {
		goto aV
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cA < 1073741824 {
		goto aW
	}
	if c != ae {
		goto o
	}
e:
	cJ = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[13])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[17])))
	fv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fu, a7, fv)
	a = m.M
	if ai == 0 {
		goto aX
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cK {
		t = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cK + 1
	t = ai
K:
	fz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fA = m.G32
	if fz == fA {
		goto aY
	}
	aj = t
	O = 0
	cR = b + 60
	cS = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	k = Fn3393(m, aj, cR, cS)
	a = m.M
	if O == 0 {
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cT {
		goto p
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cU
	if cU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto L
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cW
	if cW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	if k != 0 {
		goto a0
	}
	d = 0
	e = 71
	f = c
	goto a
q:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	d = bv
	e = bw
	f = c
	goto a
n:
	bV = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[13])))
	aU = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[18])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aU, e5)
	a = m.M
	if Y == 0 {
		goto a1
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bW {
		j = Y
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bW + 1
	j = Y
M:
	bZ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[13])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[17])))
	fa = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e9, aV, fa)
	a = m.M
	if Z == 0 {
		goto a2
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		s = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	s = Z
N:
	fe = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ff = m.G32
	if fe == ff {
		goto a3
	}
	b7 = b + 60
	aa = s
	K = 0
	b8 = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = Fn3393(m, aa, b7, b8)
	a = m.M
	if K == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto O
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	if L == 0 {
		goto s
	}
	ab = Fn3508(m, L)
	a = m.M
	if ab == 0 {
		ad = L
		goto P
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto Q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	if ce != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	fg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fh = m.G32
	if fg == fh {
		goto a5
	}
	cj = -2147483647
	N = 0
	ck = b + 60
	ac = j
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	cl = Fn3393(m, ac, ck, cj)
	a = m.M
	if N == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	cs = 0
	if cl != 0 {
		n = cs
		o = cl
		p = c
		goto b
	}
	d = cs
	e = 68
	f = c
	goto a
T:
	if 1073741823 < aT {
		goto U
	}
	bU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	if c != X {
		goto J
	}
	goto n
aT:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto V
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bT, e1)
	a = m.M
	if e2 != 0 {
		goto a7
	}
	d = i
	e = 67
	f = c
	goto a
aU:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	aT = bS
	X = W
	goto T
V:
	aS = Fn3399(m, aR)
	a = m.M
	if aS != 0 {
		goto a8
	}
	d = i
	e = 67
	f = c
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
a8:
	e3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = e3
	X = aS
	goto T
U:
	if c != X {
		goto J
	}
	goto n
a1:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto W
	}
	e6 = m.G20
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bX, e7)
	a = m.M
	if e8 != 0 {
		goto a9
	}
	d = i
	e = 68
	f = c
	goto a
W:
	bY = Fn3399(m, aU)
	a = m.M
	if bY != 0 {
		j = bY
		goto M
	}
	d = i
	e = 68
	f = c
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
P:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cv = 68
	if ad == 0 {
		d = i
		e = cv
		f = c
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		d = i
		e = cv
		f = c
		goto a
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	cy = 68
	a0 = 0
	if cx == a0 {
		bu = ad
		bv = a0
		bw = cy
		goto q
	}
	d = a0
	e = cy
	f = c
	goto a
s:
	ad = 0
	goto P
a2:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ba
	}
	fb = m.G20
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, b1, fc)
	a = m.M
	if fd == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b2 = Fn3399(m, aV)
	a = m.M
	if b2 == 0 {
		goto s
	}
	s = b2
	goto N
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b3 + 1
bb:
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = b4 + 1
bc:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	b7 = b + 56
	aa = aW
	K = aX
	b8 = 2
	goto a4
a5:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cf + 1
bd:
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cg + 1
be:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	cj = 2
	N = aZ
	ck = b + 56
	ac = aY
	goto a6
u:
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		d = az
		e = aA
		f = c
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ex
	if ex != 0 {
		d = az
		e = aA
		f = c
		goto a
	}
	bu = ay
	bv = az
	bw = aA
	goto q
h:
	eu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eu {
		goto aa
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ev
	if ev != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if av == 0 {
		d = aw
		e = ax
		f = c
		goto a
	}
	ay = av
	az = aw
	aA = ax
	goto u
v:
	dE = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[13])))
	bi = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[19])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bi, f2)
	a = m.M
	if an == 0 {
		goto bf
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		v = an
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dF + 1
	v = an
ab:
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f7 = m.G32
	if f6 == f7 {
		goto bg
	}
	ao = v
	Q = 0
	dM = b + 60
	dN = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	h = Fn3393(m, ao, dM, dN)
	a = m.M
	if Q == 0 {
		goto w
	}
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dO {
		goto w
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dP
	if dP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto ac
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR
	if dR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	aK = 75
	if h != 0 {
		goto bi
	}
	d = 0
	e = aK
	f = c
	goto a
o:
	cE = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[13])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[20])))
	fp = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a4, fp)
	a = m.M
	if ag == 0 {
		goto bj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cF < 1073741824 {
		goto bk
	}
	if c == ag {
		goto e
	}
	goto v
ad:
	if 1073741823 < a3 {
		goto ae
	}
	cD = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	if c != af {
		goto o
	}
	goto e
aV:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto af
	}
	fk = m.G20
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, cC, fl)
	a = m.M
	if fm != 0 {
		goto bl
	}
	d = i
	e = 70
	f = c
	goto a
aW:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	a3 = cB
	af = ae
	goto ad
af:
	a2 = Fn3399(m, a1)
	a = m.M
	if a2 != 0 {
		goto bm
	}
	d = i
	e = 70
	f = c
	goto a
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = fn
	af = a2
	goto ad
ae:
	if c == af {
		goto e
	}
	goto o
ag:
	if 1073741823 < a6 {
		goto ah
	}
	cI = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cI
	if cI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto v
	}
	goto e
bj:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto ai
	}
	fq = m.G20
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cH, fr)
	a = m.M
	if fs != 0 {
		goto bn
	}
	d = i
	e = 70
	f = c
	goto a
bk:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	a6 = cG
	ah = ag
	goto ag
ai:
	a5 = Fn3399(m, a4)
	a = m.M
	if a5 != 0 {
		goto bo
	}
	d = i
	e = 70
	f = c
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bo:
	ft = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = ft
	ah = a5
	goto ag
ah:
	if c != ah {
		goto v
	}
	goto e
aX:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto aj
	}
	fw = m.G20
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cL, fx)
	a = m.M
	if fy != 0 {
		goto bp
	}
	d = i
	e = 71
	f = c
	goto a
aj:
	cM = Fn3399(m, a7)
	a = m.M
	if cM != 0 {
		t = cM
		goto K
	}
	d = i
	e = 71
	f = c
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cN {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cN + 1
bq:
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cO {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cO + 1
br:
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	aj = a8
	O = a9
	cR = b + 56
	cS = 2
	goto aZ
a0:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fB = m.G11
	if cX == fB {
		goto bs
	}
	fC = m.G13
	if cX != fC {
		goto bt
	}
bs:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if cY <= 1073741823 {
		goto bu
	}
	g = k
	aJ = 0
	ak = 0
x:
	C = aJ
	x = 0
bv:
	if ak != 0 {
		goto bw
	}
	fF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fG = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fF != fG {
		goto bx
	}
	if c5 <= C {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(fH+C<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c6 < 1073741824 {
		c8 = c6
		bd = bb
		goto al
	}
	be = bb
am:
	dg = C + 1
	y = be
by:
	if x == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	dj = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[13])))
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[18])))
	fM = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fL, bf, fM)
	a = m.M
	if al == 0 {
		goto bz
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		u = al
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dk + 1
	u = al
an:
	fQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fR = m.G32
	if fQ == fR {
		goto bA
	}
	am = u
	dr = -2147483647
	P = 0
	ds = b + 60
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	q = Fn3393(m, am, ds, dr)
	a = m.M
	if P == 0 {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ao:
	if q == 0 {
		goto A
	}
	fS = m.G26
	if q == fS {
		goto ap
	}
	fT = m.G14
	if q == fT {
		goto ap
	}
	fU = m.G5
	if q != fU {
		goto bC
	}
ap:
	fV = m.G26
	dy = base.B2i32(q == fV)
bD:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	if dy == 0 {
		C = dg
		x = y
		goto bv
	}
	fW = m.G26
	dB = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < dB {
		goto bE
	}
	fX = m.G26
	*(*int32)(unsafe.Add(a, uint32(fX))) = dB + 1
bE:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = m.G26
	if dC <= 1073741823 {
		goto bF
	}
	E = y
	F = fY
	G = c
	goto d
ar:
	if 1073741823 < ba {
		g = aG
		aJ = aH
		ak = aI
		goto x
	}
	c4 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		g = aG
		aJ = aH
		ak = aI
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = aG
	aJ = aH
	ak = aI
	goto x
bt:
	c1 = 71
	c2 = 0
	aF = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aF != 0 {
		goto bG
	}
	av = 0
	aw = c2
	T = k
	ax = c1
	goto h
bu:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	c0 = 0
	aG = k
	ba = cZ
	aH = c0
	aI = c0
	goto ar
bG:
	fD = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(fD)+112))
	if c3 == 0 {
		av = aF
		aw = c2
		T = k
		ax = c1
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = aF
	ba = fE
	aH = -1
	aI = c3
	goto ar
A:
	ay = g
	az = y
	aA = 72
	goto u
i:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	dd = m.G14
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < de {
		E = x
		F = dd
		G = c
		goto d
	}
	df = m.G14
	*(*int32)(unsafe.Add(a, uint32(df))) = de + 1
	E = x
	F = df
	G = c
	goto d
bw:
	c9 = m.T0[ak].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if c9 != 0 {
		dg = C
		y = c9
		goto by
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto i
	}
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = Fn3420(m, da, fJ)
	a = m.M
	if fK != 0 {
		goto bH
	}
	ay = g
	az = x
	aA = 71
	goto u
al:
	*(*int32)(unsafe.Add(a, uint32(bd))) = c8 + 1
	be = bd
	goto am
bx:
	if c5 <= C {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+16+C<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c7 {
		be = bc
		goto am
	}
	c8 = c7
	bd = bc
	goto al
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bz:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bI
	}
	fN = m.G20
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, dl, fO)
	a = m.M
	if fP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dm = Fn3399(m, bf)
	a = m.M
	if dm == 0 {
		goto A
	}
	u = dm
	goto an
bA:
	bg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dn {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dn + 1
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < do {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = do + 1
bK:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	am = bg
	dr = 2
	P = bh
	ds = b + 56
	goto bB
bC:
	dx = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dx {
		dy = dx
		goto bD
	}
	av = g
	aw = y
	T = q
	ax = 72
	goto h
bF:
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	fZ = m.G26
	if dD != 0 {
		E = y
		F = fZ
		G = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f0 = m.G26
	E = y
	F = f0
	G = c
	goto d
bf:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto au
	}
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, dG, f4)
	a = m.M
	if f5 != 0 {
		goto bL
	}
	d = i
	e = 75
	f = c
	goto a
au:
	dH = Fn3399(m, bi)
	a = m.M
	if dH != 0 {
		v = dH
		goto ab
	}
	d = i
	e = 75
	f = c
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bg:
	bj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dI + 1
bM:
	dJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dJ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dJ + 1
bN:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	ao = bj
	Q = bk
	dM = b + 56
	dN = 2
	goto bh
bi:
	f8 = m.G26
	if h == f8 {
		goto aw
	}
	f9 = m.G14
	if h == f9 {
		goto aw
	}
	ga = m.G5
	if h != ga {
		goto bO
	}
aw:
	gb = m.G26
	dU = base.B2i32(h == gb)
bP:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if dU != 0 {
		goto bQ
	}
	if 1073741823 < D {
		goto ax
	}
	dV = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dV
	if dV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	dW = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[13])))
	bl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[19])))
	gd = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bl, gd)
	a = m.M
	if ap == 0 {
		goto bR
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dX {
		l = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX + 1
	l = ap
ay:
	d0 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[13])))
	bn = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[14])))
	gi = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bn, gi)
	a = m.M
	if aq == 0 {
		goto bS
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d1 {
		w = aq
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d1 + 1
	w = aq
az:
	gm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gn = m.G32
	if gm == gn {
		goto bT
	}
	R = 0
	ar = w
	d8 = b + 60
	d9 = -2147483647
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	as = Fn3393(m, ar, d8, d9)
	a = m.M
	if R == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aA
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aA:
	if as == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = m.G32
	if gp == gq {
		goto bV
	}
	at = l
	S = 0
	ei = b + 60
	ej = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	z = Fn3393(m, at, ei, ej)
	a = m.M
	if S == 0 {
		goto D
	}
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto D
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < em {
		goto aB
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = en
	if en != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aC:
	if z != 0 {
		goto bX
	}
	d = 0
	e = aK
	f = c
	goto a
bO:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if dS <= dT {
		dU = dT
		goto bP
	}
	av = 0
	aw = dS
	T = h
	ax = 75
	goto h
aD:
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	n = 0
	o = bt
	p = c
	goto b
bQ:
	bm = 0
	if 1073741823 < D {
		n = bm
		o = h
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	if D == 1073741823 {
		n = bm
		o = h
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		n = bm
		o = h
		p = c
		goto b
	}
	bt = h
	goto aD
bR:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aE
	}
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dY, gf)
	a = m.M
	if gg != 0 {
		goto bY
	}
	d = 0
	e = aK
	f = c
	goto a
aE:
	dZ = Fn3399(m, bl)
	a = m.M
	if dZ != 0 {
		l = dZ
		goto ay
	}
	d = 0
	e = aK
	f = c
	goto a
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
C:
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if eq <= 1073741823 {
		goto bZ
	}
	d = 0
	e = 76
	f = c
	goto a
bS:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto b0
	}
	gj = m.G20
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, d2, gk)
	a = m.M
	if gl == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	d3 = Fn3399(m, bn)
	a = m.M
	if d3 == 0 {
		goto C
	}
	w = d3
	goto az
bT:
	bo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d4 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d4 + 1
b1:
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = d5 + 1
b2:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	R = bp
	ar = bo
	d8 = b + 56
	d9 = 2
	goto bU
bV:
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ee {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ee + 1
b3:
	ef = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ef {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ef + 1
b4:
	eg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aG:
	at = bq
	S = br
	ei = b + 56
	ej = 2
	goto bW
bX:
	bs = 0
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		n = bs
		o = z
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	if au == 1073741823 {
		n = bs
		o = z
		p = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au == 0 {
		bt = z
		goto aD
	}
	n = bs
	o = z
	p = c
	goto b
bZ:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = er
	es = 76
	et = 0
	if er != 0 {
		d = et
		e = es
		f = c
		goto a
	}
	bu = l
	bv = et
	bw = es
	goto q
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, e3, b, aR, bE, aS, aT, bF, aU, bG, aV, bH, e4, e5, e6, aW int32
	var bI, bJ, e7, ac, bK, ad, bL, e8, bM, e9, bN, ae, fa, aX, fb, aY int32
	var bO, bP, aZ, bQ, a0, bR, a1, bS, fc, af, bT, fd, bU, fe, bV, J int32
	var ff, bW, bX, fg, fh, fi, q, ag, bY, K, B, n, fj, a2, u, fk int32
	var bZ, a3, b0, a4, b1, fl, g, ah, h, fm, fn, fo, fp, b2, b3, b4 int32
	var fq, ai, fr, aj, fs, ft, i, b5, b6, fu, fv, L, b7, a5, b8, b9 int32
	var ca, cb, a6, fw, fx, f, cc, cd, fy, fz, r, ce, fA, fB, a7, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ak, a8, a9, cn, v, co, cp, al, cq int32
	var cr, cs, ct, cu, cv, am, C, an, cw, cx, k, s, cy, ao, cz, cA int32
	var cB, cC, cD, ap, cE, cF, t, ba, cG, D, cH, E, cI, o, c, cJ int32
	var fC, bb, fD, N, cK, cL, fE, fF, fG, cM, d, fH, fI, fJ, fK, cN int32
	var fL, cO, bc, cP, bd, be, cQ, cR, bf, cS, fM, O, cT, bg, bh, cU int32
	var fN, cV, bi, F, fO, fP, fQ, aq, bj, cW, bk, cX, fR, cY, bl, cZ int32
	var fS, c0, P, bm, fT, ar, c1, c2, fU, fV, as, c3, c4, c5, c6, c7 int32
	var c8, at, c9, e, da, db, fW, bn, fX, Q, dc, dd, fY, fZ, f0, de int32
	var l, df, f1, f2, w, dg, f3, f4, G, dh, di, dj, dk, dl, dm, f5 int32
	var f6, bo, bp, dn, do, dp, dq, H, dr, ds, x, f7, y, dt, bq, du int32
	var dv, dw, dx, dy, dz, dA, dB, br, dC, dD, dE, z, au, f8, dF, f9 int32
	var ga, bs, dG, dH, bt, dI, dJ, bu, dK, dL, dM, dN, dO, av, dP, dQ int32
	var dR, dS, dT, dU, dV, aw, bv, bw, bx, by, bz, R, S, T, U, V int32
	var W, X, ax, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, p, bA int32
	var gb, d7, d8, bB, d9, Y, ea, bC, eb, Z, aa, ec, ed, ee, ef, ay int32
	var eg, eh, ei, ej, ek, el, I, az, aA, gc, gd, aB, em, en, eo, ep int32
	var eq, er, A, es, aC, et, eu, ev, ew, ex, ey, aD, ez, eA, aE, eB int32
	var eC, aF, eD, eE, eF, j, aG, eG, eH, aH, eI, eJ, aI, eK, eL, aJ int32
	var eM, eN, aK, eO, eP, eQ, aL, ge, gf, gg, aM, eR, eS, aN, eT, eU int32
	var aO, eV, eW, aP, eX, eY, aQ, eZ, e0, e1, ab int32
	var e2, gh, gi, gj int64
	_, _, _, _, _ = ff, fi, fV, gd, gg
	bD = 0
	e3 = m.G0
	b = e3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e2
	aR = m.G1
	gh = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gj
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bD {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto k
	}
	if aS == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 64372
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29282
	ff = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	bW = J + 7868
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	if l2 < 2 {
		goto aM
	}
	bX = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bX
	fg = m.G16
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, J+107279, b)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		goto l
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aO == 0 {
		goto m
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eX {
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eZ {
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e0
	if e0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	e1 = m.G1
	Fn3552(m, e1+64342, 173, e1+3459)
	a = m.M
	ab = 0
h:
	m.G0 = b + 144
	return ab
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aM == 0 {
		goto g
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eR {
		goto g
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eS
	if eS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto g
ad:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 64372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 29282
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, aL+107279, b+32)
	a = m.M
	goto k
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(n)+92))
	a2 = fj
aO:
	u = *(*int32)(unsafe.Add(a, uint32(a2)))
	if u == 0 {
		goto aP
	}
	fk = m.G5
	if u != fk {
		goto aQ
	}
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if bZ != 0 {
		a2 = bZ
		goto aO
	}
	a3 = 0
	g = a3
	ah = a3
	h = a3
aR:
	fm = m.G26
	if q == fm {
		goto ae
	}
	fn = m.G14
	if q == fn {
		goto ae
	}
	fo = m.G5
	if q != fo {
		goto aS
	}
ae:
	fp = m.G26
	b4 = base.B2i32(q == fp)
aT:
	fq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[24])))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if b4 == 0 {
		goto aU
	}
	if aj == 0 {
		goto aV
	}
	fs = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, K, ai)
	a = m.M
	i = fs
aW:
	b5 = 183
	if i != 0 {
		goto aX
	}
	k = 0
	s = b5
b:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cy
	ao = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ao == cy {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cB
	if k == cB {
		goto q
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		goto r
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(n)+88))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	if t != 0 {
		goto aY
	}
	cG = 0
	o = cG
	c = cG
s:
	cJ = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[25])))
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[26])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if N == 0 {
		goto aZ
	}
	cK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cK {
		d = N
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cK + 1
	d = N
af:
	if c == d {
		ar = 1
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < fI {
		goto u
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if fJ&64 == 0 {
		goto u
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < cN {
		goto ag
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if fL&64 == 0 {
		goto ag
	}
	cO = 1
	if c == d {
		O = cO
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bc == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= cP {
		goto a1
	}
	cT = 0
a2:
	ar = cT
t:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto ah
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	if t == 0 {
		goto ai
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if fU == o {
		goto ai
	}
	fV = m.Env.PyException_SetTraceback(m, t, o)
	a = m.M
ai:
	as = *(*int32)(unsafe.Add(a, uint32(n)+88))
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = t
	if as == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto x
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	if ar == at {
		A = s
		goto c
	}
	c9 = m.G1
	Fn3552(m, c9+64342, s, c9+3459)
	a = m.M
	Fn3667(m, n, b+136, b+140, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a3:
	db = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[25])))
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[27])))
	fX = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bn, fX)
	a = m.M
	if Q == 0 {
		goto a4
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dc {
		l = Q
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dc + 1
	l = Q
aj:
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = df + 1
a5:
	f1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[28])))
	if w == 0 {
		dl = e
		goto a6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dg + 1
a7:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[29])))
	G = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), w)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	if G != 0 {
		goto a8
	}
	dl = 0
a6:
	dm = 0
	bv = l
	bw = dm
	bx = 190
	by = dm
	bz = dl
am:
	R = bv
	S = 0
	T = bw
	U = bx
	V = by
	W = bz
a9:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	if V == ax {
		goto y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dW {
		goto y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dX
	if dX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if T == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if S == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	p = *(*int32)(unsafe.Add(a, uint32(d6)))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(d6))) = bA
	if p == bA {
		goto ba
	}
	gb = m.G5
	if p != gb {
		goto bb
	}
ba:
	if p == 0 {
		goto D
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto D
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	eb = 0
	Z = eb
	aa = eb
	ec = bA
bc:
	Fn3667(m, X, b+128, b+124, b+120)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto an
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	ef = *(*int32)(unsafe.Add(a, uint32(X)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = ec
	if ay == 0 {
		goto E
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto E
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	if aa == 0 {
		goto F
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ei {
		goto F
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ej
	if ej != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if Z == 0 {
		goto G
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ek {
		goto G
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = el
	if el != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		goto ao
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if gc == I {
		goto ao
	}
	gd = m.Env.PyException_SetTraceback(m, aA, I)
	a = m.M
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(X)+88))
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = aA
	if aB == 0 {
		goto H
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		goto H
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = en
	if en != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	if az == 0 {
		goto I
	}
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	if I == 0 {
		A = U
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eq {
		A = U
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = er
	if er != 0 {
		A = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = U
c:
	es = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = ah
	if aC == 0 {
		goto J
	}
	et = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aD == 0 {
		goto M
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ez {
		goto M
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA
	if eA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aE == 0 {
		goto N
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eB {
		goto N
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eC
	if eC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
N:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aF == 0 {
		goto O
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
O:
	eF = m.G1
	Fn3552(m, eF+64342, A, eF+3459)
	a = m.M
	j = 0
a:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto P
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto Q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto R
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eK {
		goto R
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eL
	if eL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ == 0 {
		goto S
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eM {
		goto S
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eN
	if eN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
S:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		ab = j
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		ab = j
		goto h
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		ab = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ab = j
	goto h
Z:
	switch l2 + -2 {
	case 0:
		bP = 1
		goto ap
	case 1:
		goto bd
	default:
		goto aJ
	}
aa:
	e4 = m.G1
	e5 = Fn3650(m, l3, l1+l2<<2, b+64, b+96, l2, aS, e4+64372)
	a = m.M
	if e5 < 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e6 != 0 {
		goto be
	}
	aW = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bI + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		ad = bJ
		goto bg
	}
	e7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[30])))
	bK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bK + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ad = ac
bg:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL != 0 {
		ae = bL
		goto bi
	}
	e8 = m.G14
	bM = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < bM {
		goto bj
	}
	e9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(e9))) = bM + 1
bj:
	bN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	ae = bN
bi:
	if 1 < uint32(l2) {
		q = ae
		ag = ad
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fa == 0 {
		eQ = l2
		goto ad
	}
	aX = l2 + 1
	if aX == 2 {
		q = ae
		ag = ad
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b+96+aX<<2)))
	if fb == 0 {
		eQ = aX
		goto ad
	}
	q = ae
	ag = ad
	goto i
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bH {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bH + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	goto aa
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	goto ab
aI:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	goto ac
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bR {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bR + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a0
	if bP == 0 {
		goto bp
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bS {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bS + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
bp:
	fc = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[30])))
	bT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bT + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	fd = m.G14
	bU = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < bU {
		goto bs
	}
	fe = m.G14
	*(*int32)(unsafe.Add(a, uint32(fe))) = bU + 1
bs:
	bV = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bV
	q = bV
	ag = af
	goto i
bd:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	bP = 0
	goto ap
aK:
	bW = J + 8549
	goto aL
aM:
	bX = 2
	goto aN
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 + 1
bu:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
bv:
	fl = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	g = a4
	ah = u
	h = fl
	goto aR
aq:
	aw = 0
	bv = aw
	bw = aw
	bx = 189
	by = aw
	bz = aw
	goto am
ar:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = dV
	goto a
aS:
	b2 = 0
	b3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b2 <= b3 {
		b4 = b3
		goto aT
	}
	k = b2
	s = 182
	goto b
j:
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		goto as
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cx
	if cx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	k = am
	s = an
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = cn
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(n)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = ah
	if al == 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cq {
		goto T
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cr
	if cr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	if g == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	if h == 0 {
		j = v
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		j = v
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		j = v
		goto a
	}
	dV = v
	goto ar
bw:
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if a9 == 0 {
		am = a6
		C = L
		an = cb
		goto j
	}
	cn = a6
	v = a9
	co = L
	goto at
aU:
	if aj == 0 {
		goto bx
	}
	fw = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, K, ai)
	a = m.M
	f = fw
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	cc = 185
	if f != 0 {
		goto bz
	}
	k = 0
	s = cc
	goto b
aV:
	ft = m.Env.PyObject_GetAttr(m, K, ai)
	a = m.M
	i = ft
	goto aW
aX:
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b6 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	L = m.Env.PyObject_VectorcallMethod(m, fv, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b7 < 1073741824 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
V:
	if L != 0 {
		goto bC
	}
	k = 0
	s = b5
	goto b
bB:
	a5 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	b9 = a5
bE:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto V
bD:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8
	goto bE
bC:
	cb = 183
	a6 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if a6 != 0 {
		goto bw
	}
	am = 0
	C = L
	an = cb
	goto j
bx:
	fx = m.Env.PyObject_GetAttr(m, K, ai)
	a = m.M
	f = fx
	goto by
bz:
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
bF:
	fy = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	fz = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	if r == 0 {
		goto bG
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ce + 1
bH:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[33])))
	a7 = m.Env.PyObject_VectorcallMethod(m, fB, b+64, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto au
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	ch = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ch {
		goto av
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ci
	if ci != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto aw
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if a7 == 0 {
		k = cj
		s = cc
		goto b
	}
	cm = 0
	ak = m.Env.PyList_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if ak != 0 {
		goto bI
	}
	k = cm
	s = 186
	goto b
bG:
	am = f
	C = f
	an = 185
	goto j
bI:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	if a8 != 0 {
		cn = ak
		v = a8
		co = a7
		goto at
	}
	am = 0
	C = ak
	an = 185
	goto j
aY:
	D = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cH + 1
bJ:
	E = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	if E == 0 {
		o = 0
		c = D
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cI {
		o = E
		c = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cI + 1
	o = E
	c = D
	goto s
aZ:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ax
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cL, fF)
	a = m.M
	if fG != 0 {
		goto bK
	}
	A = 188
	goto c
ax:
	cM = Fn3555(m, bb)
	a = m.M
	if cM != 0 {
		d = cM
		goto af
	}
	A = 188
	goto c
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
u:
	fT = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	ar = fT
	goto t
ag:
	if cN&67108864 == 0 {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= bg {
		goto bL
	}
	bm = 0
ay:
	ar = bm
	goto t
d:
	cT = O
	goto a2
a0:
	bf = c
bM:
	if bf == 0 {
		goto bN
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if cS != d {
		bf = cS
		goto bM
	}
	O = cO
	goto d
a1:
	bd = bc + 16
	be = cP + -1
bO:
	cQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	cR = base.B2i32(cQ == d)
	if cQ == d {
		O = cR
		goto d
	}
	if be != 0 {
		bd = bd + 4
		be = be + -1
		goto bO
	}
	O = cR
	goto d
bN:
	fM = m.G23
	O = base.B2i32(d == fM)
	goto d
bL:
	bh = d + 16
	cU = bg
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if c == fN {
		goto bQ
	}
	cV = cU + -1
	if cV != 0 {
		bh = bh + 4
		cU = cV
		goto bP
	}
	bi = 0
bR:
	F = *(*int32)(unsafe.Add(a, uint32(d+16+bi<<2)))
	fO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto e
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if fQ&64 == 0 {
		goto e
	}
	aq = 1
	if c == F {
		P = aq
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bj == 0 {
		goto bS
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if cW < 1 {
		goto e
	}
	bk = bj + 16
	cX = cW
bT:
	fR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fR == F {
		P = aq
		goto f
	}
	cY = cX + -1
	if cY == 0 {
		goto e
	}
	bk = bk + 4
	cX = cY
	goto bT
bQ:
	bm = 1
	goto ay
f:
	bm = P
	goto ay
bU:
	P = 0
	goto f
e:
	c0 = bi + 1
	if c0 != bg {
		bi = c0
		goto bR
	}
	goto bU
bS:
	bl = c
bV:
	if bl == 0 {
		goto bW
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	if cZ != F {
		bl = cZ
		goto bV
	}
	P = aq
	goto f
bW:
	fS = m.G23
	if F == fS {
		P = aq
		goto f
	}
	goto e
a4:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bX
	}
	fY = m.G20
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, dd, fZ)
	a = m.M
	if f0 == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	de = Fn3555(m, bn)
	a = m.M
	if de == 0 {
		goto aq
	}
	l = de
	goto aj
a8:
	f5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f6 = m.G32
	if f5 == f6 {
		goto bY
	}
	H = l
	dr = b + 68
	ds = -2147483648
	x = 0
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	f7 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[34])))
	if y == 0 {
		dC = H
		dD = G
		dE = x
		goto b0
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
b1:
	bq = m.Env.PyObject_Vectorcall(m, H, dr, ds, y)
	a = m.M
	if x == 0 {
		goto W
	}
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto W
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	dy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dy {
		goto aA
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dz
	if dz != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	if bq != 0 {
		goto b2
	}
	br = 0
	dC = br
	dD = br
	dE = br
b0:
	bv = dC
	bw = dD
	bx = 189
	by = dE
	bz = 0
	goto am
bY:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dn + 1
b3:
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
b4:
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto aC
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	H = bo
	dr = b + 64
	ds = 1
	x = bp
	goto bZ
b2:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z == 0 {
		au = 0
		R = au
		S = bq
		T = au
		U = 189
		V = au
		W = au
		goto a9
	}
	f8 = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < dF {
		goto b5
	}
	f9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f9))) = dF + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bq
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ga
	bs = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto aD
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dH
	if dH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dK {
		goto aF
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dL
	if dL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aF:
	dM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dM {
		goto aG
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dN
	if dN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(n)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = ah
	if av == 0 {
		goto X
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto Y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if h == 0 {
		j = z
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dT {
		j = z
		goto a
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dU
	if dU != 0 {
		j = z
		goto a
	}
	dV = z
	goto ar
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d9 + 1
b6:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if Y != 0 {
		goto b7
	}
	bC = 0
aH:
	Z = bC
	aa = bB
	ec = p
	goto bc
b7:
	ea = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ea {
		bC = Y
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ea + 1
	bC = Y
	goto aH
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, fE, b, fF, bo, bp, b0, fG, fH, ae, ba, fI, fJ, fK, bb, b1 int32
	var af, C, b2, bc, fL, fM, fN, b3, b4, h, b5, fO, fP, b6, b7, bd int32
	var fQ, b8, D, c, bq, ap, d, j, k, i, f, e, fR, fS, b9, aq int32
	var fT, br, ca, bs, cb, cc, bt, fU, bu, bv, cd, ce, fV, fW, fX, cf int32
	var cg, ch, q, ci, cj, ck, fY, cl, ar, as, fZ, bw, cm, f0, ag, bx int32
	var cn, f1, ah, co, cp, cq, cr, cs, z, f2, f3, by, f4, f5, ct, cu int32
	var cv, cw, be, cx, cy, f6, cz, cA, f7, f8, f9, cB, cC, cD, at, au int32
	var bf, bg, cE, cF, bz, cG, cH, l, cI, ga, gb, cJ, cK, bh, cL, gc int32
	var cM, bA, cN, cO, aZ, gd, ge, gf, gg, bB, cP, cQ, cR, gh, gi, gj int32
	var bi, cS, bC, cT, cU, cV, bD, a0, a1, cW, cX, bE, r, cY, cZ, c0 int32
	var c1, gk, bF, ai, a2, c2, gl, gm, c3, c4, c5, c6, c7, o, g, c8 int32
	var c9, da, db, dc, gn, bG, gp, a3, dd, de, gq, gr, gs, df, A, gt int32
	var gu, bH, bI, dg, dh, di, dj, aj, av, dk, dl, gv, ak, dm, n, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, gw, bJ, gx, a4 int32
	var dA, dB, gy, gz, gA, dC, w, gB, dD, gC, dE, gD, gE, al, gF, gG int32
	var bK, bL, dF, dG, dH, dI, am, dJ, dK, aw, dL, gH, an, dM, x, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, bM, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, gI, d6, gJ, d7, gK, gL, p, d8, d9, ea, eb, gM, a5 int32
	var ec, ed, ee, ax, ef, gN, bN, eg, eh, ei, gO, gP, ej, ek, el, em int32
	var bj, bO, bP, en, eo, ep, gQ, eq, bQ, s, bk, t, y, gR, gS, er int32
	var gT, bR, es, bS, et, bT, eu, bU, ev, ew, gU, gV, gW, ex, ey, a6 int32
	var u, ez, eA, eB, ay, eC, eD, eE, eF, eG, v, gX, gY, eH, bl, eI int32
	var gZ, eJ, g0, g1, g2, eK, bm, eL, eM, eN, eO, eP, eQ, eR, bV, bW int32
	var bX, eS, eT, eU, eV, eW, eX, eY, eZ, e0, g3, e1, e2, g4, g5, g6 int32
	var bY, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, E, F, G, H, I int32
	var J, K, L, N, O, P, e3, Q, R, S, T, U, V, ao, W, X int32
	var Y, Z, aa, ab, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, a7, fe int32
	var ff, aJ, aK, aL, aM, aN, aO, aP, aQ, fg, fh, fi, ac, aR, aS, aT int32
	var aU, aV, aW, aX, aY, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, ad, B, bn, fB, fC, fD, a8, a9 int32
	var g7 int64
	_, _, _, _, _ = fK, fN, gg, gj, g6
	bZ = 0
	fE = m.G0
	b = fE - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	fF = m.G1
	g7 = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	if l3 == bZ {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto b
	}
	if bo == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 20894
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 107899
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, bc+107279, b+48)
	a = m.M
b:
	fD = m.G1
	Fn5720(m, fD+20872, 132, fD+1906)
	a = m.M
	a8 = 0
	a9 = b
f:
	m.G0 = a9 + 144
	return a8
d:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+108))
	if bn == 0 {
		a8 = ad
		a9 = B
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fB {
		a8 = ad
		a9 = B
		goto f
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fC
	if fC != 0 {
		a8 = ad
		a9 = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	a8 = ad
	a9 = B
	goto f
aD:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto aE
	}
	fh = 137
aF:
	fi = m.G1
	Fn5720(m, fi+20872, fh, fi+1906)
	a = m.M
	ac = 0
	aR = ac
	aS = ac
	aT = ac
	aU = ac
	aV = ac
	aW = ac
	aX = ac
	aY = ac
Q:
	fj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if h == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if aT == 0 {
		goto o
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		goto o
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fo
	if fo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	if aV == 0 {
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto p
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	if aW == 0 {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fr {
		goto q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs
	if fs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	if aX == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aR == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if aU == 0 {
		ad = aS
		B = b
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fz {
		ad = aS
		B = b
		goto d
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fA
	if fA != 0 {
		ad = aS
		B = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ad = aS
	B = b
	goto d
aG:
	if ae == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto b
u:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto aD
	}
	b2 = m.G1
	Fn5720(m, b2+20872, 135, b2+1906)
	a = m.M
	ad = 0
	B = b
	goto d
O:
	if l2 != 1 {
		goto aC
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	af = bb
	goto u
P:
	fG = m.G1
	fH = Fn5817(m, l3, l1+l2<<2, b+112, b+108, l2, bo, fG+20894)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fH < 0 {
		goto aG
	}
	if l2 != 0 {
		af = ae
		goto u
	}
	if ae != 0 {
		af = ae
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 20894
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba + 107899
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, ba+107279, b+80)
	a = m.M
	goto b
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto P
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fO = m.G11
	if b5 == fO {
		goto aJ
	}
	fP = m.G13
	if b5 != fP {
		goto aK
	}
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
aL:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b7
	c = af
	bq = b7
aM:
	ap = 0
	d = ap
	j = ap
	k = ap
	i = ap
	f = ap
	e = ap
v:
	if bq != 0 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if fR != fS {
		goto aO
	}
	if b9 <= aq {
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fT+aq<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if ca < 1073741824 {
		cc = ca
		bt = br
		goto S
	}
	bu = aq
	bv = br
T:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu + 1
	l = bv
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ga = m.G13
	if cI == ga {
		goto aQ
	}
	gb = m.G11
	if cI != gb {
		goto aR
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cJ != 2 {
		aZ = cJ
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cL {
		cM = cK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cL + 1
	gc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = gc
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cN <= 1073741823 {
		cU = cN
		cV = bh
		bD = bA
		goto V
	}
	a0 = bh
	a1 = bA
W:
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		o = a0
		g = a1
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX == 0 {
		c5 = l
		c6 = a0
		c7 = a1
		goto X
	}
	o = a0
	g = a1
h:
	if j == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[36])))
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[37])))
	gp = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bG, gp)
	a = m.M
	if a3 == 0 {
		goto aT
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dd {
		A = a3
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd + 1
	A = a3
Y:
	gt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gu = m.G32
	if gt == gu {
		goto aU
	}
	aj = 0
	av = A
	dk = -2147483648
	dl = b + 116
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	gv = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[38])))
	if ak == 0 {
		du = aj
		dv = av
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm + 1
aX:
	n = m.Env.PyObject_Vectorcall(m, av, dl, dk, ak)
	a = m.M
	if aj == 0 {
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto Z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		goto aa
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ds
	if ds != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aa:
	if n != 0 {
		goto aY
	}
	dt = 0
	du = dt
	dv = dt
aW:
	dw = 0
	dY = du
	dZ = dv
	d0 = 139
	d1 = dw
	d2 = dw
	d3 = i
aZ:
	Q = d
	R = dY
	S = dZ
	T = 0
	U = o
	V = d0
	ao = c
	W = d1
	X = d2
	Y = g
	Z = d3
	aa = f
	ab = e
i:
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e4 {
		goto ab
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	if T == 0 {
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto A
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if R == 0 {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fa {
		goto B
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fb
	if fb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if W == 0 {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fc {
		goto C
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	if fd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	a7 = 0
	if X == a7 {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fe {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ff
	if ff != 0 {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aJ = Q
	aK = U
	aL = V
	aM = a7
	aN = Y
	aO = Z
	aP = aa
	aQ = ab
e:
	fg = m.G1
	Fn5720(m, fg+20872, aL, fg+1906)
	a = m.M
	aR = aJ
	aS = 0
	aT = aK
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	goto Q
a:
	e3 = 0
	Q = E
	R = e3
	S = e3
	T = F
	U = G
	V = H
	ao = I
	W = J
	X = K
	Y = L
	Z = N
	aa = O
	ab = P
	goto i
c:
	E = az
	F = 0
	G = aA
	H = aB
	I = aC
	J = aD
	K = aE
	L = aF
	N = aG
	O = aH
	P = aI
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	bd = m.Env.PyObject_GetIter(m, af)
	a = m.M
	if bd == 0 {
		fh = 138
		goto aF
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fQ)+112))
	if b8 != 0 {
		c = bd
		bq = b8
		goto aM
	}
	D = 0
	az = D
	aA = D
	aB = 138
	aC = bd
	aD = D
	aE = D
	aF = D
	aG = D
	aH = D
	aI = D
	goto c
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	g3 = Fn5822(m)
	a = m.M
	if g3 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eY
	e1 = m.G1
	if ai != 0 {
		goto a1
	}
	e2 = 29282
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e1 + e2
	g4 = m.G34
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, e1+56102, b+32)
	a = m.M
a0:
	bY = 0
	Q = d
	R = bY
	S = ai
	T = bY
	U = j
	V = bE
	ao = c
	W = 0
	X = bY
	Y = k
	Z = i
	aa = f
	ab = e
	goto i
ae:
	eX = 0
	az = d
	aA = o
	aB = 139
	aC = c
	aD = eX
	aE = eX
	aF = g
	aG = i
	aH = f
	aI = e
	goto c
af:
	az = d
	aA = o
	aB = eV
	aC = c
	aD = eW
	aE = 0
	aF = g
	aG = n
	aH = f
	aI = e
	goto c
ag:
	eV = 140
	eW = 0
	goto af
ah:
	E = eS
	F = eT
	G = o
	H = eU
	I = c
	J = a5
	K = 0
	L = g
	N = n
	O = x
	P = p
	goto a
D:
	E = u
	F = s
	G = o
	H = bV
	I = c
	J = bW
	K = bX
	L = g
	N = n
	O = x
	P = p
	goto a
a3:
	bV = eQ
	bW = eR
	bX = 0
	goto D
g:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a4
	}
	aJ = d
	aK = j
	aL = 153
	aM = 0
	aN = k
	aO = i
	aP = f
	aQ = e
	goto e
aN:
	cd = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cd != 0 {
		l = cd
		goto aP
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto g
	}
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = Fn5742(m, ce, fW)
	a = m.M
	if fX != 0 {
		goto a5
	}
	cf = 0
	az = d
	aA = j
	aB = 138
	aC = c
	aD = cf
	aE = cf
	aF = k
	aG = i
	aH = f
	aI = e
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
	fU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bu = fU
	bv = bt
	goto T
aO:
	if b9 <= aq {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+16+aq<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cb {
		bu = aq
		bv = bs
		goto T
	}
	cc = cb
	bt = bs
	goto S
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
a4:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = m.Env.PyDict_Size(m, h)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ck + 1
a6:
	fY = m.Env.PyDict_Size(m, h)
	a = m.M
	if cj != fY {
		cz = ci
		cA = 0
		goto a7
	}
	cl = 0
	ar = cl
	as = cl
a8:
	fZ = m.Env.PyDict_Next(m, h, b+136, b+112, b+140)
	a = m.M
	if fZ == 0 {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cm {
		ag = bw
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cm + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ag = f0
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cn {
		ah = bx
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cn + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ah = f1
bb:
	if ar == 0 {
		goto E
	}
	co = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if as == 0 {
		goto F
	}
	cq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cq {
		goto F
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cr
	if cr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	cs = 154
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		cB = ah
		cC = ag
		cD = cs
		goto bc
	}
	f2 = m.Env.PyDict_SetItem(m, z, ag, ah)
	a = m.M
	if f2 < 0 {
		at = ah
		au = ag
		bf = cs
		bg = z
		goto aj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f3 <= by {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = by + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(f4+by<<2))) = z
be:
	f6 = m.Env.PyDict_Size(m, h)
	a = m.M
	if cj == f6 {
		ar = ag
		as = ah
		goto a8
	}
	cz = ah
	cA = ag
a7:
	f7 = m.G1
	f8 = m.G6
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+49510)
	a = m.M
	cB = cz
	cC = cA
	cD = 154
bc:
	at = cB
	au = cC
	bf = cD
	bg = 0
aj:
	if au == 0 {
		goto G
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	bz = 0
	if at == bz {
		goto H
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	E = d
	F = h
	G = j
	H = bf
	I = q
	J = bz
	K = bg
	L = k
	N = i
	O = f
	P = e
	goto a
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	Fn5701(m, ar)
	a = m.M
	Fn5701(m, as)
	a = m.M
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if be != 0 {
		goto bf
	}
	aJ = d
	aK = j
	aL = 156
	aM = q
	aN = k
	aO = i
	aP = f
	aQ = e
	goto e
bd:
	f5 = m.Env.PyList_Append(m, q, z)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto al
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	if f5 == 0 {
		goto be
	}
	at = ah
	au = ag
	bf = 153
	bg = z
	goto aj
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cx + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = C
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cy + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = q
	aR = d
	aS = be
	aT = j
	aU = q
	aV = k
	aW = i
	aX = f
	aY = e
	goto Q
H:
	E = d
	F = h
	G = j
	H = bf
	I = q
	J = bz
	K = bg
	L = k
	N = i
	O = f
	P = e
	goto a
X:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	o = c6
	g = c7
	goto h
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	gk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ai != 0 {
		goto bj
	}
	eY = 0
	goto ac
an:
	cZ = 0
	E = d
	F = l
	G = j
	H = cY
	I = c
	J = cZ
	K = cZ
	L = k
	N = i
	O = f
	P = e
	goto a
aR:
	bE = 138
	r = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if r != 0 {
		goto bi
	}
	cY = bE
	goto an
V:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cU + 1
	a0 = cV
	a1 = bD
	goto W
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cS + 1
bl:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= cT {
		a0 = bi
		a1 = bC
		goto W
	}
	cU = cT
	cV = bi
	bD = bC
	goto V
U:
	if aZ < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gd = m.G1
	ge = m.G34
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+107363, b)
	a = m.M
	cY = 138
	goto an
aQ:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cO == 2 {
		goto bk
	}
	aZ = cO
	goto U
bm:
	bB = 0
	cP = 138
	if !(bB <= aZ) {
		E = d
		F = l
		G = j
		H = cP
		I = c
		J = bB
		K = 0
		L = k
		N = i
		O = f
		P = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	cQ = m.G1
	if aZ == 1 {
		goto bn
	}
	cR = 29282
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + cR
	gh = m.G34
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cQ+56102, b+16)
	a = m.M
	E = d
	F = l
	G = j
	H = cP
	I = c
	J = bB
	K = 0
	L = k
	N = i
	O = f
	P = e
	goto a
bn:
	cR = 107899
	goto bo
bj:
	a2 = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if a2 == 0 {
		eY = 1
		goto ac
	}
	c2 = 0
	gl = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gm = Fn5819(m, gl, 2)
	a = m.M
	if !(c2 <= gm) {
		Q = d
		R = a2
		S = ai
		T = 0
		U = j
		V = bE
		ao = c
		W = r
		X = c2
		Y = k
		Z = i
		aa = f
		ab = e
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		o = ai
		g = a2
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		o = ai
		g = a2
		goto h
	}
	c5 = r
	c6 = ai
	c7 = a2
	goto X
aT:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bp
	}
	gq = m.G20
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	df = Fn5723(m, bG)
	a = m.M
	if df == 0 {
		goto ae
	}
	A = df
	goto Y
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dg + 1
bq:
	dh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dh + 1
br:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	aj = bI
	av = bH
	dk = 1
	dl = b + 112
	goto aV
bs:
	if f == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	gI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[39])))
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if d7 == 0 {
		goto bt
	}
	gK = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, n, d6)
	a = m.M
	p = gK
bu:
	if p != 0 {
		goto bv
	}
	d8 = 0
	az = d
	aA = o
	aB = 145
	aC = c
	aD = d8
	aE = d8
	aF = g
	aG = n
	aH = x
	aI = e
	goto c
aY:
	if i == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dz = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[36])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[40])))
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bJ, gx)
	a = m.M
	if a4 == 0 {
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dA {
		w = a4
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dA + 1
	w = a4
ap:
	gB = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[41])))
	gC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dE == 0 {
		goto bx
	}
	gD = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, n, dD)
	a = m.M
	al = gD
by:
	if al != 0 {
		goto bz
	}
	eV = 141
	eW = w
	goto af
bw:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bA
	}
	gy = m.G20
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dB, gz)
	a = m.M
	if gA == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dC = Fn5723(m, bJ)
	a = m.M
	if dC == 0 {
		goto ag
	}
	w = dC
	goto ap
bx:
	gE = m.Env.PyObject_GetAttr(m, n, dD)
	a = m.M
	al = gE
	goto by
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gG = m.G32
	if gF == gG {
		goto bB
	}
	am = 0
	dJ = -2147483647
	dK = b + 112 | 4
	aw = w
bC:
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	gH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[42])))
	if an == 0 {
		dV = al
		dW = am
		dX = aw
		goto bD
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
bE:
	x = m.Env.PyObject_Vectorcall(m, aw, dK, dJ, an)
	a = m.M
	if am == 0 {
		goto K
	}
	dN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dN {
		goto K
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dO
	if dO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dR {
		goto ar
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dS
	if dS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dT {
		goto as
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dU
	if dU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	if x != 0 {
		goto bs
	}
	bM = 0
	dV = bM
	dW = bM
	dX = bM
bD:
	dY = dV
	dZ = dW
	d0 = 140
	d1 = dX
	d2 = 0
	d3 = n
	goto aZ
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dF + 1
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dG {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dG + 1
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	am = bL
	dJ = 2
	dK = b + 112
	aw = bK
	goto bC
bt:
	gL = m.Env.PyObject_GetAttr(m, n, d6)
	a = m.M
	p = gL
	goto bu
bv:
	if e == 0 {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	eb = 0
	gM = m.Env.PyDict_SetItem(m, C, p, x)
	a = m.M
	if eb <= gM {
		goto bH
	}
	bO = 146
	bP = eb
au:
	en = bO
	eo = bP
	ep = 0
bI:
	az = d
	aA = o
	aB = en
	aC = c
	aD = eo
	aE = ep
	aF = g
	aG = n
	aH = x
	aI = p
	goto c
M:
	t = d
	y = bQ
j:
	if bk != 0 {
		goto bJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gS = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gR != gS {
		goto bK
	}
	if er <= y {
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(gT+y<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(bR)))
	if es < 1073741824 {
		bT = bR
		eu = es
		goto av
	}
	bU = bR
aw:
	a6 = y + 1
	u = bU
bL:
	if t == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	eB = 151
	ay = Fn5833(m, h, p)
	a = m.M
	if ay == 0 {
		eQ = eB
		eR = a5
		goto ax
	}
	eC = 0
	eD = m.Env.PySequence_Contains(m, ay, u)
	a = m.M
	if eC <= eD {
		goto bM
	}
	bV = eB
	bW = ay
	bX = eC
	goto D
bN:
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	if eq == 0 {
		eS = d
		eT = bj
		eU = em
		goto ah
	}
	bQ = -1
	s = bj
	bk = eq
	goto M
bH:
	a5 = 0
	ec = m.Env.PyDict_Contains(m, h, p)
	a = m.M
	if !(a5 <= ec) {
		bO = 148
		bP = a5
		goto au
	}
	if ec != 0 {
		goto l
	}
	ed = 149
	ee = 0
	ax = m.Env.PyList_New(m, ee)
	a = m.M
	if ax != 0 {
		goto bO
	}
	en = ed
	eo = 0
	ep = ee
	goto bI
l:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gO = m.G11
	if ei == gO {
		goto bP
	}
	gP = m.G13
	if ei != gP {
		goto bQ
	}
bP:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		bQ = ej
		s = g
		bk = ej
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ek + 1
	el = 0
	bQ = el
	s = g
	bk = el
	goto M
bO:
	ef = 0
	gN = m.Env.PyDict_SetItem(m, h, p, ax)
	a = m.M
	if !(ef <= gN) {
		bN = 0
		Q = d
		R = bN
		S = ef
		T = ax
		U = o
		V = ed
		ao = c
		W = bN
		X = bN
		Y = g
		Z = n
		aa = x
		ab = p
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bQ:
	em = 150
	bj = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bj != 0 {
		goto bN
	}
	bO = em
	bP = a5
	goto au
k:
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		d = t
		j = o
		k = g
		i = n
		f = x
		e = p
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		d = t
		j = o
		k = g
		i = n
		f = x
		e = p
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = t
	j = o
	k = g
	i = n
	f = x
	e = p
	goto v
bJ:
	ev = m.T0[bk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ev != 0 {
		a6 = y
		u = ev
		goto bL
	}
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto k
	}
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = Fn5742(m, ew, gV)
	a = m.M
	if gW != 0 {
		goto bR
	}
	eS = t
	eT = s
	eU = 150
	goto ah
av:
	*(*int32)(unsafe.Add(a, uint32(bT))) = eu + 1
	bU = bT
	goto aw
bK:
	if er <= y {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+16+y<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < et {
		bU = bS
		goto aw
	}
	bT = bS
	eu = et
	goto av
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ax:
	goto a3
bM:
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	if eD != 0 {
		t = u
		y = a6
		goto j
	}
	eG = 152
	v = Fn5833(m, h, p)
	a = m.M
	if v == 0 {
		eQ = eG
		eR = 0
		goto ax
	}
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G11
	if gX != gY {
		goto bS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eH <= bl {
		goto az
	}
	if bl <= eH>>1 {
		goto az
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eI + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bl + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bl<<2))) = u
m:
	eO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eO {
		t = u
		y = a6
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eP
	if eP != 0 {
		t = u
		y = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = u
	y = a6
	goto j
bU:
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto m
aA:
	bV = eG
	bW = v
	bX = eL
	goto D
bS:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	eK = 0
	bm = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483646), eK)
	a = m.M
	if bm != 0 {
		goto bU
	}
	eL = eK
	goto aA
az:
	eJ = 0
	g0 = m.Env.PyList_Append(m, v, u)
	a = m.M
	if g0 < eJ {
		eL = eJ
		goto aA
	}
	goto m
a1:
	e2 = 107899
	goto a2
}
func Fn7443(m *base.Module, l0 int32) int32 {
	a := m.M
	var eL, b, eM, bv, eN, eO, eP, bw, bx, aA, aY, by, bz, bA, bB, bC int32
	var bD, aZ, eQ, eR, eS, eT, a0, bE, a1, bF, eU, bG, a2, eV, bH, eW int32
	var bI, bJ, bK, bL, bM, bN, bO, a3, j, ae, bP, bQ, a4, eX, eY, U int32
	var aB, D, eZ, e0, bR, bS, e1, bT, bU, a5, af, e2, e3, a6, aC, a7 int32
	var a8, aD, aE, a9, aF, ba, bb, e4, e5, bV, bW, aG, e6, aH, bX, bY int32
	var e7, bZ, b0, e8, bc, b1, e9, b2, fa, b3, b4, b5, bd, fb, fc, fd int32
	var b6, fe, b7, ag, b8, b9, ca, cb, ff, fg, cc, fh, fi, be, fj, cd int32
	var ce, cf, cg, ch, fk, fl, fm, bf, fn, fo, fp, fq, bg, fr, fs, ci int32
	var ft, fu, v, bh, fv, fw, fx, fy, cj, fz, fA, E, ck, fB, cl, V int32
	var cm, fC, fD, fE, cn, co, cp, cq, cr, fF, F, fG, G, cs, fH, ct int32
	var W, cu, fI, fJ, fK, cv, cw, cx, cy, cz, fL, fM, H, cA, fN, fO int32
	var X, cB, cC, fP, fQ, fR, cD, cE, cF, cG, cH, fS, fT, I, cI, fU int32
	var cJ, Y, cK, fV, fW, fX, cL, cM, cN, cO, cP, fY, fZ, J, cQ, f0 int32
	var cR, Z, cS, f1, f2, f3, cT, cU, cV, cW, cX, f4, f5, K, cY, f6 int32
	var cZ, aa, c0, f7, f8, f9, c1, c2, c3, c4, c5, ga, gb, L, c6, gc int32
	var c7, ab, c8, gd, ge, gf, c9, da, db, dc, gg, gh, ac, dd, de, g int32
	var bi, df, dg, dh, f, di, dj, dk, h, bj, aI, bk, dl, gi, gj, e int32
	var dm, gk, gl, dn, do, i, dp, dq, gm, gn, gp, gq, dr, gr, gs, gt int32
	var gu, bl, gv, gw, gx, gy, k, ds, dt, gz, gA, gB, du, dv, gC, gD int32
	var gE, dw, dx, gF, gG, gH, dy, dz, gI, gJ, gK, bm, ah, gL, gM, gN int32
	var gO, o, gP, dA, dB, dC, dD, dE, dF, gQ, gR, gS, dG, gT, gU, dH int32
	var dI, dJ, dK, C, dL, dM, dN, gV, gW, gX, bn, ai, gY, gZ, g0, g1 int32
	var w, g2, aj, g3, g4, g5, dO, g6, g7, dP, dQ, dR, dS, dT, dU, l int32
	var dV, dW, dX, g8, g9, ha, bo, dY, hb, hc, hd, ak, he, hf, hg, hh int32
	var x, hi, al, hj, hk, hl, dZ, hm, hn, d0, d1, d2, d3, ho, hp, N int32
	var d4, hq, d5, d6, hr, hs, ht, d7, d8, d9, ea, eb, ec, ed, ee, ad int32
	var ef, eg, hu, hv, hw, eh, ei, ej, aJ, aK, ek, am, an, ao, O, P int32
	var el, y, z, A, B, em, ap, aq, ar, as, at, au, p, q, n, r int32
	var s, t, u, en, eo, aL, aM, aN, aO, aP, aQ, ep, eq, av, aw, ax int32
	var ay, az, aR, aS, aT, aU, aV, er, es, Q, R, S, T, et, eu, ev int32
	var ew, aW, ex, ey, ez, bp, bq, eA, eB, hx, hy, hz, br, bs, eC, eD int32
	var eE, eF, c, d, hA, eG, hB, hC, bt, eH, aX, hD, eI, eJ, hE, hF int32
	var hG, hH, hI, hJ, eK, bu int32
	_, _, _, _, _ = eU, gP, g2, hi, hq
	eL = m.G0
	b = eL - 256
	m.G0 = b
	eM = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[44])))
	if bv == 0 {
		goto ac
	}
	if bv != l0 {
		goto ad
	}
	bu = 0
s:
	m.G0 = b + 256
	return bu
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw + 1
ae:
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[44]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[45]))) = aA
	aY = 0
	if aA != 0 {
		goto af
	}
	c = aY
	d = 1
a:
	hA = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[44])))
	if eG == 0 {
		goto ag
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[45])))
	if c^1|base.B2i32(hC == 0) != 0 {
		aX = eG
		goto ah
	}
	bt = m.G1
	Fn7457(m, bt+52602, d, bt+2538)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[44])))
	if eH == 0 {
		goto e
	}
	aX = eH
ah:
	hD = m.G1
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[44]))) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto e
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
e:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[44])))
	if hJ != 0 {
		goto ai
	}
	eK = -1
aj:
	bu = eK
	goto s
ad:
	eN = m.G1
	eO = m.G6
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	m.Env.PyErr_SetString(m, eP, eN+104875)
	a = m.M
	bu = -1
	goto s
af:
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < by {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = by + 1
ak:
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[46]))) = bA
	if bA == 0 {
		c = aY
		d = 1
		goto a
	}
	bB = m.G1
	bC = m.Env.PyImport_AddModuleRef(m, bB+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47]))) = bC
	if bC == 0 {
		c = aY
		d = 1
		goto a
	}
	bD = 0
	aZ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[44])))
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[46])))
	eS = m.Env.PyObject_SetAttrString(m, eQ, aZ+89047, eR)
	a = m.M
	if !(bD <= eS) {
		c = bD
		d = 1
		goto a
	}
	eT = m.G7
	a0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if a0&-65536 == 51314688 {
		goto al
	}
	bE = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(a0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(a0)>>(uint(bE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1 + 52607
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 58501
	bF = b + 48
	eU = m.Env.PyOS_snprintf(m, bF, int32(200), a1+80033, b+bE)
	a = m.M
	bG = 1
	a2 = 0
	eV = m.Env.PyErr_WarnEx(m, a2, bF, bG)
	a = m.M
	if eV < a2 {
		c = a2
		d = bG
		goto a
	}
al:
	bH = 0
	eW = m.G1
	bI = m.Env.PyTuple_New(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[48]))) = bI
	if bI == 0 {
		c = bH
		d = 1
		goto a
	}
	bJ = 0
	bK = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, bK+107899, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49]))) = bL
	if bL == 0 {
		c = bJ
		d = 1
		goto a
	}
	bM = 0
	bN = m.G1
	bO = m.Env.PyUnicode_FromStringAndSize(m, bN+107899, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[50]))) = bO
	if bO == 0 {
		c = bM
		d = 1
		goto a
	}
	a3 = 0
	j = m.Env.PyBytes_FromStringAndSize(m, a3, int32(2544))
	a = m.M
	if j == a3 {
		c = a3
		d = 1
		goto a
	}
	ae = j + 16
	bP = 0
	bQ = bP
	a4 = bP
am:
	eX = m.G1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+431984+a4))))
	U = bQ
	aB = eY | 65280
	D = a4 + 1
an:
	if aB&1 == 0 {
		goto ao
	}
	eZ = m.G1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+431984+D))))
	*(*uint8)(unsafe.Add(a, uint32(ae+U))) = uint8(e0)
	bR = 1
	aD = U + bR
	aE = D + bR
ap:
	if 2544 <= uint32(aD) {
		goto aq
	}
	if aB&512 == 0 {
		bQ = aD
		a4 = aE
		goto am
	}
	U = aD
	aB = int32(uint32(aB) >> 1)
	D = aE
	goto an
aq:
	if aE != 1489 {
		goto ar
	}
	a9 = 0
	aF = a9
	ba = a9
	bb = a9
as:
	e4 = m.G1
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(e4+431664+aF))))
	bV = e5 & 1023
	bW = 0
	aG = m.Env.PyUnicode_DecodeUTF8(m, ae+ba, bV, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	if aG == bW {
		aH = aG
		goto t
	}
	if uint32(bb) < 15 {
		aH = aG
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aH = e6
t:
	if aH != 0 {
		goto at
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto l
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	c = 0
	d = 1
	goto a
ao:
	bS = D + 2
	e1 = m.G1
	bT = e1 + 431984 + D
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	a5 = bU & 255
	af = int32(*(*uint8)(unsafe.Add(a, uint32(bT+1))))
	if bU <= -1 {
		goto au
	}
	a6 = bS
	aC = af
	a7 = a5
u:
	a8 = aC + 3
	if a8 == 0 {
		goto av
	}
	base.MemoryCopy(m, ae+U, ae+(U-(a7+aC))+-3, a8)
av:
	aD = a8 + U
	aE = a6
	goto ap
au:
	if !(base.I32_extend8_s(af) < 0) {
		a6 = bS
		aC = af & 31
		a7 = af<<2&384 + a5
		goto u
	}
	e2 = m.G1
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+431984+D+2))))
	a6 = D + 3
	aC = e3
	a7 = af<<7&16256 + a5
	goto u
v:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = eE
	d = eF
	goto a
ar:
	hx = m.G1
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+78537)
	a = m.M
	br = 0
	bs = 1
	eC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eC {
		c = br
		d = bs
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eD
	if eD != 0 {
		c = br
		d = bs
		goto a
	}
	eE = br
	eF = bs
	goto v
aw:
	e8 = m.G1
	bc = ae + bZ
	b1 = m.Env.PyBytes_FromStringAndSize(m, bc, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[51]))) = b1
	if b1 == 0 {
		goto m
	}
	e9 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, bc+72, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[52]))) = b2
	if b2 == 0 {
		goto m
	}
	fa = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, bc+102, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[53]))) = b3
	if b3 == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bd = 112
ax:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb+978388+bd)))
	fd = m.Env.PyObject_Hash(m, fc)
	a = m.M
	if fd == -1 {
		goto l
	}
	b6 = bd + 4
	if b6 != 432 {
		bd = b6
		goto ax
	}
	fe = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = fe
	b7 = 1
	ag = m.Env.PyTuple_Pack(m, b7, b)
	a = m.M
	if ag == 0 {
		goto ay
	}
	b8 = m.G1
	b9 = Fn7444(m, 0, b8+830624, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[54]))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		cc = b9
		goto az
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[54])))
	cc = fg
az:
	if cc != 0 {
		goto x
	}
ay:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto x
	}
	c = 1
	d = b7
	goto a
at:
	e7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e7+978388+aF+112))) = aH
	bZ = ba + bV
	b0 = bb + 1
	if b0 != 77 {
		aF = aF + 4
		ba = bZ
		bb = b0
		goto as
	}
	goto aw
m:
	bp = 0
	bq = 1
	eA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eA {
		c = bp
		d = bq
		goto a
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eB
	if eB == 0 {
		eE = bp
		eF = bq
		goto v
	}
	c = bp
	d = bq
	goto a
x:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi != 0 {
		goto b
	}
	be = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[54])))
	cd = 0
	ce = Fn7444(m, fj, be+830712, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[55]))) = ce
	if ce == cd {
		goto aB
	}
	cf = m.G1
	cg = 0
	ch = Fn7444(m, cg, cf+830732, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[56]))) = ch
	if ch != 0 {
		goto aC
	}
aB:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk != 0 {
		goto b
	}
aC:
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[57])))
	if fm == 0 {
		goto aD
	}
	bf = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[58])))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[59])))
	fq = m.Env.PyObject_SetAttr(m, fn, fo, fp)
	a = m.M
	if fq < 0 {
		goto b
	}
aD:
	bg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bg == 0 {
		goto b
	}
	fr = m.G1
	fs = m.Env.PyDict_GetItemString(m, bg, fr+52607)
	a = m.M
	if fs != 0 {
		goto aE
	}
	ci = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[44])))
	fu = m.Env.PyDict_SetItemString(m, bg, ci+52607, ft)
	a = m.M
	if fu < 0 {
		goto b
	}
aE:
	v = m.G1
	bh = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63]))) = v + 978804
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64]))) = v + 978748
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))) = v + 978728
	fv = Fn7445(m)
	a = m.M
	if fv < 0 {
		goto b
	}
	fw = Fn7446(m)
	a = m.M
	if fw < 0 {
		goto b
	}
	fx = Fn7447(m)
	a = m.M
	if fx < 0 {
		goto b
	}
	fy = Fn7448(m)
	a = m.M
	if fy < 0 {
		goto b
	}
	cj = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[67])))
	E = Fn7449(m, fA, b+48)
	a = m.M
	if E == 0 {
		goto b
	}
	ck = 1
	fB = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[66])))
	V = Fn7450(m, E, cl)
	a = m.M
	if V == 0 {
		O = ck
		P = E
		goto f
	}
	cm = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[45])))
	fE = m.Env.PyDict_SetItem(m, fD, cl, V)
	a = m.M
	if fE < cm {
		y = ck
		z = E
		A = cm
		B = V
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	F = 1
	fG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[69])))
	G = Fn7449(m, fG, b+48)
	a = m.M
	if G != 0 {
		goto aF
	}
	c = F
	d = 3
	goto a
b:
	ez = 1
	c = ez
	d = ez
	goto a
i:
	if S == 0 {
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < et {
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	if eu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ev {
		goto o
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ew
	if ew != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aW = 1
	if T == 0 {
		c = aW
		d = R
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		c = aW
		d = R
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		c = aW
		d = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = aW
	d = R
	goto a
A:
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		Q = aR
		R = aS
		S = aU
		T = aV
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		Q = aR
		R = aS
		S = aU
		T = aV
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	Q = aR
	R = aS
	S = aU
	T = aV
	goto i
j:
	if ax == 0 {
		Q = av
		R = aw
		S = ay
		T = az
		goto i
	}
	aR = av
	aS = aw
	aT = ax
	aU = ay
	aV = az
	goto A
B:
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ep {
		av = aL
		aw = aM
		ax = aN
		ay = aP
		az = aQ
		goto j
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eq
	if eq != 0 {
		av = aL
		aw = aM
		ax = aN
		ay = aP
		az = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	av = aL
	aw = aM
	ax = aN
	ay = aP
	az = aQ
	goto j
d:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto C
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if s == 0 {
		av = p
		aw = q
		ax = r
		ay = t
		az = u
		goto j
	}
	aL = p
	aM = q
	aN = r
	aO = s
	aP = t
	aQ = u
	goto B
g:
	p = ap
	q = aq
	n = ar
	r = as
	s = at
	t = au
	u = 0
	goto d
c:
	em = 0
	ap = em
	aq = y
	ar = z
	as = A
	at = B
	au = em
	goto g
f:
	el = 0
	y = O
	z = P
	A = el
	B = el
	goto c
aF:
	cs = 3
	fH = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[68])))
	W = Fn7450(m, G, ct)
	a = m.M
	if W == 0 {
		O = cs
		P = G
		goto f
	}
	cu = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[45])))
	fK = m.Env.PyDict_SetItem(m, fJ, ct, W)
	a = m.M
	if fK < cu {
		y = cs
		z = G
		A = cu
		B = W
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cx {
		goto E
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cy
	if cy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	cz = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[71])))
	H = Fn7449(m, fM, b+48)
	a = m.M
	if H == 0 {
		c = F
		d = 4
		goto a
	}
	cA = 4
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[70])))
	X = Fn7450(m, H, fO)
	a = m.M
	if X == 0 {
		O = cA
		P = H
		goto f
	}
	cB = 0
	cC = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[45])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[72])))
	fR = m.Env.PyDict_SetItem(m, fP, fQ, X)
	a = m.M
	if fR < cB {
		y = cA
		z = H
		A = cB
		B = X
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto G
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	cH = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	I = Fn7449(m, fT, b+48)
	a = m.M
	if I == 0 {
		c = F
		d = 5
		goto a
	}
	cI = 5
	fU = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[73])))
	Y = Fn7450(m, I, cJ)
	a = m.M
	if Y == 0 {
		O = cI
		P = I
		goto f
	}
	cK = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[45])))
	fX = m.Env.PyDict_SetItem(m, fW, cJ, Y)
	a = m.M
	if fX < cK {
		y = cI
		z = I
		A = cK
		B = Y
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	cP = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[76])))
	J = Fn7449(m, fZ, b+48)
	a = m.M
	if J == 0 {
		c = F
		d = 6
		goto a
	}
	cQ = 6
	f0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[75])))
	Z = Fn7450(m, J, cR)
	a = m.M
	if Z == 0 {
		O = cQ
		P = J
		goto f
	}
	cS = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[45])))
	f3 = m.Env.PyDict_SetItem(m, f2, cR, Z)
	a = m.M
	if f3 < cS {
		y = cQ
		z = J
		A = cS
		B = Z
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	cX = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[78])))
	K = Fn7449(m, f5, b+48)
	a = m.M
	if K == 0 {
		c = F
		d = 7
		goto a
	}
	cY = 7
	f6 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[77])))
	aa = Fn7450(m, K, cZ)
	a = m.M
	if aa == 0 {
		O = cY
		P = K
		goto f
	}
	c0 = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[45])))
	f9 = m.Env.PyDict_SetItem(m, f8, cZ, aa)
	a = m.M
	if f9 < c0 {
		y = cY
		z = K
		A = c0
		B = aa
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		goto L
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c2
	if c2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	c5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[80])))
	L = Fn7449(m, gb, b+48)
	a = m.M
	if L == 0 {
		c = F
		d = 8
		goto a
	}
	c6 = 8
	gc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[79])))
	ab = Fn7450(m, L, c7)
	a = m.M
	if ab == 0 {
		O = c6
		P = L
		goto f
	}
	c8 = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[45])))
	gf = m.Env.PyDict_SetItem(m, ge, c7, ab)
	a = m.M
	if gf < c8 {
		y = c6
		z = L
		A = c8
		B = ab
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c9 {
		goto N
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = da
	if da != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto O
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[73])))
	ac = Fn7451(m, gh)
	a = m.M
	if ac == 0 {
		c = F
		d = 11
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	dd = 11
	de = 0
	g = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if g == 0 {
		bi = 0
		ap = bi
		aq = dd
		ar = ac
		as = bi
		at = bi
		au = de
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dh + 1
aG:
	f = Fn7452(m, g)
	a = m.M
	if f == 0 {
		di = 0
		ap = di
		aq = dd
		ar = g
		as = di
		at = g
		au = de
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto Q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	h = Fn7453(m, f)
	a = m.M
	if h == 0 {
		bj = 0
		aL = bj
		aM = 11
		aN = f
		aO = g
		aP = bj
		aQ = bj
		goto B
	}
	aI = 11
	bk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[70])))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[81])))
	gj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[82])))
	e = Fn7454(m, h, f, dl, dl, gi, gj)
	a = m.M
	if e == 0 {
		y = aI
		z = h
		A = f
		B = g
		goto c
	}
	if f == g {
		goto aH
	}
	dm = 0
	gk = m.G1
	gl = m.Env.PyDict_SetItemString(m, e, gk+89379, g)
	a = m.M
	if gl < dm {
		ap = dm
		aq = aI
		ar = h
		as = f
		at = g
		au = e
		goto g
	}
aH:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto R
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aI
	}
	dp = 0
	an = dp
	ao = dp
k:
	p = an
	q = 22
	n = h
	r = f
	s = ao
	t = e
	u = 0
	goto d
aI:
	dq = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[83])))
	gp = m.G5
	gq = m.Env.PyDict_SetItem(m, i, gn, gp)
	a = m.M
	if gq < dq {
		an = dq
		ao = i
		goto k
	}
	dr = 0
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[84])))
	gt = m.G5
	gu = m.Env.PyDict_SetItem(m, i, gs, gt)
	a = m.M
	if gu < dr {
		an = dr
		ao = i
		goto k
	}
	bl = 0
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[85])))
	gx = m.G26
	gy = m.Env.PyDict_SetItem(m, i, gw, gx)
	a = m.M
	if gy < bl {
		an = bl
		ao = i
		goto k
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		an = bl
		ao = i
		goto k
	}
	ds = 0
	dt = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[86])))
	gA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[87])))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < ds {
		am = ds
		goto h
	}
	du = 0
	dv = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[83])))
	gD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[88])))
	gE = m.Env.PyDict_SetItem(m, k, gC, gD)
	a = m.M
	if gE < du {
		am = du
		goto h
	}
	dw = 0
	dx = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[84])))
	gG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[89])))
	gH = m.Env.PyDict_SetItem(m, k, gF, gG)
	a = m.M
	if gH < dw {
		am = dw
		goto h
	}
	dy = 0
	dz = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[85])))
	gJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[90])))
	gK = m.Env.PyDict_SetItem(m, k, gI, gJ)
	a = m.M
	if gK < dy {
		am = dy
		goto h
	}
	bm = 0
	ah = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[91])))
	gM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[81])))
	gN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[45])))
	gO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	o = Fn7455(m, ah+830576, bm, gL, gM, gN, gO)
	a = m.M
	if o == bm {
		am = bm
		goto h
	}
	gP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = i
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dA + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dB + 1
aK:
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto S
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto T
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gR = m.G9
	gS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[93])))
	if gQ != gR {
		goto aL
	}
	gT = m.Env.PyDict_SetItem(m, e, dG, o)
	a = m.M
	dH = gT
aM:
	dI = 0
	if dI <= dH {
		goto aN
	}
	p = 0
	q = 22
	n = h
	r = f
	s = dI
	t = e
	u = o
	goto d
h:
	p = k
	q = 22
	n = h
	r = f
	s = i
	t = e
	u = am
	goto d
aL:
	gU = m.Env.PyObject_SetItem(m, e, dG, o)
	a = m.M
	dH = gU
	goto aM
aN:
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto aO
	}
	dL = 0
	dR = dL
	dS = dL
aP:
	p = dR
	q = 80
	n = h
	r = f
	s = dS
	t = e
	u = 0
	goto d
V:
	p = 0
	q = 80
	n = h
	r = f
	s = ek
	t = e
	u = C
	goto d
aQ:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto W
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aR
	}
	dV = 0
	aJ = dV
	aK = dV
p:
	p = aJ
	q = 87
	n = h
	r = f
	s = aK
	t = e
	u = 0
	goto d
aO:
	dM = 0
	dN = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[94])))
	gW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[75])))
	gX = m.Env.PyDict_SetItem(m, C, gV, gW)
	a = m.M
	if gX < dM {
		ek = dM
		goto V
	}
	bn = 0
	ai = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[95])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[81])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[96])))
	w = Fn7455(m, ai+830592, bn, gY, gZ, g0, g1)
	a = m.M
	if w == bn {
		ek = bn
		goto V
	}
	g2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj + 1
	if aj == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g4 = m.G9
	g5 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[97])))
	if g3 != g4 {
		goto aS
	}
	g6 = m.Env.PyDict_SetItem(m, e, dO, w)
	a = m.M
	dP = g6
aT:
	dQ = 0
	if dQ <= dP {
		goto aQ
	}
	dR = w
	dS = dQ
	goto aP
aS:
	g7 = m.Env.PyObject_SetItem(m, e, dO, w)
	a = m.M
	dP = g7
	goto aT
aR:
	dW = 0
	dX = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[98])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[77])))
	ha = m.Env.PyDict_SetItem(m, l, g8, g9)
	a = m.M
	if ha < dW {
		aJ = l
		aK = dW
		goto p
	}
	bo = 0
	dY = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[94])))
	hc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[99])))
	hd = m.Env.PyDict_SetItem(m, l, hb, hc)
	a = m.M
	if hd < bo {
		aJ = l
		aK = bo
		goto p
	}
	ak = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[100])))
	hf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[81])))
	hg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[45])))
	hh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[101])))
	x = Fn7455(m, ak+830608, 8, he, hf, hg, hh)
	a = m.M
	if x == 0 {
		aJ = l
		aK = bo
		goto p
	}
	hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = l
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	if al == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	hj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hk = m.G9
	hl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[102])))
	if hj != hk {
		goto aU
	}
	hm = m.Env.PyDict_SetItem(m, e, dZ, x)
	a = m.M
	d0 = hm
aV:
	d1 = 0
	if d1 <= d0 {
		goto aW
	}
	p = 0
	q = 87
	n = h
	r = f
	s = d1
	t = e
	u = x
	goto d
aU:
	hn = m.Env.PyObject_SetItem(m, e, dZ, x)
	a = m.M
	d0 = hn
	goto aV
aW:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[70])))
	N = Fn7456(m, h, hp, f, e)
	a = m.M
	if N == 0 {
		d4 = 0
		ap = d4
		aq = aI
		ar = h
		as = f
		at = d4
		au = e
		goto g
	}
	hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	d5 = 0
	d6 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[45])))
	hs = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70])))
	ht = m.Env.PyDict_SetItem(m, hr, hs, N)
	a = m.M
	if !(d5 <= ht) {
		p = 0
		q = aI
		n = h
		r = f
		s = d5
		t = e
		u = N
		goto d
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d7 {
		goto Y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto Z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	eb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eb {
		goto aa
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ec
	if ec != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ed {
		goto ab
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ee
	if ee != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		goto b
	}
	ef = 0
	eg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[45])))
	hv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[103])))
	hw = m.Env.PyDict_SetItem(m, hu, hv, ad)
	a = m.M
	if !(ef <= hw) {
		eh = 0
		aR = eh
		aS = 1
		aT = ad
		aU = eh
		aV = ef
		goto A
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ei {
		goto e
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ej
	if ej != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
ag:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE != 0 {
		goto e
	}
	hF = m.G1
	hG = m.G3
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetString(m, hH, hF+52602)
	a = m.M
	goto e
ai:
	eK = 0
	goto aj
}
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ge, b, cs, gf, bA, ct, bU, cu, bV, cv, gg, gh, bW, cw, bX, cx int32
	var bB, gi, gj, gk, gl, gm, cy, bY, bZ, cz, gn, cA, cB, b0, al, am int32
	var gp, gq, gr, gs, cC, gt, cD, an, ao, gu, cE, gv, gw, g, cF, gx int32
	var cG, gy, cH, gz, gA, s, t, gB, cI, gC, cJ, gD, gE, h, aS, gF int32
	var cK, gG, cL, gH, gI, d, bC, cM, gJ, b1, gK, aT, cN, cO, gL, gM int32
	var gN, cP, w, gO, cQ, gP, cR, gQ, gR, x, cS, cT, cU, gS, gT, b2 int32
	var b3, cV, cW, cX, cY, cZ, ap, aU, c0, c, c1, c2, c3, c4, aq, gU int32
	var c5, c6, gV, gW, gX, gY, c7, gZ, c8, c9, b4, e, da, g0, b5, g1 int32
	var aV, db, dc, g2, g3, g4, dd, y, g5, de, g6, df, g7, g8, j, dg int32
	var dh, di, dj, R, dk, dl, dm, dn, do, ar, as, dp, dq, dr, ds, dt int32
	var aW, bD, g9, ha, b6, b7, du, dv, dw, dx, aX, at, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, b8, dJ, au, dK, S, dL, dM, dN, dO int32
	var av, i, dP, dQ, dR, dS, dT, dU, hb, b9, hc, aY, dV, dW, hd, he int32
	var hf, dX, z, hg, dY, hh, dZ, hi, hj, A, d0, d1, hk, hl, ca, cb int32
	var d2, d3, d4, d5, aw, aZ, d6, d7, f, d8, d9, ea, eb, hm, ec, ed int32
	var hn, ho, hp, hq, hr, ee, cc, ef, hs, cd, ht, a0, eg, eh, hu, hv int32
	var hw, ei, B, hx, ej, hy, ek, hz, hA, u, ce, el, em, en, a1, hB int32
	var hC, cf, cg, eo, ep, eq, er, a2, ax, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, hD, ch, hE, a3, eC, eD, hF, hG, hH, eE, C, hI, eF int32
	var hJ, eG, hK, hL, k, eH, eI, eJ, eK, T, eL, ay, eM, a4, eN, eO int32
	var hM, hN, ci, cj, eP, eQ, eR, eS, az, eT, eU, a5, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, ck, cl, cm, cn, co int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, cp, fj, fk, fl, fm, cq, l int32
	var n, o, p, q, r, fn, aA, aB, aC, aD, aE, aF, fo, bE, fp, v int32
	var D, E, F, G, H, I, J, K, L, N, O, P, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, fG, fH, bi, bj, bk, bl, bm, U, bn, bo, V, bp int32
	var bq, fI, fJ, fK, fL, bF, bG, bH, bI, bJ, bK, bL, bM, bN, fM, fN int32
	var br, bs, bt, bu, bv, bO, bw, bx, fO, cr, W, X, Y, Z, aa, ab int32
	var ac, ad, fP, fQ, ae, af, ag, ah, ai, aj, ak, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, Q, bP, f5, f6, bQ, f7, f8 int32
	var by, bR, hO, hP, hQ, bS, f9, ga, bT, gb, gc, gd, bz int32
	var hR int64
	var hS, hT float64
	_, _ = gk, hQ
	ge = m.G0
	b = ge - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	hR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	if l3 == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto d
	}
	if bA == 0 {
		goto H
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto I
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 79516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + 29282
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bB+107279, b)
	a = m.M
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT == 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gb {
		goto l
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gc
	if gc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
l:
	gd = m.G1
	Fn8677(m, gd+79497, 794, gd+1614)
	a = m.M
	bz = 0
f:
	m.G0 = b + 80
	return bz
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 79516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR + 29282
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, bR+107279, b+32)
	a = m.M
	goto d
aB:
	by = al + 2
	goto b
aC:
	by = al + 3
	goto b
g:
	gt = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[106])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cE == 0 {
		goto aD
	}
	gv = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, ao, cD)
	a = m.M
	g = gv
aE:
	if g != 0 {
		goto aF
	}
	cF = m.G1
	Fn8677(m, cF+79497, 796, cF+1614)
	a = m.M
	Q = 0
h:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		bz = Q
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f7 {
		bz = Q
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f8
	if f8 != 0 {
		bz = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bz = Q
	goto f
J:
	cy = (2 - l2) & 3
	if cy == 0 {
		b0 = l2
		goto aG
	}
	bY = l2
	bZ = b + 56 + l2<<2
	cz = cy
aH:
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gn == 0 {
		by = bY
		goto b
	}
	cA = bY + 1
	cB = cz + -1
	if cB != 0 {
		bY = cA
		bZ = bZ + 4
		cz = cB
		goto aH
	}
	b0 = cA
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	al = b0
	am = b + 56 + b0<<2
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if gp == 0 {
		by = al
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if gq != 0 {
		goto aJ
	}
	by = al + 1
	goto b
ay:
	gl = m.G1
	gm = Fn8778(m, l3, ct, b+64, b+56, l2, bA, gl+79516)
	a = m.M
	if gm < 0 {
		goto d
	}
	goto J
H:
	if l2 != 2 {
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cw + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	goto g
I:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	gg = m.G1
	gh = Fn8778(m, l3, ct, b+64, b+56, l2, bA, gg+79516)
	a = m.M
	if gh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto J
az:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	goto I
aJ:
	gr = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if gr == 0 {
		goto aB
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if gs == 0 {
		goto aC
	}
	cC = al + 4
	if cC != 2 {
		al = cC
		am = am + 16
		goto aI
	}
	goto g
aD:
	gw = m.Env.PyObject_GetAttr(m, ao, cD)
	a = m.M
	g = gw
	goto aE
aF:
	gx = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[107])))
	gy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cH == 0 {
		goto aO
	}
	gz = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, ao, cG)
	a = m.M
	s = gz
aP:
	if s != 0 {
		goto aQ
	}
	t = 0
	D = t
	E = t
	F = t
	G = g
	H = t
	I = t
	J = t
	K = 796
	L = t
	N = t
	O = t
	P = t
c:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = 0
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	fs = 0
	if fr != 0 {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = fs
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	ft = D
	fu = E
	fv = F
	fw = G
	fx = H
	fy = I
	fz = J
	fA = fs
	fB = K
	fC = L
	fD = N
	fE = O
	fF = P
aR:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	aG = ft
	aH = fu
	aI = fv
	aJ = fx
	aK = fy
	aL = fz
	aM = fA
	aN = fB
	aO = fC
	aP = fD
	aQ = fE
	aR = fF
i:
	if aI == 0 {
		bi = aG
		bj = aH
		bk = aJ
		bl = aK
		bm = aL
		U = aM
		bn = aN
		bo = aO
		V = aP
		bp = aQ
		bq = aR
		goto n
	}
	a6 = aG
	a7 = aH
	a8 = aI
	a9 = aJ
	ba = aK
	bb = aL
	bc = aM
	bd = aN
	be = aO
	bf = aP
	bg = aQ
	bh = aR
K:
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fH
	if fH != 0 {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bi = a6
	bj = a7
	bk = a9
	bl = ba
	bm = bb
	U = bc
	bn = bd
	bo = be
	V = bf
	bp = bg
	bq = bh
n:
	if V == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if bo == 0 {
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bm
		bO = bn
		bw = bp
		bx = bq
		goto q
	}
	bF = bi
	bG = bj
	bH = bk
	bI = bl
	bJ = bm
	bK = bn
	bL = bo
	bM = bp
	bN = bq
aS:
	fM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fM {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fN
	if fN != 0 {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	br = bF
	bs = bG
	bt = bH
	bu = bI
	bv = bJ
	bO = bK
	bw = bM
	bx = bN
q:
	fO = m.G1
	Fn8677(m, fO+79497, bO, fO+1614)
	a = m.M
	cr = 0
	if bv == cr {
		ae = br
		af = bs
		ag = bt
		ah = bu
		ai = cr
		aj = bw
		ak = bx
		goto r
	}
	W = br
	X = bs
	Y = bt
	Z = bu
	aa = bv
	ab = cr
	ac = bw
	ad = bx
j:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ae = W
	af = X
	ag = Y
	ah = Z
	ai = ab
	aj = ac
	ak = ad
r:
	if s == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fX {
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fY
	if fY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fZ {
		goto w
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f0
	if f0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if aj == 0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if ah == 0 {
		Q = ai
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		Q = ai
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		Q = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	goto h
aO:
	gA = m.Env.PyObject_GetAttr(m, ao, cG)
	a = m.M
	s = gA
	goto aP
aQ:
	gB = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[106])))
	gC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cJ == 0 {
		goto aT
	}
	gD = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, an, cI)
	a = m.M
	h = gD
aU:
	if h != 0 {
		goto aV
	}
	aS = 0
	l = aS
	n = aS
	o = 797
	p = aS
	q = aS
	r = aS
a:
	fn = m.G1
	Fn8677(m, fn+79497, o, fn+1614)
	a = m.M
	W = l
	X = n
	Y = h
	Z = p
	aa = g
	ab = 0
	ac = q
	ad = r
	goto j
aT:
	gE = m.Env.PyObject_GetAttr(m, an, cI)
	a = m.M
	h = gE
	goto aU
k:
	fo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fo <= 1073741823 {
		goto aW
	}
	bE = 0
	aG = aA
	aH = d
	aI = aB
	aJ = aD
	aK = bE
	aL = g
	aM = aE
	aN = aF
	aO = bE
	aP = 0
	aQ = bE
	aR = bE
	goto i
aV:
	gF = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[107])))
	gG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cL == 0 {
		goto aX
	}
	gH = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, an, cK)
	a = m.M
	d = gH
aY:
	if d != 0 {
		goto aZ
	}
	bC = 0
	aA = bC
	aB = bC
	aC = h
	aD = bC
	aE = bC
	aF = 797
	goto k
aX:
	gI = m.Env.PyObject_GetAttr(m, an, cK)
	a = m.M
	d = gI
	goto aY
aZ:
	cM = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[108])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[109])))
	gK = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, b1, gK)
	a = m.M
	if aT == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cN {
		w = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cN + 1
	w = aT
L:
	gO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[110])))
	gP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cR == 0 {
		goto a1
	}
	gQ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, w, cQ)
	a = m.M
	x = gQ
a2:
	if x != 0 {
		goto a3
	}
	cS = 0
	dk = cS
	dl = w
	dm = 798
	dn = cS
a4:
	ck = dk
	cl = dl
	cm = dm
	cn = 0
	co = dn
M:
	fa = 0
	fb = ck
	fc = cl
	fd = fa
	fe = cm
	ff = fa
	fg = cn
	fh = co
a5:
	fi = 0
	a6 = fb
	a7 = d
	a8 = fc
	a9 = h
	ba = fd
	bb = g
	bc = fi
	bd = fe
	be = fi
	bf = ff
	bg = fg
	bh = fh
	goto K
N:
	cq = 0
	l = cq
	n = d
	o = 798
	p = fm
	q = cq
	r = cq
	goto a
O:
	fm = 0
	goto N
a0:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto a6
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cO, gM)
	a = m.M
	if gN == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cP = Fn8673(m, b1)
	a = m.M
	if cP == 0 {
		goto O
	}
	w = cP
	goto L
a1:
	gR = m.Env.PyObject_GetAttr(m, w, cQ)
	a = m.M
	x = gR
	goto a2
P:
	fl = 0
	l = c
	n = d
	o = fj
	p = fk
	q = fl
	r = fl
	goto a
y:
	fj = 800
	fk = cp
	goto P
a7:
	au = m.Env.PyNumber_FloorDivide(m, d, c)
	a = m.M
	if au != 0 {
		goto a8
	}
	l = c
	n = d
	o = 802
	p = aq
	q = 0
	r = e
	goto a
a9:
	do = 800
	ar = Fn8794(m, s, h, 0)
	a = m.M
	if ar != 0 {
		goto ba
	}
	aA = c
	aB = j
	aC = R
	aD = h
	aE = 0
	aF = do
	goto k
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gT = m.G32
	if gS == gT {
		goto bb
	}
	cZ = b + 68
	ap = 0
	aU = x
	c0 = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	c = Fn8663(m, aU, cZ, c0)
	a = m.M
	if ap == 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	aq = 0
	if c == aq {
		fm = aq
		goto N
	}
	gU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[111])))
	if c == c5 {
		goto S
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G27
	if c6 != gV {
		goto bd
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gW&-6 != 8 {
		goto be
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = base.B2i32(gX == 1)
T:
	if b4 != 0 {
		goto S
	}
be:
	e = m.Env.PyNumber_FloorDivide(m, s, c)
	a = m.M
	if e != 0 {
		goto a7
	}
	fj = 801
	fk = aq
	goto P
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cV + 1
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cW + 1
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cZ = b + 64
	ap = b3
	aU = b2
	c0 = 3
	goto bc
S:
	da = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[108])))
	b5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[112])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b5, g1)
	a = m.M
	if aV == 0 {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		y = aV
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = db + 1
	y = aV
V:
	g5 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[113])))
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if df == 0 {
		goto bi
	}
	g7 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, y, de)
	a = m.M
	j = g7
bj:
	if j != 0 {
		goto bk
	}
	dg = 0
	aA = c
	aB = dg
	aC = y
	aD = h
	aE = dg
	aF = 800
	goto k
bd:
	gY = m.G25
	if c6 == gY {
		hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
		b4 = base.F64_eq(hS, float64(1))
		goto T
	}
	c7 = 0
	gZ = m.Env.PyObject_RichCompare(m, c, c5, int32(2))
	a = m.M
	c8 = Fn8785(m, gZ)
	a = m.M
	if c7 <= c8 {
		b4 = c8
		goto T
	}
	c9 = 0
	l = c
	n = d
	o = 799
	p = c9
	q = c7
	r = c9
	goto a
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bl
	}
	g2 = m.G20
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dc, g3)
	a = m.M
	if g4 == 0 {
		cp = aq
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dd = Fn8673(m, b5)
	a = m.M
	if dd == 0 {
		cp = aq
		goto y
	}
	y = dd
	goto V
bi:
	g8 = m.Env.PyObject_GetAttr(m, y, de)
	a = m.M
	j = g8
	goto bj
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto W
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	dj = 0
	R = Fn8794(m, g, d, dj)
	a = m.M
	if R != 0 {
		goto a9
	}
	dk = c
	dl = j
	dm = 800
	dn = dj
	goto a4
ba:
	as = Fn8795(m, R, ar)
	a = m.M
	if as == 0 {
		aA = c
		aB = j
		aC = R
		aD = h
		aE = ar
		aF = do
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	dt = 0
	aW = Fn8794(m, s, d, dt)
	a = m.M
	if aW == 0 {
		bD = 0
		a6 = c
		a7 = d
		a8 = j
		a9 = h
		ba = bD
		bb = g
		bc = bD
		bd = 800
		be = as
		bf = bD
		bg = bD
		bh = dt
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = m.G32
	if g9 == ha {
		goto bm
	}
	aX = j
	at = 0
	dy = -2147483646
	dz = b + 68
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	dA = Fn8663(m, aX, dz, dy)
	a = m.M
	if at == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	b8 = 0
	if dA == b8 {
		cp = b8
		goto y
	}
	dJ = 0
	W = c
	X = d
	Y = h
	Z = b8
	aa = g
	ab = dA
	ac = dJ
	ad = dJ
	goto j
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < du {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = du + 1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bp:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	aX = b6
	at = b7
	dy = 3
	dz = b + 64
	goto bn
a8:
	dK = 0
	S = Fn8794(m, g, au, dK)
	a = m.M
	if S != 0 {
		goto bq
	}
	dL = 0
	e4 = dL
	e5 = au
	e6 = 802
	e7 = dK
	e8 = dL
br:
	e9 = 0
	D = c
	E = d
	F = e4
	G = e5
	H = h
	I = e9
	J = g
	K = e6
	L = e7
	N = e8
	O = e9
	P = e
	goto c
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto ad
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ad:
	dO = 0
	av = Fn8794(m, h, e, dO)
	a = m.M
	if av == 0 {
		ck = c
		cl = S
		cm = 802
		cn = dO
		co = e
		goto M
	}
	i = Fn8795(m, S, av)
	a = m.M
	if i == 0 {
		dP = 0
		e4 = S
		e5 = av
		e6 = 802
		e7 = dP
		e8 = dP
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	dU = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[108])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[109])))
	hc = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, hb, b9, hc)
	a = m.M
	if aY == 0 {
		goto bs
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		z = aY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dV + 1
	z = aY
ag:
	hg = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[110])))
	hh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dZ == 0 {
		goto bt
	}
	hi = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, dY)
	a = m.M
	A = hi
bu:
	if A != 0 {
		goto bv
	}
	ck = c
	cl = z
	cm = 803
	cn = i
	co = e
	goto M
B:
	l = c
	n = d
	o = 803
	p = 0
	q = i
	r = e
	goto a
bs:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bw
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dW, he)
	a = m.M
	if hf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dX = Fn8673(m, b9)
	a = m.M
	if dX == 0 {
		goto B
	}
	z = dX
	goto ag
bt:
	hj = m.Env.PyObject_GetAttr(m, z, dY)
	a = m.M
	A = hj
	goto bu
bv:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G32
	if hk == hl {
		goto bx
	}
	aw = 0
	aZ = A
	d6 = b + 68
	d7 = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	f = Fn8663(m, aZ, d6, d7)
	a = m.M
	if aw == 0 {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto C
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ai:
	if f == 0 {
		goto B
	}
	hm = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[111])))
	if f == ec {
		goto bz
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hn = m.G27
	if ed != hn {
		goto bA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ho&-6 != 8 {
		goto aj
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = base.B2i32(hp == 1)
ak:
	if cc == 0 {
		goto aj
	}
bz:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[108])))
	cd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[112])))
	ht = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hs, cd, ht)
	a = m.M
	if a0 == 0 {
		goto bB
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		B = a0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eg + 1
	B = a0
al:
	hx = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[113])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ek == 0 {
		goto bC
	}
	hz = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, B, ej)
	a = m.M
	u = hz
bD:
	if u != 0 {
		goto bE
	}
	ce = 0
	D = c
	E = d
	F = ce
	G = B
	H = h
	I = f
	J = g
	K = 805
	L = ce
	N = ce
	O = i
	P = e
	goto c
bx:
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = d2 + 1
bF:
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d4 {
		goto am
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d5
	if d5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	aw = cb
	aZ = ca
	d6 = b + 64
	d7 = 3
	goto by
D:
	hI = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[113])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eG == 0 {
		goto bH
	}
	hK = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, C, eF)
	a = m.M
	k = hK
bI:
	eH = 0
	if k != 0 {
		goto bJ
	}
	eI = 0
	D = c
	E = d
	F = eI
	G = C
	H = h
	I = f
	J = g
	K = 806
	L = eI
	N = eH
	O = i
	P = e
	goto c
E:
	l = c
	n = d
	o = 805
	p = f
	q = i
	r = e
	goto a
aj:
	eB = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[108])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[112])))
	hE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, hD, ch, hE)
	a = m.M
	if a3 == 0 {
		goto bK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eC {
		C = a3
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eC + 1
	C = a3
	goto D
bA:
	hq = m.G25
	if ed == hq {
		hT = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cc = base.F64_eq(hT, float64(1))
		goto ak
	}
	hr = m.Env.PyObject_RichCompare(m, f, ec, int32(2))
	a = m.M
	ee = Fn8785(m, hr)
	a = m.M
	if 0 <= ee {
		cc = ee
		goto ak
	}
	l = c
	n = d
	o = 804
	p = f
	q = i
	r = e
	goto a
bB:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bL
	}
	hu = m.G20
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	ei = Fn8673(m, cd)
	a = m.M
	if ei == 0 {
		goto E
	}
	B = ei
	goto al
bC:
	hA = m.Env.PyObject_GetAttr(m, B, ej)
	a = m.M
	u = hA
	goto bD
bE:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	en = 0
	a1 = Fn8794(m, e, d, en)
	a = m.M
	if a1 == 0 {
		fb = c
		fc = u
		fd = f
		fe = 805
		ff = en
		fg = i
		fh = e
		goto a5
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hC = m.G32
	if hB == hC {
		goto bM
	}
	a2 = u
	ax = 0
	es = b + 68
	et = -2147483646
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	eu = Fn8663(m, a2, es, et)
	a = m.M
	if ax == 0 {
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto F
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if eu == 0 {
		goto E
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eu
	ac = i
	ad = e
	goto j
bM:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eo + 1
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ep + 1
bP:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	a2 = cf
	ax = cg
	es = b + 64
	et = 3
	goto bN
bK:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ar
	}
	hF = m.G20
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eD, hG)
	a = m.M
	if hH != 0 {
		goto bQ
	}
	l = c
	n = d
	o = 806
	p = f
	q = i
	r = e
	goto a
ar:
	eE = Fn8673(m, ch)
	a = m.M
	if eE != 0 {
		C = eE
		goto D
	}
	l = c
	n = d
	o = 806
	p = f
	q = i
	r = e
	goto a
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bH:
	hL = m.Env.PyObject_GetAttr(m, C, eF)
	a = m.M
	k = hL
	goto bI
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	T = m.Env.PyNumber_FloorDivide(m, i, f)
	a = m.M
	if T == 0 {
		bF = c
		bG = d
		bH = h
		bI = f
		bJ = g
		bK = 806
		bL = k
		bM = i
		bN = e
		goto aS
	}
	eL = 806
	ay = m.Env.PyNumber_FloorDivide(m, d, f)
	a = m.M
	if ay == 0 {
		D = c
		E = d
		F = 0
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = eH
		O = i
		P = e
		goto c
	}
	eM = 0
	a4 = Fn8794(m, e, ay, eM)
	a = m.M
	if a4 == 0 {
		D = c
		E = d
		F = eM
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = ay
		O = i
		P = e
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto at
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	hM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hN = m.G32
	if hM == hN {
		goto bR
	}
	az = 0
	eT = b + 68
	eU = -2147483646
	a5 = k
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	eV = Fn8663(m, a5, eT, eU)
	a = m.M
	if az == 0 {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eW {
		goto G
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eX
	if eX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aw:
	if eV == 0 {
		goto bT
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eV
	ac = i
	ad = e
	goto j
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eP + 1
bU:
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
bV:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	az = cj
	eT = b + 64
	eU = 3
	a5 = ci
	goto bS
bT:
	l = c
	n = d
	o = 806
	p = f
	q = i
	r = e
	goto a
aW:
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fp
	v = 0
	if fp != 0 {
		aG = aA
		aH = d
		aI = aB
		aJ = aD
		aK = v
		aL = g
		aM = aE
		aN = aF
		aO = v
		aP = v
		aQ = v
		aR = v
		goto i
	}
	ft = aA
	fu = d
	fv = aB
	fw = aC
	fx = aD
	fy = v
	fz = g
	fA = aE
	fB = aF
	fC = v
	fD = v
	fE = v
	fF = v
	goto aR
}
func Fn8859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ge, b, cs, gf, bA, ct, bU, cu, bV, cv, gg, gh, bW, cw, bX, cx int32
	var bB, gi, gj, gk, gl, gm, cy, bY, bZ, cz, gn, cA, cB, b0, al, am int32
	var gp, gq, gr, gs, cC, gt, cD, an, ao, gu, cE, gv, gw, g, cF, gx int32
	var cG, gy, cH, gz, gA, s, t, gB, cI, gC, cJ, gD, gE, h, aS, gF int32
	var cK, gG, cL, gH, gI, d, bC, cM, gJ, b1, gK, aT, cN, cO, gL, gM int32
	var gN, cP, w, gO, cQ, gP, cR, gQ, gR, x, cS, cT, cU, gS, gT, b2 int32
	var b3, cV, cW, cX, cY, cZ, ap, aU, c0, c, c1, c2, c3, c4, aq, gU int32
	var c5, c6, gV, gW, gX, gY, c7, gZ, c8, c9, b4, e, da, g0, b5, g1 int32
	var aV, db, dc, g2, g3, g4, dd, y, g5, de, g6, df, g7, g8, j, dg int32
	var dh, di, dj, R, dk, dl, dm, dn, do, ar, as, dp, dq, dr, ds, dt int32
	var aW, bD, g9, ha, b6, b7, du, dv, dw, dx, aX, at, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, b8, dJ, au, dK, S, dL, dM, dN, dO int32
	var av, i, dP, dQ, dR, dS, dT, dU, hb, b9, hc, aY, dV, dW, hd, he int32
	var hf, dX, z, hg, dY, hh, dZ, hi, hj, A, d0, d1, hk, hl, ca, cb int32
	var d2, d3, d4, d5, aw, aZ, d6, d7, f, d8, d9, ea, eb, hm, ec, ed int32
	var hn, ho, hp, hq, hr, ee, cc, ef, hs, cd, ht, a0, eg, eh, hu, hv int32
	var hw, ei, B, hx, ej, hy, ek, hz, hA, u, ce, el, em, en, a1, hB int32
	var hC, cf, cg, eo, ep, eq, er, a2, ax, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, hD, ch, hE, a3, eC, eD, hF, hG, hH, eE, C, hI, eF int32
	var hJ, eG, hK, hL, k, eH, eI, eJ, eK, T, eL, ay, eM, a4, eN, eO int32
	var hM, hN, ci, cj, eP, eQ, eR, eS, az, eT, eU, a5, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, ck, cl, cm, cn, co int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, cp, fj, fk, fl, fm, cq, l int32
	var n, o, p, q, r, fn, aA, aB, aC, aD, aE, aF, fo, bE, fp, v int32
	var D, E, F, G, H, I, J, K, L, N, O, P, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, fG, fH, bi, bj, bk, bl, bm, U, bn, bo, V, bp int32
	var bq, fI, fJ, fK, fL, bF, bG, bH, bI, bJ, bK, bL, bM, bN, fM, fN int32
	var br, bs, bt, bu, bv, bO, bw, bx, fO, cr, W, X, Y, Z, aa, ab int32
	var ac, ad, fP, fQ, ae, af, ag, ah, ai, aj, ak, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, Q, bP, f5, f6, bQ, f7, f8 int32
	var by, bR, hO, hP, hQ, bS, f9, ga, bT, gb, gc, gd, bz int32
	var hR int64
	var hS, hT float64
	_, _ = gk, hQ
	ge = m.G0
	b = ge - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	hR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	if l3 == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto d
	}
	if bA == 0 {
		goto H
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto I
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 80819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + 29282
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bB+107279, b)
	a = m.M
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bT == 0 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gb {
		goto l
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gc
	if gc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
l:
	gd = m.G1
	Fn8677(m, gd+80800, 810, gd+1614)
	a = m.M
	bz = 0
f:
	m.G0 = b + 80
	return bz
d:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS == 0 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < f9 {
		goto e
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ga
	if ga != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 80819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR + 29282
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, bR+107279, b+32)
	a = m.M
	goto d
aB:
	by = al + 2
	goto b
aC:
	by = al + 3
	goto b
g:
	gt = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[106])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if cE == 0 {
		goto aD
	}
	gv = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, ao, cD)
	a = m.M
	g = gv
aE:
	if g != 0 {
		goto aF
	}
	cF = m.G1
	Fn8677(m, cF+80800, 812, cF+1614)
	a = m.M
	Q = 0
h:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bP == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		bz = Q
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f7 {
		bz = Q
		goto f
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f8
	if f8 != 0 {
		bz = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	bz = Q
	goto f
J:
	cy = (2 - l2) & 3
	if cy == 0 {
		b0 = l2
		goto aG
	}
	bY = l2
	bZ = b + 56 + l2<<2
	cz = cy
aH:
	gn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if gn == 0 {
		by = bY
		goto b
	}
	cA = bY + 1
	cB = cz + -1
	if cB != 0 {
		bY = cA
		bZ = bZ + 4
		cz = cB
		goto aH
	}
	b0 = cA
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	al = b0
	am = b + 56 + b0<<2
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if gp == 0 {
		by = al
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if gq != 0 {
		goto aJ
	}
	by = al + 1
	goto b
ay:
	gl = m.G1
	gm = Fn8778(m, l3, ct, b+64, b+56, l2, bA, gl+80819)
	a = m.M
	if gm < 0 {
		goto d
	}
	goto J
H:
	if l2 != 2 {
		goto aA
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cw + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cx + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	goto g
I:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bV
	gg = m.G1
	gh = Fn8778(m, l3, ct, b+64, b+56, l2, bA, gg+80819)
	a = m.M
	if gh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto J
az:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	goto I
aJ:
	gr = *(*int32)(unsafe.Add(a, uint32(am+8)))
	if gr == 0 {
		goto aB
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if gs == 0 {
		goto aC
	}
	cC = al + 4
	if cC != 2 {
		al = cC
		am = am + 16
		goto aI
	}
	goto g
aD:
	gw = m.Env.PyObject_GetAttr(m, ao, cD)
	a = m.M
	g = gw
	goto aE
aF:
	gx = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[107])))
	gy = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cH == 0 {
		goto aO
	}
	gz = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, ao, cG)
	a = m.M
	s = gz
aP:
	if s != 0 {
		goto aQ
	}
	t = 0
	D = t
	E = t
	F = t
	G = g
	H = t
	I = t
	J = t
	K = 812
	L = t
	N = t
	O = t
	P = t
c:
	fq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fq {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = 0
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	fs = 0
	if fr != 0 {
		aG = D
		aH = E
		aI = F
		aJ = H
		aK = I
		aL = J
		aM = fs
		aN = K
		aO = L
		aP = N
		aQ = O
		aR = P
		goto i
	}
	ft = D
	fu = E
	fv = F
	fw = G
	fx = H
	fy = I
	fz = J
	fA = fs
	fB = K
	fC = L
	fD = N
	fE = O
	fF = P
aR:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	aG = ft
	aH = fu
	aI = fv
	aJ = fx
	aK = fy
	aL = fz
	aM = fA
	aN = fB
	aO = fC
	aP = fD
	aQ = fE
	aR = fF
i:
	if aI == 0 {
		bi = aG
		bj = aH
		bk = aJ
		bl = aK
		bm = aL
		U = aM
		bn = aN
		bo = aO
		V = aP
		bp = aQ
		bq = aR
		goto n
	}
	a6 = aG
	a7 = aH
	a8 = aI
	a9 = aJ
	ba = aK
	bb = aL
	bc = aM
	bd = aN
	be = aO
	bf = aP
	bg = aQ
	bh = aR
K:
	fG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fG {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fH
	if fH != 0 {
		bi = a6
		bj = a7
		bk = a9
		bl = ba
		bm = bb
		U = bc
		bn = bd
		bo = be
		V = bf
		bp = bg
		bq = bh
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bi = a6
	bj = a7
	bk = a9
	bl = ba
	bm = bb
	U = bc
	bn = bd
	bo = be
	V = bf
	bp = bg
	bq = bh
n:
	if V == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if bo == 0 {
		br = bi
		bs = bj
		bt = bk
		bu = bl
		bv = bm
		bO = bn
		bw = bp
		bx = bq
		goto q
	}
	bF = bi
	bG = bj
	bH = bk
	bI = bl
	bJ = bm
	bK = bn
	bL = bo
	bM = bp
	bN = bq
aS:
	fM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fM {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fN
	if fN != 0 {
		br = bF
		bs = bG
		bt = bH
		bu = bI
		bv = bJ
		bO = bK
		bw = bM
		bx = bN
		goto q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	br = bF
	bs = bG
	bt = bH
	bu = bI
	bv = bJ
	bO = bK
	bw = bM
	bx = bN
q:
	fO = m.G1
	Fn8677(m, fO+80800, bO, fO+1614)
	a = m.M
	cr = 0
	if bv == cr {
		ae = br
		af = bs
		ag = bt
		ah = bu
		ai = cr
		aj = bw
		ak = bx
		goto r
	}
	W = br
	X = bs
	Y = bt
	Z = bu
	aa = bv
	ab = cr
	ac = bw
	ad = bx
j:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		ae = W
		af = X
		ag = Y
		ah = Z
		ai = ab
		aj = ac
		ak = ad
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ae = W
	af = X
	ag = Y
	ah = Z
	ai = ab
	aj = ac
	ak = ad
r:
	if s == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if ag == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	if af == 0 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if ae == 0 {
		goto v
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fX {
		goto v
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fY
	if fY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	if ak == 0 {
		goto w
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fZ {
		goto w
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f0
	if f0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	if aj == 0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	if ah == 0 {
		Q = ai
		goto h
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < f3 {
		Q = ai
		goto h
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f4
	if f4 != 0 {
		Q = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	goto h
aO:
	gA = m.Env.PyObject_GetAttr(m, ao, cG)
	a = m.M
	s = gA
	goto aP
aQ:
	gB = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[106])))
	gC = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cJ == 0 {
		goto aT
	}
	gD = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, an, cI)
	a = m.M
	h = gD
aU:
	if h != 0 {
		goto aV
	}
	aS = 0
	l = aS
	n = aS
	o = 813
	p = aS
	q = aS
	r = aS
a:
	fn = m.G1
	Fn8677(m, fn+80800, o, fn+1614)
	a = m.M
	W = l
	X = n
	Y = h
	Z = p
	aa = g
	ab = 0
	ac = q
	ad = r
	goto j
aT:
	gE = m.Env.PyObject_GetAttr(m, an, cI)
	a = m.M
	h = gE
	goto aU
k:
	fo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fo <= 1073741823 {
		goto aW
	}
	bE = 0
	aG = aA
	aH = d
	aI = aB
	aJ = aD
	aK = bE
	aL = g
	aM = aE
	aN = aF
	aO = bE
	aP = 0
	aQ = bE
	aR = bE
	goto i
aV:
	gF = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[107])))
	gG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cL == 0 {
		goto aX
	}
	gH = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, an, cK)
	a = m.M
	d = gH
aY:
	if d != 0 {
		goto aZ
	}
	bC = 0
	aA = bC
	aB = bC
	aC = h
	aD = bC
	aE = bC
	aF = 813
	goto k
aX:
	gI = m.Env.PyObject_GetAttr(m, an, cK)
	a = m.M
	d = gI
	goto aY
aZ:
	cM = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[108])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[109])))
	gK = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, gJ, b1, gK)
	a = m.M
	if aT == 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cN {
		w = aT
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cN + 1
	w = aT
L:
	gO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[110])))
	gP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cR == 0 {
		goto a1
	}
	gQ = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, w, cQ)
	a = m.M
	x = gQ
a2:
	if x != 0 {
		goto a3
	}
	cS = 0
	dk = cS
	dl = w
	dm = 814
	dn = cS
a4:
	ck = dk
	cl = dl
	cm = dm
	cn = 0
	co = dn
M:
	fa = 0
	fb = ck
	fc = cl
	fd = fa
	fe = cm
	ff = fa
	fg = cn
	fh = co
a5:
	fi = 0
	a6 = fb
	a7 = d
	a8 = fc
	a9 = h
	ba = fd
	bb = g
	bc = fi
	bd = fe
	be = fi
	bf = ff
	bg = fg
	bh = fh
	goto K
N:
	cq = 0
	l = cq
	n = d
	o = 814
	p = fm
	q = cq
	r = cq
	goto a
O:
	fm = 0
	goto N
a0:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto a6
	}
	gL = m.G20
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cO, gM)
	a = m.M
	if gN == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cP = Fn8673(m, b1)
	a = m.M
	if cP == 0 {
		goto O
	}
	w = cP
	goto L
a1:
	gR = m.Env.PyObject_GetAttr(m, w, cQ)
	a = m.M
	x = gR
	goto a2
P:
	fl = 0
	l = c
	n = d
	o = fj
	p = fk
	q = fl
	r = fl
	goto a
y:
	fj = 816
	fk = cp
	goto P
a7:
	au = m.Env.PyNumber_FloorDivide(m, d, c)
	a = m.M
	if au != 0 {
		goto a8
	}
	l = c
	n = d
	o = 818
	p = aq
	q = 0
	r = e
	goto a
a9:
	do = 816
	ar = Fn8794(m, s, h, 0)
	a = m.M
	if ar != 0 {
		goto ba
	}
	aA = c
	aB = j
	aC = R
	aD = h
	aE = 0
	aF = do
	goto k
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	gS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gT = m.G32
	if gS == gT {
		goto bb
	}
	cZ = b + 68
	ap = 0
	aU = x
	c0 = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	c = Fn8663(m, aU, cZ, c0)
	a = m.M
	if ap == 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
R:
	aq = 0
	if c == aq {
		fm = aq
		goto N
	}
	gU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[111])))
	if c == c5 {
		goto S
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = m.G27
	if c6 != gV {
		goto bd
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gW&-6 != 8 {
		goto be
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = base.B2i32(gX == 1)
T:
	if b4 != 0 {
		goto S
	}
be:
	e = m.Env.PyNumber_FloorDivide(m, s, c)
	a = m.M
	if e != 0 {
		goto a7
	}
	fj = 817
	fk = aq
	goto P
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cV + 1
bf:
	cW = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cW + 1
bg:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cZ = b + 64
	ap = b3
	aU = b2
	c0 = 3
	goto bc
S:
	da = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[108])))
	b5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[112])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b5, g1)
	a = m.M
	if aV == 0 {
		goto bh
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		y = aV
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = db + 1
	y = aV
V:
	g5 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[113])))
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if df == 0 {
		goto bi
	}
	g7 = m.T0[df].(func(*base.Module, int32, int32) int32)(m, y, de)
	a = m.M
	j = g7
bj:
	if j != 0 {
		goto bk
	}
	dg = 0
	aA = c
	aB = dg
	aC = y
	aD = h
	aE = dg
	aF = 816
	goto k
bd:
	gY = m.G25
	if c6 == gY {
		hS = *(*float64)(unsafe.Add(a, uint32(c)+8))
		b4 = base.F64_eq(hS, float64(1))
		goto T
	}
	c7 = 0
	gZ = m.Env.PyObject_RichCompare(m, c, c5, int32(2))
	a = m.M
	c8 = Fn8785(m, gZ)
	a = m.M
	if c7 <= c8 {
		b4 = c8
		goto T
	}
	c9 = 0
	l = c
	n = d
	o = 815
	p = c9
	q = c7
	r = c9
	goto a
bh:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bl
	}
	g2 = m.G20
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dc, g3)
	a = m.M
	if g4 == 0 {
		cp = aq
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	dd = Fn8673(m, b5)
	a = m.M
	if dd == 0 {
		cp = aq
		goto y
	}
	y = dd
	goto V
bi:
	g8 = m.Env.PyObject_GetAttr(m, y, de)
	a = m.M
	j = g8
	goto bj
bk:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto W
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	dj = 0
	R = Fn8794(m, g, d, dj)
	a = m.M
	if R != 0 {
		goto a9
	}
	dk = c
	dl = j
	dm = 816
	dn = dj
	goto a4
ba:
	as = Fn8800(m, R, ar)
	a = m.M
	if as == 0 {
		aA = c
		aB = j
		aC = R
		aD = h
		aE = ar
		aF = do
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		goto X
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto Y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	dt = 0
	aW = Fn8794(m, s, d, dt)
	a = m.M
	if aW == 0 {
		bD = 0
		a6 = c
		a7 = d
		a8 = j
		a9 = h
		ba = bD
		bb = g
		bc = bD
		bd = 816
		be = as
		bf = bD
		bg = bD
		bh = dt
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = m.G32
	if g9 == ha {
		goto bm
	}
	aX = j
	at = 0
	dy = -2147483646
	dz = b + 68
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	dA = Fn8663(m, aX, dz, dy)
	a = m.M
	if at == 0 {
		goto A
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto A
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	dD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dD {
		goto Z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dE
	if dE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dF {
		goto aa
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dG
	if dG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aa:
	dH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dH {
		goto ab
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dI
	if dI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ab:
	b8 = 0
	if dA == b8 {
		cp = b8
		goto y
	}
	dJ = 0
	W = c
	X = d
	Y = h
	Z = b8
	aa = g
	ab = dA
	ac = dJ
	ad = dJ
	goto j
bm:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	du = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < du {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = du + 1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dv + 1
bp:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	aX = b6
	at = b7
	dy = 3
	dz = b + 64
	goto bn
a8:
	dK = 0
	S = Fn8794(m, g, au, dK)
	a = m.M
	if S != 0 {
		goto bq
	}
	dL = 0
	e4 = dL
	e5 = au
	e6 = 818
	e7 = dK
	e8 = dL
br:
	e9 = 0
	D = c
	E = d
	F = e4
	G = e5
	H = h
	I = e9
	J = g
	K = e6
	L = e7
	N = e8
	O = e9
	P = e
	goto c
bq:
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto ad
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ad:
	dO = 0
	av = Fn8794(m, h, e, dO)
	a = m.M
	if av == 0 {
		ck = c
		cl = S
		cm = 818
		cn = dO
		co = e
		goto M
	}
	i = Fn8800(m, S, av)
	a = m.M
	if i == 0 {
		dP = 0
		e4 = S
		e5 = av
		e6 = 818
		e7 = dP
		e8 = dP
		goto br
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	dU = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[108])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[109])))
	hc = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, hb, b9, hc)
	a = m.M
	if aY == 0 {
		goto bs
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dV {
		z = aY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dV + 1
	z = aY
ag:
	hg = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[110])))
	hh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dZ == 0 {
		goto bt
	}
	hi = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, z, dY)
	a = m.M
	A = hi
bu:
	if A != 0 {
		goto bv
	}
	ck = c
	cl = z
	cm = 819
	cn = i
	co = e
	goto M
B:
	l = c
	n = d
	o = 819
	p = 0
	q = i
	r = e
	goto a
bs:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bw
	}
	hd = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dW, he)
	a = m.M
	if hf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dX = Fn8673(m, b9)
	a = m.M
	if dX == 0 {
		goto B
	}
	z = dX
	goto ag
bt:
	hj = m.Env.PyObject_GetAttr(m, z, dY)
	a = m.M
	A = hj
	goto bu
bv:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G32
	if hk == hl {
		goto bx
	}
	aw = 0
	aZ = A
	d6 = b + 68
	d7 = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	f = Fn8663(m, aZ, d6, d7)
	a = m.M
	if aw == 0 {
		goto C
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto C
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
C:
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ai:
	if f == 0 {
		goto B
	}
	hm = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[111])))
	if f == ec {
		goto bz
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hn = m.G27
	if ed != hn {
		goto bA
	}
	ho = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ho&-6 != 8 {
		goto aj
	}
	hp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = base.B2i32(hp == 1)
ak:
	if cc == 0 {
		goto aj
	}
bz:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[108])))
	cd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[112])))
	ht = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hs, cd, ht)
	a = m.M
	if a0 == 0 {
		goto bB
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eg {
		B = a0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eg + 1
	B = a0
al:
	hx = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[113])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if ek == 0 {
		goto bC
	}
	hz = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, B, ej)
	a = m.M
	u = hz
bD:
	if u != 0 {
		goto bE
	}
	ce = 0
	D = c
	E = d
	F = ce
	G = B
	H = h
	I = f
	J = g
	K = 821
	L = ce
	N = ce
	O = i
	P = e
	goto c
bx:
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = d2 + 1
bF:
	d3 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < d3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = d3 + 1
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d4 {
		goto am
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d5
	if d5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	aw = cb
	aZ = ca
	d6 = b + 64
	d7 = 3
	goto by
D:
	hI = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[113])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eG == 0 {
		goto bH
	}
	hK = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, C, eF)
	a = m.M
	k = hK
bI:
	eH = 0
	if k != 0 {
		goto bJ
	}
	eI = 0
	D = c
	E = d
	F = eI
	G = C
	H = h
	I = f
	J = g
	K = 822
	L = eI
	N = eH
	O = i
	P = e
	goto c
E:
	l = c
	n = d
	o = 821
	p = f
	q = i
	r = e
	goto a
aj:
	eB = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[108])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[112])))
	hE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, hD, ch, hE)
	a = m.M
	if a3 == 0 {
		goto bK
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eC {
		C = a3
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = eC + 1
	C = a3
	goto D
bA:
	hq = m.G25
	if ed == hq {
		hT = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cc = base.F64_eq(hT, float64(1))
		goto ak
	}
	hr = m.Env.PyObject_RichCompare(m, f, ec, int32(2))
	a = m.M
	ee = Fn8785(m, hr)
	a = m.M
	if 0 <= ee {
		cc = ee
		goto ak
	}
	l = c
	n = d
	o = 820
	p = f
	q = i
	r = e
	goto a
bB:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bL
	}
	hu = m.G20
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	ei = Fn8673(m, cd)
	a = m.M
	if ei == 0 {
		goto E
	}
	B = ei
	goto al
bC:
	hA = m.Env.PyObject_GetAttr(m, B, ej)
	a = m.M
	u = hA
	goto bD
bE:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	en = 0
	a1 = Fn8794(m, e, d, en)
	a = m.M
	if a1 == 0 {
		fb = c
		fc = u
		fd = f
		fe = 821
		ff = en
		fg = i
		fh = e
		goto a5
	}
	hB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hC = m.G32
	if hB == hC {
		goto bM
	}
	a2 = u
	ax = 0
	es = b + 68
	et = -2147483646
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	eu = Fn8663(m, a2, es, et)
	a = m.M
	if ax == 0 {
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto F
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	ex = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	if eu == 0 {
		goto E
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eu
	ac = i
	ad = e
	goto j
bM:
	cf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eo + 1
bO:
	ep = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ep {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ep + 1
bP:
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eq {
		goto aq
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = er
	if er != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	a2 = cf
	ax = cg
	es = b + 64
	et = 3
	goto bN
bK:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ar
	}
	hF = m.G20
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eD, hG)
	a = m.M
	if hH != 0 {
		goto bQ
	}
	l = c
	n = d
	o = 822
	p = f
	q = i
	r = e
	goto a
ar:
	eE = Fn8673(m, ch)
	a = m.M
	if eE != 0 {
		C = eE
		goto D
	}
	l = c
	n = d
	o = 822
	p = f
	q = i
	r = e
	goto a
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bH:
	hL = m.Env.PyObject_GetAttr(m, C, eF)
	a = m.M
	k = hL
	goto bI
bJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto as
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	T = m.Env.PyNumber_FloorDivide(m, i, f)
	a = m.M
	if T == 0 {
		bF = c
		bG = d
		bH = h
		bI = f
		bJ = g
		bK = 822
		bL = k
		bM = i
		bN = e
		goto aS
	}
	eL = 822
	ay = m.Env.PyNumber_FloorDivide(m, d, f)
	a = m.M
	if ay == 0 {
		D = c
		E = d
		F = 0
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = eH
		O = i
		P = e
		goto c
	}
	eM = 0
	a4 = Fn8794(m, e, ay, eM)
	a = m.M
	if a4 == 0 {
		D = c
		E = d
		F = eM
		G = T
		H = h
		I = f
		J = g
		K = eL
		L = k
		N = ay
		O = i
		P = e
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto at
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	hM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hN = m.G32
	if hM == hN {
		goto bR
	}
	az = 0
	eT = b + 68
	eU = -2147483646
	a5 = k
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	eV = Fn8663(m, a5, eT, eU)
	a = m.M
	if az == 0 {
		goto G
	}
	eW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eW {
		goto G
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eX
	if eX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eY {
		goto au
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eZ
	if eZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	e0 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e0 {
		goto av
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e1
	if e1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	e2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e2 {
		goto aw
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e3
	if e3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aw:
	if eV == 0 {
		goto bT
	}
	W = c
	X = d
	Y = h
	Z = f
	aa = g
	ab = eV
	ac = i
	ad = e
	goto j
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eP {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eP + 1
bU:
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eQ + 1
bV:
	eR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	az = cj
	eT = b + 64
	eU = 3
	a5 = ci
	goto bS
bT:
	l = c
	n = d
	o = 822
	p = f
	q = i
	r = e
	goto a
aW:
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fp
	v = 0
	if fp != 0 {
		aG = aA
		aH = d
		aI = aB
		aJ = aD
		aK = v
		aL = g
		aM = aE
		aN = aF
		aO = v
		aP = v
		aQ = v
		aR = v
		goto i
	}
	ft = aA
	fu = d
	fv = aB
	fw = aC
	fx = aD
	fy = v
	fz = g
	fA = aE
	fB = aF
	fC = v
	fD = v
	fE = v
	fF = v
	goto aR
}
func Fn8883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, b0, fk, bl, bm, b1, bn, b2, fl, fm, b3, fn, b4, fo, b5 int32
	var bo, fp, aX, fq, fr, fs, aY, b6, b7, aZ, b8, bp, bq, b9, ft, ca int32
	var fu, fv, fw, Y, fx, cb, cc, cd, fy, fz, fA, a0, ce, cf, cg, l int32
	var fB, br, H, fC, ch, fD, ci, fE, fF, c, fG, cj, fH, ck, fI, fJ int32
	var I, cl, j, cm, cn, co, fK, fL, cp, cq, a1, cr, fM, cs, bs, ct int32
	var cu, am, fN, fO, fP, fQ, bt, cv, cw, cx, fR, fS, fT, a2, cy, bu int32
	var cz, bv, cA, cB, an, ao, cC, cD, n, cE, cF, fU, bw, E, ap, fV int32
	var fW, cG, cH, cI, cJ, cK, d, e, cL, fX, fY, cM, bx, cN, cO, cP int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, f, aq, f7, cQ, f8, f9, ga, gb int32
	var g, cR, gc, ar, by, cS, bz, cT, cU, cV, cW, as, bA, cX, bB, bC int32
	var bD, gd, ge, bE, cY, gf, bF, cZ, gg, c0, c1, gh, gi, gj, c2, gk int32
	var gl, c3, gm, gn, gp, gq, gr, c4, gs, gt, gu, gv, v, bG, y, gw int32
	var gx, gy, gz, gA, a3, c5, c6, gB, gC, gD, c7, gE, gF, bH, gG, gH int32
	var J, gI, gJ, gK, h, bI, c8, c9, gL, gM, da, db, gN, a4, gO, w int32
	var dc, dd, gP, gQ, gR, de, df, dg, gS, gT, gU, dh, u, at, di, gV int32
	var gW, Z, dj, dk, dl, dm, dn, au, do, dp, dq, dr, ds, dt, du, dv int32
	var gX, gY, bJ, bK, dw, dx, dy, dz, dA, dB, aa, av, dC, dD, dE, dF int32
	var dG, dH, dI, x, bL, aw, dJ, gZ, g0, ax, dK, dL, g1, g2, bM, bN int32
	var dM, dN, dO, dP, ab, dQ, dR, ay, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var bO, z, g3, g4, g5, g6, g7, a5, d0, d1, F, G, d2, a6, a7, A int32
	var az, d3, a8, i, k, d4, d5, d6, d7, d8, g8, g9, d9, bP, ea, eb int32
	var ec, ha, hb, hc, hd, he, hf, hg, hh, aA, K, ed, ee, ef, eg, eh int32
	var hi, hj, ac, bQ, ei, ej, ek, el, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, ad, bR, hu, hv, em, en, eo, ep, eq, hw, hx, er, es, et int32
	var eu, hy, ae, af, ag, ah, ev, bS, bT, bU, ew, ex, ey, hz, ez, eA int32
	var hA, hB, hC, eB, bV, eC, eD, eE, bW, bX, bY, aB, aC, aD, aE, aF int32
	var aG, aH, eF, eG, eH, eI, eJ, eK, eL, eM, aI, a9, aJ, aK, aL, aM int32
	var eN, eO, eP, eQ, eR, ba, eS, eT, eU, eV, eW, eX, eY, L, N, O int32
	var P, Q, R, bb, bc, bd, be, bf, bg, bh, eZ, e0, aN, aO, aP, aQ int32
	var aR, bi, e1, bZ, o, p, q, r, s, t, e2, e3, S, T, U, V int32
	var W, e4, e5, e6, e7, B, C, e8, ai, aj, ak, aS, aT, aU, e9, fa int32
	var X, D, bj, fb, fc, bk, fd, fe, aV, aW int32
	var hD, hE, hF, ff, fg int64
	var fh, hG, hH, al, fi, hI float64
	_, _, _, _, _, _ = fs, fx, fA, fQ, fT, hC
	fj = m.G0
	b = fj - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	b0 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fk
	hD = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	if l3 == 0 {
		goto I
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bl < 0 {
		goto u
	}
	if bl == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 96771
	fx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	cb = Y + 7868
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	if l2 < 1 {
		goto aF
	}
	cc = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	if l2 < 1 {
		goto aH
	}
	cd = Y + 29282
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	fy = m.G16
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, Y+107279, b)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cf
	if cf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
v:
	cg = m.G1
	Fn8677(m, cg+96752, 970, cg+1614)
	a = m.M
	aV = 0
	aW = b
l:
	m.G0 = aW + 128
	return aV
m:
	bj = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if bj == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fb {
		goto w
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fc
	if fc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if bk == 0 {
		aV = X
		aW = D
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fd {
		aV = X
		aW = D
		goto l
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fe
	if fe != 0 {
		aV = X
		aW = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aV = X
	aW = D
	goto l
x:
	e9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e9 {
		X = aS
		D = aT
		goto m
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fa
	if fa != 0 {
		X = aS
		D = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	X = aS
	D = aT
	goto m
i:
	if ak == 0 {
		X = ai
		D = aj
		goto m
	}
	aS = ai
	aT = aj
	aU = ak
	goto x
c:
	e8 = m.G1
	Fn8677(m, e8+96752, B, e8+1614)
	a = m.M
	ai = 0
	aj = b
	ak = C
	goto i
n:
	if U == 0 {
		goto y
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto y
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if S == 0 {
		ai = T
		aj = V
		ak = W
		goto i
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		ai = T
		aj = V
		ak = W
		goto i
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		ai = T
		aj = V
		ak = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ai = T
	aj = V
	ak = W
	goto i
b:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		S = o
		T = p
		U = q
		V = r
		W = t
		goto n
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		S = o
		T = p
		U = q
		V = r
		W = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = o
	T = p
	U = q
	V = r
	W = t
	goto n
o:
	e1 = m.G1
	Fn8677(m, e1+96752, bi, e1+1614)
	a = m.M
	bZ = 0
	if aQ == bZ {
		S = aN
		T = bZ
		U = aO
		V = aP
		W = aR
		goto n
	}
	o = aN
	p = bZ
	q = aO
	r = aP
	s = aQ
	t = aR
	goto b
L:
	eZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eZ {
		aN = bb
		aO = bc
		aP = bd
		aQ = be
		aR = bf
		bi = bh
		goto o
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e0
	if e0 != 0 {
		aN = bb
		aO = bc
		aP = bd
		aQ = be
		aR = bf
		bi = bh
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aN = bb
	aO = bc
	aP = bd
	aQ = be
	aR = bf
	bi = bh
	goto o
f:
	if Q == 0 {
		aN = L
		aO = N
		aP = b
		aQ = O
		aR = P
		bi = R
		goto o
	}
	bb = L
	bc = N
	bd = b
	be = O
	bf = P
	bg = Q
	bh = R
	goto L
M:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	L = eS
	N = eU
	O = eV
	P = eW
	Q = eX
	R = eY
	goto f
N:
	eN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eN {
		goto O
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eO
	if eO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
O:
	eP = 0
	if aI != 0 {
		goto aJ
	}
	L = 0
	N = eP
	O = aJ
	P = aK
	Q = aL
	R = aM
	goto f
P:
	eM = 0
	aI = eM
	a9 = eI
	aJ = eJ
	aK = eK
	aL = eM
	aM = eL
	goto N
Q:
	eI = eH
	eJ = c
	eK = 0
	eL = 977
	goto P
z:
	eF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eF {
		L = aB
		N = aD
		O = aE
		P = aF
		Q = aG
		R = aH
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eG
	if eG == 0 {
		eS = aB
		eT = aC
		eU = aD
		eV = aE
		eW = aF
		eX = aG
		eY = aH
		goto M
	}
	L = aB
	N = aD
	O = aE
	P = aF
	Q = aG
	R = aH
	goto f
A:
	bY = 0
	aB = bY
	aC = j
	aD = bY
	aE = c
	aF = bY
	aG = bW
	aH = bX
	goto z
R:
	o = eC
	p = 0
	q = eD
	r = b
	s = c
	t = eE
	goto b
S:
	ex = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	hz = Fn8676(m)
	a = m.M
	if hz != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	ez = m.G1
	if E != 0 {
		goto aL
	}
	eA = 29282
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez + eA
	hA = m.G34
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, ez+56102, b+64)
	a = m.M
aK:
	if E != 0 {
		eH = E
		goto Q
	}
	eB = m.G1
	Fn8677(m, eB+96752, 977, eB+1614)
	a = m.M
	bV = 0
	eC = bV
	eD = bV
	eE = bV
	goto R
B:
	aB = d
	aC = bS
	aD = e
	aE = c
	aF = 0
	aG = bT
	aH = bU
	goto z
g:
	ev = m.G1
	Fn8677(m, ev+96752, ag, ev+1614)
	a = m.M
	eC = af
	eD = ah
	eE = 0
	goto R
a:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto U
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if k == 0 {
		goto aN
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d7 <= 1073741823 {
		goto aO
	}
	o = d
	p = e
	q = e
	r = b
	s = c
	t = d6
	goto b
p:
	i = g
	k = int32(uint32(a8) >> 31)
	goto a
C:
	if az == 0 {
		i = g
		k = bA
		goto a
	}
	if ar&2 != 0 {
		goto aP
	}
	d3 = az
aQ:
	a8 = d3
	goto p
d:
	i = A
	k = 0
	goto a
q:
	bS = a6
	bT = a7
	bU = 978
	goto B
e:
	d2 = 0
	if d2 <= G {
		i = F
		k = G
		goto a
	}
	a6 = F
	a7 = d2
	goto q
V:
	bO = 0
	z = m.Env.PyObject_RichCompare(m, g, c, bO)
	a = m.M
	if z == bO {
		a6 = g
		a7 = bO
		goto q
	}
	g3 = m.G26
	if z == g3 {
		goto W
	}
	g4 = m.G14
	if z == g4 {
		goto W
	}
	g5 = m.G5
	if z != g5 {
		goto aR
	}
W:
	g6 = m.G26
	a5 = base.B2i32(z == g6)
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d0 {
		F = g
		G = a5
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d1
	if d1 != 0 {
		F = g
		G = a5
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	F = g
	G = a5
	goto e
D:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[116])))
	gK = m.G5
	h = m.Env.PyNumber_Power(m, gJ, J, gK)
	a = m.M
	if h != 0 {
		goto aT
	}
	bI = 0
	do = bI
	dp = J
	dq = bI
	dr = bI
	ds = 987
aU:
	dt = 0
	aB = do
	aC = dp
	aD = dt
	aE = dt
	aF = dq
	aG = dr
	aH = ds
	goto z
aV:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = gG - gH
	goto C
aW:
	gB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gC = m.G27
	if gB != gC {
		goto aX
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if gD&2 != 0 {
		goto aY
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		J = l
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c7 + 1
	J = l
	goto D
X:
	fC = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[107])))
	fD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if ci == 0 {
		goto aZ
	}
	fE = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, H, ch)
	a = m.M
	c = fE
a0:
	if c != 0 {
		goto a1
	}
	B = 976
	C = 0
	goto c
E:
	fB = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l != fB {
		goto aW
	}
	H = br
	goto X
I:
	switch l2 + -1 {
	case 0:
		bp = 0
		goto Y
	case 1:
		goto a2
	default:
		goto aC
	}
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aY == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto k
J:
	fl = m.G1
	fm = Fn8778(m, l3, l1+l2<<2, b+112, b+104, l2, bl, fl+96771)
	a = m.M
	if fm < 0 {
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b3 != 0 {
		bo = b3
		goto a3
	}
	fn = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < b4 {
		goto a4
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = b4 + 1
a4:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b5
	bo = b5
a3:
	if l2 != 0 {
		l = bo
		goto E
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fp != 0 {
		l = bo
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX + 96771
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX + 107899
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aX+107279, b+80)
	a = m.M
	goto u
K:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b2 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	goto J
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b1 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b1 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	goto K
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b9 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b9 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	if bp != 0 {
		l = bp
		goto E
	}
	ft = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ca {
		goto a8
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ca + 1
a8:
	fv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = fw
	goto X
a2:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b8 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b8 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	bp = aZ
	goto Y
aD:
	cb = Y + 8549
	goto aE
aF:
	cc = 1
	goto aG
aH:
	cd = Y + 107899
	goto aI
aZ:
	fF = m.Env.PyObject_GetAttr(m, H, ch)
	a = m.M
	c = fF
	goto a0
a1:
	fG = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[106])))
	fH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if ck == 0 {
		goto ba
	}
	fI = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, H, cj)
	a = m.M
	I = fI
bb:
	if I != 0 {
		goto bc
	}
	cl = 0
	af = cl
	ag = 977
	ah = cl
	goto g
ba:
	fJ = m.Env.PyObject_GetAttr(m, H, cj)
	a = m.M
	I = fJ
	goto bb
bc:
	j = m.Env.PyNumber_Divmod(m, I, c)
	a = m.M
	if j == 0 {
		eH = I
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto Z
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cn
	if cn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = m.G13
	if co == fK {
		goto bd
	}
	fL = m.G11
	if co != fL {
		goto be
	}
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cp != 2 {
		am = cp
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cr {
		cs = cq
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cr + 1
	fM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cs = fM
bf:
	bs = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ct <= 1073741823 {
		bv = bs
		cA = a1
		cB = ct
		goto ab
	}
	an = bs
	ao = a1
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		d = an
		e = ao
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD == 0 {
		cI = an
		cJ = j
		cK = ao
		goto ad
	}
	d = an
	e = ao
r:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fX = m.G27
	fY = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[117])))
	if cL != fX {
		goto bg
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bx&1 == 0 {
		goto bh
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		g = d
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cN + 1
	g = d
ae:
	if g == c {
		A = g
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = m.G27
	if cR != gc {
		goto bi
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != by {
		goto bj
	}
	as = int32(uint32(ar) >> 3)
bk:
	bA = 0
	if as == bA {
		i = g
		k = bA
		goto a
	}
	if as == 1 {
		goto aV
	}
	cX = as<<2 + 8
	bB = as
	bC = g + cX
	bD = c + cX
bl:
	gd = *(*int32)(unsafe.Add(a, uint32(bC)))
	ge = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = gd - ge
	if uint32(bB) < 2 {
		az = bE
		goto C
	}
	cY = -4
	if bE == 0 {
		bB = bB + -1
		bC = bC + cY
		bD = bD + cY
		goto bl
	}
	az = bE
	goto C
ad:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	d = cI
	e = cK
	goto r
bm:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	fU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(fU)+112))
	E = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if E != 0 {
		goto bn
	}
	ew = 0
	goto S
ag:
	bW = 0
	bX = 977
	goto A
be:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n != 0 {
		goto bm
	}
	goto ag
ab:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cB + 1
	an = bv
	ao = cA
	goto ac
bo:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cy {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cy + 1
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= cz {
		an = bu
		ao = a2
		goto ac
	}
	bv = bu
	cA = a2
	cB = cz
	goto ab
aa:
	if am < 3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	fN = m.G1
	fO = m.G34
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, fN+107363, b+32)
	a = m.M
	goto ag
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cu == 2 {
		goto bo
	}
	am = cu
	goto aa
bq:
	bt = 0
	cv = 977
	if am < bt {
		bW = bt
		bX = cv
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	cw = m.G1
	if am == 1 {
		goto br
	}
	cx = 29282
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw + cx
	fR = m.G34
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cw+56102, b+48)
	a = m.M
	bW = bt
	bX = cv
	goto A
br:
	cx = 107899
	goto bs
bn:
	ap = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		ew = 1
		goto S
	}
	fV = m.T0[bw].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fW = Fn8671(m, fV, 2)
	a = m.M
	if !(0 <= fW) {
		aI = ap
		a9 = E
		aJ = c
		aK = 0
		aL = n
		aM = 977
		goto N
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		d = ap
		e = E
		goto r
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		d = ap
		e = E
		goto r
	}
	cI = ap
	cJ = n
	cK = E
	goto ad
ah:
	i = f
	k = int32(uint32(c2) >> 31)
	goto a
h:
	bG = 0
	y = m.Env.PyObject_RichCompare(m, v, c, bG)
	a = m.M
	if y == bG {
		a6 = v
		a7 = bG
		goto q
	}
	gw = m.G26
	if y == gw {
		goto ai
	}
	gx = m.G14
	if y == gx {
		goto ai
	}
	gy = m.G5
	if y != gy {
		goto bt
	}
ai:
	gz = m.G26
	a3 = base.B2i32(y == gz)
bu:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		F = v
		G = a3
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		F = v
		G = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	F = v
	G = a3
	goto e
bv:
	gh = m.G33
	if aq != gh {
		goto bw
	}
	if f == c {
		A = f
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gj = m.G33
	if gi != gj {
		v = f
		goto h
	}
	c2 = m.Env.PyUnicode_Compare(m, f, c)
	a = m.M
	if c2 != -1 {
		goto ah
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto ah
	}
	a6 = f
	a7 = 0
	goto q
s:
	if f != 0 {
		goto bx
	}
	af = d
	ag = 978
	ah = e
	goto g
bg:
	f4 = m.G25
	if cL != f4 {
		goto by
	}
	fh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f5 = m.Env.PyFloat_FromDouble(m, base.F64_add(fh, fh))
	a = m.M
	f = f5
	goto s
bh:
	if bx&-8 != 8 {
		goto bz
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bx&2 != 0 {
		goto bA
	}
	cP = cO
bB:
	fZ = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cP)<<1)
	a = m.M
	f = fZ
	goto s
bz:
	f0 = m.G27
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+48))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	f = f3
	goto s
bA:
	cP = 0 - cO
	goto bB
by:
	f6 = m.Env.PyNumber_Multiply(m, d, cM)
	a = m.M
	f = f6
	goto s
bx:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f7 = m.G25
	if aq != f7 {
		goto bC
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = m.G25
	if cQ != f8 {
		goto bD
	}
	hG = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_lt(hG, hH) == 0 {
		A = f
		goto d
	}
	i = f
	k = 1
	goto a
bC:
	gb = m.G27
	if aq != gb {
		goto bv
	}
	g = f
	goto ae
bD:
	f9 = m.G27
	if cQ != f9 {
		v = f
		goto h
	}
	ga = Fn8811(m, f, c)
	a = m.M
	F = f
	G = ga
	goto e
bi:
	gf = m.G25
	if cR != gf {
		v = g
		goto h
	}
	al = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(bF) {
		goto bE
	}
	cZ = 1
	gg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_gt(al, base.F64_convert_i32_s(gg*(cZ-bF&3))) != 0 {
		i = g
		k = cZ
		goto a
	}
	A = g
	goto d
bj:
	cS = 3
	bz = ar & cS
	cT = by & cS
	if !(uint32(bz) <= uint32(cT)) {
		a8 = -1
		goto p
	}
	if !(uint32(cT) <= uint32(bz)) {
		a8 = 1
		goto p
	}
	cU = 3
	cV = int32(uint32(ar) >> (uint(cU) % 32))
	cW = (cV - int32(uint32(by)>>(uint(cU)%32))) * (1 - bz)
	if cW != 0 {
		a8 = cW
		goto p
	}
	as = cV
	goto bk
bE:
	if uint64(base.I64_reinterpret_f64(al)<<1) < 18437736874454810624 {
		goto bF
	}
	if base.F64_gt(al, float64(0)) == 0 {
		A = g
		goto d
	}
	i = g
	k = 1
	goto a
bF:
	c0 = bF & 3
	if base.F64_ge(al, float64(0)) == 0 {
		goto bG
	}
	c1 = 1
	if uint32(c1) < uint32(c0) {
		i = g
		k = c1
		goto a
	}
	if base.F64_lt(al, float64(1.073741824e+09)) != 0 {
		A = g
		goto d
	}
	goto V
bG:
	if c0 == 0 {
		A = g
		goto d
	}
	if base.F64_gt(al, float64(-1.073741824e+09)) == 0 {
		goto V
	}
	i = g
	k = 1
	goto a
bw:
	gl = m.G42
	if aq != gl {
		goto bH
	}
	if f == c {
		A = f
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = m.G42
	if c3 != gm {
		goto bI
	}
	gn = Fn8884(m, f, c)
	a = m.M
	i = f
	k = gn
	goto a
bH:
	gr = m.G38
	if aq != gr {
		v = f
		goto h
	}
	if f == c {
		A = f
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G38
	if c4 != gs {
		goto bJ
	}
	gt = Fn8886(m, f, c)
	a = m.M
	i = f
	k = gt
	goto a
bI:
	gp = m.G38
	if c3 != gp {
		v = f
		goto h
	}
	gq = Fn8885(m, f, c)
	a = m.M
	i = f
	k = gq
	goto a
bJ:
	gu = m.G42
	if c4 != gu {
		v = f
		goto h
	}
	gv = Fn8887(m, f, c)
	a = m.M
	i = f
	k = gv
	goto a
bt:
	gA = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	a3 = gA
	goto bu
aj:
	if bH != 0 {
		J = bH
		goto D
	}
	B = 987
	C = 0
	goto c
aX:
	gF = m.Env.PyNumber_Absolute(m, l)
	a = m.M
	bH = gF
	goto aj
aY:
	gE = Fn8780(m, l)
	a = m.M
	bH = gE
	goto aj
F:
	bL = 0
	aw = Fn8794(m, br, h, bL)
	a = m.M
	if aw == bL {
		dZ = bL
		goto ak
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dJ
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = Fn8663(m, g0, b+116, -2147483647)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
al:
	if ax == 0 {
		dZ = dJ
		goto ak
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g2 = m.G32
	if g1 == g2 {
		goto bK
	}
	ab = 0
	dQ = b + 116
	dR = -2147483646
	ay = x
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	dS = Fn8663(m, ay, dQ, dR)
	a = m.M
	if ab == 0 {
		goto G
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		goto am
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dW
	if dW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	dX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dX {
		goto an
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dY
	if dY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
an:
	if dS != 0 {
		aS = dS
		aT = b
		aU = h
		goto x
	}
	B = 992
	C = h
	goto c
bM:
	du = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	gX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gY = m.G32
	if gX == gY {
		goto bN
	}
	dA = -2147483647
	dB = b + 116
	aa = 0
	av = u
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	dC = Fn8663(m, av, dB, dA)
	a = m.M
	if aa == 0 {
		goto H
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto ap
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	if dC != 0 {
		aS = dC
		aT = b
		aU = h
		goto x
	}
	B = 994
	C = h
	goto c
aT:
	c8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c8 {
		goto ar
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c9
	if c9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[119])))
	da = Fn8839(m, l, gM)
	a = m.M
	if !(0 <= da) {
		B = 991
		C = h
		goto c
	}
	db = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[108])))
	a4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[112])))
	gO = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, gN, a4, gO)
	a = m.M
	if da == 0 {
		goto bP
	}
	if w == 0 {
		goto bQ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		x = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dc + 1
	x = w
	goto F
bP:
	if w == 0 {
		goto bR
	}
	df = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < df {
		u = w
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = df + 1
	u = w
as:
	at = m.Env.PyNumber_TrueDivide(m, br, h)
	a = m.M
	if at != 0 {
		goto bS
	}
	dl = 0
bT:
	dm = 0
	bb = dl
	bc = dm
	bd = b
	be = dm
	bf = h
	bg = u
	bh = 994
	goto L
bQ:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto at
	}
	gP = m.G20
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, dd, gQ)
	a = m.M
	if gR != 0 {
		goto bU
	}
	B = 992
	C = h
	goto c
at:
	de = Fn8673(m, a4)
	a = m.M
	if de != 0 {
		x = de
		goto F
	}
	B = 992
	C = h
	goto c
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bR:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto au
	}
	gS = m.G20
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dg, gT)
	a = m.M
	if gU != 0 {
		goto bV
	}
	B = 994
	C = h
	goto c
au:
	dh = Fn8673(m, a4)
	a = m.M
	if dh != 0 {
		u = dh
		goto as
	}
	B = 994
	C = h
	goto c
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bW:
	dn = 0
	au = Fn8794(m, Z, h, dn)
	a = m.M
	if au != 0 {
		goto bM
	}
	do = dn
	dp = Z
	dq = h
	dr = u
	ds = 994
	goto aU
bS:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	Z = Fn8663(m, gW, b+116, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	if Z != 0 {
		goto bW
	}
	dl = di
	goto bT
bN:
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dw {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dw + 1
bX:
	dx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dx {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dx + 1
bY:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto aw
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	dA = 2
	dB = b + 112
	aa = bK
	av = bJ
	goto bO
ak:
	eI = x
	eJ = dZ
	eK = h
	eL = 992
	goto P
bK:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dM + 1
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dO {
		goto ax
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dP
	if dP != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	ab = bN
	dQ = b + 112
	dR = 3
	ay = bM
	goto bL
aR:
	g7 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	a5 = g7
	goto aS
aP:
	d3 = 0 - az
	goto aQ
aN:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g8 = m.G27
	g9 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[117])))
	if d8 != g8 {
		goto b1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bP&1 == 0 {
		goto b2
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		K = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ea + 1
	K = d
ay:
	ed = 0
	ee = Fn8823(m, K, c)
	a = m.M
	if ed <= ee {
		goto b3
	}
	bS = K
	bT = ed
	bU = 980
	goto B
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
	o = d
	p = e
	q = e
	r = b
	s = c
	t = d6
	goto b
t:
	if aA != 0 {
		K = aA
		goto ay
	}
	af = d
	ag = 980
	ah = e
	goto g
b1:
	hf = m.G25
	if d8 != hf {
		goto b4
	}
	fi = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hg = m.Env.PyFloat_FromDouble(m, base.F64_add(fi, fi))
	a = m.M
	aA = hg
	goto t
b2:
	if bP&-8 != 8 {
		goto b5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bP&2 != 0 {
		goto b6
	}
	ec = eb
b7:
	ha = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(ec)<<1)
	a = m.M
	aA = ha
	goto t
b5:
	hb = m.G27
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+48))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	aA = he
	goto t
b6:
	ec = 0 - eb
	goto b7
b4:
	hh = m.Env.PyNumber_Multiply(m, d, d9)
	a = m.M
	aA = hh
	goto t
b3:
	ef = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
az:
	if ee == 0 {
		goto b8
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hi = m.G27
	hj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[111])))
	if eh != hi {
		goto b9
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bQ&1 == 0 {
		goto ca
	}
	ei = 0
	ej = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ej {
		o = d
		p = ac
		q = e
		r = b
		s = c
		t = ei
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ej + 1
	o = d
	p = ac
	q = e
	r = b
	s = c
	t = ei
	goto b
j:
	if ae == 0 {
		goto cb
	}
	o = d
	p = ae
	q = e
	r = b
	s = c
	t = 0
	goto b
cc:
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ek != 0 {
		goto cd
	}
	eu = et
ce:
	hy = m.Env.PyLong_FromLong(m, eu+1)
	a = m.M
	ae = hy
	goto j
b8:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[117])))
	ad = Fn8888(m, e, ht)
	a = m.M
	if ad != 0 {
		goto cf
	}
	af = d
	ag = 983
	ah = e
	goto g
b9:
	hp = m.G25
	if eh != hp {
		goto cg
	}
	hI = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hq = m.Env.PyFloat_FromDouble(m, base.F64_add(hI, float64(1)))
	a = m.M
	ae = hq
	goto j
ca:
	ek = bQ & 2
	el = int32(uint32(bQ) >> 3)
	if el == 1 {
		goto cc
	}
	if el != 2 {
		goto ch
	}
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ff = hE<<30 | hF
	if ek != 0 {
		goto ci
	}
	fg = ff
cj:
	hk = m.Env.PyLong_FromLongLong(m, fg+1)
	a = m.M
	ae = hk
	goto j
ch:
	hl = m.G27
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	ae = ho
	goto j
ci:
	fg = 0 - ff
	goto cj
cg:
	hr = m.Env.PyNumber_Add(m, e, ac)
	a = m.M
	ae = hr
	goto j
cf:
	bR = 0
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[119])))
	em = Fn8791(m, ad, hv, bR)
	a = m.M
	if !(bR <= em) {
		bS = ad
		bT = bR
		bU = 983
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < en {
		goto aA
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eo
	if eo != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if em == 0 {
		goto ck
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq <= 1073741823 {
		goto cl
	}
	o = d
	p = e
	q = e
	r = b
	s = c
	t = ep
	goto b
ck:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[111])))
	er = 0
	es = Fn8803(m, e, hx, 1, er)
	a = m.M
	if es == er {
		goto cm
	}
	o = d
	p = es
	q = e
	r = b
	s = c
	t = 0
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(e))) = eq + 1
	o = d
	p = e
	q = e
	r = b
	s = c
	t = ep
	goto b
cm:
	af = d
	ag = 986
	ah = e
	goto g
cd:
	eu = 0 - et
	goto ce
cb:
	af = d
	ag = 981
	ah = e
	goto g
aL:
	eA = 107899
	goto aM
aJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if !(eQ <= 1073741823) {
		L = 0
		N = eP
		O = aJ
		P = aK
		Q = aL
		R = aM
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eR
	ba = 0
	if eR != 0 {
		L = ba
		N = ba
		O = aJ
		P = aK
		Q = aL
		R = aM
		goto f
	}
	eS = ba
	eT = aI
	eU = ba
	eV = aJ
	eW = aK
	eX = aL
	eY = aM
	goto M
}
func Fn10345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, eu, b, ev, aU, aV, bg, aW, ew, ex, B, am, ey, ez, eA, an int32
	var bh, c, o, bi, eB, aX, eC, V, bj, ao, eD, eE, eF, bk, bl, bm int32
	var eG, eH, eI, bn, aY, bo, C, eJ, bp, eK, bq, eL, eM, h, aZ, ap int32
	var br, bs, eN, bt, eO, bu, eP, eQ, aq, eR, bv, eS, bw, eT, eU, O int32
	var eV, eW, a0, a1, bx, by, bz, bA, W, P, bB, bC, eX, eY, bD, eZ int32
	var bE, bF, a2, bG, bH, bI, bJ, bK, bL, ar, bM, bN, bO, bP, e0, bQ int32
	var e1, bR, e2, e3, X, as, a3, e4, bS, e5, bT, e6, e7, at, v, e8 int32
	var bU, e9, bV, fa, fb, D, fc, bW, fd, bX, fe, ff, Q, fg, fh, E int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, fi, b8, fj, b9, fk, fl int32
	var ca, au, cb, cc, Y, fm, a4, F, fn, cd, a5, ce, a6, cf, fo, G int32
	var f, g, fp, cg, fq, ch, fr, fs, d, av, ci, cj, ft, a7, fu, Z int32
	var ck, cl, fv, fw, fx, cm, p, fy, cn, fz, co, fA, fB, w, cp, cq int32
	var cr, fC, a8, fD, aa, cs, ct, fE, fF, fG, cu, q, fH, cv, fI, cw int32
	var fJ, fK, R, cx, cy, cz, cA, fL, fM, ab, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, aw, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ac, ad int32
	var ae, cU, ax, cV, cW, cX, ay, az, aA, cY, cZ, H, I, aB, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, fN, aC, J, x, fO, c8, fP, fQ, fR, fS int32
	var fT, a9, c9, ba, da, fU, db, bb, dc, fV, fW, bc, dd, e, de, fX int32
	var df, fY, dg, fZ, f0, r, aD, dh, di, f1, bd, f2, af, dj, dk, f3 int32
	var f4, f5, dl, s, f6, dm, f7, dn, f8, f9, K, do, dp, dq, dr, ds int32
	var dt, du, dv, ga, gb, gc, ag, dw, dx, aE, dy, dz, dA, dB, dC, aF int32
	var dD, dE, dF, aG, dG, dH, dI, dJ, dK, dL, dM, gd, dN, ge, dO, gf int32
	var gg, i, dP, gh, gi, gj, gk, aH, dQ, dR, dS, dT, dU, be, gl, gm int32
	var ah, dV, dW, dX, dY, dZ, d0, d1, aI, aJ, aK, d2, d3, d4, d5, aL int32
	var S, d6, d7, gn, gp, gq, gr, gs, gt, T, y, d8, aM, d9, ea, eb int32
	var ec, ai, ed, ee, t, u, aN, aO, aP, j, k, l, n, aQ, ef, eg int32
	var eh, ei, z, L, A, aj, aR, ej, ek, el, em, en, eo, aS, ep, eq int32
	var er, U, N, aT, es, et, ak, al int32
	var gu int64
	_, _ = eA, eF
	bf = 0
	eu = m.G0
	b = eu - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	ev = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gu
	if l3 == bf {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto d
	}
	if aU == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 13977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 107899
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ao+107279, b)
	a = m.M
d:
	bo = m.G1
	Fn10121(m, bo+13950, 1060, bo+1036)
	a = m.M
	ak = 0
	al = b
f:
	m.G0 = al + 128
	return ak
k:
	aT = *(*int32)(unsafe.Add(a, uint32(N)+60))
	if aT == 0 {
		ak = U
		al = N
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		ak = U
		al = N
		goto f
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		ak = U
		al = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = U
	al = N
	goto f
e:
	aR = *(*int32)(unsafe.Add(a, uint32(L)+120))
	if aR == 0 {
		goto l
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ej {
		goto l
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ek
	if ek != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < el {
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = em
	if em != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(L)+116))
	if aS == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eq
	if eq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
o:
	er = m.G1
	Fn10121(m, er+13950, aj, er+1036)
	a = m.M
	U = 0
	N = L
	goto k
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ == 0 {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ef {
		goto p
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eg
	if eg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
p:
	if l == 0 {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eh {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ei
	if ei != 0 {
		z = j
		L = b
		A = k
		aj = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = j
	L = b
	A = k
	aj = n
	goto e
g:
	j = aN
	k = aO
	l = 0
	n = aP
	goto b
a:
	aN = 0
	aO = t
	aP = u
	goto g
K:
	eJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[121])))
	eK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bq == 0 {
		goto az
	}
	eL = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, C, bp)
	a = m.M
	h = eL
aA:
	aZ = 1062
	ap = 0
	if h == ap {
		t = ap
		u = aZ
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	eN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[122])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bu == 0 {
		goto aB
	}
	eP = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	aq = eP
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	if aq == 0 {
		aN = h
		aO = ap
		aP = aZ
		goto g
	}
	eR = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[123])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bw == 0 {
		goto aD
	}
	eT = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	O = eT
aE:
	if O == 0 {
		aN = h
		aO = ap
		aP = aZ
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eW = m.G32
	if eV == eW {
		goto aF
	}
	W = h
	P = 0
	bB = b + 64 | 4
	bC = -2147483644
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	bD = 0
	eZ = Fn10105(m, W, bB, bC, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eZ
	if P == bD {
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar != 0 {
		goto aH
	}
	bM = 0
	z = bM
	L = b
	A = bM
	aj = 1062
	goto e
aI:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto P
	}
	eG = m.G20
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, bm, eH)
	a = m.M
	if eI != 0 {
		goto aJ
	}
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	t = bn
	u = 1062
	goto a
aK:
	if B == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
r:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bi = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[125])))
	aX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[126])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if V == o {
		goto aI
	}
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	C = V
	goto K
I:
	if l2 != 1 {
		goto ay
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	c = an
	goto r
J:
	aW = 0
	ew = m.G1
	ex = Fn10222(m, l3, l1+l2<<2, b+64, aW, b+60, l2, aU, ew+13977, aW)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ex < aW {
		goto aK
	}
	if l2 != 0 {
		c = B
		goto r
	}
	if B != 0 {
		c = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 13977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 107899
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, am+107279, b+32)
	a = m.M
	goto d
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bg {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bg + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto J
P:
	aY = Fn10124(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aY
	if aY != 0 {
		C = aY
		goto K
	}
	t = 0
	u = 1062
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
az:
	eM = m.Env.PyObject_GetAttr(m, C, bp)
	a = m.M
	h = eM
	goto aA
aB:
	eQ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	aq = eQ
	goto aC
aD:
	eU = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	O = eU
	goto aE
aF:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
aO:
	by = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = by + 1
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	W = a0
	P = a1
	bB = b + 64
	bC = 5
	goto aG
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bO
	if bO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aQ:
	e0 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[122])))
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if bR == 0 {
		goto aR
	}
	e2 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	X = e2
aS:
	as = 1064
	a3 = 0
	if X != 0 {
		goto aT
	}
	j = c
	k = 0
	l = a3
	n = as
	goto b
aR:
	e3 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	X = e3
	goto aS
aT:
	e4 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[123])))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if bT == 0 {
		goto aU
	}
	e6 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	at = e6
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	if at != 0 {
		goto aW
	}
	j = c
	k = X
	l = a3
	n = as
	goto b
aU:
	e7 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	at = e7
	goto aV
aW:
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v == 0 {
		j = c
		k = X
		l = a3
		n = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = X
	e8 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[127])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if bV == 0 {
		goto aX
	}
	fa = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	D = fa
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		goto S
	}
	fc = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[128])))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if bX == 0 {
		goto aZ
	}
	fe = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	Q = fe
a0:
	if Q == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	b7 = 1063
	if E != 0 {
		goto a1
	}
	aN = b4
	aO = 0
	aP = b7
	goto g
aX:
	fb = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	D = fb
	goto aY
S:
	j = c
	k = 0
	l = v
	n = as
	goto b
aZ:
	ff = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	Q = ff
	goto a0
a1:
	fi = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[130])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if b9 == 0 {
		goto a2
	}
	fk = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, E)
	a = m.M
	ca = fk
a3:
	au = 0
	if ca < au {
		j = au
		k = au
		l = au
		n = b7
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto X
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a4 = fm
a4:
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	if F == 0 {
		goto a5
	}
	fn = m.G5
	if F != fn {
		goto a6
	}
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cd != 0 {
		a4 = cd
		goto a4
	}
	a5 = 0
	G = a5
	f = a5
	g = a5
a7:
	fp = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[130])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if ch == 0 {
		goto a8
	}
	fr = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, c, cg)
	a = m.M
	d = fr
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	av = 0
	if d == av {
		ac = av
		ad = av
		ae = av
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
ba:
	cj = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[125])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[131])))
	fu = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ft, a7, fu)
	a = m.M
	if Z == 0 {
		goto bb
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		p = Z
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ck + 1
	p = Z
Y:
	fy = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[132])))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if co == 0 {
		goto bc
	}
	fA = m.T0[co].(func(*base.Module, int32, int32) int32)(m, p, cn)
	a = m.M
	w = fA
bd:
	if w != 0 {
		goto be
	}
	ac = p
	ad = 0
	ae = d
s:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == cU {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	if ac == cX {
		H = ad
		I = ae
		goto u
	}
	ay = ac
	az = ad
	aA = ae
bf:
	cY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cY {
		H = az
		I = aA
		goto u
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cZ
	if cZ != 0 {
		H = az
		I = aA
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	H = az
	I = aA
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aB == 0 {
		goto v
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto v
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	if H == c2 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if I == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	fN = m.G71
	aC = 1067
	if c7 == 0 {
		y = aC
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	x = *(*int32)(unsafe.Add(a, uint32(fN)))
	if J == x {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if c8&67108864 == 0 {
		goto bg
	}
	fP = Fn10132(m, J, x)
	a = m.M
	bc = fP
Z:
	if bc == 0 {
		y = aC
		goto h
	}
y:
	dd = m.G1
	Fn10121(m, dd+13950, 1067, dd+1036)
	a = m.M
	Fn10223(m, Y, b+124, b+120, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bh:
	fX = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[133])))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dg == 0 {
		goto bi
	}
	fZ = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, e, df)
	a = m.M
	r = fZ
bj:
	aD = 1069
	if r != 0 {
		goto bk
	}
	dh = 0
	aI = dh
	aJ = dh
	aK = aD
z:
	d2 = aI
	d3 = aJ
	d4 = aK
	d5 = 0
bl:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	Fn10088(m, d5)
	a = m.M
	Fn10088(m, d3)
	a = m.M
	Fn10088(m, d2)
	a = m.M
	Fn10232(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn10223(m, aL, b+112, b+108, b+104)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10120(m, aL, gn, gp, gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10134(m, aL, gr, gs, gt)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	y = d4
h:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = G
	if aM == 0 {
		goto A
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto A
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ai = 0
	if g == ai {
		t = ai
		u = y
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		t = ai
		u = y
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		t = ai
		u = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = ai
	u = y
	goto a
a2:
	fl = m.Env.PyObject_SetAttr(m, c, b8, E)
	a = m.M
	ca = fl
	goto a3
a6:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ce + 1
bm:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
bn:
	fo = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	f = a6
	g = fo
	goto a7
a8:
	fs = m.Env.PyObject_GetAttr(m, c, cg)
	a = m.M
	d = fs
	goto a9
ab:
	aI = 0
	aJ = r
	aK = aD
	goto z
c:
	gd = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[134])))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if dO == 0 {
		goto bo
	}
	gf = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, c, dN)
	a = m.M
	i = gf
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	dP = 1072
	if i != 0 {
		goto bq
	}
	t = 0
	u = dP
	goto a
ac:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
ad:
	ac = 0
	ad = cT
	ae = d
	goto s
ae:
	cT = 0
	goto ad
bb:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto br
	}
	fv = m.G20
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cl, fw)
	a = m.M
	if fx == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	cm = Fn10124(m, a7)
	a = m.M
	if cm == 0 {
		goto ae
	}
	p = cm
	goto Y
bc:
	fB = m.Env.PyObject_GetAttr(m, p, cn)
	a = m.M
	w = fB
	goto bd
be:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	cr = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[125])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[131])))
	fD = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a8, fD)
	a = m.M
	if aa == 0 {
		goto bs
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		q = aa
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs + 1
	q = aa
ag:
	fH = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[135])))
	fI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cw == 0 {
		goto bt
	}
	fJ = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, q, cv)
	a = m.M
	R = fJ
bu:
	if R != 0 {
		goto bv
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	ay = q
	az = w
	aA = d
	goto bf
ah:
	cT = w
	goto ad
bs:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto bw
	}
	fE = m.G20
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, ct, fF)
	a = m.M
	if fG == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cu = Fn10124(m, a8)
	a = m.M
	if cu == 0 {
		goto ah
	}
	q = cu
	goto ag
bt:
	fK = m.Env.PyObject_GetAttr(m, q, cv)
	a = m.M
	R = fK
	goto bu
bv:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cA = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ab = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cF {
		goto al
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cG
	if cG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto am
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if ab == aw {
		ac = aw
		ad = aw
		ae = cH
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto an
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if f == cM {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto C
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if G == 0 {
		goto D
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto D
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	if g == 0 {
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cS
	if cS == 0 {
		goto ac
	}
	goto c
bg:
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+84))
	if -1 < fR {
		goto i
	}
	if -1 < c8 {
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if fS&1073741824 == 0 {
		goto i
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fT&64 == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if a9 == 0 {
		goto bx
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c9 < 1 {
		y = aC
		goto h
	}
	ba = a9 + 16
	da = c9
by:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fU == x {
		goto y
	}
	db = da + -1
	if db == 0 {
		y = aC
		goto h
	}
	ba = ba + 4
	da = db
	goto by
i:
	fW = m.Env.PyErr_GivenExceptionMatches(m, J, x)
	a = m.M
	bc = fW
	goto Z
bx:
	bb = J
bz:
	if bb == 0 {
		goto bA
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dc != x {
		bb = dc
		goto bz
	}
	goto y
bA:
	fV = m.G23
	bc = base.B2i32(x == fV)
	goto Z
bi:
	f0 = m.Env.PyObject_GetAttr(m, e, df)
	a = m.M
	r = f0
	goto bj
bk:
	di = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[125])))
	bd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[133])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f1, bd, f2)
	a = m.M
	if af == 0 {
		goto bB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		s = af
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dj + 1
	s = af
ao:
	f6 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[138])))
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if dn == 0 {
		goto bC
	}
	f8 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, s, dm)
	a = m.M
	K = f8
bD:
	if K == 0 {
		aI = s
		aJ = r
		aK = aD
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto ap
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	dq = 0
	dr = Fn10258(m, r, K)
	a = m.M
	if dr < dq {
		d2 = dq
		d3 = r
		d4 = aD
		d5 = K
		goto bl
	}
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto aq
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if dr == 0 {
		goto bE
	}
	ga = m.Env.PyThreadState_Get(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10134(m, ga, gb, e, gc)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	aI = ag
	aJ = ag
	aK = 1070
	goto z
bB:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bF
	}
	f3 = m.G20
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_GivenExceptionMatches(m, dk, f4)
	a = m.M
	if f5 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dl = Fn10124(m, bd)
	a = m.M
	if dl == 0 {
		goto ab
	}
	s = dl
	goto ao
bC:
	f9 = m.Env.PyObject_GetAttr(m, s, dm)
	a = m.M
	K = f9
	goto bD
bE:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aE == 0 {
		goto E
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		goto E
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto at
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dB
	if dB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dC
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aF == dC {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	dF = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = G
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	if aG == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto G
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if g == 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto c
	}
	goto ac
bo:
	gg = m.Env.PyObject_GetAttr(m, c, dN)
	a = m.M
	i = gg
	goto bp
bq:
	gh = m.G26
	if i == gh {
		goto au
	}
	gi = m.G14
	if i == gi {
		goto au
	}
	gj = m.G5
	if i != gj {
		goto bG
	}
au:
	gk = m.G26
	dR = base.B2i32(i == gk)
bH:
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dS {
		goto av
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dT
	if dT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	if dR == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
bI:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, gm, b+64, int32(-2147483647), be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if ah != 0 {
		goto bJ
	}
	t = be
	u = 1073
	goto a
bG:
	aH = 0
	dQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dQ < aH {
		j = aH
		k = aH
		l = aH
		n = dP
		goto b
	}
	dR = dQ
	goto bH
j:
	dZ = m.G5
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		U = dZ
		N = b
		goto k
	}
	d1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d1))) = d0 + 1
	U = d1
	N = b
	goto k
bJ:
	dX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dX {
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dY
	if dY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto j
}
func Fn12419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, d6, b, i, D, d7, aA, aB, a5, d8, d9, a6, ea, a7, eb, a8 int32
	var aC, a9, ec, ba, ed, bb, aD, bc, ee, bd, ef, be, aE, bf, eg, bg int32
	var eh, bh, aF, bi, ei, bj, ej, bk, aG, bl, ek, bm, el, bn, aH, bo int32
	var em, bp, en, bq, aI, eo, ac, ep, eq, er, ad, br, bs, aJ, bt, es int32
	var w, et, bu, bv, eu, bw, ev, ew, bx, aK, ex, ey, by, ae, ez, eA int32
	var eB, eC, eD, aL, eE, eF, bz, eG, eH, aM, eI, eJ, bA, eK, eL, aN int32
	var eM, eN, t, E, g, F, G, H, I, J, c, bB, bC, aO, bD, bE int32
	var bF, eO, eP, l, bG, bH, bI, eQ, eR, eS, eT, bJ, bK, bL, bM, aP int32
	var eU, eV, u, eW, eX, aQ, aR, bN, bO, bP, bQ, aS, K, bR, bS, bT int32
	var eY, eZ, L, bU, bV, bW, bX, bY, e0, e1, e2, e3, bZ, e4, b0, e5 int32
	var e6, o, e7, b1, e8, b2, e9, fa, k, b3, b4, aT, fb, b5, b6, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, af, fn, aU, ag, b7, v int32
	var fo, fp, N, b8, b9, ca, fq, fr, O, cb, cc, cd, ce, cf, cg, ch int32
	var ci, fs, aV, ft, P, cj, ck, fu, fv, fw, cl, p, fx, fy, aW, aX int32
	var cm, cn, co, cp, x, Q, cq, cr, cs, R, ct, cu, cv, cw, cx, fz int32
	var fA, cy, cz, cA, cB, cC, cD, cE, h, fB, fC, fD, fE, fF, fG, fH int32
	var fI, cF, fJ, aY, fK, S, cG, cH, fL, fM, fN, fO, fP, cI, cJ, fQ int32
	var aZ, fR, T, cK, cL, fS, fT, fU, fV, fW, cM, cN, cO, cP, a0, fX int32
	var cQ, fY, cR, fZ, j, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, a1, q, gp int32
	var cS, gq, cT, gr, gs, cU, gt, gu, gv, gw, cV, n, cW, cX, cY, gx int32
	var gy, cZ, c0, a2, c1, c2, c3, c4, c5, c6, r, gz, c7, gA, c8, gB int32
	var gC, s, c9, da, gD, gE, a3, a4, db, dc, dd, de, df, U, dg, y int32
	var dh, di, dj, dk, dl, dm, dn, V, W, X, do, dp, ah, ai, dq, dr int32
	var z, A, B, C, d, e, f, ds, Y, Z, aa, dt, du, dv, dw, aj int32
	var dx, dy, ak, dz, dA, al, dB, dC, am, dD, dE, an, dF, dG, ao, dH int32
	var dI, ap, dJ, dK, aq, dL, dM, dN, dO, ar, dP, dQ, as, dR, dS, at int32
	var dT, dU, au, dV, dW, av, dX, dY, aw, dZ, d0, ax, d1, d2, d3, d4 int32
	var d5, ab int32
	var ay, gF, gG, gH, gI int64
	_, _ = er, eB
	az = 0
	d6 = m.G0
	b = d6 - 144
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ay
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == az {
		ab = az
		goto d
	}
	D = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d7
	gF = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	if l3 == 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto f
	}
	if aA == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 28503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 107899
	ez = m.G16
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ae+107279, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dP {
		goto g
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dQ
	if dQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == 0 {
		goto h
	}
	dR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dR {
		goto h
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dS
	if dS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dT {
		goto i
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dU
	if dU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if au == 0 {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dV {
		goto j
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dW
	if dW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av == 0 {
		goto k
	}
	dX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dX {
		goto k
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dY
	if dY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aw == 0 {
		goto l
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dZ {
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d0
	if d0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax == 0 {
		goto m
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto m
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2
	if d2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
m:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= d3 {
		goto I
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d4
	if d4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d5 = m.G1
	Fn12358(m, d5+28498, 313, d5+3254)
	a = m.M
	ab = az
d:
	m.G0 = b + 144
	return ab
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
as:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bC + 1
at:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if bD&268435456 == 0 {
		goto au
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
av:
	bF = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bI = 358
	if l == 0 {
		d = c
		e = g
		f = bI
		goto a
	}
	eQ = m.G26
	if l == eQ {
		goto K
	}
	eR = m.G14
	if l == eR {
		goto K
	}
	eS = m.G5
	if l != eS {
		goto aw
	}
K:
	eT = m.G26
	bK = base.B2i32(l == eT)
ax:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if bK == 0 {
		h = c
		goto M
	}
	aP = 359
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[147])))
	u = Fn12355(m, eV)
	a = m.M
	if u == 0 {
		d = c
		e = g
		f = aP
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eX = m.G32
	if eW == eX {
		goto ay
	}
	aS = 0
	K = u
	bR = b + 64 | 4
	bS = -2147483645
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bT = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eZ
	L = Fn12357(m, K, bR, bS, 0)
	a = m.M
	Fn12346(m, aS)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	if L == 0 {
		d = c
		e = g
		f = aP
		goto a
	}
	Fn12420(m, L)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		d = c
		e = g
		f = aP
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	bY = 359
	if bX == 0 {
		z = c
		A = L
		B = g
		C = bY
		goto c
	}
	d = c
	e = g
	f = bY
a:
	ds = m.G1
	Fn12358(m, ds+28498, f, ds+3254)
	a = m.M
	Y = d
	Z = 0
	aa = e
O:
	dt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto o
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dy
	if dy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dz {
		goto p
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dA
	if dA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		goto q
	}
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dD {
		goto r
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dE
	if dE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto s
	}
	dF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dF {
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dG
	if dG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		goto t
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dH {
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI
	if dI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ap == 0 {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dK
	if dK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= dN {
		ab = Z
		goto d
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		ab = Z
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ab = Z
	goto d
R:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eE
	if 1073741823 < aL {
		goto aA
	}
	eF = m.G5
	bz = aL + 1
	*(*int32)(unsafe.Add(a, uint32(eF))) = bz
	aM = bz
aB:
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eI
	if 1073741823 < aM {
		goto aC
	}
	eJ = m.G5
	bA = aM + 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bA
	aN = bA
aD:
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eM
	if 1073741823 < aN {
		goto aE
	}
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN))) = aN + 1
aE:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	E = t
	g = t
	F = t
	G = t
	H = t
	I = t
	J = t
	goto n
S:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	aL = eD
	goto R
G:
	if l2 != 1 {
		goto ar
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	es = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(es)))
	if w < 1073741824 {
		goto aG
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = et
aH:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	eu = *(*int32)(unsafe.Add(a, uint32(bv)))
	aK = eu
aI:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ex
	if 1073741823 < aK {
		goto S
	}
	ey = m.G5
	by = aK + 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = by
	aL = by
	goto R
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
H:
	d8 = m.G1
	d9 = Fn12398(m, l3, l1+l2<<2, b+64, i, b+112, l2, aA, d8+28503, 1)
	a = m.M
	if d9 < 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 != 0 {
		aC = a6
		goto aJ
	}
	ea = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < a7 {
		goto aK
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = a7 + 1
aK:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	aC = a8
aJ:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a9 != 0 {
		aD = a9
		goto aL
	}
	ec = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ba {
		goto aM
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ba + 1
aM:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	aD = bb
aL:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc != 0 {
		aE = bc
		goto aN
	}
	ee = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bd {
		goto aO
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bd + 1
aO:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	aE = be
aN:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf != 0 {
		aF = bf
		goto aP
	}
	eg = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bg {
		goto aQ
	}
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eh))) = bg + 1
aQ:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	aF = bh
aP:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi != 0 {
		aG = bi
		goto aR
	}
	ei = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bj {
		goto aS
	}
	ej = m.G5
	*(*int32)(unsafe.Add(a, uint32(ej))) = bj + 1
aS:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	aG = bk
aR:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl != 0 {
		aH = bl
		goto aT
	}
	ek = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bm {
		goto aU
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bm + 1
aU:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	aH = bn
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo != 0 {
		aI = bo
		goto aV
	}
	em = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < bp {
		goto aW
	}
	en = m.G5
	*(*int32)(unsafe.Add(a, uint32(en))) = bp + 1
aW:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	aI = bq
aV:
	if l2 != 0 {
		E = aI
		g = aC
		F = aH
		G = aD
		H = aE
		I = aF
		J = aG
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eo != 0 {
		E = aI
		g = aC
		F = aH
		G = aD
		H = aE
		I = aF
		J = aG
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 28503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 107899
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, ac+107279, b+32)
	a = m.M
	goto f
aq:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	goto H
aY:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	if w < 1073741822 {
		goto aZ
	}
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ev
	goto S
aG:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	if w != 1073741823 {
		goto aY
	}
	goto aH
aZ:
	ew = m.G5
	bx = w + 3
	*(*int32)(unsafe.Add(a, uint32(ew))) = bx
	aK = bx
	goto aI
aA:
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aM = eH
	goto aB
aC:
	eK = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aN = eL
	goto aD
c:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = z
	e = B
	f = C
	goto a
T:
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dq {
		d = c
		e = g
		f = ai
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dr
	if dr != 0 {
		d = c
		e = g
		f = ai
		goto a
	}
	z = c
	A = ah
	B = g
	C = ai
	goto c
w:
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		d = V
		e = g
		f = X
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dp
	if dp == 0 {
		z = V
		A = W
		B = g
		C = X
		goto c
	}
	d = V
	e = g
	f = X
	goto a
x:
	V = c
	W = c
	X = 365
	goto w
y:
	gz = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[150])))
	gA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if c8 == 0 {
		goto a0
	}
	gB = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, r, c7)
	a = m.M
	s = gB
a1:
	if s != 0 {
		goto a2
	}
	V = h
	W = r
	X = 371
	goto w
U:
	f0 = m.G5
	if G == f0 {
		goto V
	}
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[151])))
	f3 = m.Env.PyDict_SetItem(m, i, f2, G)
	a = m.M
	if 0 <= f3 {
		goto V
	}
	d = h
	e = j
	f = 375
	goto a
z:
	fX = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < cQ {
		goto W
	}
	fY = m.G5
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = cR
	if cR != 0 {
		goto W
	}
	fZ = m.G5
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
W:
	j = a0
	goto U
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		d = c
		e = g
		f = bI
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	cP = 358
	if cO != 0 {
		d = c
		e = g
		f = cP
		goto a
	}
	z = c
	A = l
	B = g
	C = cP
	goto c
M:
	fB = m.G5
	if g != fB {
		j = g
		goto U
	}
	fC = m.G5
	if E != fC {
		goto b
	}
	fD = m.G5
	if F != fD {
		goto b
	}
	fE = m.G5
	if J != fE {
		goto b
	}
	fF = m.G5
	if H != fF {
		goto b
	}
	fG = m.G5
	if G != fG {
		goto b
	}
	fH = m.G5
	if I != fH {
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fI != 0 {
		goto b
	}
	cF = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[152])))
	aY = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[153])))
	fK = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, aY, fK)
	a = m.M
	if S == 0 {
		goto a4
	}
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		r = S
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cG + 1
	r = S
	goto y
au:
	e0 = m.G38
	if aO == e0 {
		goto A
	}
	if bD&134217728 != 0 {
		goto A
	}
	e1 = m.G38
	e2 = m.Env.PyType_IsSubtype(m, aO, e1)
	a = m.M
	if e2 != 0 {
		goto A
	}
	e3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[154])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b0 == 0 {
		goto a5
	}
	e5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = e5
a6:
	if o != 0 {
		goto a7
	}
	d = c
	e = g
	f = 364
	goto a
aw:
	bJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bJ < 0 {
		goto a3
	}
	bK = bJ
	goto ax
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + 1
a8:
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bO {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bO + 1
a9:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto X
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	aS = aR
	K = aQ
	bR = b + 64
	bS = 4
	goto az
A:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
ba:
	ci = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[152])))
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[155])))
	ft = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fs, aV, ft)
	a = m.M
	if P == 0 {
		goto bb
	}
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cj {
		p = P
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cj + 1
	p = P
Y:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fy = m.G32
	if fx == fy {
		goto bc
	}
	x = 0
	Q = p
	cq = b + 68
	cr = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	cs = 0
	R = Fn12357(m, Q, cq, cr, cs)
	a = m.M
	if x == cs {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cv {
		goto Z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cw
	if cw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	cx = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cy = m.Env.PyObject_VectorcallMethod(m, fA, b+64, int32(-2147483645), int32(0))
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if cy != 0 {
		goto be
	}
	d = c
	e = g
	f = 365
	goto a
a5:
	e6 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = e6
	goto a6
a7:
	e7 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[157])))
	e8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if b2 == 0 {
		goto bf
	}
	e9 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, o, b1)
	a = m.M
	k = e9
bg:
	if k != 0 {
		goto bh
	}
	ah = o
	ai = 364
	goto T
bf:
	fa = m.Env.PyObject_GetAttr(m, o, b1)
	a = m.M
	k = fa
	goto bg
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fb = m.G33
	if aT != fb {
		goto bi
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b5 <= 1073741823 {
		goto bj
	}
	v = k
C:
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[158])))
	N = m.Env.PyUnicode_Concat(m, fp, v)
	a = m.M
	if N != 0 {
		goto bk
	}
	ah = v
	ai = 363
	goto T
ad:
	if 1073741823 < aU {
		v = ag
		goto C
	}
	b7 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		v = ag
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = ag
	goto C
bi:
	fc = m.G27
	if aT != fc {
		goto bl
	}
	fd = m.G27
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
	ff = m.T0[fe].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	af = ff
ae:
	if af != 0 {
		goto bm
	}
	V = c
	W = k
	X = 364
	goto w
bj:
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	aU = b6
	ag = k
	goto ad
bl:
	fg = m.G25
	if aT == fg {
		fh = m.G25
		fi = *(*int32)(unsafe.Add(a, uint32(fh)+44))
		fj = m.T0[fi].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		af = fj
		goto ae
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[159])))
	fm = m.Env.PyObject_Format(m, k, fl)
	a = m.M
	af = fm
	goto ae
bm:
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = fn
	ag = af
	goto ad
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto af
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	O = Fn12357(m, fr, b+68, -2147483647, ca)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	cd = 363
	if O == 0 {
		d = c
		e = g
		f = cd
		goto a
	}
	Fn12420(m, O)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		d = c
		e = g
		f = cd
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	cg = 363
	if cf == 0 {
		z = c
		A = O
		B = g
		C = cg
		goto c
	}
	d = c
	e = g
	f = cg
	goto a
bb:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bn
	}
	fu = m.G20
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, ck, fv)
	a = m.M
	if fw == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cl = Fn12360(m, aV)
	a = m.M
	if cl == 0 {
		goto x
	}
	p = cl
	goto Y
bc:
	aW = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cm {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cm + 1
bo:
	cn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn + 1
bp:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	x = aX
	Q = aW
	cq = b + 64
	cr = 2
	goto bd
be:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ai
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	h = cy
	goto M
b:
	cJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[152])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[160])))
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, aZ, fR)
	a = m.M
	if T == 0 {
		goto bq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		a0 = T
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cK + 1
	a0 = T
	goto z
a4:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto aj
	}
	fL = m.G20
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.G5
	fO = m.Env.PyErr_GivenExceptionMatches(m, cH, fM)
	a = m.M
	if fO != 0 {
		goto br
	}
	d = h
	e = fN
	f = 371
	goto a
aj:
	fP = m.G5
	cI = Fn12360(m, aY)
	a = m.M
	if cI != 0 {
		r = cI
		goto y
	}
	d = h
	e = fP
	f = 371
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bq:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ak
	}
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.G5
	fV = m.Env.PyErr_GivenExceptionMatches(m, cL, fT)
	a = m.M
	if fV != 0 {
		goto bs
	}
	d = h
	e = fU
	f = 373
	goto a
ak:
	fW = m.G5
	cM = Fn12360(m, aZ)
	a = m.M
	if cM != 0 {
		a0 = cM
		goto z
	}
	d = h
	e = fW
	f = 373
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
V:
	f4 = m.G5
	if F == f4 {
		goto bt
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[161])))
	f7 = m.Env.PyDict_SetItem(m, i, f6, F)
	a = m.M
	if !(0 <= f7) {
		d = h
		e = j
		f = 377
		goto a
	}
bt:
	f8 = m.G5
	if E == f8 {
		goto bu
	}
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[162])))
	gb = m.Env.PyDict_SetItem(m, i, ga, E)
	a = m.M
	if !(0 <= gb) {
		d = h
		e = j
		f = 379
		goto a
	}
bu:
	gc = m.G5
	if H == gc {
		goto bv
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[163])))
	gf = m.Env.PyDict_SetItem(m, i, ge, H)
	a = m.M
	if !(0 <= gf) {
		d = h
		e = j
		f = 381
		goto a
	}
bv:
	gg = m.G5
	if I == gg {
		goto bw
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[164])))
	gj = m.Env.PyDict_SetItem(m, i, gi, I)
	a = m.M
	if !(0 <= gj) {
		d = h
		e = j
		f = 383
		goto a
	}
bw:
	gk = m.G5
	if J == gk {
		goto bx
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[165])))
	gn = m.Env.PyDict_SetItem(m, i, gm, J)
	a = m.M
	if !(0 <= gn) {
		d = h
		e = j
		f = 385
		goto a
	}
bx:
	a1 = 386
	q = m.Env.PyDict_Copy(m, i)
	a = m.M
	if q == 0 {
		d = h
		e = j
		f = a1
		goto a
	}
	gp = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[166])))
	gq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gq)+64))
	if cT == 0 {
		goto by
	}
	gr = m.G1
	gs = m.Env.Py_EnterRecursiveCall(m, gr+14230)
	a = m.M
	if gs != 0 {
		goto D
	}
	cU = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, j, cS, q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cU != 0 {
		n = cU
		goto al
	}
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt != 0 {
		goto D
	}
	gu = m.G1
	gv = m.G24
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetString(m, gw, gu+53532)
	a = m.M
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		d = h
		e = j
		f = a1
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	c6 = 386
	if c5 == 0 {
		z = h
		A = q
		B = j
		C = c6
		goto c
	}
	d = h
	e = j
	f = c6
	goto a
al:
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto am
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cY + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	cZ = m.Env.PyObject_VectorcallMethod(m, gy, b+64, int32(-2147483646), int32(0))
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c0 {
		goto E
	}
	a2 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		c2 = a2
		goto bA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto E
	}
	c2 = c1
bA:
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if cZ == 0 {
		d = h
		e = j
		f = a1
		goto a
	}
	Y = h
	Z = cZ
	aa = j
	goto O
by:
	cV = m.Env.PyObject_Call(m, j, cS, q)
	a = m.M
	if cV == 0 {
		goto D
	}
	n = cV
	goto al
a0:
	gC = m.Env.PyObject_GetAttr(m, r, c7)
	a = m.M
	s = gC
	goto a1
a2:
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	gD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gE = m.G32
	if gD == gE {
		goto bB
	}
	df = -2147483647
	U = s
	dg = b + 68
	y = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	dh = 0
	di = Fn12357(m, U, dg, df, dh)
	a = m.M
	if y == dh {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	dn = m.G5
	if di != 0 {
		Y = h
		Z = di
		aa = dn
		goto O
	}
	d = h
	e = dn
	f = 371
	goto a
bB:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	db = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < db {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = db + 1
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	df = 2
	U = a3
	dg = b + 64
	y = a4
	goto bC
}
