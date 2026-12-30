//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p80"
	"unsafe"
)

func Fn557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, d6, b, br, aG, aH, bs, aI, bt, aJ, bu, d7, d8, bv, d9, bw int32
	var ea, bx, ak, eb, aK, ec, al, by, aL, aM, bz, aN, bA, ed, bB, ee int32
	var bC, Y, ef, bD, bE, eg, eh, ei, R, g, B, bF, bG, ej, ek, aO int32
	var l, aP, el, em, C, bH, en, eo, aQ, h, bI, bJ, bK, bL, Z, bM int32
	var bN, ep, bO, eq, bP, er, es, i, bQ, et, eu, aa, d, bR, aR, bS int32
	var bT, bU, bV, ab, ev, bW, ew, bX, ex, ey, j, bY, ez, eA, eB, eC int32
	var bZ, b0, b1, b2, b3, eD, b4, eE, b5, eF, eG, O, b6, b7, b8, eH int32
	var b9, eI, ca, eJ, eK, e, eL, cb, eM, cc, eN, eO, c, aS, cd, ce int32
	var eP, ac, eQ, eR, aT, eS, eT, eU, eV, w, eW, eX, eY, eZ, e0, aU int32
	var cf, cg, ch, ci, aV, e1, e2, x, cj, e3, ck, e4, cl, e5, e6, S int32
	var e7, e8, cm, cn, co, cp, cq, aW, cr, cs, ct, cu, cv, cw, cx, e9 int32
	var fa, cy, f, cz, cA, fb, y, fc, cB, fd, aX, fe, cC, aY, z, ff int32
	var fg, fh, fi, fj, am, cD, cE, fk, ad, aZ, cF, a0, cG, cH, cI, cJ int32
	var ae, cK, a1, a2, a3, fl, fm, a4, cL, fn, fo, af, cM, fp, fq, ag int32
	var cN, an, cO, fr, a5, cP, fs, ft, cQ, cR, cS, ao, ap, aq, cT, cU int32
	var a6, fu, fv, fw, cV, n, cW, cX, cY, cZ, c0, c1, c2, fx, fy, c3 int32
	var ar, c4, as, c5, A, a7, c6, fz, fA, c7, fB, fC, c8, fD, a8, c9 int32
	var fE, fF, at, da, db, D, au, dc, fG, dd, fH, fI, av, de, df, dg int32
	var ah, a9, dh, ba, fJ, P, di, fK, fL, dj, dk, dl, dm, dn, bb, do int32
	var dp, dq, aw, bc, bd, be, bf, bg, bh, bi, T, U, V, W, dr, ds int32
	var dt, du, dv, dw, dx, dy, bj, ax, bk, bl, bm, bn, bo, bp, bq, o int32
	var p, q, r, s, t, u, v, dz, E, F, G, H, I, J, K, L int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var Q, k, N, dQ, dR, ay, dS, dT, az, dU, dV, aA, dW, dX, dY, aB int32
	var fM, fN, fO, aC, dZ, d0, aD, d1, d2, aE, d3, d4, d5, ai, aj int32
	var fP, fQ int64
	var X float64
	_, _, _ = ef, ei, fO
	aF = 0
	d6 = m.G0
	b = d6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	br = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fQ
	if l3 == aF {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto n
	}
	if aG == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27538
	ef = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ar
	}
	bD = Y + 6718
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	if l2 < 2 {
		goto at
	}
	bE = 3
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, Y+124398, b)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	d5 = m.G1
	Fn433(m, d5+61329, 120, d5+2336)
	a = m.M
	ai = b
	aj = 0
g:
	m.G0 = ai + 112
	return aj
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dZ {
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d0
	if d0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 27538
	fM = m.G15
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aB+124398, b+32)
	a = m.M
	goto n
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
av:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[2])))
	aO = 0
	l = Fn429(m, ek, aO, aO)
	a = m.M
	if l == aO {
		goto aw
	}
	aP = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[3])))
	C = Fn429(m, em, aP, aP)
	a = m.M
	if C != 0 {
		goto ax
	}
	bK = 0
	bL = 141
ay:
	Z = 0
	o = B
	p = Z
	q = Z
	r = bK
	s = Z
	t = bL
	u = Z
	v = Z
a:
	dz = m.G1
	Fn433(m, dz+61329, t, dz+2336)
	a = m.M
	E = o
	F = p
	G = q
	H = r
	I = s
	J = aP
	K = u
	L = v
h:
	dA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if C == 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dC {
		goto q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	if dD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto r
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if L == 0 {
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto s
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	if H == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if G == 0 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dK {
		goto u
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto v
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if K == 0 {
		Q = E
		k = b
		N = J
		goto i
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		Q = E
		k = b
		N = J
		goto i
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		Q = E
		k = b
		N = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = E
	k = b
	N = J
i:
	dQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dQ {
		goto M
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dR
	if dR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if ay == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if az == 0 {
		goto x
	}
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto x
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if aA == 0 {
		ai = k
		aj = N
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dW {
		ai = k
		aj = N
		goto g
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dX
	if dX != 0 {
		ai = k
		aj = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ai = k
	aj = N
	goto g
G:
	switch l2 + -2 {
	case 0:
		aL = aF
		goto N
	case 1:
		goto az
	default:
		goto aq
	}
H:
	d7 = m.G1
	d8 = Fn537(m, l3, l1+l2<<2, b+80, b+64, l2, aG, d7+61349)
	a = m.M
	if d8 < 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv != 0 {
		ak = bv
		goto aA
	}
	d9 = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < bw {
		goto aB
	}
	ea = m.G18
	*(*int32)(unsafe.Add(a, uint32(ea))) = bw + 1
aB:
	bx = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ak = bx
aA:
	if 1 < uint32(l2) {
		R = ak
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if eb == 0 {
		dY = l2
		goto K
	}
	aK = l2 + 1
	if aK == 2 {
		R = ak
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b+64+aK<<2)))
	if ec == 0 {
		dY = aK
		goto K
	}
	R = ak
	goto d
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	goto H
J:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bt {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	goto I
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bs {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	goto J
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bz + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	if aL != 0 {
		R = aL
		goto d
	}
	ed = m.G18
	bB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bB {
		goto aH
	}
	ee = m.G18
	*(*int32)(unsafe.Add(a, uint32(ee))) = bB + 1
aH:
	bC = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	R = bC
	goto d
az:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aL = al
	goto N
ar:
	bD = Y + 7192
	goto as
at:
	bE = 2
	goto au
y:
	o = h
	p = bk
	q = bl
	r = bm
	s = bn
	t = bo
	u = bp
	v = bq
	goto a
z:
	ax = 0
	bk = d
	bl = ax
	bm = aa
	bn = ax
	bo = bj
	bp = ax
	bq = ax
	goto y
O:
	dy = 0
	E = dt
	F = d
	G = dy
	H = dy
	I = du
	J = dv
	K = dw
	L = dx
	goto h
c:
	dr = m.G1
	Fn433(m, dr+61329, U, dr+2336)
	a = m.M
	ds = 0
	dt = T
	du = ds
	dv = ds
	dw = V
	dx = W
	goto O
A:
	T = h
	U = bh
	V = 0
	W = bi
	goto c
B:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	T = bc
	U = bd
	V = bf
	W = bg
	goto c
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		ba = a9
		goto aJ
	}
	dh = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dh
	ba = dh
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	fJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[4])))
	if P == 0 {
		goto aK
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = di + 1
aL:
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[5])))
	dj = m.Env.PyObject_VectorcallMethod(m, fL, b+80, int32(-2147483646), P)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto R
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	bb = 0
	if dj == bb {
		goto aM
	}
	do = 0
	dt = h
	du = do
	dv = dj
	dw = do
	dx = bb
	goto O
S:
	de = *(*int32)(unsafe.Add(a, uint32(av)))
	if de <= 1073741823 {
		goto aN
	}
	bh = 146
	bi = 0
	goto A
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b2 {
		goto U
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if b1 == 0 {
		goto P
	}
	eD = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[6])))
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if b5 == 0 {
		goto aO
	}
	eF = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, d, b4)
	a = m.M
	O = eF
aP:
	if O == 0 {
		bj = bY
		goto z
	}
	b6 = m.Env.PyObject_Size(m, O)
	a = m.M
	if b6 != -1 {
		goto aQ
	}
	av = O
	goto S
aw:
	b0 = m.G1
	Fn433(m, b0+61329, 140, b0+2336)
	a = m.M
	Q = B
	k = b
	N = 0
	goto i
aR:
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ep = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[7])))
	eq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bP == 0 {
		goto aS
	}
	er = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, C, bO)
	a = m.M
	i = er
aT:
	if i == 0 {
		bV = aQ
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bQ + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aa = 0
	d = m.Env.PyObject_VectorcallMethod(m, eu, b+80, int32(-2147483646), aa)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto C
	}
	aR = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		bT = aR
		goto aW
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS
aW:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if d != 0 {
		goto aX
	}
	bV = aa
aU:
	ab = 0
	bk = ab
	bl = ab
	bm = bV
	bn = ab
	bo = 145
	bp = ab
	bq = ab
	goto y
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aQ = 0
	h = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), aQ)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	if h != 0 {
		goto aR
	}
	bK = aQ
	bL = 144
	goto ay
aS:
	es = m.Env.PyObject_GetAttr(m, C, bO)
	a = m.M
	i = es
	goto aT
aX:
	ev = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[6])))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bX == 0 {
		goto aZ
	}
	ex = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, d, bW)
	a = m.M
	j = ex
a0:
	bY = 146
	if j == 0 {
		bj = bY
		goto z
	}
	ez = m.G18
	if j == ez {
		goto X
	}
	eA = m.G17
	if j == eA {
		goto X
	}
	eB = m.G5
	if j != eB {
		goto a1
	}
X:
	eC = m.G18
	b1 = base.B2i32(j == eC)
	goto T
aZ:
	ey = m.Env.PyObject_GetAttr(m, d, bW)
	a = m.M
	j = ey
	goto a0
a1:
	bZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bZ {
		b1 = bZ
		goto T
	}
	av = j
	goto S
aO:
	eG = m.Env.PyObject_GetAttr(m, d, b4)
	a = m.M
	O = eG
	goto aP
aQ:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if b6 < 2 {
		goto P
	}
	eH = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[6])))
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if ca == 0 {
		goto a2
	}
	eJ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	e = eJ
a3:
	if e != 0 {
		goto a4
	}
	bj = 147
	goto z
a2:
	eK = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	e = eK
	goto a3
a4:
	eL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[10])))
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if cc == 0 {
		goto a5
	}
	eN = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, d, cb)
	a = m.M
	c = eN
a6:
	if c != 0 {
		goto a7
	}
	aS = 0
	bk = d
	bl = aS
	bm = aa
	bn = aS
	bo = 148
	bp = aS
	bq = e
	goto y
a5:
	eO = m.Env.PyObject_GetAttr(m, d, cb)
	a = m.M
	c = eO
	goto a6
a7:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	eP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[11])))
	eQ = m.G5
	if ac != eQ {
		goto a8
	}
	eR = m.G5
	if e != eR {
		goto j
	}
D:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cw + 1
a9:
	cx = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cy = 0
	f = m.Env.PyObject_VectorcallMethod(m, fa, b+80, int32(-2147483646), cy)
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
	if f != 0 {
		goto ba
	}
	ao = cy
	ap = 0
	aq = 158
E:
	cT = 0
	o = c
	p = d
	q = ao
	r = ap
	s = cT
	t = aq
	u = cT
	v = e
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c2 = 0
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[14])))
	c3 = Fn558(m, n, fy)
	a = m.M
	if c2 <= c3 {
		goto bc
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 163
	u = c2
	v = e
	goto a
ab:
	c1 = 0
	o = c
	p = d
	q = c1
	r = cY
	s = c1
	t = cZ
	u = c0
	v = e
	goto a
b:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	a6 = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cV = 0
	n = m.Env.PyObject_VectorcallMethod(m, fw, b+80, int32(-2147483644), cV)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto ac
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	if n != 0 {
		goto bb
	}
	cY = f
	cZ = 162
	c0 = cV
	goto ab
ad:
	ao = 0
	ap = cv
	aq = 151
	goto E
ae:
	if ci != 0 {
		goto D
	}
	aV = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[16])))
	x = Fn429(m, e2, aV, aV)
	a = m.M
	if x != 0 {
		goto be
	}
	ao = 0
	ap = aV
	aq = 172
	goto E
j:
	w = m.Env.PyObject_RichCompare(m, e, ac, int32(2))
	a = m.M
	if w == 0 {
		cv = aa
		goto ad
	}
	eW = m.G18
	if w == eW {
		goto af
	}
	eX = m.G17
	if w == eX {
		goto af
	}
	eY = m.G5
	if w != eY {
		goto bf
	}
af:
	eZ = m.G18
	aU = base.B2i32(w == eZ)
bg:
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ag
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	ch = 0
	if aU < ch {
		cv = ch
		goto ad
	}
	ci = aU
	goto ae
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eS = m.G10
	if aT == eS {
		goto j
	}
	eT = m.G26
	if aT != eT {
		goto bh
	}
	if e == ac {
		goto D
	}
	goto j
bh:
	eU = m.G27
	if aT != eU {
		goto j
	}
	if e == ac {
		goto D
	}
	eV = m.Env.PyUnicode_Equal(m, e, ac)
	a = m.M
	ci = base.B2i32(eV != 0)
	goto ae
bf:
	e0 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	aU = e0
	goto bg
be:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cj + 1
bi:
	e3 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[17])))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cl == 0 {
		goto bj
	}
	e5 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, x, ck)
	a = m.M
	S = e5
bk:
	if S == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	cm = m.Env.PyObject_VectorcallMethod(m, e8, b+80, int32(-2147483644), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto ai
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	aW = 0
	if cm == aW {
		goto bm
	}
	cr = 0
	E = c
	F = d
	G = cr
	H = aW
	I = cr
	J = cm
	K = x
	L = e
	goto h
bj:
	e6 = m.Env.PyObject_GetAttr(m, x, ck)
	a = m.M
	S = e6
	goto bk
bl:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if cs <= 1073741823 {
		goto bn
	}
	T = c
	U = 174
	V = x
	W = e
	goto c
bm:
	cY = aW
	cZ = 174
	c0 = x
	goto ab
bn:
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	cu = 174
	if ct == 0 {
		bc = c
		bd = cu
		be = g
		bf = x
		bg = e
		goto B
	}
	T = c
	U = cu
	V = x
	W = e
	goto c
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	fb = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[14])))
	fc = m.G5
	if y == fc {
		goto aj
	}
	if f == y {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fd = m.G10
	if cB != fd {
		goto bo
	}
	X = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 15 < uint32(aX) {
		goto bp
	}
	fe = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if base.F64_lt(X, base.F64_convert_i32_s(fe*(1-aX&3))) != 0 {
		goto e
	}
	goto b
ak:
	ao = cS
	ap = f
	aq = 159
	goto E
e:
	fr = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[19])))
	cP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cP {
		cQ = a5
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP + 1
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[19])))
	cQ = ft
bq:
	cR = 0
	E = c
	F = d
	G = cR
	H = f
	I = 0
	J = cQ
	K = cR
	L = e
	goto h
al:
	if cO == 0 {
		goto b
	}
	goto e
k:
	cO = int32(uint32(an) >> 31)
	goto al
F:
	if ag == 0 {
		goto b
	}
	if ad&2 != 0 {
		goto br
	}
	cN = ag
bs:
	an = cN
	goto k
bt:
	fp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ag = fp - fq
	goto F
l:
	cM = 0
	if af < cM {
		cS = cM
		goto ak
	}
	cO = af
	goto al
aj:
	fn = m.Env.PyObject_RichCompare(m, f, y, int32(0))
	a = m.M
	fo = Fn535(m, fn)
	a = m.M
	af = fo
	goto l
bo:
	fk = m.G26
	if cB != fk {
		goto aj
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ad != aZ {
		goto bu
	}
	ae = int32(uint32(ad) >> 3)
bv:
	if ae == 0 {
		goto b
	}
	if ae == 1 {
		goto bt
	}
	cK = ae<<2 + 8
	a1 = ae
	a2 = f + cK
	a3 = y + cK
bw:
	fl = *(*int32)(unsafe.Add(a, uint32(a2)))
	fm = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = fl - fm
	if uint32(a1) < 2 {
		ag = a4
		goto F
	}
	cL = -4
	if a4 == 0 {
		a1 = a1 + -1
		a2 = a2 + cL
		a3 = a3 + cL
		goto bw
	}
	ag = a4
	goto F
bp:
	if uint64(base.I64_reinterpret_f64(X)<<1) < 18437736874454810624 {
		goto bx
	}
	if base.F64_lt(X, float64(0)) == 0 {
		goto b
	}
	goto e
bx:
	cC = aX & 3
	if base.F64_ge(X, float64(0)) == 0 {
		goto by
	}
	if 1 < uint32(cC) {
		goto b
	}
	if base.F64_lt(X, float64(1.073741824e+09)) != 0 {
		goto e
	}
bz:
	aY = 0
	z = m.Env.PyObject_RichCompare(m, f, y, aY)
	a = m.M
	if z == aY {
		cS = aY
		goto ak
	}
	ff = m.G18
	if z == ff {
		goto am
	}
	fg = m.G17
	if z == fg {
		goto am
	}
	fh = m.G5
	if z != fh {
		goto bA
	}
am:
	fi = m.G18
	am = base.B2i32(z == fi)
bB:
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		af = am
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		af = am
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	af = am
	goto l
by:
	if cC == 0 {
		goto e
	}
	if base.F64_gt(X, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto bz
bA:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	am = fj
	goto bB
bu:
	cF = 3
	a0 = ad & cF
	cG = aZ & cF
	if !(uint32(a0) <= uint32(cG)) {
		an = -1
		goto k
	}
	if !(uint32(cG) <= uint32(a0)) {
		an = 1
		goto k
	}
	cH = 3
	cI = int32(uint32(ad) >> (uint(cH) % 32))
	cJ = (cI - int32(uint32(aZ)>>(uint(cH)%32))) * (1 - a0)
	if cJ != 0 {
		an = cJ
		goto k
	}
	ae = cI
	goto bv
br:
	cN = 0 - ag
	goto bs
bc:
	if c3 == 0 {
		goto bC
	}
	ar = 0
	c4 = Fn559(m, c, ar, b+104, ar, ar)
	a = m.M
	if c4 != 0 {
		A = c4
		goto an
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 164
	u = ar
	v = e
	goto a
an:
	a7 = 0
	c6 = 167
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[20])))
	c7 = m.Env.PySequence_Contains(m, A, fA)
	a = m.M
	if a7 <= c7 {
		goto bD
	}
	o = c
	p = d
	q = n
	r = f
	s = A
	t = c6
	u = a7
	v = e
	goto a
bC:
	as = 0
	c5 = Fn559(m, c, as, b+108, as, as)
	a = m.M
	if c5 != 0 {
		A = c5
		goto an
	}
	o = c
	p = d
	q = n
	r = f
	s = 0
	t = 166
	u = as
	v = e
	goto a
bD:
	if c7 == 1 {
		goto ao
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[21])))
	c8 = m.Env.PySequence_Contains(m, A, fC)
	a = m.M
	if 0 <= c8 {
		goto bE
	}
	o = c
	p = d
	q = n
	r = f
	s = A
	t = c6
	u = 0
	v = e
	goto a
m:
	au = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if au != 0 {
		goto bF
	}
	o = c
	p = d
	q = n
	r = f
	s = D
	t = 169
	u = a7
	v = e
	goto a
ao:
	fD = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[22])))
	c9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c9 {
		at = a8
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c9 + 1
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[22])))
	at = fF
bG:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < da {
		D = at
		goto m
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = db
	if db != 0 {
		D = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = at
	goto m
bE:
	if c8 == 0 {
		goto ao
	}
	D = A
	goto m
bF:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dc + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = D
	fG = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < dd {
		goto bI
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = dd + 1
bI:
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = fI
	E = c
	F = d
	G = n
	H = f
	I = D
	J = au
	K = 0
	L = e
	goto h
aN:
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = df
	dg = 146
	ah = 0
	if df == ah {
		bc = h
		bd = dg
		be = av
		bf = ah
		bg = ah
		goto B
	}
	T = h
	U = dg
	V = ah
	W = ah
	goto c
aK:
	if ba <= 1073741823 {
		goto bJ
	}
	bh = 150
	bi = 0
	goto A
aM:
	bh = 150
	bi = bb
	goto A
bJ:
	dp = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	dq = 150
	aw = 0
	if dp != 0 {
		T = h
		U = dq
		V = aw
		W = aw
		goto c
	}
	bc = h
	bd = dq
	be = g
	bf = aw
	bg = aw
	goto B
}
func Fn1066(m *base.Module, l0 int32) int32 {
	Fn1060(m, l0)
	return 0
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, av, dY, aw, ax, a1, ay, a2, az, a3, aA, a4, aB, dZ, d0 int32
	var a5, d1, a6, d2, a7, aC, a8, d3, a9, d4, ba, aD, bb, d5, bc, d6 int32
	var bd, aE, d7, S, d8, d9, ea, T, be, bf, z, U, bg, bh, V, bi int32
	var bj, bk, W, bl, aF, aG, aH, aI, bm, eb, bn, ec, bo, aJ, ed, bp int32
	var ee, bq, aK, ef, br, eg, bs, l, X, Y, eh, bt, bu, bv, ei, aL int32
	var ej, K, bw, A, ek, bx, by, bz, el, em, en, Z, bA, bB, aa, bC int32
	var bD, ab, bE, bF, bG, bH, eo, ep, eq, bI, aM, n, er, es, ac, ad int32
	var bJ, bK, bL, bM, L, B, bN, bO, bP, d, bQ, bR, bS, bT, bU, aN int32
	var bV, bW, aO, bX, et, aP, eu, N, bY, bZ, ev, ew, ex, b0, aQ, o int32
	var ey, ez, ae, af, b1, b2, b3, b4, C, O, b5, b6, b7, eA, s, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, eB, t, ch, ci, u, eC, cj, ck int32
	var eD, eE, cl, e, eF, cm, cn, v, co, cp, cq, ag, eG, cr, w, eH int32
	var ah, aR, cs, ct, cu, cv, D, P, cw, cx, aS, c, cy, cz, cA, cB int32
	var cC, cD, cE, Q, eI, aT, x, eJ, cF, aU, cG, aV, cH, eK, ai, f int32
	var g, cI, cJ, eL, eM, aj, cK, cL, cM, cN, ak, cO, cP, cQ, cR, cS int32
	var cT, cU, eN, cV, eO, cW, eP, cX, E, F, G, H, eQ, cY, eR, eS int32
	var eT, cZ, eU, eV, eW, eX, j, c0, c1, c2, c3, eY, eZ, e0, e1, e2 int32
	var aW, c4, c5, e3, aX, c6, al, c7, c8, c9, da, am, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, an, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, e4, e5, dw, e6, e7, e8, e9, I, dx, dy, dz, dA, fa, fb int32
	var aY, aZ, dB, dC, k, h, i, ao, dD, dE, ap, dF, dG, aq, dH, dI int32
	var dJ, a0, p, q, r, dK, dL, J, y, dM, dN, ar, dO, dP, as, dQ int32
	var dR, at, dS, dT, au, dU, dV, R int32
	var dW, fc, fd int64
	_, _, _ = ea, ek, en
	dX = m.G0
	b = dX - 128
	m.G0 = b
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dW
	av = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
	fc = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	if l3 == 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto h
	}
	if aw == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 6596
	ek = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aq
	}
	bx = A + 6718
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 1 {
		goto as
	}
	by = 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	if l2 < 1 {
		goto au
	}
	bz = A + 27538
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, A+124398, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto i
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bE {
		goto k
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	if bF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	bG = m.G1
	Fn3922(m, bG+6545, 308, bG+2454)
	a = m.M
	R = 0
e:
	m.G0 = b + 128
	return R
f:
	dM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dM {
		goto N
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dN
	if dN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ar == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		R = y
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		R = y
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		R = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	R = y
	goto e
b:
	dK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dK {
		J = q
		y = r
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dL
	if dL != 0 {
		J = q
		y = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	J = q
	y = r
	goto f
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	dJ = m.G1
	Fn3922(m, dJ+6545, k, dJ+2454)
	a = m.M
	a0 = 0
	if h == a0 {
		J = i
		y = a0
		goto f
	}
	p = h
	q = i
	r = a0
	goto b
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	bX = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[26])))
	aP = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[27])))
	eu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, et, aP, eu)
	a = m.M
	if N == aO {
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	o = N
az:
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = m.G12
	if ey == ez {
		goto aA
	}
	C = 0
	O = o
	b5 = b + 80 | 4
	b6 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	b7 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
	s = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[29])))
	if s == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
