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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 19371
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 29262
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, an+106450, b+80)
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
	Fn780(m, ex+19344, 2687, ex+2244)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH + 19371
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH + 29262
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, aH+106450, b+112)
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
	Fn780(m, ek+19344, g, ek+2244)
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
	eG = Fn927(m, l3, bp, b+144, aP, b+136, l2, am, eF+19371, aP)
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
	eB = Fn927(m, l3, bp, b+144, aM, b+136, l2, am, eA+19371, aM)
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
	fN = m.Env.PyErr_Format(m, fM, fK+71406, b)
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
	m.Env.PyErr_SetString(m, fx, fv+53042)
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
	dL = 29262
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK + dL
	gk = m.G34
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, dK+55352, b+64)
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
	f6 = m.Env.PyErr_Format(m, f5, f3+106534, b+32)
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
	di = 29262
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + di
	f7 = m.G34
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, dh+55352, b+48)
	a = m.M
	y = i
	z = a8
	A = dg
	goto c
bS:
	di = 107070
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
	dL = 107070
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
	gC = m.Env.PyErr_Format(m, gB, gz+71406, b+16)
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
	gh = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 63622
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 29262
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
	fi = m.Env.PyErr_Format(m, fh, J+106450, b)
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
	Fn3552(m, e1+63592, 173, e1+3459)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 63622
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 29262
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, aL+106450, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[15])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[16])))
	bb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[17])))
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
	Fn3552(m, c9+63592, s, c9+3459)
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
	fW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[16])))
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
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
	w = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[19])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[20])))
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
	Fn3552(m, eF+63592, A, eF+3459)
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
	e5 = Fn3650(m, l3, l1+l2<<2, b+64, b+96, l2, aS, e4+63622)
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
	ac = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[21])))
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
	af = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[21])))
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
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[22])))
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
	r = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[23])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[24])))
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
	y = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[25])))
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
	gr = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 55869
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av + 107070
	eb = m.G16
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, av+106450, c)
	a = m.M
f:
	d0 = m.G1
	Fn3811(m, d0+55840, 1117, d0+1634)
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[27])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28])))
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
	bo = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[29])))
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
	e8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[32])))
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
	Fn3811(m, dV+55840, H, dV+1634)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[33])))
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
	d4 = Fn3972(m, l3, l1+l2<<2, c+64, aH, c+60, l2, aF, d3+55869, aH)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at + 55869
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = at + 107070
	d5 = m.G16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, at+106450, c+32)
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
	Fn3811(m, bk+55840, 1131, bk+1634)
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
	di = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[28])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[34])))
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
	bV = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[35])))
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
	bX = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[36])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[37])))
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
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[38])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[39])))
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
	b5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[40])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[41])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[42])))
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
	co = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[43])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[41])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[44])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[45])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[46])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[47])))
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
	da = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[28])))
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
	df = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[29])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[48])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[49])))
	be = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[50])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[48])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[51])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[48])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[52])))
	if b3 == 0 {
		goto a7
	}
	b4 = m.G1
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[52]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b4+940036+b5<<2+712)))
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
	m.Env.PyErr_SetString(m, eM, eK+38932)
	a = m.M
	d = l1
	e = bk
	goto a
