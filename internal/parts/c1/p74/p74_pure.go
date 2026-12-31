//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p73"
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
	eE = m.Env.PyErr_Format(m, eD, an+107209, b+80)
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
	gH = m.Env.PyErr_Format(m, gG, aH+107209, b+112)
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
	fN = m.Env.PyErr_Format(m, fM, fK+72129, b)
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
	m.Env.PyErr_SetString(m, fx, fv+53462)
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
	gm = m.Env.PyErr_Format(m, gl, dK+56032, b+64)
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
	f6 = m.Env.PyErr_Format(m, f5, f3+107293, b+32)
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
	f9 = m.Env.PyErr_Format(m, f8, dh+56032, b+48)
	a = m.M
	y = i
	z = a8
	A = dg
	goto c
bS:
	di = 107829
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
	dL = 107829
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
	gC = m.Env.PyErr_Format(m, gB, gz+72129, b+16)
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
func Fn2248(m *base.Module) int32 {
	a := m.M
	var bs, b, an, c, N, bt, bu, bv, bw, bx, ao, F, by, bz, bA, bB int32
	var bC, bD, ap, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var aq, O, bQ, bR, bS, bT, bU, ar, P, bV, bW, bX, bY, bZ, as, Q int32
	var b0, b1, b2, b3, b4, at, G, b5, b6, b7, b8, b9, ca, au, R, cb int32
	var cc, cd, ce, cf, av, q, cg, ch, ci, cj, ck, cl, cm, aw, H, cn int32
	var co, cp, cq, cr, cs, ax, r, ct, cu, cv, cw, cx, cy, cz, ay, S int32
	var cA, cB, cC, cD, cE, az, T, cF, cG, cH, cI, cJ, aA, U, cK, cL int32
	var cM, cN, cO, aB, h, cP, cQ, cR, aC, cS, cT, cU, cV, aD, I, cW int32
	var cX, cY, cZ, c0, c1, aE, f, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var aF, i, db, dc, dd, de, df, dg, dh, di, aG, V, dj, dk, dl, dm int32
	var dn, aH, W, do, dp, dq, dr, ds, aI, X, dt, du, dv, dw, dx, aJ int32
	var J, dy, dz, dA, dB, dC, dD, aK, s, dE, dF, dG, dH, dI, dJ, dK int32
	var aL, t, dL, dM, dN, dO, dP, dQ, dR, aM, u, dS, dT, dU, dV, dW int32
	var dX, dY, aN, v, dZ, d0, d1, d2, d3, d4, d5, aO, w, d6, d7, d8 int32
	var d9, ea, eb, ec, aP, Y, ed, ee, ef, eg, eh, aQ, K, ei, ej, ek int32
	var el, em, en, aR, d, eo, ep, eq, er, es, et, eu, ev, aS, ew, ex int32
	var ey, ez, aT, x, eA, eB, eC, eD, eE, eF, eG, aU, Z, eH, eI, eJ int32
	var eK, eL, aV, L, eM, aW, eN, eO, eP, eQ, aX, aa, eR, eS, eT, eU int32
	var eV, aY, j, eW, eX, eY, eZ, e0, e1, e2, e3, aZ, y, e4, e5, e6 int32
	var e7, e8, e9, fa, a0, ab, fb, fc, fd, fe, ff, a1, ac, fg, fh, fi int32
	var fj, fk, a2, ad, fl, fm, fn, fo, fp, a3, g, fq, a4, fr, fs, ft int32
	var fu, fv, fw, fx, a5, z, fy, fz, fA, fB, fC, fD, fE, a6, ae, fF int32
	var fG, fH, fI, fJ, a7, A, fK, fL, fM, fN, fO, fP, fQ, a8, af, fR int32
	var fS, fT, fU, fV, a9, ag, fW, fX, fY, fZ, f0, ba, ah, f1, f2, f3 int32
	var f4, f5, bb, k, f6, f7, f8, f9, ga, gb, gc, gd, bc, ai, ge, gf int32
	var gg, gh, gi, bd, l, gj, gk, gl, gm, gn, gp, gq, gr, be, B, gs int32
	var gt, gu, gv, gw, gx, gy, bf, aj, gz, gA, gB, gC, gD, bg, n, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, bh, o, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, bi, p, gU, gV, gW, gX, gY, gZ, g0, g1, bj, C, g2, g3, g4 int32
	var g5, g6, g7, g8, bk, D, g9, ha, hb, hc, hd, he, hf, bl, E, hg int32
	var hh, hi, hj, hk, hl, hm, bm, bn, bo, al, bp, am, bq, br, ak int32
	bs = m.G0
	b = bs - 288
	m.G0 = b
	an = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ak = an
		goto b
	}
	N = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	bx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	ao = Fn2267(m, b+236, b+240, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17]))) = ao
	if ao == 0 {
		goto a
	}
	F = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[15])))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	ap = Fn2267(m, b+232, b+240, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))) = ap
	if ap == 0 {
		goto a
	}
	e = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bP
	aq = Fn2267(m, b+228, b+240, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = aq
	if aq == 0 {
		goto a
	}
	O = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	ar = Fn2267(m, b+224, b+240, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[37]))) = ar
	if ar == 0 {
		goto a
	}
	P = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	bY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[25])))
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	as = Fn2267(m, b+220, b+240, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39]))) = as
	if as == 0 {
		goto a
	}
	Q = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[36])))
	at = Fn2267(m, b+216, b+240, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[41]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	b9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	au = Fn2267(m, b+212, b+240, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	ce = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[48])))
	av = Fn2267(m, b+208, b+240, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49]))) = av
	if av == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[53])))
	aw = Fn2267(m, b+204, b+240, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54]))) = aw
	if aw == 0 {
		goto a
	}
	H = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	ax = Fn2267(m, b+200, b+240, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59]))) = ax
	if ax == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	cz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	ay = Fn2267(m, b+196, b+240, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	cD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	cE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[36])))
	az = Fn2267(m, b+192, b+240, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[65]))) = az
	if az == 0 {
		goto a
	}
	T = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	cI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	cJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[36])))
	aA = Fn2267(m, b+188, b+240, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[67]))) = aA
	if aA == 0 {
		goto a
	}
	U = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	cN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	aB = Fn2267(m, b+184, b+240, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70]))) = aB
	if aB == 0 {
		goto a
	}
	h = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cR
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aC
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	aD = Fn2267(m, b+180, b+240, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))) = aD
	if aD == 0 {
		goto a
	}
	I = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	aE = Fn2267(m, b+176, b+240, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77]))) = aE
	if aE == 0 {
		goto a
	}
	f = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	da = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	aF = Fn2267(m, b+172, b+240, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))) = aF
	if aF == 0 {
		goto a
	}
	i = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	aG = Fn2267(m, b+168, b+240, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	aH = Fn2267(m, b+164, b+240, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[93]))) = aH
	if aH == 0 {
		goto a
	}
	W = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	dr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	ds = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	aI = Fn2267(m, b+160, b+240, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[96]))) = aI
	if aI == 0 {
		goto a
	}
	X = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	dw = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	dx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	aJ = Fn2267(m, b+156, b+240, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[100]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103])))
	aK = Fn2267(m, b+152, b+240, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104]))) = aK
	if aK == 0 {
		goto a
	}
	s = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	aL = Fn2267(m, b+148, b+240, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110]))) = aL
	if aL == 0 {
		goto a
	}
	t = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	dQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	dR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	aM = Fn2267(m, b+144, b+240, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	dX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	aN = Fn2267(m, b+140, b+240, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = aN
	if aN == 0 {
		goto a
	}
	v = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	aO = Fn2267(m, b+136, b+240, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123]))) = aO
	if aO == 0 {
		goto a
	}
	w = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	aP = Fn2267(m, b+132, b+240, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128]))) = aP
	if aP == 0 {
		goto a
	}
	Y = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[130])))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	aQ = Fn2267(m, b+128, b+240, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[131]))) = aQ
	if aQ == 0 {
		goto a
	}
	K = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	em = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	en = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[135])))
	aR = Fn2267(m, b+124, b+240, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136]))) = aR
	if aR == 0 {
		goto a
	}
	d = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aS
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	aT = Fn2267(m, b+120, b+240, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))) = aT
	if aT == 0 {
		goto a
	}
	x = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	eF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	eG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	aU = Fn2267(m, b+116, b+240, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[146]))) = aU
	if aU == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[137])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	aV = Fn2267(m, b+112, b+240, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[148]))) = aV
	if aV == 0 {
		goto a
	}
	L = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eM
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	eN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	eP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[60])))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	aX = Fn2267(m, b+108, b+240, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151]))) = aX
	if aX == 0 {
		goto a
	}
	aa = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153])))
	aY = Fn2267(m, b+104, b+240, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[154]))) = aY
	if aY == 0 {
		goto a
	}
	j = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	aZ = Fn2267(m, b+100, b+240, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157]))) = aZ
	if aZ == 0 {
		goto a
	}
	y = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	e9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	fa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	a0 = Fn2267(m, b+96, b+240, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	fe = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[162])))
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36])))
	a1 = Fn2267(m, b+92, b+240, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[163]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	fj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[165])))
	fk = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	a2 = Fn2267(m, b+88, b+240, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[166]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[168])))
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[36])))
	a3 = Fn2267(m, b+84, b+240, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[169]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fq
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a4
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	a5 = Fn2267(m, b+80, b+240, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172]))) = a5
	if a5 == 0 {
		goto a
	}
	z = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	fE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	a6 = Fn2267(m, b+76, b+240, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175]))) = a6
	if a6 == 0 {
		goto a
	}
	ae = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	a7 = Fn2267(m, b+72, b+240, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[179]))) = a7
	if a7 == 0 {
		goto a
	}
	A = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	fP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[89])))
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181])))
	a8 = Fn2267(m, b+68, b+240, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[182]))) = a8
	if a8 == 0 {
		goto a
	}
	af = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	fU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[184])))
	fV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[36])))
	a9 = Fn2267(m, b+64, b+240, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[185]))) = a9
	if a9 == 0 {
		goto a
	}
	ag = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	ba = Fn2267(m, b+60, b+240, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188]))) = ba
	if ba == 0 {
		goto a
	}
	ah = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[190])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[191])))
	bb = Fn2267(m, b+56, b+240, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[192]))) = bb
	if bb == 0 {
		goto a
	}
	k = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	bc = Fn2267(m, b+52, b+240, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196]))) = bc
	if bc == 0 {
		goto a
	}
	ai = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[198])))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[36])))
	bd = Fn2267(m, b+48, b+240, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[199]))) = bd
	if bd == 0 {
		goto a
	}
	l = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	gq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	gr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	be = Fn2267(m, b+44, b+240, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202]))) = be
	if be == 0 {
		goto a
	}
	B = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	gx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	bf = Fn2267(m, b+40, b+240, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205]))) = bf
	if bf == 0 {
		goto a
	}
	aj = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	gC = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[207])))
	gD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[36])))
	bg = Fn2267(m, b+36, b+240, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[208]))) = bg
	if bg == 0 {
		goto a
	}
	n = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	gK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	gL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	bh = Fn2267(m, b+32, b+240, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210]))) = bh
	if bh == 0 {
		goto a
	}
	o = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	gS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	gT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	bi = Fn2267(m, b+28, b+240, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212]))) = bi
	if bi == 0 {
		goto a
	}
	p = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	bj = Fn2267(m, b+24, b+240, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218]))) = bj
	if bj == 0 {
		goto a
	}
	C = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	g7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[220])))
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	bk = Fn2267(m, b+20, b+240, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222]))) = bk
	if bk == 0 {
		goto a
	}
	D = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	he = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	hf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	bl = Fn2267(m, b+16, b+240, hd, he, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226]))) = bl
	if bl == 0 {
		goto a
	}
	E = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	hl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	hm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
	bm = Fn2267(m, b+12, b+240, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[230]))) = bm
	if bm == 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		ak = 0
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	al = 0
	if bo == al {
		br = al
		goto c
	}
	ak = al
b:
	m.G0 = b + 288
	return ak
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = br
	goto b
a:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		ak = an
		goto b
	}
	am = -1
	bq = bp + am
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		ak = am
		goto b
	}
	br = am
	goto c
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
	gh = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[233])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 64302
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
	fi = m.Env.PyErr_Format(m, fh, J+107209, b)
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
	Fn3552(m, e1+64272, 173, e1+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 64302
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 29282
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, aL+107209, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[234])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[235])))
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[236])))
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
	Fn3552(m, c9+64272, s, c9+3459)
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
	fW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[235])))
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[237])))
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
	w = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[238])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[239])))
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
	Fn3552(m, eF+64272, A, eF+3459)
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
	e5 = Fn3650(m, l3, l1+l2<<2, b+64, b+96, l2, aS, e4+64302)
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
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[240])))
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
	af = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[240])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[241])))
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
	r = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[242])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[243])))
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
	y = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[244])))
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
func Fn3982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, d1, c, d2, aF, aG, a4, aH, d3, d4, ac, at, d5, d6, d7, au int32
	var a5, b, d8, a6, d9, a7, ea, av, eb, ec, ed, a8, a9, ee, K, ba int32
	var bb, ef, eg, d, bc, aI, bd, be, bf, eh, bg, ei, bh, ej, ek, L int32
	var bi, el, em, en, eo, bj, bk, bl, bm, bn, ep, bo, eq, bp, er, es int32
	var e, al, et, bq, eu, ev, aJ, br, ew, aK, bs, aL, S, ex, ey, ez int32
	var eA, eB, aw, bt, bu, eC, bv, eD, ax, aM, bw, bx, by, bz, bA, am int32
	var bB, aN, aO, aP, eE, eF, aQ, bC, eG, aR, bD, eH, aS, bE, aT, T int32
	var eI, eJ, eK, eL, eM, ay, bF, bG, eN, eO, eP, eQ, eR, bH, eS, eT int32
	var eU, eV, eW, bI, eX, eY, eZ, e0, U, e1, e2, e3, e4, e5, az, bJ int32
	var bK, aU, aV, Y, e6, e7, aW, f, bL, bM, bN, e8, aX, e9, an, bO int32
	var bP, fa, fb, fc, bQ, g, fd, bR, fe, bS, ff, fg, P, E, fh, bT int32
	var fi, bU, fj, fk, h, fl, bV, fm, bW, fn, fo, i, I, fp, bX, fq int32
	var bY, fr, fs, j, N, ft, bZ, fu, b0, fv, fw, A, Q, fx, b1, fy int32
	var b2, fz, fA, C, V, fB, b3, fC, b4, fD, fE, D, Z, fF, b5, fG int32
	var b6, fH, fI, F, ad, fJ, b7, fK, b8, fL, fM, J, aj, fN, b9, fO int32
	var ca, fP, fQ, W, cb, aY, fR, cc, fS, cd, fT, fU, O, aA, ce, cf int32
	var fV, cg, fW, ch, fX, fY, R, ci, cj, ck, cl, cm, cn, fZ, co, f0 int32
	var cp, f1, f2, X, aZ, f3, cq, f4, cr, f5, f6, aa, cs, f7, ct, f8 int32
	var cu, f9, ga, ae, gb, gc, a0, a1, cv, cw, cx, cy, cz, ak, af, cA int32
	var gd, ag, cB, ah, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, ge, da, gf, db, gg, gh, dc, dd, de, gi int32
	var df, gj, dg, gk, gl, dh, gm, di, gn, dj, gp, gq, a2, dk, G, k int32
	var l, B, n, o, p, q, r, s, t, u, v, w, x, y, z, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, ao int32
	var aB, aC, dR, dS, dT, dU, H, dV, aD, dW, dX, ai, ab, aE, dY, dZ int32
	var d0, ap, aq int32
	var gr int64
	var gs, gt, ar, as float64
	_, _ = d7, ed
	a3 = 0
	d1 = m.G0
	c = d1 - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a3
	d2 = m.G1
	gr = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gr
	if l3 == a3 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto f
	}
	if aF == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 56549
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av + 107829
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, av+107209, c)
	a = m.M
f:
	d0 = m.G1
	Fn3811(m, d0+56520, 1117, d0+1634)
	a = m.M
	ap = 0
	aq = c
i:
	m.G0 = aq + 128
	return ap
F:
	if K == 0 {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
an:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bb
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	d = m.Env.PyObject_VectorcallMethod(m, eg, c+64, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto j
	}
	aI = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		be = aI
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto j
	}
	be = bd