aC:
	b9 = m.Env.PyObject_Vectorcall(m, O, b5, b6, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	if C == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto P
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	if b9 == cg {
		goto c
	}
	eB = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[30])))
	u = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if u == 0 {
		goto aD
	}
	eC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eC)+136))
	if cj != 0 {
		goto aE
	}
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ck {
		e = u
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ck + 1
	e = u
R:
	eF = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[31])))
	v = m.Env.X_PyType_Lookup(m, cm, cn)
	a = m.M
	if v == 0 {
		goto aF
	}
	co = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+136))
	if cp != 0 {
		goto aG
	}
	cq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	cr = co
	w = v
aI:
	eH = m.G12
	if cr == eH {
		goto aJ
	}
	D = 0
	P = w
	cw = -2147483648
	cx = b + 84
aK:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	c = Fn3921(m, P, cx, cw, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	if D == aS {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto S
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
	if c == cC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aT = eI
aL:
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	if x == 0 {
		goto aM
	}
	eJ = m.G5
	if x != eJ {
		goto aN
	}
aM:
	cF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if cF != 0 {
		aT = cF
		goto aL
	}
	aU = 0
	ai = aU
	f = aU
	g = aU
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
aP:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483647), cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cK {
		goto U
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cM
	if aj == cM {
		goto aQ
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ai
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	if ak == cO {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if f == 0 {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto v
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	eN = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[33])))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eO)+64))
	if cW != 0 {
		goto aR
	}
	eP = m.Env.PyObject_Call(m, e, cV, int32(0))
	a = m.M
	I = eP
V:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dx {
		goto W
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dy
	if dy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if I != 0 {
		goto aS
	}
	k = 315
	h = c
	i = d
	goto a
x:
	k = 314
	h = aN
	i = l
	goto a
X:
	er = *(*int32)(unsafe.Add(a, uint32(n)+4))
	es = m.G12
	if er == es {
		goto aT
	}
	L = n
	B = 0
	bN = b + 84
	bO = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bP = 0
	d = Fn3921(m, L, bN, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if B == bP {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if d != 0 {
		goto aw
	}
	aN = bS
	goto x
aV:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Z
	}
	eo = m.G22
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, bH, ep)
	a = m.M
	if eq != 0 {
		goto aW
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	aN = bI
	goto x
g:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bt + 1
aX:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	bv = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[26])))
	aL = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[34])))
	ej = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aL, ej)
	a = m.M
	if K == bu {
		goto aV
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	n = K
	goto X
I:
	z = 0
	switch l2 + -1 {
	case 0:
		aF = z
		aG = z
		aH = z
		goto aa
	case 1:
		bj = z
		bk = z
		goto ab
	case 2:
		bh = z
		goto ac
	case 3:
		goto aZ
	default:
		goto ap
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto d
J:
	aB = 0
	dZ = m.G1
	d0 = Fn4005(m, l3, l1+l2<<2, b+80, aB, b+64, l2, aw, dZ+6596, aB)
	a = m.M
	if d0 < aB {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a5 != 0 {
		aC = a5
		goto a0
	}
	d1 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < a6 {
		goto a1
	}
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d2))) = a6 + 1
a1:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	aC = a7
a0:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8 != 0 {
		aD = a8
		goto a2
	}
	d3 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < a9 {
		goto a3
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = a9 + 1
a3:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	aD = ba
a2:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb != 0 {
		aE = bb
		goto a4
	}
	d5 = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bc {
		goto a5
	}
	d6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d6))) = bc + 1
a5:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	aE = bd
a4:
	if l2 != 0 {
		l = aC
		X = aD
		Y = aE
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d7 != 0 {
		l = aC
		X = aD
		Y = aE
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 6596
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 124857
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, S+124398, b+32)
	a = m.M
	goto h
K:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	goto J
L:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	goto K
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	goto L
ao:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto M
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bm + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if aF != 0 {
		aJ = aF
		goto bb
	}
	eb = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < bn {
		goto bc
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = bn + 1
bc:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	aJ = bo
bb:
	if aG != 0 {
		aK = aG
		goto bd
	}
	ed = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < bp {
		goto be
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp + 1
be:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	aK = bq
bd:
	if aH != 0 {
		l = aJ
		X = aK
		Y = aH
		goto g
	}
	ef = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < br {
		goto bf
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = br + 1
bf:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	l = aJ
	X = aK
	Y = bs
	goto g
ab:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bl + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aF = W
	aG = bj
	aH = bk
	goto aa
ac:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bi {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bi + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	bj = V
	bk = bh
	goto ab
aZ:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bg {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bg + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	bh = U
	goto ac
aq:
	bx = A + 7192
	goto ar
as:
	by = 1
	goto at
au:
	bz = A + 124857
	goto av
Z:
	aM = Fn3929(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	if aM != 0 {
		n = aM
		goto X
	}
	aN = 0
	goto x
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aT:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ + 1
bj:
	bK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	L = ad
	B = ac
	bN = b + 80
	bO = 2
	goto aU
c:
	k = 315
	h = 0
	i = d
	goto a
ax:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto ae
	}
	ev = m.G22
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_GivenExceptionMatches(m, bZ, ew)
	a = m.M
	if ex != 0 {
		goto bl
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	k = 315
	h = b0
	i = d
	goto a
ae:
	aQ = Fn3929(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	if aQ == 0 {
		goto c
	}
	o = aQ
	goto az
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aA:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b1 + 1
bm:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b2 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto af
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	C = ae
	O = af
	b5 = b + 80
	b6 = 2
	goto aB
aE:
	cl = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, u, t, ch)
	a = m.M
	if cl == 0 {
		goto c
	}
	e = cl
	goto R
aD:
	eD = m.G4
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetObject(m, eE, ci)
	a = m.M
	goto c
t:
	aY = 0
	aZ = 315
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		k = aZ
		h = aY
		i = d
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		k = aZ
		h = aY
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = aZ
	h = aY
	i = d
	goto a
aF:
	fa = m.G4
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	m.Env.PyErr_SetObject(m, fb, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto t
aG:
	ag = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, v, t, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cr = eG
	w = ag
	goto aI
aJ:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cs {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cs + 1
bo:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	D = aR
	P = ah
	cw = 1
	cx = b + 80
	goto aK
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cG + 1
bq:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cH + 1
br:
	eK = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ai = x
	f = aV
	g = eK
	goto aO
aR:
	e4 = m.G1
	e5 = m.Env.Py_EnterRecursiveCall(m, e4+12755)
	a = m.M
	if e5 != 0 {
		goto ah
	}
	dw = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, e, cV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		I = dw
		goto V
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 != 0 {
		goto ah
	}
	e7 = m.G1
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+51292)
	a = m.M
ah:
	I = 0
	goto V
aQ:
	cX = m.G1
	Fn3922(m, cX+6545, 316, cX+2454)
	a = m.M
	Fn4030(m, Q, b+116, b+124, b+120)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if H == 0 {
		goto z
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	if cY != 0 {
		goto bs
	}
	eR = m.Env.PyObject_Call(m, e, H, int32(0))
	a = m.M
	j = eR
ai:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	c2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	if j == 0 {
		goto z
	}
	eY = m.G18
	if j == eY {
		goto al
	}
	eZ = m.G17
	if j == eZ {
		goto al
	}
	e0 = m.G5
	if j != e0 {
		goto bt
	}
al:
	e1 = m.G18
	aW = base.B2i32(j == e1)
bu:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c4 {
		goto am
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if aW < 0 {
		goto z
	}
	if aW != 0 {
		goto bv
	}
	e3 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3945(m, e3, E, F, G)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
z:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	al = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = ai
	if al == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c7 {
		goto A
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c8
	if c8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c9 {
		goto B
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = da
	if da != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	am = 315
	if g == 0 {
		k = am
		h = c
		i = d
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		k = am
		h = c
		i = d
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		k = am
		h = c
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = am
	h = c
	i = d
	goto a
bv:
	if E == 0 {
		goto C
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto C
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = df
	if F == df {
		goto D
	}
	dg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dg {
		goto D
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dh
	if dh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if G == di {
		goto E
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto E
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dk
	if dk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	dl = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = ai
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dm
	if an == dm {
		goto F
	}
	dn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dn {
		goto F
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = do
	if do != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if f == 0 {
		goto G
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto G
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto H
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		p = c
		q = d
		r = dt
		goto b
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	p = c
	q = d
	r = dv
	goto b
bs:
	eS = m.G1
	eT = m.Env.Py_EnterRecursiveCall(m, eS+12755)
	a = m.M
	if eT != 0 {
		goto an
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, e, H, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		j = cZ
		goto ai
	}
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU != 0 {
		goto an
	}
	eV = m.G1
	eW = m.G20
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	m.Env.PyErr_SetString(m, eX, eV+51292)
	a = m.M
an:
	j = 0
	goto ai
bt:
	e2 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aW = e2
	goto bu
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dz {
		p = c
		q = d
		r = aj
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		p = c
		q = d
		r = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = c
	q = d
	r = aj
	goto b
}
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, eC, b, eD, bi, bj, bO, eE, eF, A, aH, eG, eH, eI, aI, bP int32
	var e, bQ, eJ, bk, eK, af, bR, aJ, eL, eM, eN, bS, bT, bU, eO, eP int32
	var eQ, bV, n, bW, bX, eR, eS, bY, ag, bZ, b0, eT, eU, bl, bm, b1 int32
	var b2, b3, b4, ah, b5, K, b6, eV, eW, f, b7, b8, b9, ca, cb, cc int32
	var cd, eX, eY, ce, eZ, bn, cf, cg, bo, e0, e1, e2, e3, ch, ci, bp int32
	var cj, e4, e5, e6, bq, ck, cl, br, ai, cm, cn, k, co, cp, cq, e7 int32
	var cr, aj, e8, e9, cs, ct, cu, cv, cw, cx, fa, cy, fb, fc, fd, cz int32
	var d, cA, fe, bs, ff, ak, cB, cC, fg, fh, fi, cD, B, cE, cF, aK int32
	var aL, aM, aN, bt, cG, cH, bu, fj, fk, q, cI, fl, fm, r, fn, bv int32
	var fo, cJ, fp, fq, fr, fs, L, aO, cK, ft, fu, bw, bx, cL, cM, cN int32
	var cO, cP, by, cQ, al, am, cR, cS, cT, cU, an, cV, cW, cX, fv, bz int32
	var fw, ao, cY, cZ, fx, fy, fz, c0, o, c1, c2, c3, c4, c5, fA, c6 int32
	var c7, bA, aP, c8, g, c9, da, ap, db, fB, C, dc, fC, fD, dd, N int32
	var de, df, dg, dh, di, dj, bB, aQ, dk, dl, c, l, h, dm, j, fE int32
	var fF, dn, fG, aR, bC, do, dp, dq, dr, ds, aq, dt, du, bD, bE, bF int32
	var fH, fI, bG, dv, fJ, fK, fL, fM, bH, dw, fN, fO, bI, D, dx, dy int32
	var s, dz, dA, dB, dC, fP, dD, dE, bJ, aS, dF, i, dG, dH, ar, dI int32
	var dJ, dK, fQ, fR, O, dL, dM, bK, dN, dO, dP, dQ, aT, dR, dS, dT int32
	var dU, dV, dW, aU, t, aV, fS, fT, dX, aW, dY, fU, fV, fW, fX, dZ int32
	var aX, d0, d1, d2, d3, d4, as, at, au, av, aw, ax, ay, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, d5, d6, d7, bL, d8, d9, P, Q, R, u, v int32
	var w, x, ea, a6, a7, eb, az, ec, ed, p, ee, ef, eg, eh, ei, ej int32
	var ek, el, S, T, U, V, W, X, Y, a8, a9, ba, bb, bc, bd, be int32
	var bf, em, en, bg, E, aA, aB, aC, aD, aE, eo, ep, eq, bM, Z, aa int32
	var ab, ac, ad, ae, er, es, F, G, H, I, J, et, eu, ev, ew, ex int32
	var ey, z, y, bh, ez, eA, eB, aF, aG int32
	var fY int64
	_, _, _, _, _ = eI, eN, e3, e6, fd
	bN = 0
	eC = m.G0
	b = eC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	eD = m.G1
	fY = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fY
	if l3 == bN {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto b
	}
	if bi == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 110373
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 124857
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aJ+124398, b+48)
	a = m.M
b:
	eB = m.G1
	Fn4106(m, eB+110355, 1519, eB+3479)
	a = m.M
	aF = 0
	aG = b
j:
	m.G0 = aG + 128
	return aF
e:
	bh = *(*int32)(unsafe.Add(a, uint32(y)+108))
	if bh == 0 {
		aF = z
		aG = y
		goto j
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ez {
		aF = z
		aG = y
		goto j
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eA
	if eA != 0 {
		aF = z
		aG = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aF = z
	aG = y
	goto j
k:
	if H == 0 {
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < et {
		goto q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eu
	if eu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	if J == 0 {
		z = F
		y = G
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ex {
		z = F
		y = G
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	if ey != 0 {
		z = F
		y = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = F
	y = G
	goto e
l:
	er = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < er {
		F = Z
		G = aa
		H = ab
		I = ac
		J = ae
		goto k
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = es
	if es != 0 {
		F = Z
		G = aa
		H = ab
		I = ac
		J = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	F = Z
	G = aa
	H = ab
	I = ac
	J = ae
	goto k
m:
	if E == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	eq = m.G1
	Fn4106(m, eq+110355, bg, eq+3479)
	a = m.M
	bM = 0
	if aD == bM {
		F = bM
		G = aA
		H = aB
		I = aC
		J = aE
		goto k
	}
	Z = bM
	aa = aA
	ab = aB
	ac = aC
	ad = aD
	ae = aE
	goto l
E:
	em = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < em {
		bg = a8
		E = a9
		aA = ba
		aB = bb
		aC = bd
		aD = be
		aE = bf
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = en
	if en != 0 {
		bg = a8
		E = a9
		aA = ba
		aB = bb
		aC = bd
		aD = be
		aE = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bg = a8
	E = a9
	aA = ba
	aB = bb
	aC = bd
	aD = be
	aE = bf
	goto m
f:
	if V == 0 {
		bg = S
		E = T
		aA = b
		aB = U
		aC = W
		aD = X
		aE = Y
		goto m
	}
	a8 = S
	a9 = T
	ba = b
	bb = U
	bc = V
	bd = W
	be = X
	bf = Y
	goto E
F:
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	S = ee
	T = ef
	U = eh
	V = ei
	W = ej
	X = ek
	Y = el
	goto f
G:
	eb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eb <= 1073741823 {
		goto aw
	}
	az = 0
	S = 1520
	T = az
	U = az
	V = a7
	W = az
	X = az
	Y = az
	goto f
a:
	ea = m.G1
	Fn4106(m, ea+110355, x, ea+3479)
	a = m.M
	Z = 0
	aa = b
	ab = u
	ac = v
	ad = d
	ae = w
	goto l
c:
	u = P
	v = Q
	w = 0
	x = R
	goto a
H:
	d9 = 0
	P = d9
	Q = d9
	R = 1521
	goto c
I:
	d8 = 0
	P = d8
	Q = d8
	R = bu
	goto c
n:
	bL = 0
	a8 = 1523
	a9 = cI
	ba = b
	bb = bL
	bc = q
	bd = bL
	be = d
	bf = bL
	goto E
J:
	P = an
	Q = 0
	R = bu
	goto c
K:
	d7 = 0
	P = d7
	Q = d7
	R = 1524
	goto c
L:
	d5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d5 {
		S = aY
		T = aZ
		U = a1
		V = a2
		W = a3
		X = a4
		Y = a5
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d6
	if d6 == 0 {
		ee = aY
		ef = aZ
		eg = a0
		eh = a1
		ei = a2
		ej = a3
		ek = a4
		el = a5
		goto F
	}
	S = aY
	T = aZ
	U = a1
	V = a2
	W = a3
	X = a4
	Y = a5
	goto f
g:
	aY = as
	aZ = 0
	a0 = at
	a1 = au
	a2 = av
	a3 = aw
	a4 = ax
	a5 = ay
	goto L
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cG {
		goto M
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cH
	if cH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if cF == 0 {
		goto ay
	}
	bu = 1522
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[36])))
	q = Fn4103(m, fk)
	a = m.M
	if q == 0 {
		goto I
	}
	cI = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[37])))
	r = Fn4103(m, fm)
	a = m.M
	if r == cI {
		goto n
	}
	fn = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[38])))
	fo = m.G5
	if bv == fo {
		goto az
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	fq = m.G27
	if cJ == fq {
		goto N
	}
	if fp&268435456 == 0 {
		goto N
	}
az:
	fr = m.Env.PyNumber_Remainder(m, bv, r)
	a = m.M
	L = fr
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if L == 0 {
		goto aB
	}
	if 1073741823 < aO {
		goto O
	}
	cK = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ft = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fu = m.G12
	if ft == fu {
		goto aC
	}
	cP = -2147483647
	by = 0
	cQ = b + 116
	al = q
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	am = Fn4115(m, al, cQ, cP)
	a = m.M
	Fn4091(m, by)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto Q
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	if am == 0 {
		goto I
	}
	an = 0
	Fn4154(m, am, an, an, an)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cV {
		goto J
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cW
	if cW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	P = an
	Q = 0
	R = bu
	goto c
o:
	bt = 0
	as = aK
	at = aL
	au = aM
	av = bt
	aw = bt
	ax = aN
	ay = bt
	goto g
h:
	cA = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[39])))
	bs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[37])))
	ff = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fe, bs, ff)
	a = m.M
	if ak == 0 {
		goto aE
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		B = ak
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	B = ak
R:
	cE = 0
	cF = Fn4326(m, d, B)
	a = m.M
	if cE <= cF {
		goto ax
	}
	aK = 1521
	aL = B
	aM = cE
	aN = d
	goto o
i:
	cz = m.G1
	Fn4106(m, cz+110355, 1520, cz+3479)
	a = m.M
	z = 0
	y = b
	goto e
t:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bW + 1
aF:
	bX = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bY = 0
	ag = m.Env.PyObject_VectorcallMethod(m, eS, b+112, int32(-2147483646), bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	if ag != 0 {
		goto aG
	}
	a6 = n
	a7 = bY
	goto G
aH:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aI
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bU, eP)
	a = m.M
	if eQ == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bV = Fn4119(m, bk)
	a = m.M
	if bV == 0 {
		goto i
	}
	n = bV
	goto t
aJ:
	if A == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
u:
	bQ = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[39])))
	bk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[42])))
	eK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, bk, eK)
	a = m.M
	if af == 0 {
		goto aH
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		n = af
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bR + 1
	n = af
	goto t
C:
	if l2 != 1 {
		goto av
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bP + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	e = aI
	goto u
D:
	eE = m.G1
	eF = Fn4198(m, l3, l1+l2<<2, b+112, b+108, l2, bi, eE+110373)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eF < 0 {
		goto aJ
	}
	if l2 != 0 {
		e = A
		goto u
	}
	if A != 0 {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH + 110373
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH + 124857
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aH+124398, b+80)
	a = m.M
	goto b
au:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	goto D
aG:
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eU = m.G12
	if eT == eU {
		goto aM
	}
	ah = n
	b5 = b + 116
	K = 0
	b6 = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	f = Fn4115(m, ah, b5, b6)
	a = m.M
	if K == 0 {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b7 {
		goto v
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	if b8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	if f == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eX = m.G13
	if cd == eX {
		goto aO
	}
	eY = m.G14
	if cd != eY {
		goto aP
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ce != 1 {
		bo = ce
		goto V
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(eZ)))
	cf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cf <= 1073741823 {
		cl = cf
		br = bn
		goto W
	}
	ai = bn
X:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		d = ai
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn == 0 {
		cu = f
		cv = ai
		goto Y
	}
	d = ai
	goto h
aM:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b1 + 1
aQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b2 + 1
aR:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	ah = bl
	b5 = b + 112
	K = bm
	b6 = 3
	goto aN
aS:
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto aa
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	fa = Fn4247(m)
	a = m.M
	if fa != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 27538
	fb = m.G9
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, cy+52812, b+32)
	a = m.M
	goto i
Y:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	d = cv
	goto h
aT:
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto ab
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e7)+112))
	aj = m.T0[cr].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aj == 0 {
		goto aS
	}
	e8 = m.T0[cr].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	e9 = Fn4252(m, e8, 1)
	a = m.M
	if 0 <= e9 {
		goto aU
	}
	a6 = aj
	a7 = k
	goto G
ac:
	co = 0
	aK = 1520
	aL = f
	aM = co
	aN = co
	goto o
aP:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto aT
	}
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(br))) = cl + 1
	ai = br
	goto X
aV:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741824 <= ck {
		ai = bq
		goto X
	}
	cl = ck
	br = bq
	goto W
V:
	if bo < 2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	e0 = m.G1
	e1 = m.G9
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, e0+124482, b)
	a = m.M
	goto ac
aO:
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cg == 1 {
		goto aV
	}
	bo = cg
	goto V
aW:
	ch = 0
	ci = 1520
	if !(ch <= bo) {
		aK = ci
		aL = f
		aM = 0
		aN = ch
		goto o
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj + 27538
	e4 = m.G9
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, cj+52812, b+16)
	a = m.M
	aK = ci
	aL = f
	aM = bp
	aN = bp
	goto o
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		d = aj
		goto h
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		d = aj
		goto h
	}
	cu = k
	cv = aj
	goto Y
aE:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto aX
	}
	fg = m.G22
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_GivenExceptionMatches(m, cC, fh)
	a = m.M
	if fi == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cD = Fn4119(m, bs)
	a = m.M
	if cD == 0 {
		goto H
	}
	B = cD
	goto R
ad:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G14
	if fS != fT {
		goto aY
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dX <= aW {
		goto ae
	}
	if aW <= dX>>1 {
		goto ae
	}
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dY + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW + 1
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+aW<<2))) = t
p:
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 <= 1073741823 {
		goto a0
	}
	Z = d2
	aa = b
	ab = aU
	ac = t
	ad = d
	ae = aV
	goto l
af:
	aU = c
	t = h
	aV = l
	goto ad
aB:
	if 1073741823 < aO {
		goto n
	}
	dW = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto n
ay:
	cX = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[39])))
	bz = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[44])))
	fw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fv, bz, fw)
	a = m.M
	if ao == 0 {
		goto a1
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cY {
		o = ao
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cY + 1
	o = ao
ag:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
a2:
	c2 = 0
	c3 = Fn4230(m, o, d)
	a = m.M
	if c2 <= c3 {
		goto a3
	}
	c4 = 0
	as = 1524
	at = o
	au = c2
	av = d
	aw = c4
	ax = d
	ay = c4
	goto g
N:
	fs = m.Env.PyUnicode_Format(m, bv, r)
	a = m.M
	L = fs
	goto aA
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL + 1
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cM + 1
a5:
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cN {
		goto ah
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cO
	if cO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	cP = 2
	by = bx
	cQ = b + 112
	al = bw
	goto aD
a1:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto a6
	}
	fx = m.G22
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cZ, fy)
	a = m.M
	if fz == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	c0 = Fn4119(m, bz)
	a = m.M
	if c0 == 0 {
		goto K
	}
	o = c0
	goto ag
a3:
	if c3 == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c5 + 1
a8:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = fA
	aP = o
a9:
	if 1073741823 < bA {
		g = aP
		goto w
	}
	c8 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		g = aP
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = aP
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap + 1
	if ap == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = db
	fB = m.G32
	C = Fn4115(m, fB, b+116, -2147483647)
	a = m.M
	if C != 0 {
		goto ba
	}
	P = g
	Q = db
	R = 1525
	goto c
a7:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		g = d
		goto w
	}
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	bA = c7
	aP = d
	goto a9