a8:
	eN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[48])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[53])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[54])))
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
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[55])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[48])))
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
	m.Env.PyErr_SetString(m, fw, fu+53042)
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
	m.Env.PyErr_SetString(m, fN, fL+53042)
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
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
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
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	hc = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hc
	ag = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[65]))) = al
	if al == 0 {
		goto a
	}
	w = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b9
	am = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	hd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	an = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75]))) = an
	if an == 0 {
		goto a
	}
	L = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	ao = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[78]))) = ao
	if ao == 0 {
		goto a
	}
	N = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ap = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	aq = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86]))) = aq
	if aq == 0 {
		goto a
	}
	ar = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	as = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[87]))) = as
	if as == 0 {
		goto a
	}
	at = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	au = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	av = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[92]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	aw = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93]))) = aw
	if aw == 0 {
		goto a
	}
	Q = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cu
	ax = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[96]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cA
	ay = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	az = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104]))) = az
	if az == 0 {
		goto a
	}
	x = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	aA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107]))) = aA
	if aA == 0 {
		goto a
	}
	k = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	he = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = he
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	aB = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	aC = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[113]))) = aE
	if aE == 0 {
		goto a
	}
	y = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117]))) = aF
	if aF == 0 {
		goto a
	}
	z = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	aG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[118]))) = aG
	if aG == 0 {
		goto a
	}
	A = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	aH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120]))) = aH
	if aH == 0 {
		goto a
	}
	aI = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	aJ = m.G5
	aK = m.Env.PySlice_New(m, aJ, aJ, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[122]))) = aK
	if aK == 0 {
		goto a
	}
	S = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	aL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124]))) = aL
	if aL == 0 {
		goto a
	}
	B = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127]))) = aM
	if aM == 0 {
		goto a
	}
	C = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	aN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))) = aN
	if aN == 0 {
		goto a
	}
	d = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ds
	hf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hf
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	aO = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))) = aO
	if aO == 0 {
		goto a
	}
	g = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	hg = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hg
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dP
	aP = m.Env.PyTuple_FromArray(m, b, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))) = aP
	if aP == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159]))) = aQ
	if aQ == 0 {
		goto a
	}
	h = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	aR = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163]))) = aR
	if aR == 0 {
		goto a
	}
	i = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	aS = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	aU = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[166]))) = aU
	if aU == 0 {
		goto a
	}
	c = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eA
	hh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hh
	eB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eK
	aV = m.Env.PyTuple_FromArray(m, b, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = aV
	if aV == 0 {
		goto a
	}
	s = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eO
	aW = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171]))) = aW
	if aW == 0 {
		goto a
	}
	U = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	aX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[173]))) = aX
	if aX == 0 {
		goto a
	}
	V = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	aY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[176]))) = aY
	if aY == 0 {
		goto a
	}
	D = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	aZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[177]))) = aZ
	if aZ == 0 {
		goto a
	}
	W = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	a0 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[178]))) = a0
	if a0 == 0 {
		goto a
	}
	t = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e1
	a1 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180]))) = a1
	if a1 == 0 {
		goto a
	}
	X = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	a2 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[182]))) = a2
	if a2 == 0 {
		goto a
	}
	u = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	a3 = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183]))) = a3
	if a3 == 0 {
		goto a
	}
	a4 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	a5 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[184]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	a7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[186]))) = a7
	if a7 == 0 {
		goto a
	}
	a8 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	a9 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[188]))) = a9
	if a9 == 0 {
		goto a
	}
	Y = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	ba = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[189]))) = ba
	if ba == 0 {
		goto a
	}
	E = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	bb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191]))) = bb
	if bb == 0 {
		goto a
	}
	bc = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fg
	bd = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[193]))) = bd
	if bd == 0 {
		goto a
	}
	be = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fh
	bf = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[195]))) = bf
	if bf == 0 {
		goto a
	}
	bg = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	bh = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[197]))) = bh
	if bh == 0 {
		goto a
	}
	v = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fm
	bi = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202]))) = bi
	if bi == 0 {
		goto a
	}
	bj = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	bk = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[203]))) = bk
	if bk == 0 {
		goto a
	}
	bl = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	bm = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204]))) = bm
	if bm == 0 {
		goto a
	}
	bn = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	bo = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[205]))) = bo
	if bo == 0 {
		goto a
	}
	bp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	bq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[207]))) = bq
	if bq == 0 {
		goto a
	}
	Z = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fs
	br = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[209]))) = br
	if br == 0 {
		goto a
	}
	F = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	bs = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211]))) = bs
	if bs == 0 {
		goto a
	}
	bt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	bu = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[212]))) = bu
	if bu == 0 {
		goto a
	}
	aa = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	bv = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213]))) = bv
	if bv == 0 {
		goto a
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fz
	bw = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	bx = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[215]))) = bx
	if bx == 0 {
		goto a
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	by = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fC
	bz = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[217]))) = bz
	if bz == 0 {
		goto a
	}
	bA = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fD
	bB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[218]))) = bB
	if bB == 0 {
		goto a
	}
	r = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fI
	bC = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[222]))) = bC
	if bC == 0 {
		goto a
	}
	bD = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	bE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[223]))) = bE
	if bE == 0 {
		goto a
	}
	n = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fP
	bF = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225]))) = bF
	if bF == 0 {
		goto a
	}
	G = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	bG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[226]))) = bG
	if bG == 0 {
		goto a
	}
	ab = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[227]))) = bH
	if bH == 0 {
		goto a
	}
	ac = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	bI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[228]))) = bI
	if bI == 0 {
		goto a
	}
	f = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	hi = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = hi
	gc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gj
	bJ = m.Env.PyTuple_FromArray(m, b, int32(25))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229]))) = bJ
	if bJ == 0 {
		goto a
	}
	ad = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	bK = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[230]))) = bK
	if bK == 0 {
		goto a
	}
	j = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	bL = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232]))) = bL
	if bL == 0 {
		goto a
	}
	e = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gP
	hj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hj
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gX
	bM = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hk
	bO = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[235]))) = bO
	if bO == 0 {
		goto a
	}
	bP = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	bQ = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[237]))) = bQ
	if bQ == 0 {
		goto a
	}
	H = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g1
	bR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[240]))) = bR
	if bR == 0 {
		goto a
	}
	ae = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g3
	bS = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[241]))) = bS
	if bS == 0 {
		goto a
	}
	bT = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	bU = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[243]))) = bU
	if bU == 0 {
		goto a
	}
	bV = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g5
	bW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[245]))) = bW
	if bW == 0 {
		goto a
	}
	I = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g8
	bX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[246]))) = bX
	if bX == 0 {
		goto a
	}
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = g9
	ha = m.G1
	bY = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[247]))) = bY
	if bY == 0 {
		goto a
	}
	af = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	hl = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	bZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[250]))) = bZ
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
	bv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[251])))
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
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[251]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[252]))) = aA
	aY = 0
	if aA != 0 {
		goto af
	}
	c = aY
	d = 1