ao:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if d == 0 {
		goto G
	}
	eh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[247])))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bh == 0 {
		goto ap
	}
	ej = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, b, bg)
	a = m.M
	L = ej
aq:
	bi = 1132
	if L == 0 {
		H = bi
		goto c
	}
	el = m.G26
	if L == el {
		goto H
	}
	em = m.G14
	if L == em {
		goto H
	}
	en = m.G5
	if L != en {
		goto ar
	}
H:
	eo = m.G26
	bl = base.B2i32(L == eo)
as:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	if bl == 0 {
		goto at
	}
	ep = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[248])))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bp == 0 {
		goto au
	}
	er = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, b, bo)
	a = m.M
	e = er
av:
	if e == 0 {
		H = bi
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	et = m.G25
	if al != et {
		goto aw
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = m.G25
	if bq != eu {
		goto ax
	}
	gs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	gt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(gs, gt) != 0 {
		goto d
	}
	f = 1
a:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if f == 0 {
		goto K
	}
at:
	bN = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[249])))
	aX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[250])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aX, e9)
	a = m.M
	if an == 0 {
		goto ay
	}
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bO {
		g = an
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bO + 1
	g = an
L:
	fd = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[251])))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if bS == 0 {
		goto az
	}
	ff = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, b, bR)
	a = m.M
	P = ff
aA:
	E = 0
	if P != 0 {
		goto aB
	}
	dk = 1134
aC:
	G = 0
	k = G
	l = E
	B = g
	n = dk
	o = G
	p = G
	q = G
	r = G
	s = G
	t = G
	u = G
	v = G
	w = G
	x = G
	y = G
	z = G
b:
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if z == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	if P == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto m
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto n
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if w == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto u
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dJ {
		goto v
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto w
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto x
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if l == 0 {
		H = n
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		H = n
		goto c
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		H = n
		goto c
	}
	dT = l
	dU = n
aD:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	H = dU
c:
	dV = m.G1
	Fn3811(m, dV+56520, H, dV+1634)
	a = m.M
	aD = 0
aE:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		ai = aD
		ab = c
		goto y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		ai = aD
		ab = c
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ai = aD
	ab = c
y:
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+60))
	if aE == 0 {
		ap = ai
		aq = ab
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dY {
		ap = ai
		aq = ab
		goto i
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dZ
	if dZ != 0 {
		ap = ai
		aq = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ap = ai
	aq = ab
	goto i
aF:
	ee = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	K = ee
	goto F
aG:
	if ac == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
z:
	d8 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[252])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if a7 == 0 {
		goto aF
	}
	ea = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	K = ea
	goto F
D:
	if l2 != 1 {
		goto am
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	b = au
	goto z
E:
	aH = 0
	d3 = m.G1
	d4 = Fn3972(m, l3, l1+l2<<2, c+64, aH, c+60, l2, aF, d3+56549, aH)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d4 < aH {
		goto aG
	}
	if l2 != 0 {
		b = ac
		goto z
	}
	if ac != 0 {
		b = ac
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at + 56549
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at + 107829
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, at+107209, c+32)
	a = m.M
	goto f
al:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aG
	goto E
N:
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		H = aC
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		H = aC
		goto c
	}
	dT = aB
	dU = aC
	goto aD
h:
	aB = ao
	aC = 1132
	goto N
G:
	bk = m.G1
	Fn3811(m, bk+56520, 1131, bk+1634)
	a = m.M
	ai = 0
	ab = c
	goto y
ap:
	ek = m.Env.PyObject_GetAttr(m, b, bg)
	a = m.M
	L = ek
	goto aq
ar:
	bj = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bj {
		bl = bj
		goto as
	}
	ao = L
	goto h
aJ:
	k = R
	l = ae
	B = ak
	n = 1133
	o = h
	p = i
	q = aa
	r = X
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = af
	goto b
K:
	gm = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[247])))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if dj == 0 {
		goto aK
	}
	gp = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, b, di)
	a = m.M
	a2 = gp
aL:
	if a2 != 0 {
		aD = a2
		goto aE
	}
	H = 1150
	goto c
au:
	es = m.Env.PyObject_GetAttr(m, b, bo)
	a = m.M
	e = es
	goto av
A:
	f = base.B2i32(aW != 0)
	goto a
d:
	f = 0
	goto a
aM:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = e6 - e7
	goto A
e:
	if Y < 0 {
		ao = e
		goto h
	}
	f = Y
	goto a
B:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	Y = aV
	goto e
g:
	U = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if U == 0 {
		ao = e
		goto h
	}
	e1 = m.G26
	if U == e1 {
		goto O
	}
	e2 = m.G14
	if U == e2 {
		goto O
	}
	e3 = m.G5
	if U != e3 {
		goto aN
	}
O:
	e4 = m.G26
	az = base.B2i32(U == e4)
aO:
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		Y = az
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bK
	if bK != 0 {
		Y = az
		goto e
	}
	aU = U
	aV = az
	goto B
aw:
	eC = m.G27
	if al != eC {
		goto aP
	}
	if e == d {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eD = m.G27
	if bv != eD {
		goto aQ
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax != aM {
		goto aR
	}
	am = int32(uint32(ax) >> 3)
aS:
	if am != 0 {
		goto aT
	}
	f = 0
	goto a
ax:
	ev = m.G27
	if bq != ev {
		goto g
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aJ) {
		goto aU
	}
	br = 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(ar, base.F64_convert_i32_s(ew*(br-aJ&3))) != 0 {
		goto d
	}
	f = br
	goto a
aU:
	aK = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ar)<<1) {
		f = aK
		goto a
	}
	bs = aJ & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto aV
	}
	aL = 1
	if uint32(aL) < uint32(bs) {
		f = aL
		goto a
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		f = aL
		goto a
	}
aW:
	S = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if S == 0 {
		ao = e
		goto h
	}
	ex = m.G26
	if S == ex {
		goto P
	}
	ey = m.G14
	if S == ey {
		goto P
	}
	ez = m.G5
	if S != ez {
		goto aX
	}
P:
	eA = m.G26
	aw = base.B2i32(S == eA)
aY:
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		Y = aw
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu == 0 {
		aU = S
		aV = aw
		goto B
	}
	Y = aw
	goto e
aV:
	if bs == 0 {
		f = aK
		goto a
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		f = aK
		goto a
	}
	goto aW
aX:
	eB = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	aw = eB
	goto aY
aP:
	eN = m.G33
	if al != eN {
		goto aZ
	}
	if e == d {
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G33
	if eO != eP {
		goto g
	}
	eQ = m.Env.PyUnicode_Equal(m, e, d)
	a = m.M
	f = base.B2i32(eQ == 0)
	goto a
aQ:
	eG = m.G25
	if bv != eG {
		goto g
	}
	as = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aR) {
		goto a0
	}
	bD = 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(as, base.F64_convert_i32_s(eH*(bD-aR&3))) != 0 {
		f = bD
		goto a
	}
	goto d
aR:
	bw = 3
	bx = ax & bw
	if bx != aM&bw {
		f = 1
		goto a
	}
	by = 1
	bz = 3
	bA = int32(uint32(ax) >> (uint(bz) % 32))
	if base.B2i32(bA-int32(uint32(aM)>>(uint(bz)%32)) != 0)&base.B2i32(bx != by) != 0 {
		f = by
		goto a
	}
	am = bA
	goto aS
aT:
	if am == 1 {
		goto aM
	}
	bB = am<<2 + 8
	aN = am
	aO = e + bB
	aP = d + bB
a1:
	eE = *(*int32)(unsafe.Add(a, uint32(aO)))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = eE - eF
	if uint32(aN) < 2 {
		aW = aQ
		goto A
	}
	bC = -4
	if aQ == 0 {
		aN = aN + -1
		aO = aO + bC
		aP = aP + bC
		goto a1
	}
	aW = aQ
	goto A
a0:
	aS = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(as)<<1) {
		f = aS
		goto a
	}
	bE = aR & 3
	if base.F64_ge(as, float64(0)) == 0 {
		goto a2
	}
	aT = 1
	if uint32(aT) < uint32(bE) {
		f = aT
		goto a
	}
	if base.F64_lt(as, float64(1.073741824e+09)) != 0 {
		f = aT
		goto a
	}
a3:
	T = m.Env.PyObject_RichCompare(m, e, d, int32(3))
	a = m.M
	if T == 0 {
		ao = e
		goto h
	}
	eI = m.G26
	if T == eI {
		goto Q
	}
	eJ = m.G14
	if T == eJ {
		goto Q
	}
	eK = m.G5
	if T != eK {
		goto a4
	}
Q:
	eL = m.G26
	ay = base.B2i32(T == eL)
a5:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		Y = ay
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG == 0 {
		aU = T
		aV = ay
		goto B
	}
	Y = ay
	goto e
a2:
	if bE == 0 {
		f = aS
		goto a
	}
	if base.F64_gt(as, float64(-1.073741824e+09)) != 0 {
		f = aS
		goto a
	}
	goto a3
a4:
	eM = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	ay = eM
	goto a5
aZ:
	eR = m.G42
	if al != eR {
		goto a6
	}
	if e == d {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = m.G42
	if bH != eS {
		goto a7
	}
	eT = Fn3983(m, e, d)
	a = m.M
	f = eT
	goto a
a6:
	eW = m.G38
	if al != eW {
		goto g
	}
	if e == d {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eX = m.G38
	if bI != eX {
		goto a8
	}
	eY = Fn3985(m, e, d)
	a = m.M
	f = eY
	goto a
a7:
	eU = m.G38
	if bH != eU {
		goto g
	}
	eV = Fn3984(m, e, d)
	a = m.M
	f = eV
	goto a
a8:
	eZ = m.G42
	if bI != eZ {
		goto g
	}
	e0 = Fn3986(m, e, d)
	a = m.M
	f = e0
	goto a
aN:
	e5 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	az = e5
	goto aO
ay:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	fa = m.G20
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, bP, fb)
	a = m.M
	if fc != 0 {
		goto a9
	}
	H = 1133
	goto c
R:
	bQ = Fn3814(m, aX)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto L
	}
	H = 1133
	goto c
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
az:
	fg = m.Env.PyObject_GetAttr(m, b, bR)
	a = m.M
	P = fg
	goto aA
aB:
	fh = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[253])))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if bU == 0 {
		goto ba
	}
	fj = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, b, bT)
	a = m.M
	h = fj
bb:
	if h != 0 {
		goto bc
	}
	dk = 1135
	goto aC
ba:
	fk = m.Env.PyObject_GetAttr(m, b, bT)
	a = m.M
	h = fk
	goto bb
bc:
	fl = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[254])))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bW == 0 {
		goto bd
	}
	fn = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	i = fn
be:
	if i != 0 {
		goto bf
	}
	I = 0
	k = I
	l = E
	B = g
	n = 1136
	o = h
	p = I
	q = I
	r = I
	s = I
	t = I
	u = I
	v = I
	w = I
	x = I
	y = I
	z = I
	goto b
bd:
	fo = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	i = fo
	goto be
bf:
	fp = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[255])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if bY == 0 {
		goto bg
	}
	fr = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, b, bX)
	a = m.M
	j = fr
bh:
	if j != 0 {
		goto bi
	}
	N = 0
	k = N
	l = E
	B = g
	n = 1137
	o = h
	p = i
	q = N
	r = N
	s = N
	t = N
	u = N
	v = N
	w = N
	x = N
	y = N
	z = N
	goto b
bg:
	fs = m.Env.PyObject_GetAttr(m, b, bX)
	a = m.M
	j = fs
	goto bh
bi:
	ft = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[256])))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if b0 == 0 {
		goto bj
	}
	fv = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, b, bZ)
	a = m.M
	A = fv
bk:
	if A != 0 {
		goto bl
	}
	Q = 0
	k = Q
	l = E
	B = g
	n = 1138
	o = h
	p = i
	q = Q
	r = Q
	s = Q
	t = Q
	u = Q
	v = Q
	w = Q
	x = Q
	y = j
	z = Q
	goto b
bj:
	fw = m.Env.PyObject_GetAttr(m, b, bZ)
	a = m.M
	A = fw
	goto bk
bl:
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[257])))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b2 == 0 {
		goto bm
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b, b1)
	a = m.M
	C = fz
bn:
	if C != 0 {
		goto bo
	}
	V = 0
	k = V
	l = E
	B = g
	n = 1139
	o = h
	p = i
	q = V
	r = V
	s = V
	t = V
	u = V
	v = V
	w = V
	x = A
	y = j
	z = V
	goto b
bm:
	fA = m.Env.PyObject_GetAttr(m, b, b1)
	a = m.M
	C = fA
	goto bn
bo:
	fB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[258])))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b4 == 0 {
		goto bp
	}
	fD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, b, b3)
	a = m.M
	D = fD
bq:
	if D != 0 {
		goto br
	}
	Z = 0
	k = Z
	l = E
	B = g
	n = 1140
	o = h
	p = i
	q = Z
	r = Z
	s = Z
	t = Z
	u = Z
	v = Z
	w = C
	x = A
	y = j
	z = Z
	goto b
bp:
	fE = m.Env.PyObject_GetAttr(m, b, b3)
	a = m.M
	D = fE
	goto bq
br:
	fF = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[259])))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if b6 == 0 {
		goto bs
	}
	fH = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	F = fH
bt:
	if F != 0 {
		goto bu
	}
	ad = 0
	k = ad
	l = E
	B = g
	n = 1141
	o = h
	p = i
	q = ad
	r = ad
	s = ad
	t = ad
	u = ad
	v = D
	w = C
	x = A
	y = j
	z = ad
	goto b
bs:
	fI = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	F = fI
	goto bt
bu:
	fJ = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[260])))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if b8 == 0 {
		goto bv
	}
	fL = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	J = fL
bw:
	if J != 0 {
		goto bx
	}
	aj = 0
	k = aj
	l = E
	B = g
	n = 1142
	o = h
	p = i
	q = aj
	r = aj
	s = aj
	t = aj
	u = F
	v = D
	w = C
	x = A
	y = j
	z = aj
	goto b
bv:
	fM = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	J = fM
	goto bw
bx:
	fN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[261])))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ca == 0 {
		goto by
	}
	fP = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, b, b9)
	a = m.M
	W = fP
bz:
	cb = 1143
	if W != 0 {
		goto bA
	}
	aY = 0
	cj = cb
	ck = aY
	cl = aY
	cm = aY
bB:
	cn = 0
	k = cn
	l = E
	B = g
	n = cj
	o = h
	p = i
	q = ck
	r = cl
	s = cm
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = cn
	goto b
by:
	fQ = m.Env.PyObject_GetAttr(m, b, b9)
	a = m.M
	W = fQ
	goto bz
bC:
	fZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[262])))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cp == 0 {
		goto bD
	}
	f1 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, b, co)
	a = m.M
	X = f1
bE:
	if X != 0 {
		goto bF
	}
	aZ = 0
	k = R
	l = E
	B = g
	n = 1145
	o = h
	p = i
	q = aZ
	r = aZ
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = aZ
	goto b
bA:
	fR = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[260])))
	fS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cd == 0 {
		goto bG
	}
	fT = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, W, cc)
	a = m.M
	O = fT
bH:
	if O != 0 {
		goto bI
	}
	aA = 0
	k = W
	l = E
	B = g
	n = cb
	o = h
	p = i
	q = aA
	r = aA
	s = aA
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = aA
	goto b
bG:
	fU = m.Env.PyObject_GetAttr(m, W, cc)
	a = m.M
	O = fU
	goto bH
bI:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
S:
	fV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[263])))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if ch == 0 {
		goto bJ
	}
	fX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, b, cg)
	a = m.M
	R = fX
bK:
	if R != 0 {
		goto bC
	}
	ci = 0
	cj = 1144
	ck = ci
	cl = ci
	cm = O
	goto bB
bJ:
	fY = m.Env.PyObject_GetAttr(m, b, cg)
	a = m.M
	R = fY
	goto bK
bD:
	f2 = m.Env.PyObject_GetAttr(m, b, co)
	a = m.M
	X = f2
	goto bE
bF:
	f3 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[264])))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cr == 0 {
		goto bL
	}
	f5 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, b, cq)
	a = m.M
	aa = f5
bM:
	if aa != 0 {
		goto bN
	}
	cs = 0
	k = R
	l = E
	B = g
	n = 1146
	o = h
	p = i
	q = cs
	r = X
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = cs
	goto b