ba:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dc + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	dd = 0
	N = m.Env.PyObject_VectorcallMethod(m, fD, b+112, int32(-2147483646), dd)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	if N == 0 {
		u = g
		v = C
		w = dd
		x = 1526
		goto a
	}
	dg = 0
	dh = Fn4258(m, N, g)
	a = m.M
	if !(dg <= dh) {
		as = 1526
		at = N
		au = g
		av = 0
		aw = C
		ax = d
		ay = dg
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < di {
		goto ak
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dj
	if dj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	bB = 0
	if dh == bB {
		aU = g
		t = C
		aV = bB
		goto ad
	}
	aQ = 1527
	dk = Fn4230(m, g, d)
	a = m.M
	if !(0 <= dk) {
		u = g
		v = C
		w = bB
		x = aQ
		goto a
	}
	dl = dk
	c = g
	l = 0
	h = C
bc:
	if dl == 0 {
		goto af
	}
	dm = m.Env.PyObject_Size(m, h)
	a = m.M
	if dm != -1 {
		goto bd
	}
	u = c
	v = h
	w = l
	x = aQ
	goto a
be:
	u = dU
	v = bK
	w = i
	x = dV
	goto a
bd:
	j = m.Env.PyLong_FromSsize_t(m, dm)
	a = m.M
	if j == 0 {
		u = c
		v = h
		w = l
		x = aQ
		goto a
	}
	fE = m.G5
	if j != fE {
		goto bf
	}
	fF = m.G5
	if c != fF {
		goto al
	}
	D = 1
d:
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	if D == 0 {
		goto af
	}
	s = Fn4232(m, d, c)
	a = m.M
	if s != 0 {
		goto bg
	}
	u = c
	v = h
	w = l
	x = 1528
	goto a
y:
	D = base.B2i32(bI == 0)
	goto d
bh:
	fN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = fN - fO
	goto y
an:
	dw = 0
	if dw <= bH {
		D = bH
		goto d
	}
	as = 1527
	at = j
	au = c
	av = dw
	aw = h
	ax = d
	ay = l
	goto g
al:
	fL = m.Env.PyObject_RichCompare(m, j, c, int32(2))
	a = m.M
	fM = Fn4208(m, fL)
	a = m.M
	bH = fM
	goto an
bf:
	if j == c {
		D = 1
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = m.G26
	if dn != fG {
		goto bi
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR != bC {
		goto bj
	}
	aq = int32(uint32(aR) >> 3)
bk:
	if aq == 0 {
		D = 1
		goto d
	}
	if aq == 1 {
		goto bh
	}
	dt = aq << 2
	du = 8
	bD = aq
	bE = j + dt + du
	bF = c + dt + du
bl:
	fH = *(*int32)(unsafe.Add(a, uint32(bE)))
	fI = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = fH - fI
	if uint32(bD) < 2 {
		bI = bG
		goto y
	}
	dv = -4
	if bG == 0 {
		bD = bD + -1
		bE = bE + dv
		bF = bF + dv
		goto bl
	}
	bI = bG
	goto y
bi:
	fJ = m.G10
	if dn != fJ {
		goto al
	}
	fK = Fn4231(m, j, c)
	a = m.M
	bH = fK
	goto an
bj:
	do = 3
	dp = aR & do
	if dp != bC&do {
		D = 0
		goto d
	}
	dq = 0
	dr = 3
	ds = int32(uint32(aR) >> (uint(dr) % 32))
	if base.B2i32(ds-int32(uint32(bC)>>(uint(dr)%32)) != dq)&base.B2i32(dp != 1) != 0 {
		D = dq
		goto d
	}
	aq = ds
	goto bk
bg:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
bm:
	dA = 0
	dB = Fn4230(m, s, c)
	a = m.M
	if !(dA <= dB) {
		aY = 1528
		aZ = c
		a0 = s
		a1 = c
		a2 = dA
		a3 = h
		a4 = d
		a5 = l
		goto L
	}
	if dB == 0 {
		goto bn
	}
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dC + 1
bo:
	fP = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = fP
	aS = s
bp:
	if 1073741823 < bJ {
		i = aS
		goto z
	}
	dF = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		i = aS
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aS
z:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto ao
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
	if ar == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto B
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	if dJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	O = m.Env.PyObject_VectorcallMethod(m, fR, b+112, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dL {
		goto ap
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dM
	if dM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if O != 0 {
		goto br
	}
	u = c
	v = h
	w = i
	x = 1529
	goto a
bn:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		i = c
		goto z
	}
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	bJ = dE
	aS = c
	goto bp
br:
	bK = Fn4217(m, h, O, 1)
	a = m.M
	if bK == 0 {
		as = 1529
		at = O
		au = c
		av = 0
		aw = h
		ax = d
		ay = i
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto aq
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	aT = Fn4217(m, c, i, 1)
	a = m.M
	if aT != 0 {
		goto bs
	}
	dU = c
	dV = 1530
bt:
	goto be
bs:
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	dT = Fn4230(m, aT, d)
	a = m.M
	if 0 <= dT {
		dl = dT
		c = aT
		l = i
		h = bK
		goto bc
	}
	dU = aT
	dV = aQ
	goto bt
at:
	u = aU
	v = t
	w = aV
	x = 1531
	goto a
aY:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	dZ = 0
	aX = m.Env.PyObject_VectorcallMethod(m, fX, b+112, int32(-2147483646), dZ)
	a = m.M
	if aX == dZ {
		goto at
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto p
ae:
	fV = m.Env.PyList_Append(m, e, t)
	a = m.M
	if 0 <= fV {
		goto p
	}
	goto at
a0:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	Z = d4
	aa = b
	ab = aU
	ac = t
	ad = d
	ae = aV
	goto l
aw:
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec
	ed = 1520
	p = 0
	if ec != 0 {
		S = ed
		T = p
		U = p
		V = a7
		W = p
		X = p
		Y = p
		goto f
	}
	ee = ed
	ef = p
	eg = a6
	eh = p
	ei = a7
	ej = p
	ek = p
	el = p
	goto F
}
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, ed, b, bF, aD, bG, aX, bH, aY, bI, aZ, bJ, ee, ef, a0, bK int32
	var a1, bL, a2, bM, aE, eg, eh, ei, ej, ek, bN, bO, a3, a4, el, a5 int32
	var a6, P, Q, em, en, eo, ep, bP, eq, d, g, bQ, er, es, bR, et int32
	var eu, ev, h, ew, Z, ex, ey, a7, ez, eA, eB, bS, o, eC, eD, eE int32
	var eF, eG, a8, bT, bU, bV, eH, aa, bW, bX, bY, bZ, eI, b0, eJ, b1 int32
	var eK, eL, R, b2, b3, eM, eN, c, b4, b5, b6, b7, eO, eP, b8, eQ int32
	var eR, i, eS, a9, aF, aG, eT, eU, eV, b9, q, ca, eW, eX, eY, cb int32
	var S, cc, cd, ce, eZ, e0, ba, bb, cf, cg, ch, ci, T, cj, ck, aH int32
	var cl, e1, s, cm, ab, cn, co, cp, cq, cr, cs, bc, ct, cu, cv, cw int32
	var cx, cy, cz, e2, cA, e3, cB, e4, e5, U, cC, cD, e6, e7, aI, cE int32
	var cF, e8, e9, cG, cH, fa, fb, t, cI, cJ, cK, cL, fc, fd, e, fe int32
	var cM, ff, cN, fg, fh, r, bd, be, cO, fi, aJ, fj, fk, fl, cP, j int32
	var cQ, cR, bf, fm, cS, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var aK, bg, cT, cU, fy, fz, cV, fA, fB, fC, V, bh, fD, fE, cW, cX int32
	var cY, cZ, c0, k, fF, c1, fG, c2, fH, fI, f, c3, c4, bi, fJ, c5 int32
	var c6, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, aL, fV, aM, bj int32
	var c7, n, aN, fW, fX, fY, fZ, c8, aO, f0, f1, f2, c9, bk, bl, bm int32
	var da, W, db, dc, dd, de, df, dg, f3, f4, bn, bo, dh, di, dj, dk int32
	var aP, dl, X, dm, dn, f5, u, do, ac, dp, dq, dr, ds, dt, du, bp int32
	var dv, dw, dx, dy, bq, br, bs, bt, bu, bv, dz, dA, dB, dC, dD, l int32
	var dE, bw, bx, by, bz, bA, ad, ae, af, ag, ah, ai, aj, dF, dG, ak int32
	var al, am, an, ao, ap, bB, v, w, x, y, z, A, B, dH, dI, aq int32
	var ar, as, at, au, av, C, D, E, F, G, H, dJ, dK, I, J, K int32
	var L, N, dL, dM, dN, dO, dP, dQ, aw, ax, ay, dR, dS, dT, dU, dV int32
	var O, Y, dW, bC, az, aA, dX, dY, bD, dZ, p, aQ, d0, d1, aR, d2 int32
	var d3, aS, d4, d5, aB, aT, f6, f7, f8, aU, d6, d7, aV, d8, d9, aW int32
	var ea, eb, ec, aC int32
	var f9, ga int64
	_, _ = ei, f8
	bE = 0
	ed = m.G0
	b = ed - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bF = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ga
	if l3 == bE {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto z
	}
	bG = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 69997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 27538
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aE+124398, b)
	a = m.M
f:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d8 {
		goto m
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d9
	if d9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		goto n
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ea {
		goto n
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eb
	if eb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
n:
	ec = m.G1
	Fn5180(m, ec+69929, 434, ec+3137)
	a = m.M
	aC = 0
g:
	m.G0 = b + 112
	return aC
e:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d6 {
		goto f
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d7
	if d7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 69997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 27538
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, aT+124398, b+32)
	a = m.M
	goto e
an:
	aB = Q + 2
	goto c
ao:
	aB = Q + 3
	goto c
ap:
	aB = l2 + a4
	goto c
h:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = m.G16
	es = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[49])))
	if bQ == er {
		goto aq
	}
	et = m.G35
	if bQ != et {
		goto ar
	}
aq:
	eu = Fn5234(m, g, bR)
	a = m.M
	h = eu
as:
	if h != 0 {
		goto at
	}
	bD = 435
C:
	dZ = m.G1
	Fn5180(m, dZ+69929, bD, dZ+3137)
	a = m.M
	p = 0
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3
	if d3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		aC = p
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		aC = p
		goto g
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		aC = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aC = p
	goto g
D:
	bN = 3
	bO = l2 & bN
	if bO == bN {
		a6 = l2
		goto au
	}
	a3 = b + 56 + l2<<2
	a4 = 0
av:
	el = *(*int32)(unsafe.Add(a, uint32(a3)))
	if el == 0 {
		goto ap
	}
	a5 = a4 + 1
	if bO^a5 != 3 {
		a3 = a3 + 4
		a4 = a5
		goto av
	}
	a6 = l2 + a5
au:
	if uint32(l2) < 3 {
		goto h
	}
	P = b + 56 + a6<<2
	Q = a6
aw:
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if em == 0 {
		aB = Q
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if en != 0 {
		goto ax
	}
	aB = Q + 1
	goto c
ak:
	ej = m.G1
	ek = Fn5221(m, l3, bG, b+80, b+56, l2, aD, ej+69997)
	a = m.M
	if ek < 0 {
		goto e
	}
	goto D
z:
	if l2 != 3 {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	goto h
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bJ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bJ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	ee = m.G1
	ef = Fn5221(m, l3, bG, b+80, b+56, l2, aD, ee+69997)
	a = m.M
	if ef < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto D
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bI {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bI + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto A
al:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bH {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bH + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	goto B
ax:
	eo = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if eo == 0 {
		goto an
	}
	ep = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ep == 0 {
		goto ao
	}
	bP = Q + 4
	if bP != 3 {
		P = P + 16
		Q = bP
		goto aw
	}
	goto h
ar:
	ev = m.Env.PyObject_GetItem(m, g, bR)
	a = m.M
	h = ev
	goto as
at:
	ew = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[50])))
	ex = m.G5
	if Z != ex {
		goto aE
	}
	ey = m.G5
	if h != ey {
		goto i
	}
	aa = 1
j:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if aa == 0 {
		goto aF
	}
	bY = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bY != 0 {
		p = bY
		goto d
	}
	bD = 437
	goto C
q:
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dX {
		p = az
		goto d
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dY
	if dY != 0 {
		p = az
		goto d
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	p = az
	goto d
b:
	dW = m.G1
	Fn5180(m, dW+69929, Y, dW+3137)
	a = m.M
	bC = 0
	if O == bC {
		p = bC
		goto d
	}
	az = bC
	aA = O
	goto q
F:
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	O = dU
	Y = dV
	goto b
r:
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		O = ax
		Y = ay
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dS
	if dS != 0 {
		O = ax
		Y = ay
		goto b
	}
	dT = aw
	dU = ax
	dV = ay
	goto F
aG:
	eH = m.Env.PyUnicode_Equal(m, h, Z)
	a = m.M
	aa = base.B2i32(eH != 0)
	goto j
i:
	bS = 435
	o = m.Env.PyObject_RichCompare(m, h, Z, int32(2))
	a = m.M
	if o != 0 {
		goto aH
	}
	aw = h
	ax = 0
	ay = bS
	goto r
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = m.G10
	if a7 == ez {
		goto i
	}
	eA = m.G26
	if a7 != eA {
		goto aI
	}
	if h != Z {
		goto i
	}
	aa = 1
	goto j
aI:
	eB = m.G27
	if a7 != eB {
		goto i
	}
	if h != Z {
		goto aG
	}
	aa = 1
	goto j
aH:
	eC = m.G18
	if o == eC {
		goto G
	}
	eD = m.G17
	if o == eD {
		goto G
	}
	eE = m.G5
	if o != eE {
		goto aJ
	}
G:
	eF = m.G18
	a8 = base.B2i32(o == eF)
aK:
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto H
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bV = 0
	if a8 < bV {
		aw = h
		ax = bV
		ay = bS
		goto r
	}
	aa = a8
	goto j
aJ:
	eG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	a8 = eG
	goto aK
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ + 1
aL:
	eI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[51])))
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if b1 == 0 {
		goto aM
	}
	eK = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, b0)
	a = m.M
	R = eK
aN:
	if R != 0 {
		goto aO
	}
	b2 = 0
	bw = g
	bx = b2
	by = 438
	bz = b2
I:
	bA = 0
	ad = bw
	ae = bx
	af = bA
	ag = bA
	ah = by
	ai = bz
	aj = bA
J:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto s
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		ak = ae
		al = af
		am = ag
		an = ah
		ao = ai
		ap = aj
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ak = ae
	al = af
	am = ag
	an = ah
	ao = ai
	ap = aj
s:
	bB = 0
	if ao == bB {
		aq = bB
		ar = ak
		as = al
		at = am
		au = an
		av = ap
		goto t
	}
	v = bB
	w = ak
	x = al
	y = am
	z = an
	A = ao
	B = ap
k:
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		aq = v
		ar = w
		as = x
		at = y
		au = z
		av = B
		goto t
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		aq = v
		ar = w
		as = x
		at = y
		au = z
		av = B
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = v
	ar = w
	as = x
	at = y
	au = z
	av = B
t:
	if at == 0 {
		I = aq
		J = ar
		K = as
		L = au
		N = av
		goto u
	}
	C = aq
	D = ar
	E = as
	F = at
	G = au
	H = av
l:
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		I = C
		J = D
		K = E
		L = G
		N = H
		goto u
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		I = C
		J = D
		K = E
		L = G
		N = H
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	I = C
	J = D
	K = E
	L = G
	N = H
u:
	if K == 0 {
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto w
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if I == 0 {
		O = J
		Y = L
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		O = J
		Y = L
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ == 0 {
		dT = I
		dU = J
		dV = L
		goto F
	}
	O = J
	Y = L
	goto b
aM:
	eL = m.Env.PyObject_GetAttr(m, d, b0)
	a = m.M
	R = eL
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	b3 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483645), int32(0))
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto K
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto L
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	if c == 0 {
		bD = 438
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+87)))
	if eP&16 != 0 {
		goto aP
	}
	b8 = 440
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[54])))
	i = Fn5173(m, eR)
	a = m.M
	if i == 0 {
		l = b8
		goto a
	}
	eS = m.G1
	a9 = 441
	aF = 0
	aG = m.Env.PyObject_Repr(m, c)
	a = m.M
	if aG == aF {
		bw = i
		bx = c
		by = a9
		bz = aF
		goto I
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[55])))
	eU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	eV = m.G27
	if eU == eV {
		q = aG
		goto aQ
	}
	b9 = Fn5222(m, aG, eT)
	a = m.M
	if b9 == 0 {
		bw = i
		bx = c
		by = a9
		bz = aF
		goto I
	}
	q = b9
aQ:
	ca = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	eY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	S = Fn5259(m, b+80, 3, eY+48, cb<<25>>31+int32(uint32(cb)>>2)&7)
	a = m.M
	if S != 0 {
		goto aR
	}
	cc = 0
	ad = i
	ae = c
	af = cc
	ag = q
	ah = a9
	ai = aF
	aj = cc
	goto J
a:
	dE = m.G1
	Fn5180(m, dE+69929, l, dE+3137)
	a = m.M
	az = 0
	aA = c
	goto q
M:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	l = dD
	goto a
aS:
	Fn5231(m, ac)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		l = cL
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	dB = 446
	if dA != 0 {
		l = dB
		goto a
	}
	dC = ac
	dD = dB
	goto M
N:
	if bq == 0 {
		ak = c
		al = br
		am = bs
		an = bt
		ao = bu
		ap = bv
		goto s
	}
	ad = bq
	ae = c
	af = br
	ag = bs
	ah = bt
	ai = bu
	aj = bv
	goto J
aP:
	e2 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[58])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cB == 0 {
		goto aT
	}
	e4 = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	U = e4
aU:
	if U != 0 {
		goto aV
	}
	l = 443
	goto a
aR:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto O
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e0 = m.G12
	if eZ == e0 {
		goto aW
	}
	T = i
	cj = b + 72
	ck = -2147483647
	aH = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	cl = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	s = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[60])))
	if s == 0 {
		ct = T
		cu = S
		cv = aH
		goto aY
	}
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cm + 1
aZ:
	ab = m.Env.PyObject_Vectorcall(m, T, cj, ck, s)
	a = m.M
	Fn5164(m, aH)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto R
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	if ab != 0 {
		goto a0
	}
	bc = 0
	ct = bc
	cu = bc
	cv = bc
aY:
	cw = 0
	bq = ct
	br = cu
	bs = cw
	bt = 440
	bu = cv
	bv = cw
	goto N
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cg + 1
a2:
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	T = ba
	cj = b + 68
	ck = 2
	aH = bb
	goto aX
a0:
	Fn5231(m, ab)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		l = b8
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	cz = 440
	if cy == 0 {
		dC = ab
		dD = cz
		goto M
	}
	l = cz
	goto a
aT:
	e5 = m.Env.PyObject_GetAttr(m, d, cA)
	a = m.M
	U = e5
	goto aU
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto T
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	e6 = m.G5
	e7 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != e6 {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+76))
	if cF == 0 {
		goto a4
	}
	e8 = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, d, aI, c)
	a = m.M
	cG = e8
a5:
	if 0 <= cG {
		goto U
	}
	l = 444
	goto a
x:
	fF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[58])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if c2 == 0 {
		goto a6
	}
	fH = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, d, c1)
	a = m.M
	f = fH
a7:
	c3 = 0
	c4 = 448
	if f != 0 {
		goto a8
	}
	v = 0
	w = c
	x = k
	y = e
	z = c4
	A = j
	B = c3
	goto k
U:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fy = m.G16
	fz = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[61])))
	if cU == fy {
		goto ba
	}
	fA = m.G35
	if cU != fA {
		goto bb
	}
ba:
	fB = Fn5234(m, g, cV)
	a = m.M
	V = fB
bc:
	if V != 0 {
		goto bd
	}
	bh = 0
	C = bh
	D = c
	E = bh
	F = d
	G = 451
	H = bh
	goto l
a3:
	cH = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if cH == 0 {
		goto be
	}
	fa = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, d, aI)
	a = m.M
	t = fa
bf:
	if t != 0 {
		goto bg
	}
	l = 445
	goto a
a4:
	e9 = m.Env.PyObject_SetAttr(m, d, aI, c)
	a = m.M
	cG = e9
	goto a5
be:
	fb = m.Env.PyObject_GetAttr(m, d, aI)
	a = m.M
	t = fb
	goto bf
bg:
	cI = Fn5240(m, t, c)
	a = m.M
	if !(0 <= cI) {
		aw = t
		ax = c
		ay = 445
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto V
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	if cK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	if cI == 0 {
		goto U
	}
	cL = 446
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[54])))
	e = Fn5173(m, fd)
	a = m.M
	if e == 0 {
		l = cL
		goto a
	}
	fe = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[51])))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cN == 0 {
		goto bh
	}
	fg = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	r = fg
bi:
	bd = 447
	be = 0
	if r != 0 {
		goto bj
	}
	cO = 0
	C = cO
	D = c
	E = cO
	F = e
	G = bd
	H = be
	goto l
bh:
	fh = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	r = fh
	goto bi
bj:
	fi = m.G1
	aJ = m.Env.PyObject_Repr(m, r)
	a = m.M
	if aJ == 0 {
		C = 0
		D = c
		E = r
		F = e
		G = bd
		H = be
		goto l
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[55])))
	fk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fl = m.G27
	if fk == fl {
		j = aJ
		goto W
	}
	cP = Fn5222(m, aJ, fj)
	a = m.M
	if cP != 0 {
		j = cP
		goto W
	}
	C = 0
	D = c
	E = r
	F = e
	G = bd
	H = be
	goto l
W:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = m.G27
	if bf != fm {
		goto bk
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		k = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
	k = c
	goto x
bk:
	fn = m.G26
	if bf != fn {
		goto bl
	}
	fo = m.G26
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+44))
	fq = m.T0[fp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aK = fq
Y:
	if aK != 0 {
		k = aK
		goto x
	}
	bg = 0
	v = bg
	w = c
	x = bg
	y = e
	z = 448
	A = j
	B = bg
	goto k
bl:
	fr = m.G10
	if bf == fr {
		fs = m.G10
		ft = *(*int32)(unsafe.Add(a, uint32(fs)+44))
		fu = m.T0[ft].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aK = fu
		goto Y
	}
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[55])))
	fx = m.Env.PyObject_Format(m, c, fw)
	a = m.M
	aK = fx
	goto Y
bb:
	fC = m.Env.PyObject_GetItem(m, g, cV)
	a = m.M
	V = fC
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cW = m.Env.PyObject_VectorcallMethod(m, fE, b+80, int32(-2147483645), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cZ {
		goto aa
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c0
	if c0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aa:
	if cW != 0 {
		az = cW
		aA = c
		goto q
	}
	l = 451
	goto a
a6:
	fI = m.Env.PyObject_GetAttr(m, d, c1)
	a = m.M
	f = fI
	goto a7
a8:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fJ = m.G27
	if bi != fJ {
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c5 <= 1073741823 {
		goto bn
	}
	n = f
y:
	aN = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	aO = 7
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bk = 25
	bl = 31
	bm = 2
	da = *(*int32)(unsafe.Add(a, uint32(n)+16))
	W = Fn5259(m, b+80, aO, f0+f1+f2+52, c9<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(c9)>>(uint(bm)%32))&aO|(c8<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(c8)>>(uint(bm)%32))&aO)|(da<<(uint(bk)%32)>>(uint(bl)%32)+int32(uint32(da)>>(uint(bm)%32))&aO))
	a = m.M
	if W != 0 {
		goto bo
	}
	v = n
	w = c
	x = k
	y = e
	z = 447
	A = j
	B = c3
	goto k
ab:
	if 1073741823 < bj {
		n = aM
		goto y
	}
	c7 = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		n = aM
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = aM
	goto y
bm:
	fK = m.G26
	if bi != fK {
		goto bp
	}
	fL = m.G26
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aL = fN
ac:
	if aL != 0 {
		goto bq
	}
	v = 0
	w = c
	x = k
	y = e
	z = c4
	A = j
	B = f
	goto k
bn:
	c6 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c6
	aM = f
	bj = c6
	goto ab
bp:
	fO = m.G10
	if bi == fO {
		fP = m.G10
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aL = fR
		goto ac
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[55])))
	fU = m.Env.PyObject_Format(m, f, fT)
	a = m.M
	aL = fU
	goto ac
bq:
	fV = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = aL
	bj = fV
	goto ab
bo:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		goto ae
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G12
	if f3 == f4 {
		goto br
	}
	aP = 0
	dl = b + 72
	X = e
	dm = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	dn = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f5
	u = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[60])))
	if u != 0 {
		goto bt
	}
	dv = aP
	dw = X
	dx = W
bu:
	dy = 0
	bq = dv
	br = dy
	bs = dw
	bt = 446
	bu = dy
	bv = dx
	goto N
br:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dh {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dh + 1
bv:
	di = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < di {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = di + 1
bw:
	dj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	aP = bo
	dl = b + 68
	X = bn
	dm = 2
	goto bs
bt:
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
bx:
	ac = m.Env.PyObject_Vectorcall(m, X, dl, dm, u)
	a = m.M
	Fn5164(m, aP)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ah:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	if ac != 0 {
		goto aS
	}
	bp = 0
	dv = bp
	dw = bp
	dx = bp
	goto bu
}
func Fn7577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, ct, b, cu, ag, ah, aG, cv, cw, t, L, cx, cy, cz, N, aH int32
	var ai, aI, p, cA, aj, u, cB, aJ, ak, O, cC, cD, cE, aK, aL, aM int32
	var al, aN, cF, am, j, k, aO, aP, cG, an, cH, C, aQ, aR, cI, cJ int32
	var cK, aS, l, cL, aT, cM, aU, cN, cO, h, aV, aW, cP, cQ, P, Q int32
	var aX, aY, aZ, a0, D, v, a1, a2, w, a3, a4, a5, a6, a7, a8, R int32
	var a9, ba, bb, bc, bd, be, E, S, bf, bg, i, bh, T, bi, bj, bk int32
	var bl, bm, U, bn, bo, q, ao, bp, x, bq, y, br, n, c, bs, cR int32
	var ap, cS, F, bt, bu, cT, cU, cV, bv, o, cW, bw, cX, bx, cY, cZ int32
	var d, by, bz, c0, c1, c2, c3, bA, c4, bB, aq, bC, ar, as, bD, bE int32
	var at, bF, c5, G, bG, au, av, bH, c6, bI, aw, z, c7, c8, c9, V int32
	var ax, bJ, ay, bK, da, bL, az, bM, db, bN, H, aA, dc, W, bO, bP int32
	var dd, de, X, bQ, bR, bS, bT, bU, bV, A, Y, df, aB, dg, I, bW int32
	var bX, dh, di, dj, bY, e, dk, bZ, dl, b0, aC, dm, dn, aD, b1, do int32
	var dp, dq, dr, b2, b3, J, b4, b5, B, aE, b6, b7, Z, aa, f, g int32
	var r, b8, ab, b9, ca, cb, cc, cd, ce, ac, cf, cg, ad, ch, ci, cj int32
	var ck, ae, cl, cm, cn, co, cp, s, af, cq, cr, cs, K int32
	var ds int64
	_, _, _ = cz, cE, de
	aF = 0
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	cu = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ds
	if l3 == aF {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto c
	}
	if ag == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 47057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 124857
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, O+124398, b)
	a = m.M
c:
	cs = m.G1
	Fn7462(m, cs+47026, 174, cs+1676)
	a = m.M
	K = 0
g:
	m.G0 = b + 80
	return K
G:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[69])))
	an = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[70])))
	cH = *(*int32)(unsafe.Add(a, uint32(an)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cG, an, cH)
	a = m.M
	if C == aO {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		l = C
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	l = C
H:
	cL = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[71])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aU == 0 {
		goto aa
	}
	cN = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	h = cN
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	if h == 0 {
		i = l
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cQ = m.G12
	if cP == cQ {
		goto ac
	}
	D = h
	v = 0
	a1 = b + 60
	a2 = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = Fn7459(m, D, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	if v == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	if w == a7 {
		goto ae
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	R = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = am
	if R == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if k == 0 {
		s = w
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		s = w
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		s = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = w
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		K = s
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		K = s
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		K = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	K = s
	goto g
af:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
ag:
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aN + 1
ah:
	cF = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	am = u
	j = al
	k = cF
	goto G
ai:
	if t == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(p)+92))
	aj = cA
aj:
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	if u == 0 {
		goto ak
	}
	cB = m.G5
	if u != cB {
		goto af
	}
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aJ != 0 {
		aj = aJ
		goto aj
	}
	ak = 0
	am = ak
	j = ak
	k = ak
	goto G
E:
	if l2 != 1 {
		goto Y
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	ai = N
	goto m
F:
	cv = m.G1
	cw = Fn7553(m, l3, l1+l2<<2, b+56, b+52, l2, ag, cv+47057)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cw < 0 {
		goto ai
	}
	if l2 != 0 {
		ai = t
		goto m
	}
	if t != 0 {
		ai = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 47057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 124857
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, L+124398, b+32)
	a = m.M
	goto c
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto F
a:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == bh {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if i == bk {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)+88))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	if q != 0 {
		goto an
	}
	bp = 0
	n = bp
	c = bp
q:
	bs = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[69])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[70])))
	cS = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cR, ap, cS)
	a = m.M
	if F == 0 {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		o = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bt + 1
	o = F
K:
	cW = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[72])))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bx == 0 {
		goto ap
	}
	cY = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, o, bw)
	a = m.M
	d = cY
aq:
	if d != 0 {
		goto ar
	}
	f = 0
	g = o
	r = 177
b:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = am
	if ab == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == 0 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ch {
		goto v
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ci
	if ci != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cp = m.G1
	Fn7462(m, cp+47026, r, cp+1676)
	a = m.M
	s = 0
	goto h
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto L
	}
	cI = m.G22
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aR, cJ)
	a = m.M
	if cK != 0 {
		goto as
	}
	i = 0
	goto a
L:
	aS = Fn7469(m, an)
	a = m.M
	if aS != 0 {
		l = aS
		goto H
	}
	i = 0
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aa:
	cO = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	h = cO
	goto ab
ac:
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aX + 1
at:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	D = Q
	v = P
	a1 = b + 56
	a2 = 2
	goto ad
ae:
	E = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == E {
		i = E
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bf {
		i = E
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	if bg != 0 {
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = E
	goto a
an:
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bq + 1
av:
	y = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if y == 0 {
		n = 0
		c = x
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		n = y
		c = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
	n = y
	c = x
	goto q
i:
	f = Z
	g = 0
	r = aa
	goto b
N:
	Z = 0
	aa = 177
	goto i
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aw
	}
	cT = m.G22
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bu, cU)
	a = m.M
	if cV == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bv = Fn7469(m, ap)
	a = m.M
	if bv == 0 {
		goto N
	}
	o = bv
	goto K
ap:
	cZ = m.Env.PyObject_GetAttr(m, o, bw)
	a = m.M
	d = cZ
	goto aq
ar:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if c == d {
		W = 1
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if -1 < c1 {
		goto A
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c2&64 == 0 {
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	if -1 < bA {
		goto P
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c4&64 == 0 {
		goto P
	}
	bB = 1
	if c == d {
		G = bB
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aq == 0 {
		goto ax
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if 1 <= bC {
		goto ay
	}
	bG = 0
az:
	W = bG
z:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if q == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if dd == n {
		goto R
	}
	de = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
R:
	X = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = q
	if X == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto C
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto D
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if W != 0 {
		goto aA
	}
	f = 0
	g = A
	r = 176
	goto b
A:
	dc = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	W = dc
	goto z
P:
	if bA&67108864 == 0 {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= au {
		goto aB
	}
	aA = 0
S:
	W = aA
	goto z
d:
	bG = G
	goto az
ax:
	at = c
aC:
	if at == 0 {
		goto aD
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bF != d {
		at = bF
		goto aC
	}
	G = bB
	goto d
ay:
	ar = aq + 16
	as = bC + -1
aE:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = base.B2i32(bD == d)
	if bD == d {
		G = bE
		goto d
	}
	if as != 0 {
		ar = ar + 4
		as = as + -1
		goto aE
	}
	G = bE
	goto d
aD:
	c5 = m.G24
	G = base.B2i32(d == c5)
	goto d
aB:
	av = d + 16
	bH = au
aF:
	c6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if c == c6 {
		goto aG
	}
	bI = bH + -1
	if bI != 0 {
		av = av + 4
		bH = bI
		goto aF
	}
	aw = 0
aH:
	z = *(*int32)(unsafe.Add(a, uint32(d+16+aw<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < c8 {
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if c9&64 == 0 {
		goto e
	}
	V = 1
	if c == z {
		H = V
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ax == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if bJ < 1 {
		goto e
	}
	ay = ax + 16
	bK = bJ
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if da == z {
		H = V
		goto f
	}
	bL = bK + -1
	if bL == 0 {
		goto e
	}
	ay = ay + 4
	bK = bL
	goto aJ
aG:
	aA = 1
	goto S
f:
	aA = H
	goto S
aK:
	H = 0
	goto f
e:
	bN = aw + 1
	if bN != au {
		aw = bN
		goto aH
	}
	goto aK
aI:
	az = c
aL:
	if az == 0 {
		goto aM
	}
	bM = *(*int32)(unsafe.Add(a, uint32(az)+128))
	if bM != z {
		az = bM
		goto aL
	}
	H = V
	goto f
aM:
	db = m.G24
	if z == db {
		H = V
		goto f
	}
	goto e
aA:
	Y = m.G1
	Fn7462(m, Y+47026, 176, Y+1676)
	a = m.M
	Fn7560(m, p, b+72, b+68, b+76)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[73])))
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, df, aB, dg)
	a = m.M
	if I == 0 {
		goto aN
	}
	bW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bW {
		e = I
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bW + 1
	e = I
T:
	dk = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[74])))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if b0 == 0 {
		goto aO
	}
	aC = 178
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+12755)
	a = m.M
	if dn != 0 {
		f = e
		g = A
		r = aC
		goto b
	}
	aD = 0
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, e, bZ, aD)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b1 != 0 {
		J = b1
		goto U
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		f = e
		g = aD
		r = aC
		goto b
	}
	dp = m.G1
	dq = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+51292)
	a = m.M
	f = e
	g = aD
	r = aC
	goto b
V:
	f = 0
	g = A
	r = 178
	goto b
aN:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aP
	}
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bX, di)
	a = m.M
	if dj == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bY = Fn7469(m, aB)
	a = m.M
	if bY == 0 {
		goto V
	}
	e = bY
	goto T
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	B = 0
	Fn7495(m, J, B, B, B)
	a = m.M
	aE = 178
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		Z = B
		aa = aE
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		Z = B
		aa = aE
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Z = B
	aa = aE
	goto i
aO:
	b2 = 0
	b3 = m.Env.PyObject_Call(m, e, bZ, b2)
	a = m.M
	if b3 != 0 {
		J = b3
		goto U
	}
	f = e
	g = b2
	r = 178
	goto b
}
func Fn8901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dA, b, af, dB, aF, ag, ah, aG, ai, aH, aj, aI, ak, aJ, dC, dD int32
	var aK, dE, aL, dF, aM, al, aN, O, aO, am, aP, dG, P, aQ, an, dH int32
	var Q, dI, dJ, dK, R, aR, aS, A, S, aT, aU, T, aV, aW, aX, U int32
	var aY, ao, ap, aq, ar, aZ, dL, a0, dM, a1, as, V, a2, at, dN, W int32
	var a3, E, F, B, dO, a4, c, dP, a5, dQ, C, dR, a6, a7, a8, dS int32
	var dT, dU, X, a9, ba, Y, bb, bc, Z, bd, be, bf, dV, bg, bh, bi int32
	var dW, i, bj, dX, bk, dY, bl, dZ, d0, bm, bn, bo, d1, bp, d2, bq int32
	var d3, d4, br, d5, bs, d6, bt, d7, d8, bu, n, d9, bv, ea, bw, eb int32
	var ec, bx, by, bz, o, ed, bA, ee, bB, ef, eg, bC, bD, bE, p, eh int32
	var bF, ei, bG, ej, ek, bH, bI, bJ, q, el, bK, em, bL, en, eo, bM int32
	var bN, bO, r, ep, bP, eq, bQ, er, es, bR, bS, bT, G, et, eu, j int32
	var ev, bU, ew, bV, ex, ey, g, aa, bW, bX, ez, eA, k, eB, bY, eC int32
	var bZ, eD, eE, h, b0, b1, H, eF, eG, au, av, b2, b3, b4, b5, b6 int32
	var I, aw, b7, J, b8, b9, ca, cb, cc, s, t, cd, ce, cf, cg, ch int32
	var ci, cj, eH, eI, ax, ay, ck, cl, cm, cn, co, K, az, cp, u, cq int32
	var cr, cs, ct, eJ, cu, eK, cv, eL, eM, cw, cx, cy, cz, cA, cB, eN int32
	var cC, eO, eP, cD, v, eQ, cE, eR, cF, eS, eT, cG, cH, cI, cJ, eU int32
	var eV, l, eW, eX, aA, aB, cK, cL, cM, cN, L, cO, cP, aC, eY, w int32
	var cQ, cR, eZ, cS, e0, cT, e1, e2, cU, cV, cW, x, e3, cX, e4, cY int32
	var e5, e6, cZ, c0, c1, c2, c3, e7, e8, y, c4, c5, e9, c6, fa, c7 int32
	var fb, fc, c8, c9, da, z, fd, db, fe, dc, ff, fg, dd, de, df, fh int32
	var dg, fi, dh, fj, fk, fl, fm, di, dj, dk, dl, dm, dn, e, f, do int32
	var dp, aD, aE, d, dq, D, ab, dr, ds, ac, dt, du, ad, dv, dw, ae int32
	var dx, dy, N int32
	var dz, fn, fo int64
	_, _, _ = dK, dR, dU
	dA = m.G0
	b = dA - 112
	m.G0 = b
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	af = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dB
	fn = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fo
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto f
	}
	if ag == 0 {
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
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 93776
	dR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	a6 = C + 6718
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	if l2 < 1 {
		goto ab
	}
	a7 = 4
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	if l2 < 1 {
		goto ad
	}
	a8 = C + 27538
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	dS = m.G15
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, C+124398, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bf = m.G1
	Fn8736(m, bf+93558, 273, bf+3760)
	a = m.M
	N = 0
d:
	m.G0 = b + 112
	return N
t:
	bh = 0
	if bh <= bg {
		goto af
	}
	d = 280
a:
	dq = m.G1
	Fn8736(m, dq+93558, d, dq+3760)
	a = m.M
	D = bh
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ab == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ds
	if ds != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		N = D
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dx {
		N = D
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dy
	if dy != 0 {
		N = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	N = D
	goto d
ag:
	dV = m.Env.PyObject_SetAttr(m, c, a4, B)
	a = m.M
	bg = dV
	goto t
e:
	dO = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[79])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dP)+76))
	if a5 == 0 {
		goto ag
	}
	dQ = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, B)
	a = m.M
	bg = dQ
	goto t
o:
	A = 0
	switch l2 + -1 {
	case 0:
		ao = A
		ap = A
		aq = A
		goto v
	case 1:
		aW = A
		aX = A
		goto w
	case 2:
		aU = A
		goto x
	case 3:
		goto ah
	default:
		goto Y
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto c
p:
	dC = m.G1
	dD = Fn8873(m, l3, l1+l2<<2, b+64, b+96, l2, ag, dC+93776)
	a = m.M
	if dD < 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aK != 0 {
		al = aK
		goto ai
	}
	dE = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < aL {
		goto aj
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	al = aM
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aN != 0 {
		am = aN
		goto ak
	}
	O = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aO + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	am = O
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aP != 0 {
		an = aP
		goto am
	}
	dG = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[78])))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	an = P
am:
	if l2 != 0 {
		E = an
		F = am
		B = al
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dH != 0 {
		E = an
		F = am
		B = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 124857
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, Q+124398, b+32)
	a = m.M
	goto f
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	goto p
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto q
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	goto r
X:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	goto s
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	if aq != 0 {
		as = aq
		goto at
	}
	dL = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < a0 {
		goto au
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = a0 + 1
au:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	as = a1
at:
	if ap != 0 {
		at = ap
		goto av
	}
	V = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	at = V
av:
	if ao != 0 {
		E = ao
		F = at
		B = as
		goto e
	}
	dN = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[78])))
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	E = W
	F = at
	B = as
	goto e
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	ao = aW
	ap = aX
	aq = U
	goto v
x:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	aW = aU
	aX = T
	goto w
ah:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	aU = S
	goto x
Z:
	a6 = C + 7192
	goto aa
ab:
	a7 = 1
	goto ac
ad:
	a8 = C + 124857
	goto ae
af:
	bi = m.G17
	dW = m.G18
	if B == bi {
		goto aB
	}
	i = dW
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + 1
aD:
	dX = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[80])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dY)+76))
	if bl == 0 {
		goto aE
	}
	dZ = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, i)
	a = m.M
	bm = dZ
aF:
	if 0 <= bm {
		goto aG
	}
	e = 281
	f = i
b:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		d = e
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		d = e
		goto a
	}
	aD = e
	aE = f
y:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	d = aD
	goto a
aB:
	i = bi
	goto aC
aE:
	d0 = m.Env.PyObject_SetAttr(m, c, bk, i)
	a = m.M
	bm = d0
	goto aF
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	d1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[81])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d2)+76))
	if bq == 0 {
		goto aH
	}
	d3 = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, F)
	a = m.M
	br = d3
aI:
	if 0 <= br {
		goto aJ
	}
	d = 282
	goto a
aH:
	d4 = m.Env.PyObject_SetAttr(m, c, bp, F)
	a = m.M
	br = d4
	goto aI
aJ:
	d5 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[82])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d6)+76))
	if bt == 0 {
		goto aK
	}
	d7 = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, E)
	a = m.M
	bu = d7
aL:
	if 0 <= bu {
		goto aM
	}
	d = 283
	goto a
aK:
	d8 = m.Env.PyObject_SetAttr(m, c, bs, E)
	a = m.M
	bu = d8
	goto aL
aM:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		d = 285
		goto a
	}
	d9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[83])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+76))
	if bw == 0 {
		goto aN
	}
	eb = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, n)
	a = m.M
	bx = eb
aO:
	if 0 <= bx {
		goto aP
	}
	e = 285
	f = n
	goto b
aN:
	ec = m.Env.PyObject_SetAttr(m, c, bv, n)
	a = m.M
	bx = ec
	goto aO
aP:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		d = 286
		goto a
	}
	ed = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[84])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(ee)+76))
	if bB == 0 {
		goto aQ
	}
	ef = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, o)
	a = m.M
	bC = ef
aR:
	if 0 <= bC {
		goto aS
	}
	e = 286
	f = o
	goto b
aQ:
	eg = m.Env.PyObject_SetAttr(m, c, bA, o)
	a = m.M
	bC = eg
	goto aR
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		d = 287
		goto a
	}
	eh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[85])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bG == 0 {
		goto aT
	}
	ej = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, c, bF, p)
	a = m.M
	bH = ej
aU:
	if 0 <= bH {
		goto aV
	}
	e = 287
	f = p
	goto b
aT:
	ek = m.Env.PyObject_SetAttr(m, c, bF, p)
	a = m.M
	bH = ek
	goto aU
aV:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		d = 288
		goto a
	}
	el = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[86])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(em)+76))
	if bL == 0 {
		goto aW
	}
	en = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, q)
	a = m.M
	bM = en
aX:
	if 0 <= bM {
		goto aY
	}
	e = 288
	f = q
	goto b
aW:
	eo = m.Env.PyObject_SetAttr(m, c, bK, q)
	a = m.M
	bM = eo
	goto aX
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		d = 290
		goto a
	}
	ep = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[87])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eq)+76))
	if bQ == 0 {
		goto aZ
	}
	er = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, c, bP, r)
	a = m.M
	bR = er
a0:
	if 0 <= bR {
		goto a1
	}
	e = 290
	f = r
	goto b
aZ:
	es = m.Env.PyObject_SetAttr(m, c, bP, r)
	a = m.M
	bR = es
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	G = 291
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[88])))
	j = Fn8723(m, eu)
	a = m.M
	if j == 0 {
		d = G
		goto a
	}
	ev = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[89])))
	ew = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bV == 0 {
		goto a2
	}
	ex = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, j, bU)
	a = m.M
	g = ex
a3:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto a4
	}
	if 1073741823 < aa {
		goto F
	}
	bW = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bX = 0
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[88])))
	k = Fn8723(m, eA)
	a = m.M
	if k != 0 {
		goto a5
	}
	s = 0
	t = bX
m:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if s == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if t == 0 {
		d = G
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		d = G
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	cj = 291
	if ci == 0 {
		aD = cj
		aE = t
		goto y
	}
	d = cj
	goto a
a2:
	ey = m.Env.PyObject_GetAttr(m, j, bU)
	a = m.M
	g = ey
	goto a3
a4:
	if 1073741823 < aa {
		d = G
		goto a
	}
	dm = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dm
	dn = 291
	if dm != 0 {
		d = dn
		goto a
	}
	aD = dn
	aE = j
	goto y
a6:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = m.G12
	if eH == eI {
		goto a7
	}
	co = b + 68
	K = g
	az = 0
	cp = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	u = Fn8729(m, K, co, cp)
	a = m.M
	Fn8704(m, az)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto H
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto I
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if u == 0 {
		d = G
		goto a
	}
	eJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[90])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eK)+76))
	if cv == 0 {
		goto a9
	}
	eL = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, u)
	a = m.M
	cw = eL
ba:
	if 0 <= cw {
		goto bb
	}
	e = 291
	f = u
	goto b
a5:
	eB = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[91])))
	eC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bZ == 0 {
		goto bc
	}
	eD = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	h = eD
bd:
	if h == 0 {
		s = k
		t = bX
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H != 0 {
		goto be
	}
	s = 0
	t = h
	goto m
bc:
	eE = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	h = eE
	goto bd
be:
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = m.G12
	if eF == eG {
		goto bf
	}
	b6 = b + 68
	I = h
	aw = 0
	b7 = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	J = Fn8729(m, I, b6, b7)
	a = m.M
	Fn8704(m, aw)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b8 {
		goto K
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b9
	if b9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if J != 0 {
		goto a6
	}
	cc = 0
	s = cc
	t = cc
	goto m
bf:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b2 + 1
bh:
	b3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b3 + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	b6 = b + 64
	I = au
	aw = av
	b7 = 2
	goto bg
a7:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ck {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ck + 1
bj:
	cl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cl {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cl + 1
bk:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		goto N
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	if cn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	co = b + 64
	K = ax
	az = ay
	cp = 2
	goto a8
a9:
	eM = m.Env.PyObject_SetAttr(m, c, cu, u)
	a = m.M
	cw = eM
	goto ba
bb:
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93])))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(eN)+76))
	if cC == 0 {
		goto bl
	}
	eO = m.T0[cC].(func(*base.Module, int32, int32, int32) int32)(m, c, cB, cA)
	a = m.M
	cD = eO
bm:
	if 0 <= cD {
		goto bn
	}
	d = 293
	goto a
bl:
	eP = m.Env.PyObject_SetAttr(m, c, cB, cA)
	a = m.M
	cD = eP
	goto bm
bn:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		d = 299
		goto a
	}
	eQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[94])))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if cF == 0 {
		goto bo
	}
	eS = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, v)
	a = m.M
	cG = eS
bp:
	if 0 <= cG {
		goto bq
	}
	e = 299
	f = v
	goto b
bo:
	eT = m.Env.PyObject_SetAttr(m, c, cE, v)
	a = m.M
	cG = eT
	goto bp
bq:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		goto P
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	cJ = 300
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[95])))
	l = Fn8723(m, eV)
	a = m.M
	if l == 0 {
		d = cJ
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eX = m.G12
	if eW == eX {
		goto br
	}
	L = l
	cO = b + 68
	cP = -2147483647
	aC = 0
bs:
	eY = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	w = Fn8729(m, L, cO, cP)
	a = m.M
	Fn8704(m, aC)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	if w == 0 {
		d = cJ
		goto a
	}
	eZ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[96])))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	if cT == 0 {
		goto bt
	}
	e1 = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, c, cS, w)
	a = m.M
	cU = e1
bu:
	if 0 <= cU {
		goto bv
	}
	e = 300
	f = w
	goto b
br:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cK {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cK + 1
bw:
	cL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cL + 1
bx:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	L = aA
	cO = b + 64
	cP = 2
	aC = aB
	goto bs
bt:
	e2 = m.Env.PyObject_SetAttr(m, c, cS, w)
	a = m.M
	cU = e2
	goto bu
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto S
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		d = 301
		goto a
	}
	e3 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[97])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(e4)+76))
	if cY == 0 {
		goto by
	}
	e5 = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, x)
	a = m.M
	cZ = e5
bz:
	if 0 <= cZ {
		goto bA
	}
	e = 301
	f = x
	goto b
by:
	e6 = m.Env.PyObject_SetAttr(m, c, cX, x)
	a = m.M
	cZ = e6
	goto bz
bA:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto T
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bB:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto U
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if y == 0 {
		d = 303
		goto a
	}
	e9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[99])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if c7 == 0 {
		goto bC
	}
	fb = m.T0[c7].(func(*base.Module, int32, int32, int32) int32)(m, c, c6, y)
	a = m.M
	c8 = fb
bD:
	if 0 <= c8 {
		goto bE
	}
	e = 303
	f = y
	goto b
bC:
	fc = m.Env.PyObject_SetAttr(m, c, c6, y)
	a = m.M
	c8 = fc
	goto bD
bE:
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		goto V
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		d = 311
		goto a
	}
	fd = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[100])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fe)+76))
	if dc == 0 {
		goto bF
	}
	ff = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, z)
	a = m.M
	dd = ff
bG:
	if 0 <= dd {
		goto bH
	}
	e = 311
	f = z
	goto b
bF:
	fg = m.Env.PyObject_SetAttr(m, c, db, z)
	a = m.M
	dd = fg
	goto bG