a:
	hA = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[251])))
	if eG == 0 {
		goto ag
	}
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[252])))
	if c^1|base.B2i32(hC == 0) != 0 {
		aX = eG
		goto ah
	}
	bt = m.G1
	Fn7457(m, bt+52112, d, bt+2538)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[251])))
	if eH == 0 {
		goto e
	}
	aX = eH
ah:
	hD = m.G1
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[251]))) = 0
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
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[251])))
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
	m.Env.PyErr_SetString(m, eP, eN+104046)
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
	bA = m.Env.PyImport_AddModuleRef(m, bz+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[253]))) = bA
	if bA == 0 {
		c = aY
		d = 1
		goto a
	}
	bB = m.G1
	bC = m.Env.PyImport_AddModuleRef(m, bB+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[254]))) = bC
	if bC == 0 {
		c = aY
		d = 1
		goto a
	}
	bD = 0
	aZ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[251])))
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[253])))
	eS = m.Env.PyObject_SetAttrString(m, eQ, aZ+88218, eR)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1 + 52117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 57751
	bF = b + 48
	eU = m.Env.PyOS_snprintf(m, bF, int32(200), a1+79204, b+bE)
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
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[255]))) = bI
	if bI == 0 {
		c = bH
		d = 1
		goto a
	}
	bJ = 0
	bK = m.G1
	bL = m.Env.PyBytes_FromStringAndSize(m, bK+107070, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[256]))) = bL
	if bL == 0 {
		c = bJ
		d = 1
		goto a
	}
	bM = 0
	bN = m.G1
	bO = m.Env.PyUnicode_FromStringAndSize(m, bN+107070, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[257]))) = bO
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
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+431152+a4))))
	U = bQ
	aB = eY | 65280
	D = a4 + 1