bL:
	f6 = m.Env.PyObject_GetAttr(m, b, cq)
	a = m.M
	aa = f6
	goto bM
bN:
	f7 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[265])))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cu == 0 {
		goto bO
	}
	f9 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, b, ct)
	a = m.M
	ae = f9
bP:
	if ae != 0 {
		goto bQ
	}
	k = R
	l = E
	B = g
	n = 1147
	o = h
	p = i
	q = aa
	r = X
	s = O
	t = J
	u = F
	v = D
	w = C
	x = A
	y = j
	z = 0
	goto b
bO:
	ga = m.Env.PyObject_GetAttr(m, b, ct)
	a = m.M
	ae = ga
	goto bP
bQ:
	gb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gc = m.G32
	if gb == gc {
		goto bR
	}
	cz = c + 64 | 4
	ak = g
	af = 0
	cA = -2147483648
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	gd = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[266])))
	if ag == 0 {
		goto aJ
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cB + 1
bT:
	ah = m.Env.PyObject_Vectorcall(m, ak, cz, cA, ag)
	a = m.M
	if af == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto T
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto V
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cK {
		goto W
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cL
	if cL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c2 {
		goto af
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c3
	if c3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	c4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ag:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto ai
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	if ah != 0 {
		goto bU
	}
	H = 1133
	goto c
bR:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cv + 1
bV:
	cw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cw + 1
bW:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	cz = c + 64
	ak = a0
	af = a1
	cA = 1
	goto bS
bU:
	ge = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[247])))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gf)+76))
	if db == 0 {
		goto bX
	}
	gg = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, b, da, ah)
	a = m.M
	dc = gg
bY:
	if 0 <= dc {
		goto bZ
	}
	aB = ah
	aC = 1133
	goto N
bX:
	gh = m.Env.PyObject_SetAttr(m, b, da, ah)
	a = m.M
	dc = gh
	goto bY
bZ:
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	gi = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[248])))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dg == 0 {
		goto b0
	}
	gk = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, b, df, d)
	a = m.M
	dh = gk
b1:
	if 0 <= dh {
		goto K
	}
	H = 1149
	goto c
b0:
	gl = m.Env.PyObject_SetAttr(m, b, df, d)
	a = m.M
	dh = gl
	goto b1
aK:
	gq = m.Env.PyObject_GetAttr(m, b, di)
	a = m.M
	a2 = gq
	goto aL
}
func Fn4146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, fb, b, d, aV, fc, fd, aW, bN, fe, ff, fg, fh, bO, aX, fi int32
	var bP, fj, fk, o, bQ, fl, fm, bR, bS, bT, aY, bU, aj, fn, bV, fo int32
	var aZ, ak, al, am, bW, an, ao, ap, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, a0, a1, a2, c, X, a3, a4, a5, aq, k, x, s, l, Y, fp int32
	var fq, b6, fr, a6, b7, a7, b8, b9, a8, a9, ba, ar, ca, as, cb, cc int32
	var cd, ce, fs, bb, ft, Z, cf, cg, fu, fv, fw, ch, fx, fy, fz, ci int32
	var bc, y, fA, cj, bd, fB, ck, fC, fD, D, z, fE, fF, P, aa, cl int32
	var cm, be, bf, cn, co, at, u, au, E, cp, fG, F, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, bg, fH, G, cA, cB, H, fI, cC, cD, fJ int32
	var fK, cE, A, fL, cF, cG, I, cH, cI, cJ, av, fM, J, cK, fN, Q int32
	var ab, cL, cM, bh, bi, cN, cO, aw, B, K, ax, cP, ac, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, fO, bj, L, fP, cZ, bk, c0, bl, c1, fQ int32
	var ay, az, aA, c2, bm, c3, fR, v, fS, fT, R, S, c4, c5, bn, bo int32
	var c6, c7, C, aB, N, aC, c8, e, c9, da, db, dc, dd, fU, bp, fV int32
	var fW, fX, fY, fZ, f0, de, df, f1, dg, dh, di, dj, f2, f3, f4, f5 int32
	var dk, f6, f7, aD, f8, f9, ga, gb, gc, gd, ge, n, gf, gg, gh, gi int32
	var gj, gk, gl, bq, gm, gn, gp, gq, gr, dl, br, dm, gs, gt, gu, f int32
	var gv, dn, gw, gx, gy, gz, gA, gB, gC, gD, do, bs, dp, gE, dq, dr int32
	var gF, ds, dt, ad, du, dv, gG, dw, gH, dx, dy, T, gI, gJ, aE, dz int32
	var dA, dB, j, bt, dC, dD, bu, dE, dF, aF, dG, dH, aG, dI, dJ, aH int32
	var dK, dL, aI, dM, dN, dO, gK, gL, gM, U, gN, dP, gO, gP, gQ, dQ int32
	var gR, gS, gT, gU, p, dR, dS, dT, dU, gV, gW, gX, gY, gZ, bv, dV int32
	var dW, g0, g1, g2, g3, bw, dX, aJ, dY, dZ, d0, d1, ae, aK, d2, d3 int32
	var aL, d4, d5, d6, aM, d7, d8, d9, aN, ea, eb, ec, aO, ed, ee, ef int32
	var eg, eh, ei, ej, g4, ek, g5, el, g6, g7, g8, em, g9, ha, hb, hc int32
	var w, en, eo, ep, eq, bx, hd, he, by, er, es, et, eu, ev, ew, hf int32
	var O, ex, bz, bA, g, h, i, aP, ey, ez, eA, eB, eC, eD, af, aQ int32
	var eE, eF, aR, eG, eH, hg, eI, eJ, hh, q, hi, r, hj, hk, hl, hm int32
	var eK, hn, eL, bB, eM, bC, bD, eN, eO, bE, eP, ho, ag, eQ, bF, bG int32
	var eR, hp, eS, bH, V, hq, hr, hs, aS, bI, eT, bJ, eU, ht, eV, bK int32
	var eW, hu, eX, ah, bL, hv, bM, aT, eY, eZ, aU, e0, e1, e2, hw, hx int32
	var W, ai, e3, e4, hy, hz, e5, e6, e7, e8, hA, e9 int32
	var fa int64
	_, _ = gk, gr
	t = 0
	fb = m.G0
	b = fb - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aV = b + 48
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fc {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		e9 = t
	}
aD:
	m.G0 = b + 80
	return e9
V:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e9 = hA
	goto aD
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4062(m, l0)
	a = m.M
	goto V
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto m
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eG {
		goto n
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eH
	if eH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hg == 0 {
		goto k
	}
	eI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	if eJ != 0 {
		goto aE
	}
	q = 0
aF:
	hi = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(hi)))
	if q == r {
		goto aG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+84))
	if -1 < hk {
		goto o
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if hl&64 == 0 {
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < eK {
		goto W
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if hn&64 == 0 {
		goto W
	}
	eL = 1
	if q == r {
		ag = eL
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if bB == 0 {
		goto aH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 1 <= eM {
		goto aI
	}
	eQ = 0
aJ:
	bM = eQ
X:
	if bM == 0 {
		goto c
	}
aG:
	Fn4148(m, eI, b+44, b+76, b+72)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aT == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
p:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
q:
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e2 + 49487
	hw = m.G6
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	W = m.Env.PyObject_CallFunction(m, hx, e2+29282, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W != 0 {
		goto aK
	}
	if ai == 0 {
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e3 {
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e4
	if e4 == 0 {
		e7 = ai
		goto Y
	}
c:
	e8 = m.G1
	Fn4052(m, e8+95317, af, e8+2928)
	a = m.M
	goto k
a:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eA {
		goto s
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eB
	if eB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if g == 0 {
		af = h
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eC {
		af = h
		goto f
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eD
	if eD != 0 {
		af = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = h
	goto f
t:
	g = bz
	h = bA
	i = 0
	goto a
u:
	aq = a0
	k = a1
	x = a2
	s = a3
	l = a4
	Y = a5
v:
	switch aq {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	Fn4034(m, s)
	a = m.M
	Fn4034(m, Y)
	a = m.M
	Fn4034(m, k)
	a = m.M
	if l == 0 {
		O = k
		goto d
	}
	g4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[267])))
	g5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = *(*int32)(unsafe.Add(a, uint32(g5)+64))
	if el != 0 {
		goto aN
	}
	g6 = m.Env.PyObject_Call(m, l, ek, int32(0))
	a = m.M
	w = g6
w:
	en = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if w == 0 {
		goto aa
	}
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		O = w
		goto d
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		O = w
		goto d
	}
	bx = w
aO:
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	O = bx
d:
	aq = 0
	k = O
	goto v
aC:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = fa
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = fa
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l2 == bZ {
		goto aP
	}
	a0 = 2
	a1 = b2
	a2 = b5
	c = bY
	X = b4
	a3 = b0
	a4 = b1
	a5 = b3
	goto u
aB:
	fd = m.G5
	if l2 == fd {
		goto aQ
	}
	aW = 0
	bN = 64
	if l2 == aW {
		bz = aW
		bA = bN
		goto t
	}
	fe = m.G1
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+68759)
	a = m.M
	bz = aW
	bA = bN
	goto t
aQ:
	fh = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[268])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if bP == 0 {
		goto aR
	}
	fj = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, aX, bO)
	a = m.M
	o = fj
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	if o != 0 {
		goto aT
	}
	af = 65
	goto f
aR:
	fk = m.Env.PyObject_GetAttr(m, aX, bO)
	a = m.M
	o = fk
	goto aS
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fl = m.G11
	if bQ == fl {
		goto aU
	}
	fm = m.G13
	if bQ != fm {
		goto aV
	}
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if bR <= 1073741823 {
		goto aW
	}
	an = 0
	ao = o
	ap = 0
x:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	a0 = bX
	a1 = t
	a2 = an
	c = ao
	X = ap
	a3 = t
	a4 = t
	a5 = t
	goto u
ab:
	if 1073741823 < aZ {
		an = ak
		ao = al
		ap = am
		goto x
	}
	bW = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		an = ak
		ao = al
		ap = am
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	an = ak
	ao = al
	ap = am
	goto x
aV:
	aY = 0
	bU = 65
	aj = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aj == aY {
		bz = aY
		bA = bU
		goto t
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fn)+112))
	if bV == 0 {
		g = aY
		h = bU
		i = aj
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = fo
	ak = -1
	al = aj
	am = bV
	goto ab
aW:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	bT = 0
	aZ = bS
	ak = bT
	al = o
	am = bT
	goto ab
aP:
	a0 = 1
	a1 = b2
	a2 = b5
	c = bY
	X = b4
	a3 = b0
	a4 = b1
	a5 = b3
	goto u
ac:
	g = ex
	h = 66
	i = c
	goto a
aa:
	ex = 0
	goto ac
aX:
	aq = 2
	k = ay
	x = ar
	s = az
	l = A
	Y = aA
	goto v
l:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		goto k
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = ew + 1
	goto k
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
y:
	by = 0
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		g = by
		h = z
		i = c
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		g = by
		h = z
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = by
	h = z
	i = c
	goto a
aZ:
	hd = m.G4
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.Env.PyErr_SetObject(m, he, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto y
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto A
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
A:
	dO = m.G1
	Fn4052(m, dO+94560, 67, dO+2928)
	a = m.M
	Fn4148(m, l1, b+64, b+56, b+60)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gM
	U = m.Env.PyTuple_FromArray(m, b+44, int32(3))
	a = m.M
	if U == 0 {
		goto B
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gN)+64))
	if dP != 0 {
		goto a0
	}
	gO = m.Env.PyObject_Call(m, l, U, int32(0))
	a = m.M
	p = gO
C:
	dR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dS
	if dS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if p == 0 {
		goto B
	}
	gV = m.G26
	if p == gV {
		goto ag
	}
	gW = m.G14
	if p == gW {
		goto ag
	}
	gX = m.G5
	if p != gX {
		goto a1
	}
ag:
	gY = m.G26
	bv = base.B2i32(p == gY)
a2:
	dV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dV {
		goto ah
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dW
	if dW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	if bv < 0 {
		goto B
	}
	if bv != 0 {
		goto a3
	}
	g0 = m.Env.PyThreadState_Get(m)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4078(m, g0, g1, g2, g3)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
B:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = Y
	if aJ == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dY {
		goto D
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dZ
	if dZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto E
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d1
	if d1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	ae = 0
	aK = 66
	if k == ae {
		g = ae
		h = aK
		i = c
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		g = ae
		h = aK
		i = c
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		g = ae
		h = aK
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = ae
	h = aK
	i = c
	goto a
aL:
	if X != 0 {
		goto a4
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fq = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fp != fq {
		goto a5
	}
	if b6 <= x {
		goto l
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fr+x<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if b7 < 1073741824 {
		b9 = b7
		a8 = a6
		goto ai
	}
	a9 = a6
aj:
	ar = x + 1
	ca = a9
a6:
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ca
	if as == 0 {
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cb {
		goto F
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cc
	if cc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	ce = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[269])))
	bb = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[270])))
	ft = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bb, ft)
	a = m.M
	if Z == cd {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	y = Z
a9:
	fA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[271])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ck == 0 {
		goto ba
	}
	fC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, bd, cj)
	a = m.M
	D = fC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	z = 66
	if D != 0 {
		goto bc
	}
	g = 0
	h = z
	i = c
	goto a
a7:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto ak
	}
	fx = m.G20
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, ch, fy)
	a = m.M
	if fz != 0 {
		goto bd
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	ex = ci
	goto ac
be:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto l
	}
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn4083(m, cg, fv)
	a = m.M
	if fw != 0 {
		goto aY
	}
	g = 0
	h = 65
	i = c
	goto a
a4:
	ba = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	if ba == 0 {
		goto be
	}
	ar = x
	ca = ba
	goto a6
ai:
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
	a9 = a8
	goto aj
a5:
	if b6 <= x {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c+x<<2+16)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b8 {
		a9 = a7
		goto aj
	}
	b9 = b8
	a8 = a7
	goto ai
ak:
	bc = Fn4054(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	if bc == 0 {
		goto aa
	}
	y = bc
	goto a9
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ba:
	fD = m.Env.PyObject_GetAttr(m, bd, cj)
	a = m.M
	D = fD
	goto bb
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fF = m.G32
	if fE == fF {
		goto bf
	}
	at = aV
	u = 0
	au = -2147483648
	E = y
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	cp = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	F = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[273])))
	if F == 0 {
		g = u
		h = z
		i = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cq + 1
bg:
	cr = m.Env.PyObject_Vectorcall(m, E, at, au, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if u == 0 {
		goto H
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto H
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto al
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cw {
		goto am
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	if cx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto an
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	if cr == bg {
		g = bg
		h = z
		i = c
		goto a
	}
	fH = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[274])))
	H = m.Env.X_PyType_Lookup(m, cA, cB)
	a = m.M
	if H == 0 {
		goto bh
	}
	fI = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fI)+136))
	if cC != 0 {
		goto bi
	}
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		A = H
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
	A = H