bH:
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < de {
		goto W
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = df
	if df != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	fh = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[101])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(fi)+76))
	if dh == 0 {
		goto bI
	}
	fj = m.G17
	fk = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, fj)
	a = m.M
	di = fk
bJ:
	if 0 <= di {
		goto bK
	}
	d = 315
	goto a
bI:
	fl = m.G17
	fm = m.Env.PyObject_SetAttr(m, c, dg, fl)
	a = m.M
	di = fm
	goto bJ
bK:
	dj = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		D = dj
		goto u
	}
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk + 1
	D = dl
	goto u
}
func Fn8904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, dV, b, dW, aG, aH, bt, dX, dY, w, ai, dZ, d0, d1, aj, bu int32
	var G, n, f, ak, d2, d3, d4, bv, bw, aI, bx, d5, aJ, d6, N, by int32
	var bz, d7, d8, d9, bA, i, bB, ea, aK, eb, O, bC, bD, ec, ed, ee int32
	var bE, aL, bF, bG, ef, eg, al, aM, bH, bI, bJ, bK, bL, bM, bN, P int32
	var eh, am, bO, bP, aN, bQ, bR, bS, bT, an, ei, ej, ek, Q, bU, bV int32
	var bW, c, aO, bX, bY, bZ, aP, b0, b1, el, aQ, R, o, aR, em, e int32
	var b2, b3, b4, b5, en, b6, eo, b7, ep, eq, H, b8, er, b9, es, ca int32
	var et, eu, cb, aS, ev, ew, ex, ey, cc, aT, g, aU, cd, ce, aV, ez int32
	var cf, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, ao, cg, ch, eL int32
	var eM, h, aW, ci, cj, ck, cl, cm, cn, S, eN, aX, x, eO, co, aY int32
	var cp, aZ, cq, eP, y, z, A, eQ, eR, eS, cr, eT, eU, B, eV, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, eW, a0, eX, eY, eZ, e0, cB, a1 int32
	var cC, e1, r, ap, e2, e3, s, e4, cD, e5, cE, e6, e7, p, cF, cG int32
	var e8, e9, a2, a3, cH, cI, cJ, cK, cL, a4, T, cM, fa, fb, j, cN int32
	var cO, aq, fc, fd, fe, ff, cP, cQ, cR, cS, cT, cU, fg, a5, ar, fh int32
	var fi, fj, cV, q, fk, cW, a6, fl, cX, fm, fn, d, a7, fo, cY, cZ int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, as, c0, fA, a8, at int32
	var c1, k, au, fB, fC, fD, fE, c2, av, fF, fG, fH, c3, a9, ba, bb int32
	var c4, U, c5, c6, c7, c8, c9, fI, fJ, V, da, db, aw, W, dc, dd int32
	var I, J, bc, de, df, bd, dg, dh, be, di, dj, dk, fK, fL, fM, bf int32
	var bg, bh, dl, dm, dn, bi, bj, X, Y, Z, aa, ab, ax, K, do, dp int32
	var fN, fO, fP, fQ, fR, fS, L, dq, bk, bl, dr, ds, dt, du, dv, ac int32
	var ad, ae, af, ag, ay, dw, dx, dy, dz, dA, bm, t, u, v, C, l int32
	var az, dB, dC, dD, dE, aA, dF, dG, dH, fT, dI, dJ, dK, bn, dL, dM int32
	var bo, bp, bq, br, aB, aC, aD, aE, dN, dO, D, E, F, dP, dQ, dR int32
	var dS, aF, dT, dU, ah int32
	var fU int64
	_, _ = d1, d4
	bs = 0
	dV = m.G0
	b = dV - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	dW = m.G1
	fU = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fU
	if l3 == bs {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto an
	default:
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 68913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 124857
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, ak+124398, b)
	a = m.M
b:
	dy = m.G1
	Fn8736(m, dy+68873, 328, dy+3760)
	a = m.M
	ah = 0
e:
	m.G0 = b + 144
	return ah
f:
	if D == 0 {
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dP {
		goto i
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dQ
	if dQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dR {
		goto j
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dS
	if dS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		ah = F
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dT {
		ah = F
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dU
	if dU != 0 {
		ah = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ah = F
	goto e
z:
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		D = aB
		E = aC
		F = aE
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		D = aB
		E = aC
		F = aE
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	D = aB
	E = aC
	F = aE
	goto f
A:
	if bq == 0 {
		D = bo
		E = bp
		F = br
		goto f
	}
	aB = bo
	aC = bp
	aD = bq
	aE = br
	goto z
B:
	if 1073741823 < bn {
		goto C
	}
	dM = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bo = dI
	bp = dJ
	bq = dL
	br = dK
	goto A
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if az == 0 {
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dD {
		goto l
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dE
	if dE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aA == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	dH = m.G1
	Fn8736(m, dH+68873, C, dH+3760)
	a = m.M
	if f != 0 {
		goto ap
	}
	bo = t
	bp = u
	bq = v
	br = 0
	goto A
D:
	bm = 0
	t = bm
	u = bm
	v = dz
	C = dA
	l = bm
	goto a
aq:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	bx = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[103])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[104])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aJ, d6)
	a = m.M
	if N == aI {
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		i = N
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = by + 1
	i = N
E:
	bB = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[103])))
	aK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[105])))
	eb = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aK, eb)
	a = m.M
	if O == 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	bG = O
au:
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eg = m.G12
	if ef == eg {
		goto av
	}
	bL = b + 100
	bM = 0
	bN = -2147483647
	P = i
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	eh = Fn8729(m, P, bL, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if am == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bQ {
		goto F
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bR
	if bR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if an != 0 {
		goto ax
	}
	dz = 0
	dA = 340
	goto D
ay:
	if w == 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
o:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	if f != 0 {
		goto aq
	}
	dz = n
	dA = 339
	goto D
x:
	if l2 != 1 {
		goto ao
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bu + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	G = aj
	goto o
y:
	dX = m.G1
	dY = Fn8873(m, l3, l1+l2<<2, b+96, b+60, l2, aG, dX+68913)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dY < 0 {
		goto ay
	}
	if l2 != 0 {
		G = w
		goto o
	}
	if w != 0 {
		G = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 68913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 124857
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ai+124398, b+32)
	a = m.M
	goto b
an:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto y
H:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay == 0 {
		t = ac
		u = ad
		v = ae
		C = af
		l = ag
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		t = ac
		u = ad
		v = ae
		C = af
		l = ag
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		t = ac
		u = ad
		v = ae
		C = af
		l = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	t = ac
	u = ad
	v = ae
	C = af
	l = ag
	goto a
I:
	dv = 0
	ac = dv
	ad = ds
	ae = dv
	af = dt
	ag = du
	goto H
p:
	dr = 0
	ds = dr
	dt = 340
	du = dr
	goto I
ar:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aB
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bz, d8)
	a = m.M
	if d9 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bA = Fn8739(m, aJ)
	a = m.M
	if bA == 0 {
		goto p
	}
	i = bA
	goto E
as:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto J
	}
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bD, ed)
	a = m.M
	if ee != 0 {
		goto aC
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	bF = bE
aD:
	ds = bF
	dt = 340
	du = i
	goto I
J:
	aL = Fn8739(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	if aL != 0 {
		bG = aL
		goto au
	}
	bF = 0
	goto aD
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	aM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bL = b + 96
	bM = al
	bN = 2
	P = aM
	goto aw
ax:
	ei = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ej = m.G14
	if ei != ej {
		bV = an
		goto L
	}
	ek = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, an)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ek == 0 {
		bV = Q
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		c = Q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU + 1
	c = Q
M:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bZ
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		b1 = aP
		goto aG
	}
	b0 = aP + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = b0
aG:
	el = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if el < 1 {
		bf = 0
		bg = b1
		bh = bZ
		goto O
	}
	aQ = 0
	R = aQ
	o = aQ
	aR = aQ
aH:
	em = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(em+aR<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	if R == 0 {
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	en = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[106])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if b7 == b5 {
		goto aJ
	}
	ep = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	H = ep
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	b8 = 342
	if H != 0 {
		goto aL
	}
	t = e
	u = o
	v = c
	C = b8
	l = c
	goto a
L:
	bW = m.Env.PySequence_List(m, bV)
	a = m.M
	if bW == 0 {
		goto p
	}
	c = bW
	goto M
r:
	ac = e
	ad = bk
	ae = c
	af = bl
	ag = c
	goto H
P:
	Fn8909(m, S, z, y, A)
	a = m.M
	bk = h
	bl = dq
	goto r
c:
	ax = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	Fn8704(m, ab)
	a = m.M
	Fn8704(m, X)
	a = m.M
	Fn8704(m, aa)
	a = m.M
	Fn8704(m, Y)
	a = m.M
	Fn8910(m, ax, b+80, b+76, b+72)
	a = m.M
	Fn8888(m, ax, b+92, b+88, b+84)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8909(m, ax, fN, fO, fP)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8761(m, ax, fQ, fR, fS)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	dq = Z
	goto P
s:
	bj = 0
	X = bj
	Y = bj
	Z = bi
	aa = bj
	ab = aq
	goto c
O:
	if 1073741823 < bg {
		goto R
	}
	dl = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	dm = *(*int32)(unsafe.Add(a, uint32(f)))
	if dm <= 1073741823 {
		goto aM
	}
	aB = bf
	aC = bh
	aD = c
	aE = f
	goto z
aN:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = e
	bg = fM
	bh = h
	goto O
aJ:
	eq = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	H = eq
	goto aK
aL:
	er = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[107])))
	es = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(es)+64))
	if ca == 0 {
		goto aO
	}
	et = m.G1
	eu = m.Env.Py_EnterRecursiveCall(m, et+12755)
	a = m.M
	if eu != 0 {
		goto t
	}
	cb = 0
	aS = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, H, b9, cb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS == cb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	g = aS
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cd {
		goto S
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ce
	if ce != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ez = m.G27
	if aV != ez {
		goto aR
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
aT:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[108])))
	h = Fn8905(m, b+140, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	if h == 0 {
		goto U
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	if o == ck {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	cn = aR + 1
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aX = eN
aU:
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	if x == 0 {
		goto aV
	}
	eO = m.G5
	if x != eO {
		goto aW
	}
aV:
	co = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if co != 0 {
		aX = co
		goto aU
	}
	aY = 0
	y = aY
	z = aY
	A = aY
aX:
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+87)))
	if eR&16 == 0 {
		goto W
	}
	eS = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cr == 0 {
		goto W
	}
	eT = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, G, h)
	a = m.M
	B = eT
aY:
	if B == 0 {
		goto X
	}
	eV = m.Env.PyDict_SetItem(m, f, e, B)
	a = m.M
	if eV < 0 {
		goto X
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	if z == cu {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if A == 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto g
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cn < fL {
		R = e
		o = h
		aR = cn
		goto aH
	}
	goto aN
aW:
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cp + 1
aZ:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cq + 1
a0:
	eP = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	z = aZ
	A = eP
	goto aX
U:
	bk = o
	bl = 342
	goto r
aO:
	cc = 0
	aT = m.Env.PyObject_Call(m, H, b9, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if aT == cc {
		goto U
	}
	g = aT
	goto aQ
t:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	bk = o
	bl = 342
	goto r
aP:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev != 0 {
		goto t
	}
	ew = m.G1
	ex = m.G20
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	m.Env.PyErr_SetString(m, ey, ew+51292)
	a = m.M
	goto t
aR:
	eA = m.G26
	if aV != eA {
		goto a1
	}
	eB = m.G26
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+44))
	eD = m.T0[eC].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ao = eD
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	if ao != 0 {
		goto aT
	}
	t = e
	u = o
	v = c
	C = b8
	l = c
	goto a
a1:
	eE = m.G10
	if aV == eE {
		eF = m.G10
		eG = *(*int32)(unsafe.Add(a, uint32(eF)+44))
		eH = m.T0[eG].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ao = eH
		goto Z
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[109])))
	eK = m.Env.PyObject_Format(m, g, eJ)
	a = m.M
	ao = eK
	goto Z
W:
	eU = m.Env.PyObject_GetAttr(m, G, h)
	a = m.M
	B = eU
	goto aY
X:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8704(m, eW)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	eX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8704(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	Fn8704(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a0
	eY = m.G4
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = Fn8906(m, S, eZ)
	a = m.M
	if e0 == 0 {
		dq = 344
		goto P
	}
	cB = m.G1
	Fn8736(m, cB+68873, 344, cB+3760)
	a = m.M
	Fn8888(m, S, b+132, b+140, b+136)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cC {
		r = a1
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cC + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	r = e1
a2:
	ap = 346
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[110])))
	s = Fn8723(m, e3)
	a = m.M
	if s != 0 {
		goto a3
	}
	I = ap
	J = 0
d:
	bc = 0
	X = bc
	Y = bc
	Z = I
	aa = J
	ab = bc
	goto c
a4:
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	di = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < di {
		goto ac
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dj
	if dj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ac:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dk
	fK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8704(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	Fn8909(m, S, z, y, A)
	a = m.M
	goto g
a3:
	e4 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[111])))
	e5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cE == 0 {
		goto a5
	}
	e6 = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, s, cD)
	a = m.M
	p = e6
a6:
	if p == 0 {
		I = ap
		J = s
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	e8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e9 = m.G12
	if e8 == e9 {
		goto a7
	}
	cL = -2147483647
	a4 = 0
	T = p
	cM = b + 100
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fb
	j = Fn8729(m, T, cM, cL)
	a = m.M
	Fn8704(m, a4)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	aq = 0
	if j == aq {
		bi = ap
		goto s
	}
	fc = m.G18
	if j == fc {
		goto af
	}
	fd = m.G17
	if j == fd {
		goto af
	}
	fe = m.G5
	if j != fe {
		goto a9
	}
af:
	ff = m.G18
	cS = base.B2i32(j == ff)
ba:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if cS != 0 {
		goto a4
	}
	fg = m.G1
	a5 = 349
	ar = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ar == 0 {
		bi = a5
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[109])))
	fi = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fj = m.G27
	if fi == fj {
		q = ar
		goto bb
	}
	cV = Fn8907(m, ar, fh)
	a = m.M
	if cV == 0 {
		bi = a5
		goto s
	}
	q = cV
bb:
	fk = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[113])))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if cX == 0 {
		goto bc
	}
	fm = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, a6, cW)
	a = m.M
	d = fm
bd:
	if d != 0 {
		goto be
	}
	c0 = 0
bf:
	X = q
	Y = 0
	Z = 350
	aa = c0
	ab = aq
	goto c
a5:
	e7 = m.Env.PyObject_GetAttr(m, s, cD)
	a = m.M
	p = e7
	goto a6
a7:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cH {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cH + 1
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cL = 2
	a4 = a3
	T = a2
	cM = b + 96
	goto a8
a9:
	cP = 0
	cQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cP <= cQ {
		cS = cQ
		goto ba
	}
	cR = 0
	X = cR
	Y = cR
	Z = ap
	aa = cP
	ab = j
	goto c
bc:
	fn = m.Env.PyObject_GetAttr(m, a6, cW)
	a = m.M
	d = fn
	goto bd
h:
	au = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	c2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	av = 7
	fF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a9 = 25
	ba = 31
	bb = 2
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	U = Fn8908(m, b+96, av, fF+fG+fH+71, c3<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(c3)>>(uint(bb)%32))&av|(c2<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(c2)>>(uint(bb)%32))&av)|(c4<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(c4)>>(uint(bb)%32))&av))
	a = m.M
	if U != 0 {
		goto bi
	}
	X = q
	Y = k
	Z = a5
	aa = 0
	ab = aq
	goto c
ai:
	if 1073741823 < a8 {
		k = at
		goto h
	}
	c1 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		k = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = at
	goto h
bj:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = fA
	at = as
	goto ai
be:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = m.G27
	if a7 != fo {
		goto bk
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if cY <= 1073741823 {
		goto bl
	}
	k = d
	goto h
bk:
	fp = m.G26
	if a7 != fp {
		goto bm
	}
	fq = m.G26
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+44))
	fs = m.T0[fr].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	as = fs
aj:
	if as != 0 {
		goto bj
	}
	c0 = d
	goto bf
bl:
	cZ = cY + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	a8 = cZ
	at = d
	goto ai
bm:
	ft = m.G10
	if a7 == ft {
		fu = m.G10
		fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
		fw = m.T0[fv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		as = fw
		goto aj
	}
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[109])))
	fz = m.Env.PyObject_Format(m, d, fy)
	a = m.M
	as = fz
	goto aj
bi:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto ak
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	V = Fn8729(m, fJ, b+68, -2147483647)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	aw = 348
	if V == 0 {
		I = aw
		J = c9
		goto d
	}
	W = 0
	Fn8771(m, V, W, W, r)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dc {
		I = aw
		J = W
		goto d
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dd
	if dd != 0 {
		I = aw
		J = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	I = aw
	J = W
	goto d
aM:
	dn = dm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dn
	dI = bf
	dJ = bh
	dK = f
	bn = dn
	dL = c
	goto B
ap:
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = t
	dJ = u
	dK = 0
	bn = fT
	dL = v
	goto B
}
func Fn8942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bd, eb, ak, be, aC, bf, aD, bg, ec, ed, aE, bh, aF, bi int32
	var al, ee, ef, eg, eh, ei, bj, aG, aH, bk, ej, bl, bm, aI, G, H int32
	var ek, el, em, en, bn, c, i, P, d, bo, bp, eo, ep, eq, bq, br int32
	var er, es, et, eu, bs, ev, bt, ew, ex, k, ey, Q, ez, eA, aJ, eB int32
	var eC, eD, C, eE, eF, eG, eH, eI, aK, bu, bv, bw, bx, D, eJ, R int32
	var by, bz, am, bA, bB, eK, eL, bC, e, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, eM, eN, bN, f, bO, bP, bQ, bR, eO, eP, bS, g, bT int32
	var bU, aL, aM, aN, aO, aP, bV, bW, eQ, eR, bX, h, bY, bZ, z, b0 int32
	var b1, eS, aQ, eT, S, b2, b3, eU, eV, eW, b4, E, eX, b5, eY, b6 int32
	var eZ, e0, j, b7, an, aR, b8, b9, e1, ca, cb, cc, e2, e3, cd, e4 int32
	var I, ce, e5, e6, cf, e7, cg, ch, ci, e8, cj, A, e9, fa, ck, fb int32
	var fc, fd, fe, cl, ff, J, fg, fh, cm, fi, fj, cn, aS, fk, fl, co int32
	var fm, fn, fo, fp, cp, fq, K, fr, fs, cq, ft, fu, cr, aT, fv, cs int32
	var ct, cu, fw, fx, cv, fy, L, fz, fA, cw, fB, fC, T, fD, fE, aU int32
	var aV, cx, cy, cz, cA, N, ao, cB, cC, fF, U, cD, V, cE, cF, aW int32
	var cG, cH, aX, cI, cJ, aY, cK, cL, aZ, cM, cN, cO, cP, a0, cQ, cR int32
	var cS, cT, fG, fH, a1, cU, cV, cW, cX, cY, cZ, F, c0, c1, fI, c2 int32
	var c3, fJ, fK, fL, c4, c5, c6, c7, O, a2, a3, a4, a5, c8, c9, da int32
	var db, dc, dd, de, df, a6, a7, a8, dg, dh, di, dj, a9, dk, B, y int32
	var l, n, o, p, q, r, s, t, u, v, w, x, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, W, X, Y, Z, aa, ab int32
	var ap, aq, ar, as, ac, ba, at, dz, dA, au, dB, dC, av, dD, dE, aw int32
	var dF, dG, dH, fM, bb, dI, dJ, bc, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, ad, ae, af, ag, ah, dT, dU, dV, dW, dX, dY, dZ, d0, ax, d1 int32
	var d2, ay, d3, d4, ai, az, fN, fO, fP, aA, d5, d6, aB, d7, d8, d9 int32
	var aj int32
	var fQ int64
	_, _ = eg, fP
	ea = m.G0
	b = ea - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bd = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eb
	fQ = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fQ
	if l3 == 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto d
	}
	if ak == 0 {
		goto A
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto B
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 79685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27538
	ee = m.G15
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, al+124398, b)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
j:
	d9 = m.G1
	Fn8736(m, d9+79645, 691, d9+3760)
	a = m.M
	aj = 0
f:
	m.G0 = b + 112
	return aj
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto e
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 79685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 27538
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, az+124398, b+32)
	a = m.M
	goto d
av:
	ai = G + 2
	goto b
aw:
	ai = G + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ax
	}
	bH = 0
	bI = P
	bJ = 701
ay:
	bK = 0
	aL = bH
	aM = bK
	aN = bK
	aO = bI
	aP = bJ
C:
	ap = aL
	aq = aM
	ar = aN
	as = 0
	ac = aO
	ba = aP
D:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dz {
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dA
	if dA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	dH = m.G1
	Fn8736(m, dH+79645, ba, dH+3760)
	a = m.M
	if ac != 0 {
		goto az
	}
	ad = ap
	ae = aq
	af = ar
	ag = as
	ah = 0
aA:
	if ad == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	if af == 0 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dV {
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dW
	if dW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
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
	if ag == 0 {
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dZ {
		goto r
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	if d0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ax == 0 {
		goto s
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto s
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d2
	if d2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		aj = ah
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d3 {
		aj = ah
		goto f
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d4
	if d4 != 0 {
		aj = ah
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aj = ah
	goto f
E:
	bj = (2 - l2) & 3
	if bj == 0 {
		aI = l2
		goto aB
	}
	aG = l2
	aH = b + 56 + l2<<2
	bk = bj
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if ej == 0 {
		ai = aG
		goto b
	}
	bl = aG + 1
	bm = bk + -1
	if bm != 0 {
		aG = bl
		aH = aH + 4
		bk = bm
		goto aC
	}
	aI = bl
aB:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aI
	H = b + 56 + aI<<2
aD:
	ek = *(*int32)(unsafe.Add(a, uint32(H)))
	if ek == 0 {
		ai = G
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if el != 0 {
		goto aE
	}
	ai = G + 1
	goto b
as:
	eh = m.G1
	ei = Fn8873(m, l3, be, b+64, b+56, l2, ak, eh+79685)
	a = m.M
	if ei < 0 {
		goto d
	}
	goto E
A:
	if l2 != 2 {
		goto au
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bh {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto g
B:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	ec = m.G1
	ed = Fn8873(m, l3, be, b+64, b+56, l2, ak, ec+79685)
	a = m.M
	if ed < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
at:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bf + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	goto B
aE:
	em = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if em == 0 {
		goto av
	}
	en = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if en == 0 {
		goto aw
	}
	bn = G + 4
	if bn != 2 {
		G = bn
		H = H + 16
		goto aD
	}
	goto g
F:
	ad = dO
	ae = dP
	af = dQ
	ag = dR
	ah = dS
	goto aA
G:
	if 1073741823 < bc {
		goto H
	}
	dN = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dN
	if dN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
H:
	dO = dM
	dP = dK
	dQ = dL
	dR = dI
	dS = dJ
	goto F
c:
	ap = ab
	aq = Z
	ar = aa
	as = X
	ac = W
	ba = Y
	goto D
a:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto I
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if p == 0 {
		goto t
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto t
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if r == 0 {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto v
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto w
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = du
	if du != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if l == 0 {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dy
	if dy != 0 {
		W = n
		X = q
		Y = u
		Z = v
		aa = w
		ab = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	W = n
	X = q
	Y = u
	Z = v
	aa = w
	ab = x
	goto c
J:
	B = 0
	y = d
	l = B
	n = B
	o = B
	p = B
	q = dk
	r = B
	s = B
	t = B
	u = 701
	v = B
	w = B
	x = B
	goto a
K:
	a9 = 0
	y = z
	l = a9
	n = d
	o = a9
	p = dg
	q = h
	r = dh
	s = di
	t = a9
	u = dj
	v = g
	w = f
	x = e
	goto a
y:
	dg = a6
	dh = a7
	di = 0
	dj = a8
	goto K
L:
	a6 = 0
	a7 = i
	a8 = 710
	goto y
M:
	y = z
	l = j
	n = d
	o = A
	p = de
	q = h
	r = i
	s = df
	t = 0
	u = 712
	v = g
	w = f
	x = e
	goto a
N:
	y = z
	l = j
	n = d
	o = A
	p = dc
	q = h
	r = i
	s = dd
	t = 0
	u = 713
	v = g
	w = f
	x = e
	goto a
O:
	db = 0
	y = z
	l = j
	n = d
	o = A
	p = da
	q = h
	r = i
	s = db
	t = db
	u = 714
	v = g
	w = f
	x = e
	goto a
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c8 <= 1073741823 {
		goto aJ
	}
	dO = a5
	dP = a3
	dQ = a4
	dR = a2
	dS = O
	goto F
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aL:
	bW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bX = 0
	h = m.Env.PyObject_VectorcallMethod(m, eR, b+64, int32(-2147483646), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if h != 0 {
		goto aM
	}
	ap = e
	aq = g
	ar = f
	as = bX
	ac = d
	ba = 706
	goto D
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
aO:
	bM = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bN = 0
	f = m.Env.PyObject_VectorcallMethod(m, eN, b+64, int32(-2147483646), bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if f != 0 {
		goto aP
	}
	aL = e
	aM = 0
	aN = bN
	aO = d
	aP = 704
	goto C
ax:
	bo = 0
	bp = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123])))
	ep = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[124])))
	eq = m.Env.PyDict_SetItem(m, d, eo, ep)
	a = m.M
	if eq < bo {
		dk = bo
		goto J
	}
	bq = 0
	br = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[125])))
	es = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[126])))
	et = m.Env.PyDict_SetItem(m, d, er, es)
	a = m.M
	if et < bq {
		dk = bq
		goto J
	}
	eu = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[127])))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bt == 0 {
		goto aQ
	}
	ew = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, i, bs)
	a = m.M
	k = ew