an:
	if aB&1 == 0 {
		goto ao
	}
	eZ = m.G1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+431152+D))))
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
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(e4+430832+aF))))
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
	bT = e1 + 431152 + D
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
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+431152+D+2))))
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
	m.Env.PyErr_SetString(m, hz, hx+77708)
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
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[258]))) = b1
	if b1 == 0 {
		goto m
	}
	e9 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, bc+72, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[259]))) = b2
	if b2 == 0 {
		goto m
	}
	fa = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, bc+102, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[260]))) = b3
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
	fc = *(*int32)(unsafe.Add(a, uint32(fb+971300+bd)))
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
	b9 = Fn7444(m, 0, b8+826528, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[261]))) = b9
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
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[261])))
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
	*(*int32)(unsafe.Add(a, uint32(e7+971300+aF+112))) = aH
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
	fj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[261])))
	cd = 0
	ce = Fn7444(m, fj, be+826616, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[262]))) = ce
	if ce == cd {
		goto aB
	}
	cf = m.G1
	cg = 0
	ch = Fn7444(m, cg, cf+826636, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[263]))) = ch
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[264])))
	if fm == 0 {
		goto aD
	}
	bf = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[251])))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[265])))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[266])))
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
	fs = m.Env.PyDict_GetItemString(m, bg, fr+52117)
	a = m.M
	if fs != 0 {
		goto aE
	}
	ci = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[251])))
	fu = m.Env.PyDict_SetItemString(m, bg, ci+52117, ft)
	a = m.M
	if fu < 0 {
		goto b
	}