ao:
	fL = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[275])))
	I = m.Env.X_PyType_Lookup(m, cF, cG)
	a = m.M
	if I == 0 {
		goto aZ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+136))
	if cI != 0 {
		goto bj
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = I
	cK = cH
bl:
	fN = m.G32
	if cK == fN {
		goto bm
	}
	aw = -2147483648
	B = 0
	K = J
	ax = aV
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	ac = Fn4045(m, K, ax, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if B == cP {
		goto J
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto ap
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if ac == cU {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto aq
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fO
bn:
	L = *(*int32)(unsafe.Add(a, uint32(bj)))
	if L == 0 {
		goto bo
	}
	fP = m.G5
	if L != fP {
		goto bp
	}
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cZ != 0 {
		bj = cZ
		goto bn
	}
	bk = 0
	ay = bk
	az = bk
	aA = bk
bq:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c3 {
		v = bm
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c3 + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = fR
br:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G32
	if fS == fT {
		goto bs
	}
	C = c2
	aB = aV
	N = v
	aC = -2147483648
K:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	e = Fn4045(m, N, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	if C == c8 {
		goto L
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	if e == dd {
		goto bt
	}
	fU = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[276])))
	if bp != fV {
		goto bu
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fW == 0 {
		goto bv
	}
	fX = m.G1
	fY = m.G6
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	m.Env.PyErr_SetString(m, fZ, fX+4460)
	a = m.M
	j = -1
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if j == 1 {
		goto bw
	}
	if j != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto aX
bf:
	P = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cl + 1
bx:
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	be = 1
	bf = b + 44
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		at = bf
		u = aa
		au = be
		E = P
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		at = bf
		u = aa
		au = be
		E = P
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	at = bf
	u = aa
	au = be
	E = P
	goto G
bj:
	av = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, I, G, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	if av == 0 {
		goto y
	}
	fM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	J = av
	cK = fM
	goto bl
bz:
	g = 0
	h = z
	i = c
	goto a
bi:
	cE = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, H, G, cA)
	a = m.M
	if cE == 0 {
		goto bz
	}
	A = cE
	goto ao
bh:
	fJ = m.G4
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.Env.PyErr_SetObject(m, fK, cB)
	a = m.M
	g = 0
	h = z
	i = c
	goto a
bm:
	Q = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL + 1
bA:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bh = 1
	bi = b + 44
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		aw = bh
		B = ab
		K = Q
		ax = bi
		goto I
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		aw = bh
		B = ab
		K = Q
		ax = bi
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aw = bh
	B = ab
	K = Q
	ax = bi
	goto I
bp:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c0 + 1
bC:
	bl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c1 + 1
bD:
	fQ = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	ay = fQ
	az = bl
	aA = L
	goto bq
bs:
	R = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c4 + 1
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c5 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	bn = 1
	bo = b + 44
	c6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c6 {
		C = R
		aB = bo
		N = S
		aC = bn
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c7
	if c7 != 0 {
		C = R
		aB = bo
		N = S
		aC = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = R
	aB = bo
	N = S
	aC = bn
	goto K
h:
	aq = 1
	k = ay
	x = ar
	s = az
	l = A
	Y = aA
	goto v
bt:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aG == 0 {
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto h
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto h
av:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = dB
	goto b
bG:
	gI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gJ = Fn4082(m, gI, b+68)
	a = m.M
	if gJ != 0 {
		goto bH
	}
	aE = 0
bI:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		j = aE
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		j = aE
		goto b
	}
	dB = aE
	goto av
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T
	j = 1
	goto b
bu:
	di = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	if di == 0 {
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == 0 {
		goto aw
	}
	f2 = m.T0[dj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	n = f2
M:
	if n != 0 {
		goto bJ
	}
	Fn4147(m, e)
	a = m.M
	j = -1
	goto b
bv:
	f0 = m.G5
	de = Fn4067(m, e, f0, b+68)
	a = m.M
	if de != 1 {
		j = de
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < df {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = df + 1
bK:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f1)+40))
	if dg == 0 {
		T = e
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	if dh == 0 {
		T = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dh
	T = e
	goto e
bL:
	gG = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	dw = m.T0[gG].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	if dw == 0 {
		goto bG
	}
	gH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gH)+40))
	if dx == 0 {
		T = f
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if dy == 0 {
		T = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dy
	T = f
	goto e
N:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		j = ad
		goto b
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv == 0 {
		dB = ad
		goto av
	}
	j = ad
	goto b
bM:
	gE = m.G5
	dq = Fn4067(m, f, gE, b+68)
	a = m.M
	if dq != 1 {
		ad = dq
		goto N
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dr + 1
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gF)+40))
	if ds == 0 {
		goto ax
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if dt == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dt
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	ad = 1
	goto N
ay:
	gB = m.G1
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+68886)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		j = -1
		goto b
	}
	bs = -1
	dp = do + bs
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		j = bs
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = bs
	goto b
O:
	gv = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[276])))
	if dn != gw {
		goto bL
	}
	gx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if gx == 0 {
		goto bM
	}
	gy = m.G1
	gz = m.G6
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	m.Env.PyErr_SetString(m, gA, gy+4460)
	a = m.M
	ad = -1
	goto N
bJ:
	gl = m.Env.PyIter_Check(m, n)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if gl != 0 {
		goto bO
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gm
	gn = m.G1
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+107558, b+16)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		j = -1
		goto b
	}
	br = -1
	dm = dl + br
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		j = br
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = br
	goto b
bP:
	gf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gg
	gh = m.G1
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, gh+49882, b+32)
	a = m.M
	j = -1
	goto b
aw:
	f3 = m.G59
	if bp != f3 {
		goto az
	}
	f4 = m.Env.PyGen_GetCode(m, e)
	a = m.M
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+25)))
	if f5&1 == 0 {
		goto az
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= dk {
		f = e
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dk + 1
	f = e
	goto O
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[277])))
	aD = m.Env.PyObject_VectorcallMethod(m, f7, b+44, int32(-2147483647), int32(0))
	a = m.M
	if aD != 0 {
		n = aD
		goto M
	}
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_ExceptionMatches(m, f9)
	a = m.M
	if ga == 0 {
		n = aD
		goto M
	}
	gb = m.G1
	gc = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[277])))
	ge = m.Env.PyObject_HasAttr(m, e, gd)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, gc)
	a = m.M
	if ge == 0 {
		goto bP
	}
	n = aD
	goto M
bO:
	gs = m.G60
	gt = m.G1
	if bq == gs {
		goto ay
	}
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[276])))
	if bq == gu {
		goto ay
	}
	f = n
	goto O
bH:
	aE = -1
	goto bI
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto V
a3:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto Q
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == d6 {
		goto R
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto R
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == d9 {
		goto S
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = Y
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	if aO == ed {
		goto T
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ee {
		goto T
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ef
	if ef != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	if s == 0 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eg {
		goto U
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eh
	if eh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	if k == 0 {
		O = k
		goto d
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		O = k
		goto d
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		O = k
		goto d
	}
	bx = k
	goto aO
a0:
	gP = m.G1
	gQ = m.Env.Py_EnterRecursiveCall(m, gP+14230)
	a = m.M
	if gQ != 0 {
		p = 0
		goto C
	}
	dQ = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, l, U, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dQ != 0 {
		p = dQ
		goto C
	}
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR != 0 {
		goto bQ
	}
	gS = m.G1
	gT = m.G24
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	m.Env.PyErr_SetString(m, gU, gS+53462)
	a = m.M
bQ:
	p = 0
	goto C
a1:
	gZ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = gZ
	goto a2
aN:
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+14230)
	a = m.M
	if g8 != 0 {
		w = 0
		goto w
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, l, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		w = em
		goto w
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		goto bR
	}
	ha = m.G1
	hb = m.G24
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+53462)
	a = m.M
bR:
	w = 0
	goto w
aE:
	hh = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	q = hh
	goto aF
o:
	hv = m.Env.PyErr_GivenExceptionMatches(m, q, r)
	a = m.M
	bM = hv
	goto X
W:
	if eK&67108864 == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= bF {
		goto bS
	}
	bL = 0
aA:
	bM = bL
	goto X
g:
	eQ = ag
	goto aJ
aH:
	bE = q
bT:
	if bE == 0 {
		goto bU
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if eP != r {
		bE = eP
		goto bT
	}
	ag = eL
	goto g
aI:
	bC = bB + 16
	bD = eM + -1
bV:
	eN = *(*int32)(unsafe.Add(a, uint32(bC)))
	eO = base.B2i32(eN == r)
	if eN == r {
		ag = eO
		goto g
	}
	if bD != 0 {
		bC = bC + 4
		bD = bD + -1
		goto bV
	}
	ag = eO
	goto g
bU:
	ho = m.G23
	ag = base.B2i32(r == ho)
	goto g
bS:
	bG = r + 16
	eR = bF
bW:
	hp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if q == hp {
		goto bX
	}
	eS = eR + -1
	if eS != 0 {
		bG = bG + 4
		eR = eS
		goto bW
	}
	bH = 0
bY:
	V = *(*int32)(unsafe.Add(a, uint32(r+16+bH<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+84))
	if -1 < hr {
		goto i
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hs&64 == 0 {
		goto i
	}
	aS = 1
	if q == V {
		ah = aS
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if bI == 0 {
		goto bZ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if eT < 1 {
		goto i
	}
	bJ = bI + 16
	eU = eT
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ht == V {
		ah = aS
		goto j
	}
	eV = eU + -1
	if eV == 0 {
		goto i
	}
	bJ = bJ + 4
	eU = eV
	goto b0
bX:
	bL = 1
	goto aA
j:
	bL = ah
	goto aA
b1:
	ah = 0
	goto j
i:
	eX = bH + 1
	if eX != bF {
		bH = eX
		goto bY
	}
	goto b1
bZ:
	bK = q
b2:
	if bK == 0 {
		goto b3
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+128))
	if eW != V {
		bK = eW
		goto b2
	}
	ah = aS
	goto j
b3:
	hu = m.G23
	if V == hu {
		ah = aS
		goto j
	}
	goto i
Y:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	goto c
aK:
	m.Env.PyException_SetCause(m, W, ai)
	a = m.M
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetObject(m, hz, W)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto c
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto c
	}
	e7 = W
	goto Y
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, eH, b, c, eI, eJ, bk, eK, eL, eM, eN, bl, aN, eO, bm, eP int32
	var eQ, aO, bn, eR, bo, bp, bq, C, eS, br, bs, aP, bt, bu, eT, bv int32
	var bw, bx, D, by, bz, bA, ah, eU, bB, E, eV, ai, aj, bC, bD, bE int32
	var bF, I, Z, bG, bH, bI, J, bJ, bK, bL, bM, bN, bO, bP, bQ, eW int32
	var ak, bR, bS, eX, bT, bU, K, eY, aQ, t, eZ, bV, al, bW, aR, bX int32
	var e0, bY, aS, bZ, b0, e1, L, e2, am, b1, b2, e3, b3, b4, b5, b6 int32
	var e4, e5, b7, aT, b8, b9, l, u, i, j, aa, v, e6, ca, aU, e7 int32
	var cb, e8, e9, fa, fb, cc, fc, fd, fe, cd, ce, ff, fg, fh, cf, aV int32
	var fi, cg, fj, fk, fl, fm, ch, ci, cj, ck, cl, cm, cn, co, fn, fo int32
	var cp, cq, an, N, cr, cs, aW, aX, aY, O, fp, ct, fq, fr, fs, cu int32
	var ft, fu, fv, fw, w, cv, cw, cx, cy, cz, cA, cB, fx, cC, cD, aZ int32
	var a0, a1, a2, a3, a4, ao, ap, fy, cE, n, k, P, x, ab, y, F int32
	var G, H, fz, fA, fB, fC, fD, a5, cF, cG, cH, fE, a6, Q, o, R int32
	var p, cI, aq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ar, cY, cZ, c0, c1, c2, c3, c4, S, h, fF, c5, fG, c6 int32
	var fH, fI, fJ, c7, fK, fL, fM, fN, z, c8, c9, da, db, dc, dd, de int32
	var fO, as, df, dg, fP, fQ, dh, di, at, a7, a8, dj, au, T, fR, dk int32
	var dl, a9, fS, dm, fT, fU, fV, ba, dn, do, fW, dp, fX, fY, g, U int32
	var av, dq, dr, ds, aw, dt, du, dv, ax, dw, dx, dy, q, bb, fZ, dz int32
	var dA, dB, bc, dC, ac, dD, bd, dE, dF, f0, be, f1, ad, dG, dH, f2 int32
	var f3, f4, bf, bg, A, f5, f6, ay, az, dI, dJ, dK, dL, dM, ae, V int32
	var dN, dO, W, dP, dQ, dR, dS, dT, dU, dV, dW, dX, bh, dY, dZ, d0 int32
	var d1, f7, aA, d2, d3, d4, r, s, d5, f8, d6, d7, bi, f9, d8, ga int32
	var gb, d9, ea, B, eb, ec, ed, ee, ef, eg, aB, eh, ei, aC, ej, ek int32
	var aD, aE, el, em, en, eo, ep, eq, er, es, X, aF, aG, gc, gd, aH int32
	var et, eu, ev, ew, aI, ex, ey, d, e, aJ, ez, eA, af, ag, aK, eB int32
	var eC, aL, eD, eE, ge, eF, gf, aM, Y int32
	var eG, bj int64
	_ = gd
	f = 0
	eH = m.G0
	b = eH - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eI {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	default:
		Y = f
	}
d:
	m.G0 = b + 64
	return Y
U:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = L
	m.Env.PyObject_GC_Track(m, aM)
	a = m.M
	Y = aM
	goto d
e:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Y = gf
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4178(m, l0)
	a = m.M
	goto e
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aK == 0 {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		goto m
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aL == 0 {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto n
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	ge = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if ge == 0 {
		goto i
	}
	eF = m.G1
	Fn4311(m)
	a = m.M
	Fn4167(m, eF+11540, ag, eF+843)
	a = m.M
	goto i
a:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ == 0 {
		af = d
		ag = e
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ez {
		af = d
		ag = e
		goto f
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		af = d
		ag = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	af = d
	ag = e
	goto f
V:
	Fn4304(m, g, b+52, b+36, b+40)
	a = m.M
	f8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[278])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(f9)+76))
	if d8 == 0 {
		goto aA
	}
	ga = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, bi, d6, d7)
	a = m.M
	d9 = ga
aB:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+92))
	B = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = d5
	if -1 < d9 {
		goto aC
	}
	if B == 0 {
		goto o
	}
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		goto o
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	aD = 78
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 0 {
		d = g
		e = aD
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		d = g
		e = aD
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		d = g
		e = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	d = g
	e = aD
	goto a
j:
	d4 = 0
	r = d4
	s = d4
	d5 = dz
	goto V
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
k:
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < d1 {
		goto i
	}
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f7))) = d1 + 1
	goto i
W:
	f5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aE
	}
	dM = b + 4
	ae = A
	V = 0
	dN = -2147483648
aF:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = Fn4163(m, ae, dM, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if V == dO {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = 80
	if W == dT {
		d = T
		e = dU
		goto a
	}
	dV = Fn4308(m, l0, W, b+60)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if dV == 1 {
		goto aD
	}
	if dV != 0 {
		d = T
		e = dU
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto k
v:
	d = bg
	e = 80
	goto a
az:
	if l2 != 0 {
		goto k
	}
	bg = l1
	goto v
aG:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	dF = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[279])))
	be = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[280])))
	f1 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f0, be, f1)
	a = m.M
	if ad == dE {
		goto aH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	A = ad
	goto W
b:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == U {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ds
	aw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aw == ds {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto x
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ax == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(g)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dy)))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(dy))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	if q == bb {
		goto aJ
	}
	fZ = m.G5
	if q != fZ {
		goto aK
	}
aJ:
	dz = 0
	if q == dz {
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dA {
		goto j
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	if dB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto j
aL:
	fX = m.G4
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	m.Env.PyErr_SetObject(m, fY, bq)
	a = m.M
	goto b
Z:
	if 0 <= dp {
		goto aG
	}
	d = T
	e = 78
	goto a
aM:
	fW = m.Env.PyObject_SetAttr(m, a9, dk, dl)
	a = m.M
	dp = fW
	goto Z
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dn {
		goto b
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = do
	if do != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto b
aN:
	fU = m.G4
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetObject(m, fV, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto g
aa:
	fR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[278])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if dm == 0 {
		goto aM
	}
	fT = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, a9, dk, dl)
	a = m.M
	dp = fT
	goto Z
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	T = au
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if 1073741823 < a8 {
		au = at
		goto l
	}
	dj = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dj
	if dj != 0 {
		au = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	au = at
	goto l
ay:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fP
	if l2 == 0 {
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dh < 1073741824 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	au = l1
	goto l
h:
	if h == 0 {
		T = S
		goto aa
	}
	fF = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[281])))
	fG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fG)+64))
	if c6 != 0 {
		goto aP
	}
	fH = m.Env.PyObject_Call(m, h, c5, int32(0))
	a = m.M
	z = fH
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	if z == da {
		goto b
	}
	db = Fn4308(m, l0, z, b+60)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	if db == 1 {
		goto aQ
	}
	if db != 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(de)))
	at = S
	a7 = de
	a8 = fO
	goto ab