aR:
	if k != 0 {
		goto aS
	}
	bF = 0
	bG = 702
aT:
	bH = bF
	bI = d
	bJ = bG
	goto ay
aQ:
	ex = m.Env.PyObject_GetAttr(m, i, bs)
	a = m.M
	k = ex
	goto aR
aS:
	ey = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[92])))
	ez = m.G5
	if Q != ez {
		goto aU
	}
	eA = m.G5
	if k != eA {
		goto h
	}
	R = 1
i:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	if R != 0 {
		goto aV
	}
	am = 0
	O = d
	a2 = am
	a3 = am
	a4 = am
	a5 = am
	goto P
aW:
	eJ = m.Env.PyUnicode_Equal(m, k, Q)
	a = m.M
	R = base.B2i32(eJ != 0)
	goto i
h:
	C = m.Env.PyObject_RichCompare(m, k, Q, int32(2))
	a = m.M
	if C != 0 {
		goto aX
	}
	bx = 0
aY:
	D = 0
	y = k
	l = D
	n = d
	o = D
	p = D
	q = bx
	r = D
	s = D
	t = D
	u = 702
	v = D
	w = D
	x = D
	goto a
aU:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = m.G10
	if aJ == eB {
		goto h
	}
	eC = m.G26
	if aJ != eC {
		goto aZ
	}
	if k != Q {
		goto h
	}
	R = 1
	goto i
aZ:
	eD = m.G27
	if aJ != eD {
		goto h
	}
	if k != Q {
		goto aW
	}
	R = 1
	goto i
aX:
	eE = m.G18
	if C == eE {
		goto T
	}
	eF = m.G17
	if C == eF {
		goto T
	}
	eG = m.G5
	if C != eG {
		goto a0
	}
T:
	eH = m.G18
	aK = base.B2i32(C == eH)
a1:
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	bw = 0
	if bw <= aK {
		R = aK
		goto i
	}
	bx = bw
	goto aY
a0:
	eI = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	aK = eI
	goto a1
aV:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
a2:
	bB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bC = 0
	e = m.Env.PyObject_VectorcallMethod(m, eL, b+64, int32(-2147483646), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto V
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if e != 0 {
		goto aN
	}
	bF = bC
	bG = 703
	goto aT
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
a3:
	bR = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = 0
	g = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), bS)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if g != 0 {
		goto aK
	}
	aL = e
	aM = bS
	aN = f
	aO = d
	aP = 705
	goto C
aM:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		W = d
		X = h
		Y = 708
		Z = g
		aa = f
		ab = e
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b0 + 1
a4:
	b1 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[103])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[130])))
	eT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eS, aQ, eT)
	a = m.M
	if S == 0 {
		goto a5
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		E = S
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b2 + 1
	E = S
X:
	eX = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[131])))
	eY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if b6 == 0 {
		goto a6
	}
	eZ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, E, b5)
	a = m.M
	j = eZ
a7:
	b7 = 710
	an = 0
	if j != 0 {
		goto a8
	}
	aR = 0
	y = z
	l = aR
	n = d
	o = E
	p = an
	q = h
	r = i
	s = aR
	t = aR
	u = b7
	v = g
	w = f
	x = e
	goto a
a5:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a9
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, b3, eV)
	a = m.M
	if eW == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b4 = Fn8739(m, aQ)
	a = m.M
	if b4 == 0 {
		goto L
	}
	E = b4
	goto X
a6:
	e0 = m.Env.PyObject_GetAttr(m, E, b5)
	a = m.M
	j = e0
	goto a7
a8:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Y:
	e1 = m.G5
	if e != e1 {
		goto ba
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		A = ca
		goto Z
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	A = cc
Z:
	e9 = m.G5
	if f != e9 {
		goto bb
	}
	fa = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ck {
		goto bc
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(fb))) = ck + 1
bc:
	fc = m.G5
	aS = fc
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	fk = m.G5
	if g != fk {
		goto be
	}
	fl = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < co {
		goto bf
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = co + 1
bf:
	fn = m.G5
	aT = fn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	fv = m.G5
	if h != fv {
		goto bh
	}
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		T = cs
		goto z
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	T = cu
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	fD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fE = m.G12
	if fD == fE {
		goto bi
	}
	N = j
	ao = 0
	cB = b + 64 | 4
	cC = -2147483648
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	fF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if U == 0 {
		cQ = N
		cR = A
		cS = ao
		goto bk
	}
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cD + 1
bl:
	V = m.Env.PyObject_Vectorcall(m, N, cB, cC, U)
	a = m.M
	Fn8704(m, ao)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto aa
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cI {
		goto ac
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cJ
	if cJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cO {
		goto af
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cP
	if cP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	if V != 0 {
		goto bm
	}
	a0 = 0
	cQ = a0
	cR = a0
	cS = a0
bk:
	cT = 0
	y = z
	l = cQ
	n = d
	o = cR
	p = cT
	q = h
	r = i
	s = cT
	t = cS
	u = b7
	v = g
	w = f
	x = e
	goto a
ba:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = m.G10
	if e2 != e3 {
		goto bn
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		I = e
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
	I = e
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto bo
	}
	ce = 0
	cg = ce
	ch = ce
bp:
	ci = 0
	y = z
	l = j
	n = d
	o = ci
	p = cg
	q = h
	r = i
	s = ch
	t = ci
	u = 711
	v = g
	w = f
	x = e
	goto a
bn:
	e4 = Fn8943(m, e)
	a = m.M
	I = e4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	A = cj
	goto Z
bq:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cj = e8
	goto ah
bo:
	e5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e6 = m.G10
	if e5 == e6 {
		cj = I
		goto ah
	}
	cf = 0
	e7 = Fn8944(m, b+108)
	a = m.M
	if cf <= e7 {
		goto bq
	}
	cg = 0
	ch = cf
	goto bp
bb:
	fd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fe = m.G10
	if fd != fe {
		goto br
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		J = f
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cl + 1
	J = f
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto bs
	}
	de = an
	df = 0
	goto M
br:
	ff = Fn8943(m, f)
	a = m.M
	J = ff
	goto ai
bs:
	fg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fh = m.G10
	if fg == fh {
		cn = J
		goto aj
	}
	cm = 0
	fi = Fn8944(m, b+104)
	a = m.M
	if cm <= fi {
		goto bt
	}
	de = 0
	df = cm
	goto M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aS = cn
	goto bd
bt:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cn = fj
	goto aj
be:
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fp = m.G10
	if fo != fp {
		goto bu
	}
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		K = g
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cp + 1
	K = g
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	if K != 0 {
		goto bv
	}
	dc = an
	dd = 0
	goto N
bu:
	fq = Fn8943(m, g)
	a = m.M
	K = fq
	goto ak
bv:
	fr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fs = m.G10
	if fr == fs {
		cr = K
		goto al
	}
	cq = 0
	ft = Fn8944(m, b+100)
	a = m.M
	if cq <= ft {
		goto bw
	}
	dc = 0
	dd = cq
	goto N
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aT = cr
	goto bg
bw:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cr = fu
	goto al
bh:
	fw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fx = m.G10
	if fw != fx {
		goto bx
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		L = h
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cv + 1
	L = h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if L == 0 {
		da = an
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fA = m.G10
	if fz == fA {
		T = L
		goto z
	}
	cw = 0
	fB = Fn8944(m, b+96)
	a = m.M
	if fB < cw {
		da = cw
		goto O
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = fC
	goto z
bx:
	fy = Fn8943(m, h)
	a = m.M
	L = fy
	goto am
bi:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cx + 1
by:
	cy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cy {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cy + 1
bz:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	N = aU
	ao = aV
	cB = b + 64
	cC = 1
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	a1 = m.Env.PyObject_VectorcallMethod(m, fH, b+64, int32(-2147483646), int32(0))
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto ao
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cV
	if cV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	cY = 0
	if a1 == 0 {
		a6 = 0
		a7 = cY
		a8 = 709
		goto y
	}
	cZ = 708
	F = m.Env.PyList_New(m, int32(2))
	a = m.M
	if F == 0 {
		a6 = a1
		a7 = cY
		a8 = cZ
		goto y
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		c2 = c0
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
	fI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	c2 = fI
bA:
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = d
	c3 = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[133])))
	fL = m.Env.PyDict_SetItem(m, z, fK, F)
	a = m.M
	if !(c3 <= fL) {
		dg = c3
		dh = 0
		di = F
		dj = cZ
		goto K
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto aq
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto ar
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	O = z
	a2 = h
	a3 = g
	a4 = f
	a5 = e
	goto P
aJ:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	bb = O
	dI = a2
	dJ = O
	bc = c9
	dK = a3
	dL = a4
	dM = a5
	goto G
az:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = ac
	dI = as
	dJ = 0
	bc = fM
	dK = aq
	dL = ar
	dM = ap
	goto G
}
func Fn9992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, dX, b, v, dY, aX, aY, bk, dZ, d0, H, aq, d1, d2, d3, ar int32
	var bl, f, T, d4, d5, d6, as, d7, d8, d9, bm, bn, at, ea, eb, ec int32
	var ed, Y, bo, Z, aZ, bp, bq, br, bs, ee, a0, ef, aa, bt, bu, eg int32
	var eh, ei, bv, w, ej, ek, au, a1, bw, bx, by, bz, ab, bA, bB, bC int32
	var bD, t, av, bE, bF, aw, bG, bH, el, em, en, eo, bI, bJ, bK, bL int32
	var bM, ep, bN, eq, bO, er, es, x, a2, bP, ax, bQ, et, bR, bS, ac int32
	var eu, ev, bT, bU, bV, bW, y, bX, ad, ay, az, aA, aB, ew, c, ex int32
	var bY, aC, bZ, b0, b1, b2, b3, b4, b5, b6, ey, ez, a3, eA, eB, eC int32
	var b7, ae, b8, b9, ca, cb, eD, eE, cc, u, cd, ce, cf, eF, eG, eH int32
	var eI, cg, ch, ci, cj, ck, aD, eJ, eK, aE, eL, eM, af, ag, cl, cm int32
	var eN, cn, eO, co, eP, eQ, e, d, cp, cq, eR, cr, eS, cs, eT, eU int32
	var g, aF, aG, eV, ct, eW, eX, eY, cu, eZ, e0, cv, e1, cw, cx, cy int32
	var cz, I, cA, cB, e2, e3, a4, a5, cC, cD, e4, aH, aI, ah, a6, a7 int32
	var z, cE, cF, cG, cH, a8, i, j, e5, U, cI, cJ, cK, J, cL, cM int32
	var cN, cO, cP, e6, aJ, e7, aK, cQ, cR, e8, e9, fa, fb, fc, fd, cS int32
	var fe, ff, fg, fh, fi, a9, cT, ba, cU, ai, B, cV, fj, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, fk, bb, fl, aj, c5, c6, fm, fn, fo, c7 int32
	var bc, c8, C, fp, c9, fq, da, fr, fs, D, E, db, bd, ft, fu, fv int32
	var fw, fx, fy, dc, dd, de, fz, fA, aL, be, df, dg, dh, di, V, dj int32
	var ak, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, bf, al, am, an, du int32
	var dv, dw, dx, k, h, l, n, dy, dz, bg, bh, F, G, bi, o, p int32
	var q, r, s, dA, aM, aN, aO, aP, aQ, aR, dB, dC, K, L, N, O int32
	var P, dD, dE, Q, R, A, W, aS, dF, dG, dH, dI, dJ, bj, aT, aU int32
	var aV, dK, dL, X, S, dM, dN, aW, dO, dP, dQ, dR, dS, dT, dU, ao int32
	var fB, dV, dW int64
	_, _, _, _, _, _, _ = d3, d9, eu, eE, eY, fd, fi
	ap = 0
	dX = m.G0
	b = dX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == ap {
		ao = ap
		goto f
	}
	dY = m.G1
	fB = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fB
	if l3 == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto d
	}
	if aX == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 12207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 124857
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, as+124398, b+32)
	a = m.M
d:
	dS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	dU = m.G1
	Fn9909(m, dU+12179, 22, dU+2356)
	a = m.M
	ao = ap
f:
	m.G0 = b + 112
	return ao
g:
	if S == 0 {
		goto k
	}
	dM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dM {
		goto k
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dN
	if dN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		ao = X
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		ao = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ao = X
	goto f
C:
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		X = aU
		S = aV
		goto g
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		X = aU
		S = aV
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	X = aU
	S = aV
	goto g
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		goto m
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dF {
		goto m
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dG
	if dG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto n
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dI
	if dI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	dJ = m.G1
	Fn9909(m, dJ+12179, W, dJ+2356)
	a = m.M
	bj = 0
	if Q == bj {
		X = bj
		S = R
		goto g
	}
	aT = Q
	aU = bj
	aV = R
	goto C
h:
	if K == 0 {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dE
	if dE != 0 {
		Q = L
		R = N
		A = O
		W = P
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	Q = L
	R = N
	A = O
	W = P
	goto e
D:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		K = aN
		L = aO
		N = aP
		O = aQ
		P = aR
		goto h
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		K = aN
		L = aO
		N = aP
		O = aQ
		P = aR
		goto h
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	K = aN
	L = aO
	N = aP
	O = aQ
	P = aR
	goto h
b:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dA == 0 {
		K = o
		L = p
		N = q
		O = r
		P = s
		goto h
	}
	aM = dA
	aN = o
	aO = p
	aP = q
	aQ = r
	aR = s
	goto D
c:
	bi = 0
	o = bi
	p = F
	q = bi
	r = bi
	s = G
	goto b
an:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[135])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[136])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if aa == br {
		goto ao
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bt {
		w = aa
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bt + 1
	w = aa
E:
	ej = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ek = m.G12
	if ej == ek {
		goto ap
	}
	ab = w
	bA = 0
	bB = b + 92
	bC = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bD = 0
	t = Fn9933(m, ab, bB, bC, bD)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av == bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	if t != 0 {
		goto ar
	}
	bg = 41
G:
	bh = 0
	o = bh
	p = bh
	q = bh
	r = aw
	s = bg
	goto b
as:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	Y = Fn9933(m, ed, b+92, -2147483647, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	if Y != 0 {
		goto at
	}
	bo = 0
	Q = at
	R = bo
	A = bo
	W = 36
	goto e
au:
	if H == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
p:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[138])))
	d6 = m.Env.PyObject_HasAttrWithError(m, f, d5)
	a = m.M
	switch d6 + 1 {
	case 0:
		o = T
		p = T
		q = T
		r = T
		s = 35
		goto b
	case 1:
		goto as
	default:
		goto an
	}
z:
	if l2 != 1 {
		goto am
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	f = ar
	goto p
A:
	dZ = m.G1
	d0 = Fn9985(m, l3, l1+l2<<2, b+88, v, b+84, l2, aX, dZ+12207, 1)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d0 < 0 {
		goto au
	}
	if l2 != 0 {
		f = H
		goto p
	}
	if H != 0 {
		f = H
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 12207
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 124857
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, aq+124398, b+64)
	a = m.M
	goto d
al:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	goto A
at:
	Z = 0
	Fn9942(m, Y, Z, Z)
	a = m.M
	aZ = 36
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		F = Z
		G = aZ
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	if bq != 0 {
		F = Z
		G = aZ
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	F = Z
	G = aZ
	goto c
H:
	F = 0
	G = 41
	goto c
ao:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto ax
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bu, eh)
	a = m.M
	if ei == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bv = Fn9911(m, a0)
	a = m.M
	if bv == 0 {
		goto H
	}
	w = bv
	goto E
ap:
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bw + 1
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
az:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	ab = a1
	bA = au
	bB = b + 88
	bC = 2
	goto aq
ar:
	el = m.G18
	if t == el {
		goto J
	}
	em = m.G17
	if t == em {
		goto J
	}
	en = m.G5
	if t != en {
		goto aA
	}
J:
	eo = m.G18
	bK = base.B2i32(t == eo)
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bL {
		goto K
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if bK == 0 {
		goto L
	}
	ep = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[139])))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bO == 0 {
		goto aC
	}
	er = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, f, bN)
	a = m.M
	x = er
aD:
	a2 = 42
	if x == 0 {
		bg = a2
		goto G
	}
	bP = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[140])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[141])))
	if bQ < 1 {
		goto M
	}
	et = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if et != 16 {
		goto M
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[141]))) = bS
	ac = *(*int32)(unsafe.Add(a, uint32(bR+1044212+bS<<2)+436))
	dV = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(ac))) = dV
	eu = m.Env.PyObject_Init(m, ac, ax)
	a = m.M
	m.Env.PyObject_GC_Track(m, ac)
	a = m.M
	y = ac
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bX + 1
aF:
	ad = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[142])))
	az = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[143])))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[146])))
	c = m.Env.X_PyObject_GC_New(m, ew)
	a = m.M
	if c == 0 {
		ae = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	ex = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ex + 5457
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bY + 1
aG:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aC
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aC)
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dW
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	if az == aC {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bZ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bZ + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = az
	if aA == 0 {
		goto O
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	if ay == 0 {
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ay
	if aB == 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b2 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ez)
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	if ey == a3 {
		goto aH
	}
	eA = m.G1
	eB = m.G9
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	m.Env.PyErr_SetString(m, eC, eA+54673)
	a = m.M
	b7 = 0
	o = c
	p = a3
	q = b7
	r = b7
	s = a2
	goto b
a:
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto T
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	o = k
	p = 0
	q = l
	r = aw
	s = n
	goto b
aA:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aB
	}
	k = 0
	h = t
	l = bI
	n = 41
	goto a
L:
	eN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[138])))
	eO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if co == 0 {
		goto aI
	}
	eP = m.T0[co].(func(*base.Module, int32, int32) int32)(m, f, cn)
	a = m.M
	e = eP
aJ:
	if e != 0 {
		goto aK
	}
	bg = 49
	goto G
aC:
	es = m.Env.PyObject_GetAttr(m, f, bN)
	a = m.M
	x = es
	goto aD
aH:
	eD = m.G5
	eE = Fn9924(m, c, eD, b+88)
	a = m.M
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(cc)
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u != 0 {
		goto aL
	}
	cd = 0
	o = c
	p = cd
	q = cc
	r = cd
	s = a2
	goto b
q:
	b8 = 42
	b9 = m.G1
	Fn9909(m, b9+32767, b8, b9+2356)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	k = 0
	h = x
	l = 0
	n = b8
	goto a
M:
	ev = *(*int32)(unsafe.Add(a, uint32(ax)+152))
	bT = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, ax, 0)
	a = m.M
	if bT != 0 {
		y = bT
		goto aE
	}
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ae = bU
		goto q
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ae = bW
	goto q
aL:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	eF = m.G18
	if u == eF {
		goto W
	}
	eG = m.G17
	if u == eG {
		goto W
	}
	eH = m.G5
	if u != eH {
		goto aM
	}
W:
	eI = m.G18
	ci = base.B2i32(u == eI)
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	if ci == 0 {
		goto L
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eK
	aE = 44
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	af = Fn9933(m, eM, b+92, -2147483647, aD)
	a = m.M
	if af == aD {
		F = aD
		G = aE
		goto c
	}
	ag = 0
	Fn9942(m, af, ag, ag)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		F = ag
		G = aE
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		F = ag
		G = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = ag
	G = aE
	goto c
aM:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aN
	}
	k = 0
	h = u
	l = cg
	n = 42
	goto a
aI:
	eQ = m.Env.PyObject_GetAttr(m, f, cn)
	a = m.M
	e = eQ
	goto aJ
aK:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		cp = 0
		o = cp
		p = cp
		q = e
		r = aw
		s = 50
		goto b
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	eR = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[139])))
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cs == cq {
		goto aO
	}
	eT = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	g = eT
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	aF = 0
	aG = 52
	if g == aF {
		k = aF
		h = d
		l = e
		n = aG
		goto a
	}
	eV = m.G5
	if g != eV {
		goto aQ
	}
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ct + 20011
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, ct+124562, b)
	a = m.M
	k = aF
	h = d
	l = e
	n = aG
	goto a
aO:
	eU = m.Env.PyObject_GetAttr(m, f, cr)
	a = m.M
	g = eU
	goto aP
aQ:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eZ = m.G16
	e0 = m.G1
	if cu == eZ {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[148])))
	e1 = m.G35
	if cu != e1 {
		goto aS
	}
aR:
	cw = m.Env.PyDict_Size(m, g)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if cx <= 1073741823 {
		goto aT
	}
	ah = g
	a6 = cw
	a7 = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah == 0 {
		k = aF
		h = d
		l = e
		n = aG
		goto a
	}
	z = ah
	cE = a6
	cF = a7
aU:
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	i = a8
	j = a8
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = Fn9994(m, z, cE, b+104, b+100, b+108, cF)
	a = m.M
	switch e5 + 1 {
	case 0:
		al = i
		am = j
		an = 52
		goto aa
	case 1:
		goto aV
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	if cJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i == cK {
		goto t
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto t
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = m.Env.PySequence_Contains(m, e, U)
	a = m.M
	if cO < cN {
		goto i
	}
	if cO != 1 {
		goto aW
	}
	cP = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[135])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[149])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aJ, e7)
	a = m.M
	if aK == 0 {
		goto aX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cQ < 1073741824 {
		ba = aK
		cU = cQ
		goto ab
	}
	ai = aK
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	if B == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cV {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cV + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fj = m.Env.PyDict_SetItem(m, d, U, B)
	a = m.M
	if fj != 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		i = J
		j = U
		goto r
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		i = J
		j = U
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = J
	j = U
	goto r
ac:
	z = I
	cE = 0
	cF = cz
	goto aU
aS:
	if cv == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	cz = 0
	I = m.Env.PyObject_VectorcallMethod(m, cv, b+88, int32(-2147483647), cz)
	a = m.M
	if I != 0 {
		goto a0
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	k = cA
	h = d
	l = e
	n = aG
	goto a
aT:
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx + cy
	ah = g
	a6 = cw
	a7 = cy
	goto Y
j:
	ah = aH
	a6 = aI
	a7 = 0
	goto Y
aZ:
	e4 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	aH = e4
	aI = 0
	goto j
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e2 = m.G13
	if cB == e2 {
		goto ac
	}
	e3 = m.G14
	if cB == e3 {
		goto ac
	}
	a4 = m.Env.PyObject_GetIter(m, I)
	a = m.M
	a5 = 0
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cC {
		aH = a4
		aI = a5
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cD
	if cD != 0 {
		aH = a4
		aI = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aH = a4
	aI = a5
	goto j
aa:
	if am == 0 {
		goto v
	}
	du = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < du {
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dv
	if dv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if al != 0 {
		goto a1
	}
	k = z
	h = d
	l = e
	n = an
	goto a
i:
	al = J
	am = U
	an = 51
	goto aa
aV:
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if j == 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c2 {
		goto x
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c3
	if c3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c4 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[135])))
	bb = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[150])))
	fl = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bb, fl)
	a = m.M
	if aj == 0 {
		goto a2
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	C = aj
a4:
	fp = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[151])))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if da == 0 {
		goto a5
	}
	fr = m.T0[da].(func(*base.Module, int32, int32) int32)(m, f, c9)
	a = m.M
	D = fr
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		goto a7
	}
	Q = d
	R = e
	A = 0
	W = 55
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cU + 1
	ai = ba
	goto u
aW:
	a9 = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		ai = a9
		goto u
	}
	ba = a9
	cU = cT
	goto ab
aX:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto a8
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, cR, e9)
	a = m.M
	if fa == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[152])))
	fd = m.Env.PyObject_GetOptionalAttr(m, fc, aJ, b+88)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cS != 0 {
		ai = cS
		goto u
	}
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	ff = m.G1
	fg = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+71259, b+16)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto i