aE:
	v = m.G1
	bh = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[268]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[269]))) = bh
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[270]))) = v + 971716
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271]))) = v + 971660
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[272]))) = v + 971640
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
	fz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[274])))
	E = Fn7449(m, fA, b+48)
	a = m.M
	if E == 0 {
		goto b
	}
	ck = 1
	fB = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[273])))
	V = Fn7450(m, E, cl)
	a = m.M
	if V == 0 {
		O = ck
		P = E
		goto f
	}
	cm = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[252])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	F = 1
	fG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[276])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[275])))
	W = Fn7450(m, G, ct)
	a = m.M
	if W == 0 {
		O = cs
		P = G
		goto f
	}
	cu = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[252])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[278])))
	H = Fn7449(m, fM, b+48)
	a = m.M
	if H == 0 {
		c = F
		d = 4
		goto a
	}
	cA = 4
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[277])))
	X = Fn7450(m, H, fO)
	a = m.M
	if X == 0 {
		O = cA
		P = H
		goto f
	}
	cB = 0
	cC = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[252])))
	fQ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[279])))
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
	fS = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[281])))
	I = Fn7449(m, fT, b+48)
	a = m.M
	if I == 0 {
		c = F
		d = 5
		goto a
	}
	cI = 5
	fU = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[280])))
	Y = Fn7450(m, I, cJ)
	a = m.M
	if Y == 0 {
		O = cI
		P = I
		goto f
	}
	cK = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[252])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[283])))
	J = Fn7449(m, fZ, b+48)
	a = m.M
	if J == 0 {
		c = F
		d = 6
		goto a
	}
	cQ = 6
	f0 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[282])))
	Z = Fn7450(m, J, cR)
	a = m.M
	if Z == 0 {
		O = cQ
		P = J
		goto f
	}
	cS = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[252])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[285])))
	K = Fn7449(m, f5, b+48)
	a = m.M
	if K == 0 {
		c = F
		d = 7
		goto a
	}
	cY = 7
	f6 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[284])))
	aa = Fn7450(m, K, cZ)
	a = m.M
	if aa == 0 {
		O = cY
		P = K
		goto f
	}
	c0 = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[252])))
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
	ga = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[287])))
	L = Fn7449(m, gb, b+48)
	a = m.M
	if L == 0 {
		c = F
		d = 8
		goto a
	}
	c6 = 8
	gc = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[286])))
	ab = Fn7450(m, L, c7)
	a = m.M
	if ab == 0 {
		O = c6
		P = L
		goto f
	}
	c8 = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[252])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[280])))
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
	dl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[277])))
	gi = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[288])))
	gj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[289])))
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
	gl = m.Env.PyDict_SetItemString(m, e, gk+88550, g)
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[290])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[291])))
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[292])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[293])))
	gA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[294])))
	gB = m.Env.PyDict_SetItem(m, k, gz, gA)
	a = m.M
	if gB < ds {
		am = ds
		goto h
	}
	du = 0
	dv = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[290])))
	gD = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[295])))
	gE = m.Env.PyDict_SetItem(m, k, gC, gD)
	a = m.M
	if gE < du {
		am = du
		goto h
	}
	dw = 0
	dx = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[291])))
	gG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[296])))
	gH = m.Env.PyDict_SetItem(m, k, gF, gG)
	a = m.M
	if gH < dw {
		am = dw
		goto h
	}
	dy = 0
	dz = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[292])))
	gJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[297])))
	gK = m.Env.PyDict_SetItem(m, k, gI, gJ)
	a = m.M
	if gK < dy {
		am = dy
		goto h
	}
	bm = 0
	ah = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[298])))
	gM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[288])))
	gN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[252])))
	gO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[299])))
	o = Fn7455(m, ah+826480, bm, gL, gM, gN, gO)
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
	dG = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[300])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[301])))
	gW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[282])))
	gX = m.Env.PyDict_SetItem(m, C, gV, gW)
	a = m.M
	if gX < dM {
		ek = dM
		goto V
	}
	bn = 0
	ai = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[302])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[288])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[252])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[303])))
	w = Fn7455(m, ai+826496, bn, gY, gZ, g0, g1)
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
	dO = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[304])))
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
	g8 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[305])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[284])))
	ha = m.Env.PyDict_SetItem(m, l, g8, g9)
	a = m.M
	if ha < dW {
		aJ = l
		aK = dW
		goto p
	}
	bo = 0
	dY = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[301])))
	hc = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[306])))
	hd = m.Env.PyDict_SetItem(m, l, hb, hc)
	a = m.M
	if hd < bo {
		aJ = l
		aK = bo
		goto p
	}
	ak = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[307])))
	hf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[288])))
	hg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[252])))
	hh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[308])))
	x = Fn7455(m, ak+826512, 8, he, hf, hg, hh)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[309])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[277])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[252])))
	hs = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[277])))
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
	hu = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[252])))
	hv = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[310])))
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
	m.Env.PyErr_SetString(m, hH, hF+52112)
	a = m.M
	goto e