aR:
	if F == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cR
	if G == cR {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cU
	if H == cU {
		goto B
	}
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cV {
		goto B
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cW
	if cW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	cX = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ab
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	if ar == cY {
		goto C
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if x == 0 {
		S = n
		h = P
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		S = n
		h = P
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		S = n
		h = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	S = n
	h = P
	goto h
c:
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = R
	if aq == 0 {
		goto E
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto E
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cK
	if cK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
E:
	if p == 0 {
		goto F
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto F
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if o == 0 {
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cN {
		goto b
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cO
	if cO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
G:
	fz = m.G26
	if k == fz {
		goto af
	}
	fA = m.G14
	if k == fA {
		goto af
	}
	fB = m.G5
	if k != fB {
		goto aS
	}
af:
	fC = m.G26
	a5 = base.B2i32(k == fC)
aT:
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto ag
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	if a5 < cH {
		Q = n
		o = x
		R = ab
		p = y
		goto c
	}
	if a5 != 0 {
		goto aR
	}
	fE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, fE, F, G, H)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	Q = n
	o = x
	R = ab
	p = y
	goto c
ax:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = bj
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = bj
	ao = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	fy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fy
	if l2 == a0 {
		Q = l1
		o = ao
		R = ap
		p = a3
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cE {
		n = l1
		k = l2
		P = a2
		x = ao
		ab = ap
		y = a3
		F = a4
		G = aZ
		H = a1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE + 1
	n = l1
	k = l2
	P = a2
	x = ao
	ab = ap
	y = a3
	F = a4
	G = aZ
	H = a1
	goto G
aw:
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eG
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	if l2 != 0 {
		goto aU
	}
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn4151(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	Fn4151(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	Fn4151(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Fn4310(m, aa, b+20, b+16, b+12)
	a = m.M
	Fn4304(m, aa, b+32, b+28, b+24)
	a = m.M
	e6 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[278])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e7)+76))
	if cb == v {
		goto aV
	}
	e8 = m.G26
	e9 = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, aU, ca, e8)
	a = m.M
	cc = e9
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4309(m, aa, fc, fd, fe)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 <= cc {
		goto aX
	}
	Fn4151(m, cd)
	a = m.M
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ce
	ff = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4151(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ce
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4151(m, fg)
	a = m.M
	cq = 76
aY:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	N = aa
	cr = cq
aZ:
	cs = m.G1
	Fn4167(m, cs+11520, cr, cs+843)
	a = m.M
	Fn4304(m, N, b+44, b+56, b+48)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if O == 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fp)+64))
	if ct != 0 {
		goto a0
	}
	fq = m.Env.PyObject_Call(m, u, O, int32(0))
	a = m.M
	w = fq
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	if w == 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	cz = Fn4308(m, l0, w, b+60)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto ak
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if cz == 1 {
		goto a1
	}
	if cz != 0 {
		Q = N
		o = i
		R = j
		p = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	n = N
	k = fx
	P = cC
	x = i
	ab = j
	y = l
	F = aW
	G = aX
	H = aY
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aQ = eY
a2:
	t = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if t == 0 {
		goto a3
	}
	eZ = m.G5
	if t != eZ {
		goto a4
	}
a3:
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bV != 0 {
		aQ = bV
		goto a2
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	bY = al
	aS = al
	bZ = al
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b0 {
		L = K
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b0 + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = e1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bZ
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	e3 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[282])))
	if b3 == 0 {
		goto a7
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[282]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+944772+b5<<2+712)))
	m.Env.X_Py_NewReference(m, b6)
	a = m.M
	aM = b6
	goto U
av:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if l2 == bT {
		goto g
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bU {
		K = l2
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bU + 1
	K = l2
	goto H
au:
	eJ = m.G5
	if l2 == eJ {
		goto a8
	}
	bk = 64
	if l2 == 0 {
		d = l1
		e = bk
		goto a
	}
	eK = m.G1
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetString(m, eM, eK+39036)
	a = m.M
	d = l1
	e = bk
	goto a
a8:
	eN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[278])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if bm == 0 {
		goto a9
	}
	eP = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aN, bl)
	a = m.M
	aO = eP
ba:
	if aO != 0 {
		goto bb
	}
	af = l1
	ag = 70
	goto f
a9:
	eQ = m.Env.PyObject_GetAttr(m, aN, bl)
	a = m.M
	aO = eQ
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aO
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	eR = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[283])))
	C = m.Env.X_PyType_Lookup(m, bp, bq)
	a = m.M
	if C == bn {
		goto aL
	}
	eS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	br = *(*int32)(unsafe.Add(a, uint32(eS)+136))
	if br != 0 {
		goto bc
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bs + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	bt = C
be:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu
	eT = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[284])))
	D = m.Env.X_PyType_Lookup(m, bw, bx)
	a = m.M
	if D == bu {
		goto aN
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+136))
	if bz != 0 {
		goto bf
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bA + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	bB = by
	E = D
bh:
	eV = m.G32
	if bB == eV {
		goto bi
	}
	I = 0
	Z = E
	bG = b + 4
	bH = -2147483648
bj:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = Fn4163(m, Z, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if I == bI {
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		goto al
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN
	if J == bN {
		goto g
	}
	bO = Fn4308(m, l0, J, b+60)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto am
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if bO == 1 {
		goto bk
	}
	if bO != 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = eW
	goto H
bc:
	aP = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, C, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if aP == 0 {
		goto b
	}
	bt = aP
	goto be
bf:
	ah = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, D, bv, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	if ah == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bB = eU
	E = ah
	goto bh
bi:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
bl:
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	bE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bE {
		goto an
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bF
	if bF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	I = ai
	Z = aj
	bG = b
	bH = 1
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bW + 1
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
bo:
	e0 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	bY = t
	aS = e0
	bZ = aR
	goto a5
a7:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[285])))
	b7 = m.Env.X_PyObject_GC_New(m, e5)
	a = m.M
	if b7 != 0 {
		aM = b7
		goto U
	}
	aT = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		Y = aT
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		Y = aT
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	Y = aT
	goto d
aX:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4196(m, aa, cd, fn, fo)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = 74
	goto aY
aU:
	fh = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[278])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if cg == 0 {
		goto bp
	}
	fj = m.G26
	fk = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, aV, cf, fj)
	a = m.M
	ch = fk
bq:
	if 0 <= ch {
		goto br
	}
	N = l1
	cr = 76
	goto aZ
aV:
	fa = m.G26
	fb = m.Env.PyObject_SetAttr(m, aU, ca, fa)
	a = m.M
	cc = fb
	goto aW
bp:
	fl = m.G26
	fm = m.Env.PyObject_SetAttr(m, aV, cf, fl)
	a = m.M
	ch = fm
	goto bq