a2:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto af
	}
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, c6, fn)
	a = m.M
	if fo != 0 {
		goto a9
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = c7
ba:
	o = 0
	p = d
	q = e
	r = c8
	s = 55
	goto b
af:
	bc = Fn9911(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	if bc != 0 {
		C = bc
		goto a4
	}
	c8 = 0
	goto ba
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
a5:
	fs = m.Env.PyObject_GetAttr(m, f, c9)
	a = m.M
	D = fs
	goto a6
a7:
	E = m.Env.PyDict_Copy(m, v)
	a = m.M
	if E == 0 {
		db = 0
		aM = D
		aN = db
		aO = d
		aP = e
		aQ = db
		aR = 55
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+84))
	fu = m.G35
	if bd == fu {
		goto ag
	}
	if ft&536870912 != 0 {
		goto ag
	}
	fv = m.G35
	fw = m.Env.PyType_IsSubtype(m, bd, fv)
	a = m.M
	if fw == 0 {
		goto bb
	}
ag:
	fx = Fn9995(m, E, d)
	a = m.M
	dc = fx
bc:
	dd = 0
	de = 55
	if dc < dd {
		o = dd
		p = d
		q = e
		r = E
		s = de
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fA = m.G12
	if fz == fA {
		goto bd
	}
	V = 0
	dj = -2147483647
	ak = C
	dk = b + 92
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	dl = m.Env.PyObject_VectorcallDict(m, ak, dk, dj, E)
	a = m.M
	if V == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto aj
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aj:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if dl != 0 {
		aT = d
		aU = dl
		aV = e
		goto C
	}
	o = bf
	p = d
	q = e
	r = bf
	s = de
	goto b
bb:
	fy = Fn9996(m, E, d)
	a = m.M
	dc = fy
	goto bc
bd:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+8))
	be = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < df {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = df + 1
bf:
	dg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dg {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dg + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dh {
		goto ak
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = di
	if di != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	V = be
	dj = 2
	ak = aL
	dk = b + 88
	goto be
a1:
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(dw <= 1073741823) {
		k = z
		h = d
		l = e
		n = an
		goto a
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		k = z
		h = d
		l = e
		n = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	k = z
	h = d
	l = e
	n = an
	goto a
}
func Fn10008(m *base.Module) int32 {
	a := m.M
	var aV, b, X, c, N, aW, aX, aY, aZ, a0, Y, O, a1, a2, a3, a4 int32
	var Z, P, a5, a6, a7, a8, aa, Q, a9, ba, bb, bc, bd, ab, R, be int32
	var U, bf, bg, bh, ac, j, bi, bj, bk, bl, bm, bn, bo, bp, bq, ad int32
	var k, br, bs, bt, bu, bv, bw, bx, by, bz, ae, l, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, af, n, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var ag, o, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ah, p, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ai, q, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, aj, r, cj, ck, cl, cm, cn, co, cp, cq, cr, ak, s, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, al, t, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, am, u, cK, cL, cM, cN, cO, cP, cQ, cR, cS, an, v, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, w, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, ap, x, db, dc, dd, de, df, dg, dh, di, dj, aq, y int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, ar, z, dt, du, dv, dw, dx int32
	var dy, dz, dA, dB, as, A, dC, dD, dE, dF, dG, dH, dI, dJ, dK, at int32
	var B, dL, dM, dN, dO, dP, dQ, dR, dS, dT, au, g, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, av, d, d5, d6, d7, d8, d9, ea, eb int32
	var aw, ax, ec, ed, ee, ef, ay, S, eg, eh, ei, ej, ek, az, I, el int32
	var em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, aB, ex, ey int32
	var ez, eA, aC, D, eB, eC, eD, eE, eF, eG, eH, eI, aD, K, eJ, eK int32
	var eL, eM, eN, eO, aE, E, eP, eQ, eR, eS, eT, eU, eV, eW, aF, F int32
	var eX, eY, eZ, aG, e0, e1, e2, e3, aH, f, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, aI, e, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aJ, J, ft, fu, fv, fw, fx, fy, aK, i, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, aL, L, fJ, fK, fL, fM, fN int32
	var fO, aM, G, fP, fQ, fR, fS, fT, fU, fV, fW, aN, H, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, aO, C, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var aP, aQ, aR, V, aS, W, aT, aU, T int32
	var ge, gf, gg int64
	aV = m.G0
	b = aV - 208
	m.G0 = b
	X = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		T = X
		goto b
	}
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157])))
	Y = Fn10028(m, b+156, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158]))) = Y
	if Y == 0 {
		goto a
	}
	O = m.G1
	ge = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ge
	a1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[155])))
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[161])))
	a4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	Z = Fn10028(m, b+152, b+160, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163]))) = Z
	if Z == 0 {
		goto a
	}
	P = m.G1
	gf = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gf
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[155])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[161])))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[165])))
	aa = Fn10028(m, b+148, b+160, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[166]))) = aa
	if aa == 0 {
		goto a
	}
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155])))
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156])))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157])))
	ab = Fn10028(m, b+144, b+160, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[169]))) = ab
	if ab == 0 {
		goto a
	}
	R = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = be
	U = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	bf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[155])))
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[157])))
	ac = Fn10028(m, b+140, b+160, bg, U, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[171]))) = ac
	if ac == 0 {
		goto a
	}
	j = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	ad = Fn10028(m, b+136, b+160, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178]))) = ad
	if ad == 0 {
		goto a
	}
	k = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	bz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	ae = Fn10028(m, b+132, b+160, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181]))) = ae
	if ae == 0 {
		goto a
	}
	l = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	af = Fn10028(m, b+128, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184]))) = af
	if af == 0 {
		goto a
	}
	n = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186])))
	ag = Fn10028(m, b+124, b+160, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[187]))) = ag
	if ag == 0 {
		goto a
	}
	o = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	ah = Fn10028(m, b+120, b+160, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[176])))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	ai = Fn10028(m, b+116, b+160, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192]))) = ai
	if ai == 0 {
		goto a
	}
	q = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	aj = Fn10028(m, b+112, b+160, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195]))) = aj
	if aj == 0 {
		goto a
	}
	r = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[197])))
	ak = Fn10028(m, b+108, b+160, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[198]))) = ak
	if ak == 0 {
		goto a
	}
	s = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	al = Fn10028(m, b+104, b+160, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200]))) = al
	if al == 0 {
		goto a
	}
	t = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[155])))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[176])))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	am = Fn10028(m, b+100, b+160, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[176])))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[205])))
	an = Fn10028(m, b+96, b+160, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206]))) = an
	if an == 0 {
		goto a
	}
	v = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[155])))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	ao = Fn10028(m, b+92, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[209]))) = ao
	if ao == 0 {
		goto a
	}
	w = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	ap = Fn10028(m, b+88, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212]))) = ap
	if ap == 0 {
		goto a
	}
	x = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	df = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176])))
	dj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208])))
	aq = Fn10028(m, b+84, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214]))) = aq
	if aq == 0 {
		goto a
	}
	y = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	ar = Fn10028(m, b+80, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217]))) = ar
	if ar == 0 {
		goto a
	}
	z = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	dA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[176])))
	dB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	as = Fn10028(m, b+76, b+160, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[220]))) = as
	if as == 0 {
		goto a
	}
	A = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	dK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
	at = Fn10028(m, b+72, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223]))) = at
	if at == 0 {
		goto a
	}
	B = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[176])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[202])))
	au = Fn10028(m, b+68, b+160, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[225]))) = au
	if au == 0 {
		goto a
	}
	g = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	d4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	av = Fn10028(m, b+64, b+160, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236]))) = av
	if av == 0 {
		goto a
	}
	d = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eb
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ax
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	ay = Fn10028(m, b+60, b+160, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243]))) = ay
	if ay == 0 {
		goto a
	}
	S = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[246])))
	ek = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[247])))
	az = Fn10028(m, b+56, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[248]))) = az
	if az == 0 {
		goto a
	}
	I = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[246])))
	er = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[250])))
	aA = Fn10028(m, b+52, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[251]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	aC = Fn10028(m, b+48, b+160, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	eH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259])))
	eI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[260])))
	aD = Fn10028(m, b+44, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[261]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[155])))
	eN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[233])))
	eO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[264])))
	aE = Fn10028(m, b+40, b+160, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[265]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	eW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269])))
	aF = Fn10028(m, b+36, b+160, eU, eV, eW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[270]))) = aF
	if aF == 0 {
		goto a
	}
	F = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eZ
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aG
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[274])))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	aH = Fn10028(m, b+32, b+160, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276]))) = aH
	if aH == 0 {
		goto a
	}
	f = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ff
	aI = Fn10028(m, b+28, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = aI
	if aI == 0 {
		goto a
	}
	e = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	aJ = Fn10028(m, b+24, b+160, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fu
	gg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gg
	fv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[155])))
	fx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[296])))
	fy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[297])))
	aK = Fn10028(m, b+20, b+160, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[298]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	aL = Fn10028(m, b+16, b+160, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304]))) = aL
	if aL == 0 {
		goto a
	}
	L = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[307])))
	fO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[308])))
	aM = Fn10028(m, b+12, b+160, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[309]))) = aM
	if aM == 0 {
		goto a
	}
	G = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	fV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[312])))
	fW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[313])))
	aN = Fn10028(m, b+8, b+160, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[314]))) = aN
	if aN == 0 {
		goto a
	}
	H = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[316])))
	f4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[317])))
	aO = Fn10028(m, b+4, b+160, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[318]))) = aO
	if aO == 0 {
		goto a
	}
	C = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[155])))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[322])))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[323])))
	aP = Fn10028(m, b, b+160, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[324]))) = aP
	if aP == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		T = 0
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	V = 0
	if aR == V {
		aU = V
		goto c
	}
	T = V
b:
	m.G0 = b + 208
	return T
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = aU
	goto b
a:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		T = X
		goto b
	}
	W = -1
	aT = aS + W
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		T = W
		goto b
	}
	aU = W
	goto c
}
func Fn10169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d7, b, by, d8, at, bz, aT, bA, aU, bB, d9, ea, aV, bC, aW, bD int32
	var au, eb, ec, ed, ee, ef, bE, aX, aY, bF, eg, bG, bH, aZ, O, P int32
	var eh, ei, ej, ek, bI, el, bJ, e, w, em, bK, en, eo, t, bL, h int32
	var bM, ep, eq, a0, av, bN, a1, bO, bP, bQ, bR, bS, er, bT, es, bU int32
	var et, eu, n, bV, bW, S, bX, ev, ew, r, bY, bZ, b0, b1, b2, b3 int32
	var b4, ex, a2, ey, T, b5, b6, ez, eA, eB, b7, c, U, eC, b8, eD int32
	var eE, a3, b9, eF, a4, ca, a5, x, eG, eH, eI, eJ, eK, aw, cb, cc int32
	var eL, cd, eM, ax, a6, ce, cf, cg, ch, ci, V, cj, a7, a8, a9, eN int32
	var eO, ba, ck, eP, bb, cl, eQ, bc, cm, bd, y, eR, eS, eT, eU, eV int32
	var ay, cn, co, eW, eX, eY, eZ, e0, cp, e1, e2, e3, e4, e5, cq, e6 int32
	var e7, e8, e9, z, fa, fb, fc, fd, fe, az, cr, cs, be, bf, B, ct int32
	var ff, fg, bg, d, cu, cv, fh, cw, fi, cx, fj, fk, o, cy, cz, W int32
	var cA, fl, fm, Q, cB, cC, cD, cE, cF, cG, aA, cH, cI, cJ, cK, f int32
	var fn, fo, fp, fq, cL, cM, D, cN, fr, fs, cO, cP, cQ, aB, ft, cR int32
	var cS, cT, cU, bh, s, aC, p, A, fu, fv, cV, fw, bi, cW, bj, cX int32
	var cY, bk, bl, cZ, c0, fx, fy, fz, c1, c2, c3, c4, bm, g, aD, c5 int32
	var c6, fA, c7, fB, c8, fC, fD, u, bn, fE, c9, fF, da, fG, fH, E int32
	var fI, fJ, q, db, dc, bo, fK, dd, de, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, aE, fW, aF, bp, df, v, dg, fX, fY, fZ, dh, C int32
	var di, dj, f0, f1, f2, dk, dl, dm, R, dn, do, dp, dq, f3, bq, br int32
	var dr, X, Y, Z, F, ds, dt, du, dv, aG, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, bs, bt, bu, bv, aH, bw, bx int32
	var dL, dM, aa, ab, ac, ad, ae, af, dN, dO, ag, G, ah, ai, aj, ak int32
	var al, dP, dQ, aI, aJ, aK, aL, aM, aN, dR, dS, H, I, J, K, L int32
	var dT, dU, i, j, k, l, dV, N, am, an, dW, dX, aO, dY, dZ, aP int32
	var d0, d1, ao, aQ, f4, f5, f6, aR, d2, d3, aS, d4, d5, d6, ap, aq int32
	var f7 int64
	var f8, f9, ar, as float64
	_, _ = ed, f6
	d7 = m.G0
	b = d7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	by = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d8
	f7 = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f7
	if l3 == 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto g
	}
	if at == 0 {
		goto E
	}
	bz = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto F
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 17251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27538
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, au+124398, b)
	a = m.M
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS == 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d4 {
		goto n
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d5
	if d5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
n:
	d6 = m.G1
	Fn10027(m, d6+17207, 166, d6+1596)
	a = m.M
	ap = b
	aq = 0
i:
	m.G0 = ap + 96
	return aq
g:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR == 0 {
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d2 {
		goto h
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d3
	if d3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 17251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 27538
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, aQ+124398, b+32)
	a = m.M
	goto g
as:
	ao = O + 2
	goto f
at:
	ao = O + 3
	goto f
j:
	el = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[327])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	em = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bK == 0 {
		goto au
	}
	en = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, w, bJ)
	a = m.M
	t = en
av:
	bL = 167
	h = 0
	if t != 0 {
		goto aw
	}
	i = b
	j = 0
	k = bL
	l = h
b:
	dV = m.G1
	Fn10027(m, dV+17207, k, dV+1596)
	a = m.M
	N = i
	am = j
	an = l