ai:
	eK = 0
	goto aj
}
func Fn8760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	hR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[312])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 78687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + 29262
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bB+106450, b)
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
	Fn8579(m, gd+78668, 794, gd+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 78687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR + 29262
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, bR+106450, b+32)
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
	cD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[313])))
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
	Fn8579(m, cF+78668, 796, cF+1614)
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
	gm = Fn8680(m, l3, ct, b+64, b+56, l2, bA, gl+78687)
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
	gh = Fn8680(m, l3, ct, b+64, b+56, l2, bA, gg+78687)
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
	cG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[314])))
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
	Fn8579(m, fO+78668, bO, fO+1614)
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
	cI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[313])))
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
	Fn8579(m, fn+78668, o, fn+1614)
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
	cK = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[314])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[315])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[316])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[317])))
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
	cP = Fn8575(m, b1)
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
	ar = Fn8696(m, s, h, 0)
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
	c = Fn8565(m, aU, cZ, c0)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[318])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[315])))
	b5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[319])))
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
	de = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[320])))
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
	c8 = Fn8687(m, gZ)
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
	dd = Fn8575(m, b5)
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
	R = Fn8696(m, g, d, dj)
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
	as = Fn8697(m, R, ar)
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
	aW = Fn8696(m, s, d, dt)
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
	dA = Fn8565(m, aX, dz, dy)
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
	S = Fn8696(m, g, au, dK)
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
	av = Fn8696(m, h, e, dO)
	a = m.M
	if av == 0 {
		ck = c
		cl = S
		cm = 802
		cn = dO
		co = e
		goto M
	}
	i = Fn8697(m, S, av)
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
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[315])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[316])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[317])))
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
	dX = Fn8575(m, b9)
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
	f = Fn8565(m, aZ, d6, d7)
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
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[318])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[315])))
	cd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[319])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[320])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[320])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[315])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[319])))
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
	ee = Fn8687(m, hr)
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
	ei = Fn8575(m, cd)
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
	a1 = Fn8696(m, e, d, en)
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
	eu = Fn8565(m, a2, es, et)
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
	eE = Fn8575(m, ch)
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
	a4 = Fn8696(m, e, ay, eM)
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
	eV = Fn8565(m, a5, eT, eU)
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
func Fn8761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	hR = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[312])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bB + 79990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB + 29262
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, bB+106450, b)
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
	Fn8579(m, gd+79971, 810, gd+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR + 79990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR + 29262
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, bR+106450, b+32)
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
	cD = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[313])))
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
	Fn8579(m, cF+79971, 812, cF+1614)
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
	gm = Fn8680(m, l3, ct, b+64, b+56, l2, bA, gl+79990)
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
	gh = Fn8680(m, l3, ct, b+64, b+56, l2, bA, gg+79990)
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
	cG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[314])))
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
	Fn8579(m, fO+79971, bO, fO+1614)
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
	cI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[313])))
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
	Fn8579(m, fn+79971, o, fn+1614)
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
	cK = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[314])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[315])))
	b1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[316])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[317])))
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
	cP = Fn8575(m, b1)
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
	ar = Fn8696(m, s, h, 0)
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
	c = Fn8565(m, aU, cZ, c0)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[318])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[315])))
	b5 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[319])))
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
	de = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[320])))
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
	c8 = Fn8687(m, gZ)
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
	dd = Fn8575(m, b5)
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
	R = Fn8696(m, g, d, dj)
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
	as = Fn8702(m, R, ar)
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
	aW = Fn8696(m, s, d, dt)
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
	dA = Fn8565(m, aX, dz, dy)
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
	S = Fn8696(m, g, au, dK)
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
	av = Fn8696(m, h, e, dO)
	a = m.M
	if av == 0 {
		ck = c
		cl = S
		cm = 818
		cn = dO
		co = e
		goto M
	}
	i = Fn8702(m, S, av)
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
	hb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[315])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[316])))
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
	dY = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[317])))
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
	dX = Fn8575(m, b9)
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
	f = Fn8565(m, aZ, d6, d7)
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
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[318])))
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
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[315])))
	cd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[319])))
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
	ej = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[320])))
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
	eF = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[320])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[315])))
	ch = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[319])))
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
	ee = Fn8687(m, hr)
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
	ei = Fn8575(m, cd)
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
	a1 = Fn8696(m, e, d, en)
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
	eu = Fn8565(m, a2, es, et)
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
	eE = Fn8575(m, ch)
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
	a4 = Fn8696(m, e, ay, eM)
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
	eV = Fn8565(m, a5, eT, eU)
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
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g0 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[322])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 29262
	eN = m.G16
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, aN+106450, b+48)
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
	Fn10023(m, eH+8664, 977, eH+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7 + 29262
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+106450, b+80)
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
	Fn10023(m, em+8664, af, em+1036)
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
	eR = Fn10124(m, l3, bP, b+112, bi, b+128, l2, aM, eQ+8691, bi)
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
	eM = Fn10124(m, l3, bP, b+112, be, b+128, l2, aM, eL+8691, be)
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
	eY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[324])))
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
	e1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[324])))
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
	cb = Fn10177(m, d, h)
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
	R = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[326])))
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
	Fn9990(m, fD)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	Fn9990(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	fE = m.G34
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn10021(m, ai, fF)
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
	Fn10022(m, ai, D, C, E)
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
	cl = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[327])))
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
	fC = m.Env.PyErr_Format(m, fB, fz+71406, b+32)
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
	Fn10023(m, bw+8664, 983, bw+1036)
	a = m.M
	Fn10125(m, ai, b+156, b+152, b+148)
	a = m.M
	cI = 0
	fH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[326])))
	T = Fn10147(m, d, fH, cI)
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
	U = Fn10133(m, c, s, s, b+144, s, s, s, s)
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
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[328])))
	cL = Fn10161(m, U, fJ)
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
	cO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[327])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[329])))
	j = Fn10004(m, fV)
	a = m.M
	if j == bB {
		aT = bB
		goto n
	}
	cU = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[326])))
	V = Fn10147(m, d, fX, cU)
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
	Fn9990(m, fR)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	fS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9990(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9990(m, fT)
	a = m.M
	Fn10022(m, ai, D, C, E)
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
	t = Fn10133(m, c, H, H, b+140, H, H, H, H)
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
	bC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[330])))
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
	ao = Fn10007(m, J, aS, aR, c6)
	a = m.M
	Fn9990(m, an)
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
	Fn10060(m, ao, X, X, X)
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
	gg = m.Env.PyErr_Format(m, gf, gd+71406, b+16)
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
	f = Fn10238(m, e, az, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dv = 992
	if f == az {
		goto am
	}
	gl = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[331])))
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
	dD = Fn10143(m, gz)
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
	g = Fn10238(m, e, -1, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if g == 0 {
		goto am
	}
	gA = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[325])))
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
	dO = Fn10143(m, gN)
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
	gS = m.Env.PyErr_Format(m, gR, gP+71406, b)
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[332])))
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
func Fn10247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gu = *(*int64)(unsafe.Add(a, uint32(ev)+uint32(_consts[333])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 107070
	eD = m.G16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, ao+106450, b)
	a = m.M
d:
	bo = m.G1
	Fn10023(m, bo+13950, 1060, bo+1036)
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
	Fn10023(m, er+13950, aj, er+1036)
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
	bp = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[334])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[335])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[336])))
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	bD = 0
	eZ = Fn10007(m, W, bB, bC, bD)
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
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[338])))
	aX = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[339])))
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
	ex = Fn10124(m, l3, l1+l2<<2, b+64, aW, b+60, l2, aU, ew+13977, aW)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 107070
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, am+106450, b+32)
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
	aY = Fn10026(m, aX)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[335])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[336])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[340])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[341])))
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
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[342])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[343])))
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
	cg = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[343])))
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
	ft = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[338])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[344])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[345])))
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
	fP = Fn10034(m, J, x)
	a = m.M
	bc = fP
Z:
	if bc == 0 {
		y = aC
		goto h
	}
y:
	dd = m.G1
	Fn10023(m, dd+13950, 1067, dd+1036)
	a = m.M
	Fn10125(m, Y, b+124, b+120, b+116)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = de + 1
bh:
	fX = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[346])))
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
	Fn9990(m, d5)
	a = m.M
	Fn9990(m, d3)
	a = m.M
	Fn9990(m, d2)
	a = m.M
	Fn10134(m, aL, b+100, b+96, b+92)
	a = m.M
	Fn10125(m, aL, b+112, b+108, b+104)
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
	Fn10022(m, aL, gn, gp, gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10036(m, aL, gr, gs, gt)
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
	dN = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[347])))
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
	cm = Fn10026(m, a7)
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
	fC = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[338])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[344])))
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
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[348])))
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
	cu = Fn10026(m, a8)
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
	fL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[349])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[338])))
	bd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[346])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[350])))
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
	dr = Fn10160(m, r, K)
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
	Fn10036(m, ga, gb, e, gc)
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
	dl = Fn10026(m, bd)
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
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[351])))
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