br:
	if l == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto L
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cm
	if i == cm {
		goto N
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	S = l1
	h = u
	goto h
a0:
	fr = m.G1
	fs = m.Env.Py_EnterRecursiveCall(m, fr+14230)
	a = m.M
	if fs != 0 {
		goto ao
	}
	cu = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, u, O, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cu != 0 {
		w = cu
		goto ah
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft != 0 {
		goto ao
	}
	fu = m.G1
	fv = m.G24
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	m.Env.PyErr_SetString(m, fw, fu+53462)
	a = m.M
ao:
	w = 0
	goto ah
a1:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
aS:
	fD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	a5 = fD
	goto aT
aP:
	fI = m.G1
	fJ = m.Env.Py_EnterRecursiveCall(m, fI+14230)
	a = m.M
	if fJ != 0 {
		goto ap
	}
	c7 = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, h, c5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c7 != 0 {
		z = c7
		goto ac
	}
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK != 0 {
		goto ap
	}
	fL = m.G1
	fM = m.G24
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetString(m, fN, fL+53462)
	a = m.M
ap:
	z = 0
	goto ac
aQ:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
aO:
	di = dh + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = di
	at = l1
	a7 = l2
	a8 = di
	goto ab
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dC + 1
bs:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ac != 0 {
		goto bt
	}
	bd = 0
aq:
	r = bd
	s = bc
	d5 = q
	goto V
bt:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		bd = ac
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dD + 1
	bd = ac
	goto aq
aH:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto ar
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dH, f3)
	a = m.M
	if f4 != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bg = T
	goto v
ar:
	bf = Fn4170(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	if bf != 0 {
		A = bf
		goto W
	}
	bg = T
	goto v
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dI + 1
bv:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dJ + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	dK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dM = b
	ae = az
	V = ay
	dN = 1
	goto aF
aA:
	gb = m.Env.PyObject_SetAttr(m, bi, d6, d7)
	a = m.M
	d9 = gb
	goto aB
aC:
	if B == 0 {
		goto P
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		goto P
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	if s == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aG == 0 {
		goto at
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if gc == X {
		goto at
	}
	gd = m.Env.PyException_SetTraceback(m, aG, X)
	a = m.M
at:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = aG
	if aH == 0 {
		goto S
	}
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
S:
	if aF == 0 {
		goto T
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ev {
		goto T
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ew
	if ew != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
T:
	aI = 72
	if X == 0 {
		d = g
		e = aI
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		d = g
		e = aI
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		d = g
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = g
	e = aI
	goto a
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4740(m, l0, l1, 0)
	return a
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fR, c, b, fS, fT, cn, fU, fV, fW, co, ab, cp, fX, fY, cq, cr int32
	var aT, fZ, cs, ct, aU, by, aV, bz, bA, cu, cv, cw, bB, f0, f1, d int32
	var H, ac, cx, p, f2, f3, cy, f4, bC, cz, bD, cA, cB, bE, bF, cC int32
	var cD, f5, f6, f7, cE, cF, cG, f8, bG, f9, ad, cH, cI, ga, gb, gc int32
	var cJ, q, gd, ge, ae, af, cK, cL, bH, bI, cM, cN, I, D, aW, aX int32
	var gf, gg, cO, h, cP, cQ, cR, cS, cT, gh, gi, cU, cV, cW, cX, cY int32
	var aY, gj, cZ, gk, bJ, aZ, a0, a1, c0, ag, c1, a2, c2, c3, c4, gl int32
	var bK, gm, ah, c5, c6, gn, gp, gq, c7, r, gr, gs, bL, bM, c8, c9 int32
	var da, db, N, ai, dc, dd, gt, de, i, df, dg, dh, di, s, J, dj int32
	var gu, gv, dk, dl, dm, a3, bN, gw, dn, gx, bO, a4, a5, a6, do, e int32
	var a7, O, t, gy, gz, dp, gA, bP, dq, bQ, dr, ds, bR, bS, dt, du int32
	var gB, gC, gD, dv, dw, f, aj, dx, gE, gF, dy, dz, a8, dA, gG, dB int32
	var bT, dC, dD, ak, gH, gI, gJ, gK, bU, dE, dF, gL, gM, gN, a9, dG int32
	var bV, dH, bW, dI, dJ, al, am, dK, dL, j, dM, dN, gO, bX, E, an int32
	var dO, gP, gQ, dP, dQ, dR, dS, dT, ao, ap, ba, dU, dV, bb, dW, dX int32
	var gR, gS, gT, dY, gU, bY, gV, aq, dZ, d0, gW, gX, gY, d1, u, gZ int32
	var g0, bZ, b0, d2, d3, d4, d5, K, P, d6, d7, g1, g2, g3, g4, L int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bc, ej, ek, el, g5 int32
	var b1, g6, ar, em, g7, en, eo, g8, g9, ha, b2, hb, as, b3, ep, eq int32
	var at, b4, er, hc, es, b5, et, hd, eu, b6, ev, he, ew, bd, ex, ey int32
	var v, Q, au, F, R, hf, hg, ez, hh, b7, eA, b8, eB, eC, b9, ca int32
	var eD, eE, hi, hj, hk, S, eF, eG, eH, eI, eJ, g, w, eK, eL, eM int32
	var hl, hm, eN, eO, be, eP, hn, eQ, cb, eR, eS, av, ho, hp, hq, hr int32
	var cc, eT, eU, eV, hs, ht, hu, bf, eW, cd, eX, eY, ce, eZ, aw, ax int32
	var e0, e1, k, e2, e3, hv, cf, G, ay, e4, hw, hx, e5, e6, e7, e8 int32
	var e9, az, aA, bg, fa, fb, bh, fc, fd, aB, cg, fe, hy, ff, ch, fg int32
	var hz, fh, hA, fi, hB, hC, bi, fj, fk, fl, fm, fn, fo, fp, hD, fq int32
	var fr, hE, hF, hG, fs, ft, fu, bj, bk, bl, bm, fv, T, U, V, W int32
	var ci, fw, fx, fy, cj, hH, fz, fA, hI, hJ, hK, X, Y, Z, aa, fB int32
	var aC, aD, aE, fC, ck, cl, cm, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, bn, bo, bp, bq, br, bs, bt, fD, fE, x, y, z int32
	var A, B, C, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, l, n, o int32
	var hL, fP, fQ, aS, bu, bv, bw, bx int32
	_, _, _, _, _, _ = gK, gN, hr, hu, hG, hK
	fR = m.G0
	c = fR - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fS {
	case 0:
		goto aE
	case 1:
		goto aF
	case 2:
		goto aG
	default:
		bw = c
		bx = 0
	}
q:
	m.G0 = bw + 112
	return bx
h:
	*(*int32)(unsafe.Add(a, uint32(aS)+56)) = -1
	Fn4670(m, aS)
	a = m.M
	bw = bu
	bx = bv
	goto q
a:
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hL != 0 {
		goto aH
	}
	aS = l
	bu = n
	bv = 0
	goto h
b:
	if A == 0 {
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto r
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fH {
		goto s
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fI
	if fI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fJ {
		goto t
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fK
	if fK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	fL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fL {
		goto u
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fM
	if fM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if B == 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fN {
		l = l0
		n = c
		o = z
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fO
	if fO != 0 {
		l = l0
		n = c
		o = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = l0
	n = c
	o = z
	goto a
L:
	fD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fD {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE
	if fE != 0 {
		x = bn
		y = bo
		z = bp
		A = br
		B = bs
		C = bt
		goto b
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	x = bn
	y = bo
	z = bp
	A = br
	B = bs
	C = bt
	goto b
i:
	if aO == 0 {
		x = aL
		y = aM
		z = aN
		A = aP
		B = aQ
		C = aR
		goto b
	}
	bn = aL
	bo = aM
	bp = aN
	bq = aO
	br = aP
	bs = aQ
	bt = aR
	goto L
e:
	aL = aF
	aM = aG
	aN = aH
	aO = aI
	aP = 0
	aQ = aJ
	aR = aK
	goto i
v:
	cm = 0
	aF = cm
	aG = cm
	aH = ck
	aI = d
	aJ = cl
	aK = cm
	goto e
M:
	ck = 1223
	cl = 0
	goto v
f:
	fC = 0
	aL = fC
	aM = fC
	aN = J
	aO = d
	aP = aC
	aQ = aD
	aR = aE
	goto i
c:
	fB = 0
	aF = fB
	aG = fB
	aH = X
	aI = Y
	aJ = Z
	aK = aa
	goto e
N:
	fx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fx {
		goto O
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	cj = 0
	hH = Fn4931(m)
	a = m.M
	if hH == cj {
		goto aI
	}
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
P:
	X = 1225
	Y = d
	Z = s
	aa = e
	goto c
Q:
	X = 1226
	Y = d
	Z = 0
	aa = e
	goto c
d:
	ci = 0
	bn = ci
	bo = T
	bp = U
	bq = V
	br = W
	bs = ci
	bt = ci
	goto L
j:
	fv = 0
	x = fv
	y = bj
	z = bk
	A = bl
	B = fv
	C = bm
	goto b
R:
	fu = 0
	bj = fu
	bk = fs
	bl = ft
	bm = fu
	goto j
S:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hl = m.G13
	if eM == hl {
		goto aJ
	}
	hm = m.G11
	if eM != hm {
		goto aK
	}
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN != 2 {
		av = eN
		goto T
	}
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eP {
		eQ = eO
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eP + 1
	hn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eQ = hn
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if eR <= 1073741823 {
		eY = eR
		ce = cb
		eZ = be
		goto U
	}
	aw = cb
	ax = be
V:
	e0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e0 {
		az = aw
		aA = ax
		goto k
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e1
	if e1 == 0 {
		e7 = aw
		e8 = g
		e9 = ax
		goto W
	}
	az = aw
	aA = ax
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	if bg == 0 {
		goto w
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto w
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fb
	if fb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if bh == 0 {
		goto x
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto x
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
x:
	aB = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aB != 0 {
		goto aM
	}
	fs = 1231
	ft = w
	goto R
l:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
X:
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aS = l0
		bu = c
		bv = eH
		goto h
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aS = l0
	bu = c
	bv = eJ
	goto h
aN:
	eD = m.T0[Q].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if eD != 0 {
		g = eD
		w = v
		eK = Q
		eL = au
		goto S
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		S = v
		goto l
	}
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = Fn4694(m, eE, hj)
	a = m.M
	if hk != 0 {
		goto aO
	}
	fs = 1230
	ft = v
	goto R
Y:
	hf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hg = m.G11
	ez = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if hf != hg {
		goto aP
	}
	if ez <= R {
		S = F
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh+R<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eA < 1073741824 {
		eC = eA
		b9 = b7
		goto Z
	}
	ca = b7
aa:
	g = ca
	w = F
	eK = 0
	eL = R + 1
	goto S
m:
	if Q != 0 {
		goto aN
	}
	F = v
	R = au
	goto Y
g:
	cx = c + 100
	p = ac
y:
	if H != 0 {
		goto aQ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = m.G11
	cy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f2 != f3 {
		goto aR
	}
	if cy <= p {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(f4+p<<2)))
	cz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cz < 1073741824 {
		cB = cz
		bE = bC
		goto ab
	}
	bF = bC
ac:
	ag = p + 1
	c1 = bF
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	if a2 == 0 {
		goto z
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < c2 {
		goto z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = c3
	if c3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[286])))
	bK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[287])))
	gm = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bK, gm)
	a = m.M
	if ah == 0 {
		goto aT
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		r = ah
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	r = ah
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gs = m.G32
	if gr == gs {
		goto aU
	}
	N = 0
	ai = r
	dc = -2147483647
	dd = cx
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = N
	gt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gt
	de = 0
	i = Fn4655(m, ai, dd, dc, de)
	a = m.M
	if N == de {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto ae
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	s = 0
	J = 1223
	if i == s {
		ck = J
		cl = s
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gu = m.G11
	if dj == gu {
		goto aW
	}
	gv = m.G13
	if dj != gv {
		goto aX
	}
aW:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if dk <= 1073741823 {
		goto aY
	}
	e = i
	a7 = 0
	O = 0
B:
	t = a7
C:
	if O != 0 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gz = m.G11
	dp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gy != gz {
		goto a0
	}
	if dp <= t {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gA+t<<2)))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dq < 1073741824 {
		ds = dq
		bR = bP
		goto af
	}
	bS = bP
ag:
	f = bS
	aj = t + 1
a1:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G13
	if dx == gE {
		goto a2
	}
	gF = m.G11
	if dx != gF {
		goto a3
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dy != 2 {
		ak = dy
		goto ah
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dA {
		dB = dz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dA + 1
	gG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dB = gG
a4:
	bT = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dC <= 1073741823 {
		bW = bT
		dI = a8
		dJ = dC
		goto ai
	}
	al = bT
	am = a8
aj:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		ao = al
		ap = am
		goto p
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL == 0 {
		dR = al
		dS = am
		dT = f
		goto ak
	}
	ao = al
	ap = am
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if ba == 0 {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if bb == 0 {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dW {
		goto E
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dX
	if dX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gT = m.Env.PySet_Add(m, gR, gS)
	a = m.M
	if gT != -1 {
		goto a5
	}
	X = 1224
	Y = d
	Z = s
	aa = e
	goto c
aG:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	if l2 == bB {
		goto a6
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v = cw
	Q = f0
	au = f1
	goto m
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	aV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	if l2 != 0 {
		goto a7
	}
	X = 1227
	Y = aU
	Z = by
	aa = aV
	goto c
aE:
	fT = m.G5
	if l2 == fT {
		goto a8
	}
	cn = 1216
	if l2 == 0 {
		l = l0
		n = c
		o = cn
		goto a
	}
	fU = m.G1
	fV = m.G16
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+38944)
	a = m.M
	l = l0
	n = c
	o = cn
	goto a
a8:
	co = m.Env.PySet_New(m, int32(0))
	a = m.M
	if co == 0 {
		l = l0
		n = c
		o = 1220
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fX = m.G11
	if cp == fX {
		goto a9
	}
	fY = m.G13
	if cp != fY {
		goto ba
	}
a9:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		cr = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq + 1
	cr = 0
bb:
	d = ab
	H = cr
	ac = 0
	goto g
ba:
	aT = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if aT == 0 {
		l = l0
		n = c
		o = 1222
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fZ)+112))
	if cs != 0 {
		d = aT
		H = cs
		ac = -1
		goto g
	}
	ct = 0
	T = ct
	U = 1222
	V = aT
	W = ct
	goto d
a7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cu {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv
	if cv != 0 {
		d = aU
		H = bz
		ac = bA
		goto g
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	d = aU
	H = bz
	ac = bA
	goto g
a6:
	bj = bB
	bk = 1231
	bl = cw
	bm = 0
	goto j
bc:
	at = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if at != 0 {
		goto bd
	}
	X = 1227
	Y = d
	Z = 0
	aa = e
	goto c
n:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto al
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	cG = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[286])))
	bG = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[288])))
	f9 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f8, bG, f9)
	a = m.M
	if ad == 0 {
		goto be
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		q = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH + 1
	q = ad
am:
	gd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = m.G32
	if gd == ge {
		goto bf
	}
	I = q
	D = 0
	aW = -2147483646
	aX = cx
F:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = D
	gf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gg
	cO = 0
	h = Fn4655(m, I, aX, aW, cO)
	a = m.M
	if D == cO {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cR {
		goto an
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cS
	if cS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	if h != 0 {
		goto bg
	}
	l = l0
	n = c
	o = 1230
	goto a
aQ:
	cC = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cC != 0 {
		ag = p
		c1 = cC
		goto aS
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto n
	}
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = Fn4694(m, cD, f6)
	a = m.M
	if f7 != 0 {
		goto bh
	}
	ck = 1222
	cl = 0
	goto v
ab:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cB + 1
	bF = bE
	goto ac
aR:
	if cy <= p {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d+16+p<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cA {
		bF = bD
		goto ac
	}
	cB = cA
	bE = bD
	goto ab
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
be:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto ao
	}
	ga = m.G20
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cI, gb)
	a = m.M
	if gc != 0 {
		goto bi
	}
	l = l0
	n = c
	o = 1230
	goto a
ao:
	cJ = Fn4666(m, bG)
	a = m.M
	if cJ != 0 {
		q = cJ
		goto am
	}
	l = l0
	n = c
	o = 1230
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bf:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cL + 1
bk:
	bH = 3
	bI = c + 96
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		I = ae
		D = af
		aW = bH
		aX = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	I = ae
	D = af
	aW = bH
	aX = bI
	goto F
bg:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gh = m.G11
	if cT == gh {
		goto bl
	}
	gi = m.G13
	if cT != gi {
		goto bm
	}
bl:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if cU <= 1073741823 {
		goto bn
	}
	F = h
	R = 0
	goto Y
ap:
	if 1073741823 < bJ {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	c0 = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		v = aZ
		Q = a0
		au = a1
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = aZ
	Q = a0
	au = a1
	goto m
bm:
	cX = 1230
	cY = 0
	aY = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aY != 0 {
		goto bo
	}
	T = cY
	U = cX
	V = h
	W = 0
	goto d
bn:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	cW = 0
	bJ = cV
	aZ = h
	a0 = cW
	a1 = cW
	goto ap
bo:
	gj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cZ == 0 {
		T = cY
		U = cX
		V = h
		W = aY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = gk
	aZ = aY
	a0 = cZ
	a1 = -1
	goto ap
aT:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	gn = m.G20
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn4666(m, bK)
	a = m.M
	if c7 == 0 {
		goto M
	}
	r = c7
	goto ad
aU:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	N = bM
	ai = bL
	dc = 2
	dd = c + 96
	goto aV
ar:
	if 1073741823 < bO {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	do = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		e = a4
		a7 = a5
		O = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = a4
	a7 = a5
	O = a6
	goto B
aX:
	a3 = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if a3 != 0 {
		goto bs
	}
	bN = 0
	aL = bN
	aM = bN
	aN = J
	aO = d
	aP = i
	aQ = s
	aR = bN
	goto i
aY:
	dl = dk + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	dm = 0
	bO = dl
	a4 = i
	a5 = dm
	a6 = dm
	goto ar
bs:
	gw = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gw)+112))
	if dn == 0 {
		aC = i
		aD = s
		aE = a3
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = gx
	a4 = a3
	a5 = -1
	a6 = dn
	goto ar
o:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		p = ag
		goto y
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		p = ag
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = ag
	goto y
aZ:
	dt = m.T0[O].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dt != 0 {
		f = dt
		aj = t
		goto a1
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto o
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = Fn4694(m, du, gC)
	a = m.M
	if gD == 0 {
		X = J
		Y = d
		Z = s
		aa = e
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(bR))) = ds + 1
	bS = bR
	goto ag
a0:
	if dp <= t {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+16+t<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dr {
		bS = bQ
		goto ag
	}
	ds = dr
	bR = bQ
	goto af
ak:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	ao = dR
	ap = dS
	goto p
a3:
	j = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if j == 0 {
		aC = f
		aD = s
		aE = e
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dM {
		goto as
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dN
	if dN != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(gO)+112))
	E = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if E != 0 {
		goto bt
	}
	fw = 0
	goto N
ai:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dJ + 1
	al = bW
	am = dI
	goto aj
bu:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dG {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dG + 1
bv:
	bV = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dH {
		al = bV
		am = a9
		goto aj
	}
	bW = bV
	dI = a9
	dJ = dH
	goto ai
ah:
	if ak < 3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	gH = m.G1
	gI = m.G34
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, gH+107293, c)
	a = m.M
	aC = f
	aD = s
	aE = e
	goto f
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dD == 2 {
		goto bu
	}
	ak = dD
	goto ah
bw:
	bU = 0
	if ak < bU {
		aC = f
		aD = bU
		aE = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	dE = m.G1
	if ak == 1 {
		goto bx
	}
	dF = 29282
by:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE + dF
	gL = m.G34
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, dE+56032, c+16)
	a = m.M
	aC = f
	aD = bU
	aE = e
	goto f
bx:
	dF = 107829
	goto by
bt:
	an = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if an == 0 {
		fw = 1
		goto N
	}
	dO = 0
	gP = m.T0[bX].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gQ = Fn4934(m, gP, 2)
	a = m.M
	if !(dO <= gQ) {
		aL = an
		aM = E
		aN = J
		aO = d
		aP = dO
		aQ = j
		aR = e
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dP {
		ao = an
		ap = E
		goto p
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dQ
	if dQ != 0 {
		ao = an
		ap = E
		goto p
	}
	dR = an
	dS = E
	dT = j
	goto ak
a5:
	dY = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[286])))
	bY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[289])))
	gV = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bY, gV)
	a = m.M
	if aq == 0 {
		goto bz
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		u = aq
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	u = aq
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g0 = m.G32
	if gZ == g0 {
		goto bA
	}
	K = 0
	P = u
	d6 = -2147483646
	d7 = c + 96 | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = K
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g3
	g4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[290])))
	if L == 0 {
		eh = K
		ei = P
		goto bC
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = d8 + 1
bD:
	d9 = m.Env.PyObject_Vectorcall(m, P, d7, d6, L)
	a = m.M
	if K == 0 {
		goto H
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto H
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		goto au
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto av
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if d9 != 0 {
		goto bE
	}
	eg = 0
	eh = eg
	ei = eg
bC:
	aF = eh
	aG = ei
	aH = 1225
	aI = d
	aJ = 0
	aK = e
	goto e
bz:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bF
	}
	gW = m.G20
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, d0, gX)
	a = m.M
	if gY == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	d1 = Fn4666(m, bY)
	a = m.M
	if d1 == 0 {
		goto P
	}
	u = d1
	goto at
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d2 + 1
bG:
	d3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d3 + 1
bH:
	d4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d4 {
		goto aw
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d5
	if d5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	K = b0
	P = bZ
	d6 = 3
	d7 = c + 96
	goto bB
bE:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if bc == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
I:
	el = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[286])))
	b1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[291])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b1, g6)
	a = m.M
	if ar == 0 {
		goto bI
	}
	em = *(*int32)(unsafe.Add(a, uint32(ar)))
	if em < 1073741824 {
		goto bJ
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g7 == ar {
		t = aj
		goto C
	}
ax:
	goto bc
ay:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 1073741823 < b3 {
		goto az
	}
	eq = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bI:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto bK
	}
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, eo, g9)
	a = m.M
	if ha == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	b2 = Fn4666(m, b1)
	a = m.M
	if b2 == 0 {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b2
	b3 = hb
	goto ay
bJ:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = en
	as = ar
	b3 = en
	goto ay
az:
	if ep == as {
		t = aj
		goto C
	}
	goto ax
bd:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	er = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < er {
		es = b4
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = er + 1
	hc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	es = hc
bL:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = es
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < et {
		eu = b5
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = et + 1
	hd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eu = hd
bM:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = eu
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ev {
		ew = b6
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ev + 1
	he = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ew = he
bN:
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bd == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		goto J
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bw = c
	bx = at
	goto q
Z:
	*(*int32)(unsafe.Add(a, uint32(b9))) = eC + 1
	ca = b9
	goto aa
aP:
	if ez <= R {
		S = F
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F+R<<2+16)))
	eB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eB {
		ca = b8
		goto aa
	}
	eC = eB
	b9 = b8
	goto Z
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	S = v
	goto l
aA:
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto aB
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	fo = 1230
	fp = 0
	hD = Fn4931(m)
	a = m.M
	if hD != 0 {
		bj = fp
		bk = fo
		bl = w
		bm = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fl
	fq = m.G1
	if G != 0 {
		goto bO
	}
	fr = 29282
bP:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fq + fr
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, fq+56032, c+80)
	a = m.M
	bj = fp
	bk = fo
	bl = w
	bm = G
	goto j
W:
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	az = e7
	aA = e9
	goto k
bQ:
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	G = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G != 0 {
		goto bR
	}
	fl = 0
	goto aA
aD:
	T = 0
	U = 1230
	V = g
	W = w
	goto d
aK:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k != 0 {
		goto bQ
	}
	goto aD
U:
	*(*int32)(unsafe.Add(a, uint32(ce))) = eY + 1
	aw = ce
	ax = eZ
	goto V
bS:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eW + 1
bT:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= eX {
		aw = cd
		ax = bf
		goto V
	}
	eY = eX
	ce = cd
	eZ = bf
	goto U
T:
	if av < 3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+107293, c+48)
	a = m.M
	goto aD
aJ:
	eS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eS == 2 {
		goto bS
	}
	av = eS
	goto T
bU:
	cc = 0
	eT = 1230
	if av < cc {
		T = cc
		U = eT
		V = g
		W = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = av
	eU = m.G1
	if av == 1 {
		goto bV
	}
	eV = 29282
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eU + eV
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, eU+56032, c+64)
	a = m.M
	T = cc
	U = eT
	V = g
	W = w
	goto d
bV:
	eV = 107829
	goto bW
bR:
	ay = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ay == 0 {
		fl = 1
		goto aA
	}
	e4 = 0
	hw = m.T0[cf].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	hx = Fn4934(m, hw, 2)
	a = m.M
	if !(e4 <= hx) {
		x = e4
		y = ay
		z = 1230
		A = w
		B = k
		C = G
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		az = ay
		aA = G
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		az = ay
		aA = G
		goto k
	}
	e7 = ay
	e8 = k
	e9 = G
	goto W
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fe {
		ff = cg
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fe + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ff = hy
bX:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = ff
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fg = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fg {
		fh = ch
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fg + 1
	hz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fh = hz
bY:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = fh
	hA = m.G5
	fi = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < fi {
		goto bZ
	}
	hB = m.G5
	*(*int32)(unsafe.Add(a, uint32(hB))) = fi + 1
bZ:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto K
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	if fk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bw = c
	bx = aB
	goto q
bO:
	fr = 107829
	goto bP
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fw
	fz = m.G1
	if E != 0 {
		goto b0
	}
	fA = 29282
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fz + fA
	hI = m.G34
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, fz+56032, c+32)
	a = m.M
	aF = 0
	aG = E
	aH = J
	aI = d
	aJ = cj
	aK = e
	goto e
b0:
	fA = 107829
	goto b1
aH:
	fP = 0
	Fn4949(m, fP)
	a = m.M
	fQ = m.G1
	Fn4659(m, fQ+21322, o, fQ+1823)
	a = m.M
	aS = l
	bu = n
	bv = fP
	goto h
}
func Fn6164(m *base.Module) int32 {
	a := m.M
	var b1, b, J, b2, ag, K, b3, b4, ah, ai, b5, aj, ak, b6, al, w int32
	var b7, b8, b9, am, o, ca, cb, cc, cd, an, L, ce, cf, ao, N, cg int32
	var ch, ap, p, ci, cj, ck, cl, cm, aq, ar, cn, as, at, co, au, O int32
	var cp, cq, av, P, cr, cs, aw, Q, ct, cu, ax, l, cv, cw, cx, cy int32
	var cz, cA, ay, R, cB, cC, az, x, cD, cE, cF, aA, k, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, aB, q, cP, cQ, cR, cS, cT, aC, aD, cU int32
	var aE, y, cV, cW, cX, aF, z, cY, cZ, c0, aG, A, c1, c2, c3, aH int32
	var aI, c4, aJ, aK, S, c5, c6, aL, B, c7, c8, c9, aM, C, da, db int32
	var dc, aN, d, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aO, g, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, aP, T, dQ, dR int32
	var aQ, h, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var aR, i, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var aS, aT, ek, aU, c, el, em, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, aV int32
	var s, eL, eM, eN, eO, aW, U, eP, eQ, aX, V, eR, eS, aY, D, eT int32
	var eU, eV, aZ, W, eW, eX, a0, t, eY, eZ, e0, e1, a1, X, e2, e3 int32
	var a2, u, e4, e5, e6, e7, a3, a4, e8, a5, a6, e9, a7, a8, fa, a9 int32
	var Y, fb, fc, ba, E, fd, fe, ff, bb, bc, fg, bd, be, fh, bf, bg int32
	var fi, bh, v, fj, fk, fl, fm, bi, bj, fn, bk, bl, fo, bm, bn, fp int32
	var bo, bp, fq, bq, Z, fr, fs, br, F, ft, fu, fv, bs, bt, fw, bu int32
	var aa, fx, fy, bv, fz, bw, fA, bx, fB, by, fC, bz, bA, fD, bB, r int32
	var fE, fF, fG, fH, fI, bC, bD, fJ, bE, n, fK, fL, fM, fN, fO, fP int32
	var bF, G, fQ, fR, fS, bG, ab, fT, fU, bH, ac, fV, fW, bI, f, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, bJ, ad, gk, gl, bK, j, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, bL, e, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, bM, bN, bO, bP, gY, bQ, H, gZ, g0, g1, bR, ae, g2 int32
	var g3, bS, bT, g4, bU, bV, g5, bW, I, g6, g7, g8, bX, g9, ha, bY int32
	var af, hb, bZ, b0 int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl int64
	b1 = m.G0
	b = b1 - 112
	m.G0 = b
	J = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	hc = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hc
	ag = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[294]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[297]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[299]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[301]))) = al
	if al == 0 {
		goto a
	}
	w = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	am = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[305]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	hd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	an = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311]))) = an
	if an == 0 {
		goto a
	}
	L = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[314]))) = ao
	if ao == 0 {
		goto a
	}
	N = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[316]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	aq = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[322]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	as = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[323]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[325]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[328]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[329]))) = aw
	if aw == 0 {
		goto a
	}
	Q = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[332]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	ay = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[338]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[340]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[343]))) = aA
	if aA == 0 {
		goto a
	}
	k = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	he = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = he
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	aB = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	aC = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[348]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[349]))) = aE
	if aE == 0 {
		goto a
	}
	y = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[353]))) = aF
	if aF == 0 {
		goto a
	}
	z = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	aG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[354]))) = aG
	if aG == 0 {
		goto a
	}
	A = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	aH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[356]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[357])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, aJ, aJ, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[358]))) = aK
	if aK == 0 {
		goto a
	}
	S = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[360]))) = aL
	if aL == 0 {
		goto a
	}
	B = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[363]))) = aM
	if aM == 0 {
		goto a
	}
	C = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	aN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[365]))) = aN
	if aN == 0 {
		goto a
	}
	d = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	hf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	aO = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387]))) = aO
	if aO == 0 {
		goto a
	}
	g = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	hg = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hg
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	aP = m.Env.PyTuple_FromArray(m, b, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[393]))) = aP
	if aP == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[395]))) = aQ
	if aQ == 0 {
		goto a
	}
	h = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	aR = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399]))) = aR
	if aR == 0 {
		goto a
	}
	i = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	aS = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[400]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	aU = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[402]))) = aU
	if aU == 0 {
		goto a
	}
	c = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	hh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	eB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eK
	aV = m.Env.PyTuple_FromArray(m, b, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[405]))) = aV
	if aV == 0 {
		goto a
	}
	s = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eO
	aW = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[407]))) = aW
	if aW == 0 {
		goto a
	}
	U = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	aX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[409]))) = aX
	if aX == 0 {
		goto a
	}
	V = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	aY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[412]))) = aY
	if aY == 0 {
		goto a
	}
	D = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	aZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[413]))) = aZ
	if aZ == 0 {
		goto a
	}
	W = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	a0 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[414]))) = a0
	if a0 == 0 {
		goto a
	}
	t = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e1
	a1 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[416]))) = a1
	if a1 == 0 {
		goto a
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	a2 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[418]))) = a2
	if a2 == 0 {
		goto a
	}
	u = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	a3 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[419]))) = a3
	if a3 == 0 {
		goto a
	}
	a4 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	a5 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[420]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[422]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	a9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[424]))) = a9
	if a9 == 0 {
		goto a
	}
	Y = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	ba = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[425]))) = ba
	if ba == 0 {
		goto a
	}
	E = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	bb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[427]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[429]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[431]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[433]))) = bh
	if bh == 0 {
		goto a
	}
	v = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fm
	bi = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[438]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[439]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[440]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[441]))) = bo
	if bo == 0 {
		goto a
	}
	bp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	bq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[443]))) = bq
	if bq == 0 {
		goto a
	}
	Z = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	br = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[445]))) = br
	if br == 0 {
		goto a
	}
	F = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	bs = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[447]))) = bs
	if bs == 0 {
		goto a
	}
	bt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	bu = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[448]))) = bu
	if bu == 0 {
		goto a
	}
	aa = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	bv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[449]))) = bv
	if bv == 0 {
		goto a
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fz
	bw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[451]))) = bx
	if bx == 0 {
		goto a
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	by = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[453]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[454]))) = bB
	if bB == 0 {
		goto a
	}
	r = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI
	bC = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[458]))) = bC
	if bC == 0 {
		goto a
	}
	bD = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	bE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[459]))) = bE
	if bE == 0 {
		goto a
	}
	n = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fP
	bF = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[461]))) = bF
	if bF == 0 {
		goto a
	}
	G = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	bG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[462]))) = bG
	if bG == 0 {
		goto a
	}
	ab = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[463]))) = bH
	if bH == 0 {
		goto a
	}
	ac = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	bI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[464]))) = bI
	if bI == 0 {
		goto a
	}
	f = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	hi = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = hi
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gj
	bJ = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[465]))) = bJ
	if bJ == 0 {
		goto a
	}
	ad = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	bK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[466]))) = bK
	if bK == 0 {
		goto a
	}
	j = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	bL = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[468]))) = bL
	if bL == 0 {
		goto a
	}
	e = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	hj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hj
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gX
	bM = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[469]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hk
	bO = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[471]))) = bO
	if bO == 0 {
		goto a
	}
	bP = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	bQ = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[473]))) = bQ
	if bQ == 0 {
		goto a
	}
	H = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g1
	bR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[476]))) = bR
	if bR == 0 {
		goto a
	}
	ae = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g3
	bS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[477]))) = bS
	if bS == 0 {
		goto a
	}
	bT = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	bU = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[479]))) = bU
	if bU == 0 {
		goto a
	}
	bV = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g5
	bW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[481]))) = bW
	if bW == 0 {
		goto a
	}
	I = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g8
	bX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[482]))) = bX
	if bX == 0 {
		goto a
	}
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = g9
	ha = m.G1
	bY = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[483]))) = bY
	if bY == 0 {
		goto a
	}
	af = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	hl = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	bZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[486]))) = bZ
	if bZ != 0 {
		b0 = 0
		goto b
	}