ax:
	if am == 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dW {
		goto o
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dX
	if dX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	aO = *(*int32)(unsafe.Add(a, uint32(N)+64))
	if aO == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dZ
	if dZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(N)+68))
	if aP == 0 {
		ap = N
		aq = an
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d0 {
		ap = N
		aq = an
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d1
	if d1 != 0 {
		ap = N
		aq = an
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ap = N
	aq = an
	goto i
G:
	bE = (2 - l2) & 3
	if bE == 0 {
		aZ = l2
		goto ay
	}
	aX = l2
	aY = b + 64 + l2<<2
	bF = bE
az:
	eg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eg == 0 {
		ao = aX
		goto f
	}
	bG = aX + 1
	bH = bF + -1
	if bH != 0 {
		aX = bG
		aY = aY + 4
		bF = bH
		goto az
	}
	aZ = bG
ay:
	if uint32(l2+1) < 3 {
		goto j
	}
	O = aZ
	P = b + 64 + aZ<<2
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	if eh == 0 {
		ao = O
		goto f
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if ei != 0 {
		goto aB
	}
	ao = O + 1
	goto f
ap:
	ee = m.G1
	ef = Fn10147(m, l3, bz, b+72, b+64, l2, at, ee+17251)
	a = m.M
	if ef < 0 {
		goto g
	}
	goto G
E:
	if l2 != 2 {
		goto ar
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto j
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	d9 = m.G1
	ea = Fn10147(m, l3, bz, b+72, b+64, l2, at, d9+17251)
	a = m.M
	if ea < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto G
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bA + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto F
aB:
	ej = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if ej == 0 {
		goto as
	}
	ek = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if ek == 0 {
		goto at
	}
	bI = O + 4
	if bI != 2 {
		O = bI
		P = P + 16
		goto aA
	}
	goto j
au:
	eo = m.Env.PyObject_GetAttr(m, w, bJ)
	a = m.M
	t = eo
	goto av
aw:
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	a0 = 0
	av = m.Env.PyObject_VectorcallMethod(m, eq, b+72, int32(-2147483646), a0)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto q
	}
	a1 = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		bP = a1
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO
aH:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if av == 0 {
		i = b
		j = a0
		k = bL
		l = h
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bR {
		goto H
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bS
	if bS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
H:
	er = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[262])))
	es = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if bU == 0 {
		goto aI
	}
	et = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, w, bT)
	a = m.M
	n = et
aJ:
	if n != 0 {
		goto aK
	}
	i = b
	j = a0
	k = 168
	l = h
	goto b
aI:
	eu = m.Env.PyObject_GetAttr(m, w, bT)
	a = m.M
	n = eu
	goto aJ
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bV + 1
aL:
	bW = 0
	S = m.Env.PyList_New(m, bW)
	a = m.M
	if S != 0 {
		goto aM
	}
	bX = 0
	aa = bW
	ab = n
	ac = n
	ad = bX
	ae = 168
	af = bX
I:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dN {
		ag = aa
		G = ab
		ah = b
		ai = ad
		aj = ae
		ak = h
		al = af
		goto r
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dO
	if dO != 0 {
		ag = aa
		G = ab
		ah = b
		ai = ad
		aj = ae
		ak = h
		al = af
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ag = aa
	G = ab
	ah = b
	ai = ad
	aj = ae
	ak = h
	al = af
r:
	if G == 0 {
		goto s
	}
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dP {
		goto s
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ
	if dQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if al == 0 {
		H = ag
		I = ah
		J = ai
		K = aj
		L = ak
		goto t
	}
	aI = ag
	aJ = ah
	aK = ai
	aL = aj
	aM = ak
	aN = al
aN:
	dR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dR {
		H = aI
		I = aJ
		J = aK
		K = aL
		L = aM
		goto t
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dS
	if dS != 0 {
		H = aI
		I = aJ
		J = aK
		K = aL
		L = aM
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	H = aI
	I = aJ
	J = aK
	K = aL
	L = aM
t:
	if H == 0 {
		i = I
		j = J
		k = K
		l = L
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dT {
		i = I
		j = J
		k = K
		l = L
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dU
	if dU != 0 {
		i = I
		j = J
		k = K
		l = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = I
	j = J
	k = K
	l = L
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	r = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if r == 0 {
		i = b
		j = 0
		k = 168
		l = h
		goto b
	}
	b4 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[330])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[331])))
	ey = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ex, a2, ey)
	a = m.M
	if T == 0 {
		goto aO
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		c = T
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b5 + 1
	c = T
M:
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eC = m.G10
	if U != eC {
		goto aP
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G10
	if b8 != eD {
		goto aQ
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(f8, f9) != 0 {
		goto c
	}
	d = 1
a:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d != 0 {
		goto aR
	}
	f = r
u:
	fn = m.G18
	if f == fn {
		goto O
	}
	fo = m.G17
	if f == fo {
		goto O
	}
	fp = m.G5
	if f != fp {
		goto aS
	}
O:
	fq = m.G18
	cM = base.B2i32(f == fq)
aT:
	if cM == 0 {
		goto aU
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto aV
	}
	i = b
	j = f
	k = 172
	l = h
	goto b
aO:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto P
	}
	ez = m.G22
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, b6, eA)
	a = m.M
	if eB != 0 {
		goto aW
	}
	i = b
	j = r
	k = 169
	l = h
	goto b
P:
	b7 = Fn10030(m, a2)
	a = m.M
	if b7 != 0 {
		c = b7
		goto M
	}
	i = b
	j = r
	k = 169
	l = h
	goto b
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
Q:
	dL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dL {
		goto R
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dM
	if dM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if bu == 0 {
		ag = bs
		G = bt
		ah = b
		ai = bv
		aj = bw
		ak = h
		al = bx
		goto r
	}
	aa = bs
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
	goto I
S:
	bs = 0
	bt = dF
	bu = dG
	bv = dH
	aH = dI
	bw = dJ
	bx = dK
	goto Q
T:
	dE = 0
	dF = dE
	dG = dB
	dH = r
	dI = dC
	dJ = dD
	dK = dE
	goto S
U:
	dB = 0
	dC = dz
	dD = dA
	goto T
v:
	dz = c
	dA = 169
	goto U
w:
	d = base.B2i32(bg != 0)
	goto a
c:
	d = 0
	goto a
aX:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = ff - fg
	goto w
d:
	ct = 0
	if ct <= B {
		d = B
		goto a
	}
	dB = ct
	dC = c
	dD = 169
	goto T
x:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	B = be
	goto d
e:
	z = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if z == 0 {
		goto v
	}
	fa = m.G18
	if z == fa {
		goto V
	}
	fb = m.G17
	if z == fb {
		goto V
	}
	fc = m.G5
	if z != fc {
		goto aY
	}
V:
	fd = m.G18
	az = base.B2i32(z == fd)
aZ:
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cr {
		B = az
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cs
	if cs != 0 {
		B = az
		goto d
	}
	be = az
	bf = z
	goto x
aP:
	eL = m.G26
	if U != eL {
		goto a0
	}
	if e == c {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = m.G26
	if cd != eM {
		goto a1
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax != a6 {
		goto a2
	}
	V = int32(uint32(ax) >> 3)
a3:
	if V != 0 {
		goto a4
	}
	d = 0
	goto a
aQ:
	eE = m.G26
	if b8 != eE {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a3) {
		goto a5
	}
	b9 = 1
	eF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(ar, base.F64_convert_i32_s(eF*(b9-a3&3))) != 0 {
		goto c
	}
	d = b9
	goto a
a5:
	a4 = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ar)<<1) {
		d = a4
		goto a
	}
	ca = a3 & 3
	if base.F64_ge(ar, float64(0)) == 0 {
		goto a6
	}
	a5 = 1
	if uint32(a5) < uint32(ca) {
		d = a5
		goto a
	}
	if base.F64_lt(ar, float64(1.073741824e+09)) != 0 {
		d = a5
		goto a
	}
a7:
	x = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if x == 0 {
		goto v
	}
	eG = m.G18
	if x == eG {
		goto W
	}
	eH = m.G17
	if x == eH {
		goto W
	}
	eI = m.G5
	if x != eI {
		goto a8
	}
W:
	eJ = m.G18
	aw = base.B2i32(x == eJ)
a9:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		B = aw
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc == 0 {
		be = aw
		bf = x
		goto x
	}
	B = aw
	goto d
a6:
	if ca == 0 {
		d = a4
		goto a
	}
	if base.F64_gt(ar, float64(-1.073741824e+09)) != 0 {
		d = a4
		goto a
	}
	goto a7
a8:
	eK = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aw = eK
	goto a9
a0:
	eW = m.G27
	if U != eW {
		goto ba
	}
	if e == c {
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = m.G27
	if eX != eY {
		goto e
	}
	eZ = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	d = base.B2i32(eZ == 0)
	goto a
a1:
	eP = m.G10
	if cd != eP {
		goto e
	}
	as = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(bb) {
		goto bb
	}
	cl = 1
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ne(as, base.F64_convert_i32_s(eQ*(cl-bb&3))) != 0 {
		d = cl
		goto a
	}
	goto c
a2:
	ce = 3
	cf = ax & ce
	if cf != a6&ce {
		d = 1
		goto a
	}
	cg = 1
	ch = 3
	ci = int32(uint32(ax) >> (uint(ch) % 32))
	if base.B2i32(ci-int32(uint32(a6)>>(uint(ch)%32)) != 0)&base.B2i32(cf != cg) != 0 {
		d = cg
		goto a
	}
	V = ci
	goto a3
a4:
	if V == 1 {
		goto aX
	}
	cj = V<<2 + 8
	a7 = e + cj
	a8 = c + cj
	a9 = V
bc:
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	eO = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = eN - eO
	if uint32(a9) < 2 {
		bg = ba
		goto w
	}
	ck = -4
	if ba == 0 {
		a7 = a7 + ck
		a8 = a8 + ck
		a9 = a9 + -1
		goto bc
	}
	bg = ba
	goto w
bb:
	bc = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(as)<<1) {
		d = bc
		goto a
	}
	cm = bb & 3
	if base.F64_ge(as, float64(0)) == 0 {
		goto bd
	}
	bd = 1
	if uint32(bd) < uint32(cm) {
		d = bd
		goto a
	}
	if base.F64_lt(as, float64(1.073741824e+09)) != 0 {
		d = bd
		goto a
	}
be:
	y = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if y == 0 {
		goto v
	}
	eR = m.G18
	if y == eR {
		goto X
	}
	eS = m.G17
	if y == eS {
		goto X
	}
	eT = m.G5
	if y != eT {
		goto bf
	}
X:
	eU = m.G18
	ay = base.B2i32(y == eU)
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		B = ay
		goto d
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co == 0 {
		be = ay
		bf = y
		goto x
	}
	B = ay
	goto d
bd:
	if cm == 0 {
		d = bc
		goto a
	}
	if base.F64_gt(as, float64(-1.073741824e+09)) != 0 {
		d = bc
		goto a
	}
	goto be
bf:
	eV = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	ay = eV
	goto bg
ba:
	e0 = m.G31
	if U != e0 {
		goto bh
	}
	if e == c {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G31
	if cp != e1 {
		goto bi
	}
	e2 = Fn10170(m, e, c)
	a = m.M
	d = e2
	goto a
bh:
	e5 = m.G32
	if U != e5 {
		goto e
	}
	if e == c {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e6 = m.G32
	if cq != e6 {
		goto bj
	}
	e7 = Fn10172(m, e, c)
	a = m.M
	d = e7
	goto a
bi:
	e3 = m.G32
	if cp != e3 {
		goto e
	}
	e4 = Fn10171(m, e, c)
	a = m.M
	d = e4
	goto a
bj:
	e8 = m.G31
	if cq != e8 {
		goto e
	}
	e9 = Fn10173(m, e, c)
	a = m.M
	d = e9
	goto a
aY:
	fe = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	az = fe
	goto aZ
aR:
	fh = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[262])))
	fi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cx == 0 {
		goto bk
	}
	fj = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, w, cw)
	a = m.M
	o = fj
bl:
	if o != 0 {
		goto bm
	}
	i = b
	j = r
	k = 170
	l = h
	goto b
bk:
	fk = m.Env.PyObject_GetAttr(m, w, cw)
	a = m.M
	o = fk
	goto bl
bm:
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cy + 1
bn:
	cz = 0
	W = m.Env.PyList_New(m, cz)
	a = m.M
	if W == 0 {
		aa = cz
		ab = 0
		ac = o
		ad = r
		ae = 170
		af = o
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	cA = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Q = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483645), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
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
	if Q == 0 {
		i = b
		j = r
		k = 170
		l = h
		goto b
	}
	aA = Fn10167(m, r, Q, 1)
	a = m.M
	if aA == 0 {
		dz = Q
		dA = 170
		goto U
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cJ {
		f = aA
		goto u
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cK
	if cK != 0 {
		f = aA
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = aA
	goto u
aS:
	cL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cL {
		cM = cL
		goto aT
	}
	i = b
	j = f
	k = 171
	l = h
	goto b
ac:
	dF = 0
	dG = dw
	dH = f
	dI = dx
	dJ = dy
	dK = D
	goto S
k:
	N = b
	am = f
	an = aG
	goto ax
y:
	p = 0
	A = bh
z:
	if aC != 0 {
		goto bo
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fv = m.G14
	cV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fu != fv {
		goto bp
	}
	if cV <= A {
		goto l
	}
	fw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fw+A<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cW < 1073741824 {
		cY = cW
		bk = bi
		goto ad
	}
	bl = bi
ae:
	g = bl
	aD = A + 1
bq:
	if p == 0 {
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto A
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	fA = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[227])))
	fB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if c8 == 0 {
		goto br
	}
	fC = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, g, c7)
	a = m.M
	u = fC
bs:
	bn = 0
	if u == bn {
		bq = bn
		br = g
		goto B
	}
	fE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[227])))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if da == 0 {
		goto bt
	}
	fG = m.T0[da].(func(*base.Module, int32, int32) int32)(m, g, c9)
	a = m.M
	E = fG
bu:
	if E != 0 {
		goto bv
	}
	X = 0
	Y = u
	Z = bn
	F = g
m:
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	bs = X
	bt = Y
	bu = Z
	bv = f
	aH = s
	bw = 172
	bx = D
	goto Q
aU:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		aG = cS
		goto k
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	aG = cU
	goto k
aV:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = m.G14
	if cN == fr {
		goto bw
	}
	fs = m.G13
	if cN != fs {
		goto bx
	}
bw:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		bh = cO
		s = f
		aC = cO
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
	cQ = 0
	bh = cQ
	s = f
	aC = cQ
	goto y
bx:
	aB = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aB == 0 {
		aI = 0
		aJ = b
		aK = f
		aL = 172
		aM = h
		aN = D
		goto aN
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	if cR != 0 {
		bh = -1
		s = aB
		aC = cR
		goto y
	}
	dw = 0
	dx = aB
	dy = 172
	goto ac
by:
	du = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < du {
		p = g
		A = aD
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dv
	if dv != 0 {
		p = g
		A = aD
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = g
	A = aD
	goto z
B:
	dr = 0
	X = dr
	Y = dr
	Z = bq
	F = br
	goto m
C:
	aG = D
	goto k
bz:
	bm = 0
	if p == bm {
		goto bA
	}
	bq = bm
	br = p
	goto B
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	if p == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aG = D
	goto k
bo:
	cZ = m.T0[aC].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if cZ != 0 {
		g = cZ
		aD = A
		goto bq
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto l
	}
	fx = m.G25
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn10051(m, c0, fy)
	a = m.M
	if fz == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
	bl = bk
	goto ae
bp:
	if cV <= A {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(s+16+A<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cX {
		bl = bj
		goto ae
	}
	cY = cX
	bk = bj
	goto ad
bA:
	dw = bm
	dx = s
	dy = 172
	goto ac
br:
	fD = m.Env.PyObject_GetAttr(m, g, c7)
	a = m.M
	u = fD
	goto bs
bt:
	fH = m.Env.PyObject_GetAttr(m, g, c9)
	a = m.M
	E = fH
	goto bu
bv:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	q = Fn10026(m, fJ, b+92, -2147483647)
	a = m.M
	if q == 0 {
		X = 0
		Y = u
		Z = E
		F = g
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < db {
		goto ah
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dc
	if dc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fK = m.G27
	if bo != fK {
		goto bB
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if dd <= 1073741823 {
		goto bC
	}
	v = q
D:
	dg = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	C = Fn10166(m, b+72, 3, fZ+18, dh<<25>>31+int32(uint32(dh)>>2)&7)
	a = m.M
	if C != 0 {
		goto bD
	}
	X = 0
	Y = u
	Z = v
	F = g
	goto m
ai:
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto aj
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	if do != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto ak
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	f3 = m.Env.PyDict_SetItem(m, D, R, g)
	a = m.M
	if f3 == 0 {
		goto by
	}
	bq = R
	br = g
	goto B
al:
	X = dm
	Y = u
	Z = 0
	F = g
	goto m
am:
	if 1073741823 < bp {
		v = aF
		goto D
	}
	df = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		v = aF
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = aF
	goto D
bB:
	fL = m.G26
	if bo != fL {
		goto bE
	}
	fM = m.G26
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+44))
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aE = fO
an:
	if aE == 0 {
		dm = q
		goto al
	}
	fW = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = aE
	bp = fW
	goto am
bC:
	de = dd + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	aF = q
	bp = de
	goto am
bE:
	fP = m.G10
	if bo == fP {
		fQ = m.G10
		fR = *(*int32)(unsafe.Add(a, uint32(fQ)+44))
		fS = m.T0[fR].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		aE = fS
		goto an
	}
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[336])))
	fV = m.Env.PyObject_Format(m, q, fU)
	a = m.M
	aE = fV
	goto an
bD:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[337])))
	f2 = m.Env.PyObject_GetOptionalAttr(m, u, f1, b+88)
	a = m.M
	if f2 != 0 {
		goto bF
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dk + 1
bG:
	R = C
	goto ai
bF:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dl != 0 {
		R = dl
		goto ai
	}
	dm = C
	goto al
}
func Fn11674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ex, b, aA, ey, aB, bR, bm, bS, bn, ez, eA, bo, eB, eC, eD, eE int32
	var aC, eF, eG, eH, bp, eI, eJ, eK, aD, eL, eM, eN, aE, i, h, bT int32
	var A, bU, bV, g, bW, eO, eP, B, bX, eQ, eR, d, G, bY, bZ, b0 int32
	var eS, eT, bq, e, b1, b2, b3, eU, eV, b4, b5, aF, b6, eW, b7, br int32
	var b8, b9, H, eX, eY, eZ, e0, ca, cb, cc, e1, e2, e3, aG, cd, bs int32
	var ce, bt, cf, cg, I, J, ch, ci, j, cj, ck, e4, bu, q, K, cl int32
	var e5, e6, cm, cn, co, cp, cq, cr, f, c, cs, ct, cu, e7, bv, e8 int32
	var L, cv, cw, e9, fa, fb, cx, n, cy, fc, bw, fd, N, cz, cA, cB int32
	var fe, ff, fg, bx, fh, O, by, cC, fi, cD, fj, cE, cF, fk, cG, fl int32
	var cH, fm, fn, cI, cJ, cK, cL, fo, bz, fp, P, cM, cN, cO, fq, fr int32
	var fs, bA, ft, Q, bB, cP, fu, cQ, fv, cR, fw, cS, cT, cU, cV, cW int32
	var cX, k, l, cY, fx, cZ, fy, c0, fz, fA, C, bC, fB, fC, R, S int32
	var c1, c2, bD, bE, c3, c4, o, r, aH, aI, c5, D, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, fD, df, fE, dg, fF, fG, p, fH, dh, fI, di int32
	var fJ, fK, s, fL, fM, bF, bG, dj, dk, dl, dm, E, dn, do, t, fN int32
	var u, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, aJ, dB, dC int32
	var dD, dE, dF, dG, dH, fO, dI, dJ, fP, fQ, fR, aK, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, T, U, V, W, X, Y, Z, aa, ab, dK, dL int32
	var ac, ad, ae, af, ag, ah, ai, aj, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var dM, dN, ak, al, am, an, ao, ap, aq, aT, aU, aV, aW, aX, aY, aZ int32
	var dO, dP, a0, a1, a2, a3, a4, v, dQ, dR, dS, ar, w, dT, dU, dV int32
	var a5, a6, a7, a8, a9, dW, as, at, au, x, y, dX, dY, dZ, d0, d1 int32
	var d2, av, aw, ax, d3, d4, F, z, d5, d6, ba, d7, d8, bb, d9, ea int32
	var bc, eb, ec, bd, ed, ee, be, ef, eg, bf, eh, ei, ay, ej, fS, fT int32
	var fU, fV, fW, bg, ek, el, bh, em, en, bi, eo, ep, bj, eq, er, bk int32
	var es, et, bl, eu, ev, ew, az int32
	var bQ, fX, fY, fZ int64
	_, _, _, _, _, _, _ = eE, eH, eN, e0, e3, fR, fW
	ex = m.G0
	b = ex - 224
	m.G0 = b
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bQ
	aA = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ey
	fX = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	if l3 == 0 {
		goto G
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto a
	}
	if aB == 0 {
		goto G
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 43373
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC + 124857
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aC+124398, b+16)
	a = m.M
c:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bh == 0 {
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < em {
		goto j
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = en
	if en != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bi == 0 {
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ep
	if ep != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bj == 0 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eq {
		goto l
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = er
	if er != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bk == 0 {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bl == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
n:
	ew = m.G1
	Fn11507(m, ew+43343, 483, ew+2541)
	a = m.M
	az = 0
d:
	m.G0 = b + 224
	return az
a:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bg == 0 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ek {
		goto c
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = el
	if el != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto c
H:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aE != 0 {
		goto aw
	}
	ay = b + 176 | 4
e:
	ej = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ay)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ej + 43373
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT
	fU = m.G15
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, ej+109593, b+48)
	a = m.M
	goto a
at:
	bp = 0
	eI = m.G1
	eJ = Fn11625(m, l3, bR, b+176, bp, b+144, l2, aB, eI+43373, bp)
	a = m.M
	if eJ < bp {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eK != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD + 43373
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD + 124857
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aD+124398, b+112)
	a = m.M
	goto a
G:
	if l2 != 1 {
		goto av
	}
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 43373
	eB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, bo+109593, b)
	a = m.M
	goto a
au:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = 0
	ez = m.G1
	eA = Fn11625(m, l3, bR, b+176, bn, b+144, l2, aB, ez+43373, bn)
	a = m.M
	if eA < bn {
		goto a
	}
	goto H
aw:
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if i == 0 {
		ay = b + 176 | 8
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h == 0 {
		ay = b + 176 | 12
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bT == 0 {
		ay = b + 192
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if A == 0 {
		ay = b + 196
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
ay:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
az:
	g = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bW = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[344])))
	B = Fn11491(m, eP, b+176, 1)
	a = m.M
	if B != 0 {
		goto aA
	}
	bX = m.G1
	Fn11507(m, bX+43343, 493, bX+2541)
	a = m.M
	av = i
	aw = h
	ax = 0
I:
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		F = aw
		z = ax
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		F = aw
		z = ax
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	F = aw
	z = ax
o:
	d5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d6
	if d6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ba == 0 {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d7 {
		goto p
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = d8
	if d8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
p:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bb == 0 {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < d9 {
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ea
	if ea != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bc == 0 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bd == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ed {
		goto s
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	if ee != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if be == 0 {
		goto t
	}
	ef = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ef {
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eg
	if eg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
t:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bf == 0 {
		az = z
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eh {
		az = z
		goto d
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ei
	if ei != 0 {
		az = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	az = z
	goto d
aA:
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[343])))
	d = Fn11492(m, B, eR)
	a = m.M
	if d != 0 {
		goto aB
	}
	ar = 493
	w = B
f:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto K
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	dV = m.G1
	Fn11507(m, dV+43343, ar, dV+2541)
	a = m.M
	a5 = 0
	if d != 0 {
		as = i
		at = h
		au = a5
		x = a5
		y = a5
		goto g
	}
	av = i
	aw = h
	ax = a5
	goto I
g:
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if x == 0 {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto u
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto v
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if as == 0 {
		F = at
		z = au
		goto o
	}
	av = as
	aw = at
	ax = au
	goto I
h:
	dW = m.G1
	Fn11507(m, dW+43343, a6, dW+2541)
	a = m.M
	as = a7
	at = h
	au = 0
	x = a8
	y = a9
	goto g
aB:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	if G == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b0 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	bq = 0
	e = m.Env.PyObject_VectorcallMethod(m, eT, b+176, int32(-2147483643), bq)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if e == 0 {
		a6 = 495
		a7 = i
		a8 = 0
		a9 = bq
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eU = m.G13
	if b3 == eU {
		goto aD
	}
	eV = m.G14
	if b3 != eV {
		goto aE
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 != 2 {
		H = b4
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b6 {
		b7 = b5
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = eW
aF:
	br = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if b8 <= 1073741823 {
		bt = br
		cf = aF
		cg = b8
		goto P
	}
	I = br
	J = aF
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		f = I
		c = J
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci == 0 {
		cp = e
		cq = I
		cr = J
		goto R
	}
	f = I
	c = J
i:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto S
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cu = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[346])))
	bv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[347])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bv, e8)
	a = m.M
	if L == 0 {
		goto aG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cv {
		n = L
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cv + 1
	n = L
T:
	cy = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[346])))
	bw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[348])))
	fd = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bw, fd)
	a = m.M
	if N == 0 {
		goto aH
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if cz < 1073741824 {
		goto aI
	}
	if f == N {
		goto x
	}
U:
	cL = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[346])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[347])))
	fp = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bz, fp)
	a = m.M
	if P == 0 {
		goto aJ
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if cM < 1073741824 {
		goto aK
	}
	if f != P {
		goto y
	}
V:
	k = f
	l = n
b:
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cY + 1
aL:
	fx = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[349])))
	fy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if c0 == 0 {
		goto aM
	}
	fz = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, A, cZ)
	a = m.M
	C = fz
aN:
	if C != 0 {
		goto aO
	}
	bC = 0
	T = k
	U = h
	V = bC
	W = 502
	X = c
	Y = l
	Z = bC
	aa = bC
	ab = d
W:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dK {
		ac = T
		ad = U
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		aj = aa
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dL
	if dL != 0 {
		ac = T
		ad = U
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		aj = aa
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = T
	ad = U
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
	aj = aa
z:
	if ae == 0 {
		ak = ac
		al = ad
		am = af
		an = ag
		ao = ah
		ap = ai
		aq = aj
		goto A
	}
	aL = ac
	aM = ad
	aN = ae
	aO = af
	aP = ag
	aQ = ah
	aR = ai
	aS = aj
aP:
	dM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dM {
		ak = aL
		al = aM
		am = aO
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dN
	if dN != 0 {
		ak = aL
		al = aM
		am = aO
		an = aP
		ao = aQ
		ap = aR
		aq = aS
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ak = aL
	al = aM
	am = aO
	an = aP
	ao = aQ
	ap = aR
	aq = aS
A:
	if aq == 0 {
		a0 = ak
		a1 = al
		a2 = am
		a3 = an
		a4 = ao
		v = ap
		goto B
	}
	aT = ak
	aU = al
	aV = am
	aW = an
	aX = ao
	aY = ap
	aZ = aq
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dO {
		a0 = aT
		a1 = aU
		a2 = aV
		a3 = aW
		a4 = aX
		v = aY
		goto B
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dP
	if dP != 0 {
		a0 = aT
		a1 = aU
		a2 = aV
		a3 = aW
		a4 = aX
		v = aY
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	v = aY
B:
	if v == 0 {
		goto C
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dQ {
		goto C
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dR
	if dR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	dS = m.G1
	Fn11507(m, dS+43343, a2, dS+2541)
	a = m.M
	as = a0
	at = a1
	au = 0
	x = a3
	y = a4
	goto g
X:
	if bP == 0 {
		ac = bH
		ad = bI
		ae = bJ
		af = bK
		ag = bL
		ah = bM
		ai = bN
		aj = bO
		goto z
	}
	T = bH
	U = bI
	V = bJ
	W = bK
	X = bL
	Y = bM
	Z = bN
	aa = bO
	ab = bP
	goto W
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto Z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	fO = Fn11646(m)
	a = m.M
	if fO != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dF
	dI = m.G1
	if q != 0 {
		goto aS
	}
	dJ = 27538
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dI + dJ
	fP = m.G9
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, dI+52812, b+96)
	a = m.M
aR:
	aK = 0
	bH = i
	bI = h
	bJ = aK
	bK = 495
	bL = 0
	bM = aK
	bN = aK
	bO = aK
	bP = q
	goto X
R:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	f = cq
	c = cr
	goto i
aE:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aU
	}
	ar = 495
	w = e
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cg + 1
	I = bt
	J = cf
	goto Q
aV:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cd {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cd + 1
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741824 <= ce {
		I = bs
		J = aG
		goto Q
	}
	bt = bs
	cf = aG
	cg = ce
	goto P
O:
	if H < 3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	eX = m.G1
	eY = m.G9
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, eX+124482, b+64)
	a = m.M
	ar = 495
	w = e
	goto f
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b9 == 2 {
		goto aV
	}
	H = b9
	goto O
aX:
	ca = 495
	if H < 0 {
		ar = ca
		w = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	cb = m.G1
	if H == 1 {
		goto aY
	}
	cc = 27538
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cb + cc
	e1 = m.G9
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, cb+52812, b+80)
	a = m.M
	ar = ca
	w = e
	goto f
aY:
	cc = 124857
	goto aZ
aU:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(e4)+112))
	q = m.T0[bu].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		dF = 0
		goto Y
	}
	K = m.T0[bu].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if K == 0 {
		dF = 1
		goto Y
	}
	cl = 0
	e5 = m.T0[bu].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	e6 = Fn11644(m, e5)
	a = m.M
	if !(cl <= e6) {
		cm = 0
		T = i
		U = h
		V = K
		W = 495
		X = cm
		Y = cm
		Z = cl
		aa = j
		ab = q
		goto W
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cn {
		f = K
		c = q
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = co
	if co != 0 {
		f = K
		c = q
		goto i
	}
	cp = j
	cq = K
	cr = q
	goto R
ab:
	a6 = 496
	a7 = f
	a8 = c
	a9 = bq
	goto h
aG:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto a0
	}
	e9 = m.G22
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cw, fa)
	a = m.M
	if fb == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	cx = Fn11510(m, bv)
	a = m.M
	if cx == 0 {
		goto ab
	}
	n = cx
	goto T
ac:
	a6 = cX
	a7 = f
	a8 = c
	a9 = n
	goto h
ad:
	cX = 500
	goto ac
ae:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	k = cU
	l = cW
	goto b
af:
	cX = 497
	goto ac
x:
	fi = m.G18
	cD = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cD {
		goto a1
	}
	fj = m.G18
	*(*int32)(unsafe.Add(a, uint32(fj))) = cD + 1
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	fk = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < cG {
		goto a2
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = cG + 1
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	fm = m.G5
	fn = m.G18
	if 1073741823 < cH {
		k = fm
		l = fn
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	cJ = m.G5
	cK = m.G18
	if cI == 0 {
		cU = cJ
		cV = f
		cW = cK
		goto ae
	}
	k = cJ
	l = cK
	goto b
ah:
	if 1073741823 < by {
		goto ai
	}
	cC = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cC
	if cC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	if f != O {
		goto U
	}
	goto x
aH:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto a3
	}
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cB, ff)
	a = m.M
	if fg == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bx = Fn11510(m, bw)
	a = m.M
	if bx == 0 {
		goto af
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bx)))
	O = bx
	by = fh
	goto ah
aI:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	O = N
	by = cA
	goto ah
ai:
	if f != O {
		goto U
	}
	goto x
y:
	fu = m.G17
	cQ = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < cQ {
		goto a4
	}
	fv = m.G17
	*(*int32)(unsafe.Add(a, uint32(fv))) = cQ + 1
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	fw = m.G17
	if cR <= 1073741823 {
		goto a5
	}
	k = f
	l = fw
	goto b
aj:
	if 1073741823 < bB {
		goto ak
	}
	cP = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	if f == Q {
		goto V
	}
	goto y
aJ:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto a6
	}
	fq = m.G22
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, cO, fr)
	a = m.M
	if fs == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	bA = Fn11510(m, bz)
	a = m.M
	if bA == 0 {
		goto ad
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bA)))
	Q = bA
	bB = ft
	goto aj
aK:
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	Q = P
	bB = cN
	goto aj
ak:
	if f == Q {
		goto V
	}
	goto y
a5:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	cT = m.G17
	if cS != 0 {
		k = f
		l = cT
		goto b
	}
	cU = f
	cV = n
	cW = cT
	goto ae
aM:
	fA = m.Env.PyObject_GetAttr(m, A, cZ)
	a = m.M
	C = fA
	goto aN
aO:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fC = m.G12
	if fB == fC {
		goto a7
	}
	o = 0
	r = d
	aH = -2147483644
	aI = b + 176 | 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	c5 = 0
	D = Fn11494(m, r, aI, aH, c5)
	a = m.M
	if o == c5 {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto E
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto al
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	da = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	if D != 0 {
		goto a8
	}
	a6 = 502
	a7 = k
	a8 = c
	a9 = l
	goto h
a7:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c1 + 1
a9:
	c2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = c2 + 1
ba:
	bD = 5
	bE = b + 176
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		o = S
		r = R
		aH = bD
		aI = bE
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		o = S
		r = R
		aH = bD
		aI = bE
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = S
	r = R
	aH = bD
	aI = bE
	goto D
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dc {
		goto an
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dd
	if dd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	de = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < de {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = de + 1
bb:
	fD = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[350])))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if dg == 0 {
		goto bc
	}
	fF = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	p = fF
bd:
	if p != 0 {
		goto be
	}
	aT = k
	aU = D
	aV = 507
	aW = c
	aX = l
	aY = 0
	aZ = g
	goto aQ
bc:
	fG = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	p = fG
	goto bd
be:
	fH = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[351])))
	fI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if di == 0 {
		goto bf
	}
	fJ = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	s = fJ
bg:
	if s != 0 {
		goto bh
	}
	aL = k
	aM = D
	aN = p
	aO = 510
	aP = c
	aQ = l
	aR = 0
	aS = g
	goto aP
bf:
	fK = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	s = fK
	goto bg
bh:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fM = m.G12
	if fL == fM {
		goto bi
	}
	E = g
	dn = b + 176 | 4
	do = -2147483648
	t = 0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	fN = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[352])))
	if u != 0 {
		goto bk
	}
	dB = p
	dC = s
	dD = E
	dE = t
bl:
	bH = k
	bI = D
	bJ = dB
	bK = 504
	bL = c
	bM = l
	bN = dC
	bO = dD
	bP = dE
	goto X
bi:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dj {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dj + 1
bm:
	dk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dk + 1
bn:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	E = bF
	dn = b + 176
	do = 1
	t = bG
	goto bj
bo:
	as = k
	at = D
	au = dq
	x = c
	y = l
	goto g
bk:
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dp + 1
bp:
	dq = m.Env.PyObject_Vectorcall(m, E, dn, do, u)
	a = m.M
	if t == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto aq
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto as
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if dq != 0 {
		goto bo
	}
	aJ = 0
	dB = aJ
	dC = aJ
	dD = aJ
	dE = aJ
	goto bl
aS:
	dJ = 124857
	goto aT
}