a:
	b0 = -1
b:
	m.G0 = b + 112
	return b0
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, eK, b, bO, aM, bP, bb, bQ, bc, bR, bd, bS, be, eL, eM, bf int32
	var bT, bg, bU, bh, bV, aN, eN, eO, eP, bi, eQ, eR, bW, bX, bj, bk int32
	var eS, bl, bm, N, O, eT, eU, eV, eW, bY, aO, P, c, ag, bZ, b0 int32
	var eX, b1, b2, eY, eZ, b3, d, b4, b5, e0, Q, b6, b7, e1, e2, b8 int32
	var h, b9, ca, e3, ah, cb, e4, ai, e5, bn, B, e6, cc, bo, cd, bp int32
	var ce, e7, C, D, E, cf, e8, e9, R, bq, cg, ch, ci, fa, fb, fc int32
	var fd, fe, ff, fg, fh, cj, ck, fi, F, fj, cl, fk, cm, fl, fm, S int32
	var fn, fo, cn, co, cp, aj, cq, br, fp, bs, cr, ak, fq, i, cs, ct int32
	var cu, cv, fr, fs, cw, cx, bt, ft, fu, aP, bu, cy, G, fv, cz, fw int32
	var cA, fx, cB, cC, cD, cE, cF, cG, cH, fy, fz, fA, fB, fC, aQ, fD int32
	var bv, fE, fF, fG, bw, cI, fH, T, bx, s, U, cJ, cK, by, fI, fJ int32
	var cL, bz, cM, cN, fK, cO, fL, cP, fM, fN, bA, cQ, fO, cR, fP, cS int32
	var fQ, fR, cT, fS, fT, bB, al, fU, fV, j, cU, fW, fX, V, cV, H int32
	var t, cW, cX, fY, bC, fZ, cY, f0, f1, f2, f3, I, cZ, c0, c1, f4 int32
	var f5, W, am, c2, c3, bD, bE, c4, c5, J, aR, an, aS, c6, ao, c7 int32
	var c8, c9, da, db, X, dc, dd, aT, Y, Z, aa, de, aU, aV, aW, aX int32
	var aY, ap, aq, ar, as, at, au, f6, aZ, df, f7, dg, f8, f9, u, dh int32
	var bF, ga, di, av, gb, aw, dj, dk, dl, dm, gc, gd, ge, gf, gg, dn int32
	var do, dp, dq, dr, ax, ay, e, k, K, L, gh, gi, gj, gk, ds, dt int32
	var du, az, f, dv, gl, dw, bG, gm, gn, gp, gq, aA, bH, dx, dy, gr int32
	var dz, gs, gt, gu, gv, gw, dA, gx, dB, gy, aB, dC, gz, dD, aC, dE int32
	var dF, dG, g, gA, dH, gB, gC, gD, gE, aD, bI, dI, dJ, gF, dK, gG int32
	var gH, gI, gJ, gK, dL, gL, dM, gM, aE, dN, gN, dO, aF, dP, dQ, dR int32
	var dS, dT, gO, gP, gQ, gR, gS, dU, gT, gU, aG, dV, dW, dX, l, bJ int32
	var dY, gV, bK, dZ, gW, bL, d0, v, w, x, y, z, A, d1, d2, d3 int32
	var d4, d5, d6, d7, bM, ab, ac, ad, ae, n, o, af, p, q, r, a0 int32
	var d8, d9, a1, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int32
	var a2, aH, a3, aI, aJ, en, eo, ep, eq, er, es, et, eu, a4, ev, ew int32
	var a5, ex, ey, a6, ez, eA, aK, a7, gX, gY, gZ, a8, eB, eC, a9, eD int32
	var eE, ba, eF, eG, eH, aL int32
	var g0, g1, g2, g3, eI, eJ int64
	var g4 float64
	_, _, _, _, _ = eP, fC, gg, gS, gZ
	bN = 0
	eK = m.G0
	b = eK - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bO = m.G1
	g0 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g1
	if l3 == bN {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto g
	}
	if aM == 0 {
		goto K
	}
	bP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ar
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 8691
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 29282
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aN+107209, b+48)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a9 == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ba == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	eH = m.G1
	Fn10082(m, eH+8664, 977, eH+1036)
	a = m.M
	aL = 0
i:
	m.G0 = b + 160
	return aL
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a8 == 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eB {
		goto h
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eC
	if eC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7 + 8691
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 29282
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+107209, b+80)
	a = m.M
	goto g
au:
	aK = O + 2
	goto b
av:
	aK = O + 3
	goto b
aw:
	aK = l2 + bk
	goto b
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	P = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
ay:
	eX = m.G5
	if aO == eX {
		goto az
	}
	e = c
	k = aO
	K = 0
	L = 0
aA:
	gh = m.G26
	if e == gh {
		goto N
	}
	gi = m.G14
	if e == gi {
		goto N
	}
	gj = m.G5
	if e != gj {
		goto aB
	}
N:
	gk = m.G26
	du = base.B2i32(e == gk)
aC:
	if du != 0 {
		goto aD
	}
	l = e
c:
	bJ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	if bJ != 0 {
		goto aE
	}
	v = l
	w = k
	x = K
	y = L
	z = 0
	A = 995
a:
	d1 = v
	d2 = w
	d3 = x
	d4 = y
	d5 = z
	d6 = A
	d7 = 0
aF:
	bM = 0
	ab = d1
	ac = d2
	ad = d3
	ae = d4
	n = d5
	o = bM
	af = d6
	p = d7
	q = bM
	r = bM
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a1 == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if r == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if p == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	em = m.G1
	Fn10082(m, em+8664, af, em+1036)
	a = m.M
	a2 = ab
	aH = 0
	a3 = ac
	aI = ad
	aJ = ae
aG:
	if aI == 0 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < en {
		goto B
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo
	if eo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aJ == 0 {
		goto C
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ep {
		goto C
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eq
	if eq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	er = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < er {
		goto O
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = es
	if es != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
O:
	et = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < et {
		goto P
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eu
	if eu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a4 == 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ev {
		goto D
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ew
	if ew != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a5 == 0 {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ex {
		goto E
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ey
	if ey != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a6 == 0 {
		aL = aH
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		aL = aH
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eA
	if eA != 0 {
		aL = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aL = aH
	goto i
Q:
	bW = 3
	bX = l2 & bW
	if bX == bW {
		bm = l2
		goto aH
	}
	bj = b + 128 + l2<<2
	bk = 0
aI:
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if eS == 0 {
		goto aw
	}
	bl = bk + 1
	if bX^bl != 3 {
		bj = bj + 4
		bk = bl
		goto aI
	}
	bm = l2 + bl
aH:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 128 + bm<<2
	O = bm
aJ:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if eT == 0 {
		aK = O
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if eU != 0 {
		goto aK
	}
	aK = O + 1
	goto b
ar:
	bi = 0
	eQ = m.G1
	eR = Fn10183(m, l3, bP, b+112, bi, b+128, l2, aM, eQ+8691, bi)
	a = m.M
	if eR < bi {
		goto g
	}
	goto Q
K:
	if l2 != 3 {
		goto at
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bh
	goto j
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bS {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bS + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = 0
	eL = m.G1
	eM = Fn10183(m, l3, bP, b+112, be, b+128, l2, aM, eL+8691, be)
	a = m.M
	if eM < be {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto Q
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bR + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	goto L
as:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	goto M
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if eV == 0 {
		goto au
	}
	eW = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if eW == 0 {
		goto av
	}
	bY = O + 4
	if bY != 3 {
		N = N + 16
		O = bY
		goto aJ
	}
	goto j
az:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
aR:
	b2 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b3 = 0
	d = m.Env.PyObject_VectorcallMethod(m, eZ, b+112, int32(-2147483646), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e0 = m.G5
	if d == 0 {
		Q = 0
		ab = c
		ac = e0
		ad = Q
		ae = b3
		n = Q
		o = Q
		af = 979
		p = Q
		q = Q
		r = Q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aS:
	b7 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b8 = 0
	h = m.Env.PyObject_VectorcallMethod(m, e2, b+112, int32(-2147483646), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	e3 = m.G5
	if h == 0 {
		v = c
		w = e3
		x = d
		y = 0
		z = b8
		A = 980
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	cb = Fn10236(m, d, h)
	a = m.M
	e4 = m.G5
	if !(ah <= cb) {
		v = c
		w = e4
		x = d
		y = h
		z = ah
		A = 981
		goto a
	}
	if cb == 0 {
		goto aT
	}
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	bn = e5
aU:
	B = *(*int32)(unsafe.Add(a, uint32(bn)))
	if B == 0 {
		goto aV
	}
	e6 = m.G5
	if B != e6 {
		goto aW
	}
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cc != 0 {
		bn = cc
		goto aU
	}
	bo = 0
	C = bo
	D = bo
	E = bo
aX:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e8 = m.G27
	e9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[492])))
	if cf != e8 {
		goto aY
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq&1 == 0 {
		goto aZ
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cg + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	aj = R
a1:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if br == 0 {
		goto T
	}
	fp = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if fp == 0 {
		goto T
	}
	bs = 0
	cr = m.G5
	ak = m.Env.PySlice_New(m, aj, cr, cr)
	a = m.M
	if ak == bs {
		aQ = bs
		goto k
	}
	fq = *(*int32)(unsafe.Add(a, uint32(br)+4))
	i = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cs {
		goto U
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i == 0 {
		aQ = bs
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto V
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	fr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fs = m.G27
	if fr != fs {
		goto a2
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if cw <= 1073741823 {
		goto a3
	}
	G = i
F:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fv = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < cz {
		goto W
	}
	fw = m.G5
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = cA
	if cA != 0 {
		goto W
	}
	fx = m.G5
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
W:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	if D == cB {
		goto G
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if E == 0 {
		u = G
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cG {
		u = G
		goto l
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cH
	if cH != 0 {
		u = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = G
l:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if bF == 0 {
		goto X
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if ga == 0 {
		goto X
	}
	di = m.G5
	av = m.Env.PySlice_New(m, di, d, di)
	a = m.M
	if av == 0 {
		goto Y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aw = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	if aw == 0 {
		do = ah
		goto aa
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		ax = aw
		ay = u
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	if dm == 0 {
		dp = aw
		dq = u
		dr = c
		goto ab
	}
	ax = aw
	ay = u
m:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	e = ax
	k = ay
	K = d
	L = h
	goto aA
ab:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	ax = dp
	ay = dq
	goto m
k:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10049(m, fD)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	Fn10049(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn10080(m, ai, fF)
	a = m.M
	if fG != 0 {
		goto a4
	}
	Y = 983
	Z = 0
	aa = bv
e:
	de = 0
	aU = de
	aV = Y
	aW = de
	aX = Z
	aY = aa
I:
	ap = 0
	aq = aU
	ar = aV
	as = aW
	at = aX
	au = aY
a5:
	Fn10081(m, ai, D, C, E)
	a = m.M
	f6 = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aZ == 0 {
		ab = c
		ac = f6
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	f7 = m.G5
	if 1073741823 < df {
		ab = c
		ac = f7
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dg
	f8 = m.G5
	if dg != 0 {
		ab = c
		ac = f8
		ad = d
		ae = h
		n = ap
		o = aq
		af = ar
		p = as
		q = at
		r = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	f9 = m.G5
	ab = c
	ac = f9
	ad = d
	ae = h
	n = ap
	o = aq
	af = ar
	p = as
	q = at
	r = au
	goto d
ac:
	aQ = 0
	goto k
aT:
	fj = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[493])))
	fk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cm == 0 {
		goto a6
	}
	fl = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, P, cl)
	a = m.M
	S = fl
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	fn = m.G5
	if S != 0 {
		goto a8
	}
	v = c
	w = fn
	x = d
	y = h
	z = ah
	A = 991
	goto a
aW:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cd + 1
a9:
	bp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ce {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ce + 1
ba:
	e7 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = bp
	E = e7
	goto aX
f:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F != 0 {
		aj = F
		goto a1
	}
	goto ac
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ch != 0 {
		goto bc
	}
	ck = cj
bd:
	fi = m.Env.PyLong_FromLong(m, ck+1)
	a = m.M
	F = fi
	goto f
aY:
	ff = m.G25
	if cf != ff {
		goto be
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fg = m.Env.PyFloat_FromDouble(m, base.F64_add(g4, float64(1)))
	a = m.M
	F = fg
	goto f
aZ:
	ch = bq & 2
	ci = int32(uint32(bq) >> 3)
	if ci == 1 {
		goto bb
	}
	if ci != 2 {
		goto bf
	}
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	eI = g2<<30 | g3
	if ch != 0 {
		goto bg
	}
	eJ = eI
bh:
	fa = m.Env.PyLong_FromLongLong(m, eJ+1)
	a = m.M
	F = fa
	goto f
bf:
	fb = m.G27
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+48))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, d, R)
	a = m.M
	F = fe
	goto f
bg:
	eJ = 0 - eI
	goto bh
be:
	fh = m.Env.PyNumber_Add(m, d, R)
	a = m.M
	F = fh
	goto f
bc:
	ck = 0 - cj
	goto bd
a6:
	fm = m.Env.PyObject_GetAttr(m, P, cl)
	a = m.M
	S = fm
	goto a7
a8:
	fo = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fo)))
	if !(cn <= 1073741823) {
		ax = c
		ay = S
		goto m
	}
	co = m.G5
	cp = cn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	if cp != 0 {
		ax = c
		ay = S
		goto m
	}
	dp = c
	dq = S
	dr = co
	goto ab
T:
	fy = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fz = m.G1
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_Format(m, fB, fz+72129, b+32)
	a = m.M
	goto ac
ad:
	if 1073741823 < bu {
		G = aP
		goto F
	}
	cy = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		G = aP
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = aP
	goto F
a2:
	bt = m.Env.PyNumber_Long(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	if bt != 0 {
		goto bi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = ft
	goto k
a3:
	cx = cw + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	aP = i
	bu = cx
	goto ad
bi:
	fu = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = bt
	bu = fu
	goto ad
a4:
	bw = m.G1
	Fn10082(m, bw+8664, 983, bw+1036)
	a = m.M
	Fn10184(m, ai, b+156, b+152, b+148)
	a = m.M
	cI = 0
	fH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[492])))
	T = Fn10206(m, d, fH, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	bx = 985
	if T == 0 {
		Y = bx
		Z = cI
		aa = 0
		goto e
	}
	s = 0
	U = Fn10192(m, c, s, s, b+144, s, s, s, s)
	a = m.M
	if U == s {
		Y = bx
		Z = s
		aa = T
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		goto ae
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = by
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[494])))
	cL = Fn10220(m, U, fJ)
	a = m.M
	if !(by <= cL) {
		bz = 0
		ap = U
		aq = bz
		ar = bx
		as = bz
		at = bz
		au = by
		goto a5
	}
	cM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if cL == 0 {
		goto bj
	}
	fK = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[493])))
	fL = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cP == 0 {
		goto bk
	}
	fM = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, P, cO)
	a = m.M
	bA = fM
bl:
	if bA != 0 {
		goto bm
	}
	cQ = 0
	Y = 986
	Z = cQ
	aa = cQ
	goto e
bj:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	al = 988
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[495])))
	j = Fn10063(m, fV)
	a = m.M
	if j == bB {
		aT = bB
		goto n
	}
	cU = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[492])))
	V = Fn10206(m, d, fX, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	if V != 0 {
		goto bn
	}
	cV = 0
	aU = cV
	aV = al
	aW = j
	aX = cV
	aY = cU
	goto I
bk:
	fN = m.Env.PyObject_GetAttr(m, P, cO)
	a = m.M
	bA = fN
	goto bl
bm:
	fO = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cR {
		goto ag
	}
	fP = m.G5
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = cS
	if cS != 0 {
		goto ag
	}
	fQ = m.G5
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10049(m, fR)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	fS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10049(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn10049(m, fT)
	a = m.M
	Fn10081(m, ai, D, C, E)
	a = m.M
	u = bA
	goto l
n:
	Y = al
	Z = 0
	aa = aT
	goto e
bn:
	H = 0
	t = Fn10192(m, c, H, H, b+140, H, H, H, H)
	a = m.M
	if t == 0 {
		aU = 0
		aV = al
		aW = j
		aX = V
		aY = H
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fY = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[496])))
	fZ = m.G5
	if bC == fZ {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	f1 = m.G33
	if cY == f1 {
		goto ai
	}
	if f0&268435456 == 0 {
		goto ai
	}
bo:
	f2 = m.Env.PyNumber_Remainder(m, bC, t)
	a = m.M
	I = f2
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	if I != 0 {
		goto bq
	}
	cZ = 0
	aU = t
	aV = al
	aW = j
	aX = cZ
	aY = cZ
	goto I
ai:
	f3 = m.Env.PyUnicode_Format(m, bC, t)
	a = m.M
	I = f3
	goto bp
bq:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f5 = m.G32
	if f4 == f5 {
		goto br
	}
	J = j
	aR = -2147483647
	an = 0
	aS = b + 116
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	c6 = 0
	ao = Fn10066(m, J, aS, aR, c6)
	a = m.M
	Fn10049(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	if ao == 0 {
		aT = c9
		goto n
	}
	X = 0
	Fn10119(m, ao, X, X, X)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		aT = X
		goto n
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		aT = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	Y = al
	Z = 0
	aa = X
	goto e
br:
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = c2 + 1
bs:
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c3 + 1
bt:
	bD = 2
	bE = b + 112
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		J = am
		aR = bD
		an = W
		aS = bE
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		J = am
		aR = bD
		an = W
		aS = bE
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	J = am
	aR = bD
	an = W
	aS = bE
	goto J
aa:
	v = c
	w = u
	x = d
	y = h
	z = do
	A = 989
	goto a
Y:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dn
	do = dn
	goto aa
X:
	gc = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gc
	gd = m.G1
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+72129, b+16)
	a = m.M
	goto Y
aB:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ds <= dt {
		du = dt
		goto aC
	}
	v = e
	w = k
	x = K
	y = L
	z = ds
	A = 992
	goto a
am:
	v = e
	w = k
	x = K
	y = L
	z = az
	A = dv
	goto a
an:
	d1 = e
	d2 = k
	d3 = K
	d4 = L
	d5 = 0
	d6 = dv
	d7 = d0
	goto aF
aD:
	az = 0
	f = Fn10297(m, e, az, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dv = 992
	if f == az {
		goto am
	}
	gl = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[497])))
	if f == dw {
		goto ao
	}
	bG = 0
	gm = m.G5
	if f == gm {
		aC = bG
		goto o
	}
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gp = m.G33
	if gn != gp {
		goto bu
	}
	gq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gq != 1 {
		aC = bG
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = aA & 32
	dx = int32(uint32(aA)>>2) & 7
	if dx == 1 {
		goto bv
	}
	if dx != 2 {
		goto bw
	}
	if bH == 0 {
		goto bx
	}
	if aA&64 != 0 {
		goto by
	}
	dy = 28
bz:
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(f+dy))))
	aB = gr
p:
	if aB == 91 {
		goto ao
	}
	aC = bG
o:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	if aC != 0 {
		goto bA
	}
	l = e
	goto c
ao:
	aC = 1
	goto o
bu:
	dC = 0
	gz = m.Env.PyObject_RichCompare(m, f, dw, int32(2))
	a = m.M
	dD = Fn10202(m, gz)
	a = m.M
	if dC <= dD {
		aC = dD
		goto o
	}
	d0 = dC
	goto an
bw:
	if bH == 0 {
		goto bB
	}
	if aA&64 != 0 {
		goto bC
	}
	dA = 28
bD:
	dB = f + dA
bE:
	gy = *(*int32)(unsafe.Add(a, uint32(dB)))
	aB = gy
	goto p
bx:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(gv))))
	aB = gw
	goto p
bv:
	if bH == 0 {
		goto bF
	}
	if aA&64 != 0 {
		goto bG
	}
	dz = 28
bH:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(f+dz))))
	aB = gs
	goto p
by:
	dy = 20
	goto bz
bF:
	gt = *(*int32)(unsafe.Add(a, uint32(f)+28))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	aB = gu
	goto p
bG:
	dz = 20
	goto bH
bB:
	gx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dB = gx
	goto bE
bC:
	dA = 20
	goto bD
bA:
	dG = 1
	g = Fn10297(m, e, -1, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if g == 0 {
		goto am
	}
	gA = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[491])))
	if g == dH {
		aF = dG
		goto q
	}
	gB = m.G5
	if g == gB {
		aF = 0
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G33
	if gC != gD {
		goto bI
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto bJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bI = aD & 32
	dI = int32(uint32(aD)>>2) & 7
	if dI == 1 {
		goto bK
	}
	if dI != 2 {
		goto bL
	}
	if bI == 0 {
		goto bM
	}
	if aD&64 != 0 {
		goto bN
	}
	dJ = 28
bO:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+dJ))))
	aE = gF
r:
	if aE == 93 {
		aF = 1
		goto q
	}
bJ:
	aF = 0
q:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if aF != 0 {
		goto bP
	}
	l = e
	goto c
bI:
	dN = 0
	gN = m.Env.PyObject_RichCompare(m, g, dH, int32(2))
	a = m.M
	dO = Fn10202(m, gN)
	a = m.M
	if dO < dN {
		d0 = dN
		goto an
	}
	aF = dO
	goto q
bL:
	if bI == 0 {
		goto bQ
	}
	if aD&64 != 0 {
		goto bR
	}
	dL = 28
bS:
	dM = g + dL
bT:
	gM = *(*int32)(unsafe.Add(a, uint32(dM)))
	aE = gM
	goto r
bM:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aE = gK
	goto r
bK:
	if bI == 0 {
		goto bU
	}
	if aD&64 != 0 {
		goto bV
	}
	dK = 28
bW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+dK))))
	aE = gG
	goto r
bN:
	dJ = 20
	goto bO
bU:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aE = gI
	goto r
bV:
	dK = 20
	goto bW
bQ:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dM = gL
	goto bT
bR:
	dL = 20
	goto bS
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+56))
	if dS == 0 {
		goto bX
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT != 0 {
		goto bY
	}
bX:
	gO = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	gP = m.G1
	gQ = m.G16
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+72129, b)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	dV = dU
bZ:
	v = e
	w = k
	x = K
	y = L
	z = dV
	A = 993
	goto a
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		l = aG
		goto c
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		l = aG
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = aG
	goto c
bY:
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[498])))
	aG = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, e, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	if aG != 0 {
		goto b0
	}
	dV = az
	goto bZ
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		bK = bJ
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dY + 1
	gV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bK = gV
b1:
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = l
	dZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dZ {
		bL = bK
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dZ + 1
	gW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bL = gW
b2:
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a2 = l
	aH = bL
	a3 = k
	aI = K
	aJ = L
	goto aG
}
func Fn10306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gu = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[499])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 107829
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ao+107209, b)
	a = m.M
d:
	bo = m.G1
	Fn10082(m, bo+13950, 1060, bo+1036)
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
	Fn10082(m, er+13950, aj, er+1036)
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
	bp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[500])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[501])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[502])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	bD = 0
	eZ = Fn10066(m, W, bB, bC, bD)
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
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[504])))
	aX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[505])))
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
	ex = Fn10183(m, l3, l1+l2<<2, b+64, aW, b+60, l2, aU, ew+13977, aW)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 107829
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, am+107209, b+32)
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
	aY = Fn10085(m, aX)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[501])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[502])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[506])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[507])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[508])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[509])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[509])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[504])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[510])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[511])))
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
	fP = Fn10093(m, J, x)
	a = m.M
	bc = fP
Z:
	if bc == 0 {
		y = aC
		goto h
	}
y:
	dd = m.G1
	Fn10082(m, dd+13950, 1067, dd+1036)
	a = m.M
	Fn10184(m, Y, b+124, b+120, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bh:
	fX = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[512])))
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
	Fn10049(m, d5)
	a = m.M
	Fn10049(m, d3)
	a = m.M
	Fn10049(m, d2)
	a = m.M
	Fn10193(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn10184(m, aL, b+112, b+108, b+104)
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
	Fn10081(m, aL, gn, gp, gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10095(m, aL, gr, gs, gt)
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
	dN = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[513])))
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
	cm = Fn10085(m, a7)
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
	fC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[504])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[510])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[514])))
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
	cu = Fn10085(m, a8)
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
	fL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[515])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[504])))
	bd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[512])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[516])))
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
	dr = Fn10219(m, r, K)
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
	Fn10095(m, ga, gb, e, gc)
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
	dl = Fn10085(m, bd)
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[517])))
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
