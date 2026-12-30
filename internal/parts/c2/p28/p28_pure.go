//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p27"
	"unsafe"
)

func Fn3713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, ew, b, aJ, aK, aL, bf, aM, bg, aN, bh, aO, bi, aP, bj, aQ int32
	var ex, ey, bk, ez, bl, eA, bm, ae, bn, eB, bo, eC, bp, af, bq, eD int32
	var br, eE, bs, ag, eF, aR, eG, aS, ah, bt, bu, ai, bv, bw, bx, aj int32
	var by, aT, aU, aV, aW, bz, aX, bA, eH, bB, eI, bC, aY, eJ, bD, eK int32
	var bE, aZ, eL, bF, eM, bG, R, eN, bH, bI, eO, eP, eQ, S, l, T int32
	var ak, w, bJ, bK, bL, eR, a0, eS, U, bM, bN, eT, eU, eV, bO, a1 int32
	var bP, x, eW, bQ, eX, bR, eY, eZ, o, bS, bT, bU, e0, e1, al, a2 int32
	var bV, bW, bX, bY, E, V, bZ, b0, b1, c, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, e2, ca, e3, cb, cc, e4, e5, p, a3, cd, e6, ce, e7, cf int32
	var e8, e9, q, cg, ch, fa, a4, fb, ci, fc, fd, fe, ff, F, cj, ck int32
	var cl, W, fg, fh, G, cm, cn, am, co, cp, cq, cr, fi, s, cs, fj int32
	var fk, r, ct, cu, cv, cw, cx, cy, fl, cz, cA, y, fm, cB, cC, fn int32
	var fo, cD, e, fp, cE, cF, z, cG, cH, cI, an, fq, cJ, A, fr, ao int32
	var a5, cK, cL, cM, cN, H, X, cO, cP, a6, d, cQ, cR, cS, cT, cU int32
	var cV, cW, Y, fs, a7, B, ft, cX, a8, cY, a9, cZ, fu, ap, j, k int32
	var c0, fv, fw, aq, c1, c2, c3, c4, ar, c5, c6, c7, c8, c9, da, db int32
	var fx, dc, fy, dd, fz, de, I, J, K, L, fA, df, fB, fC, fD, dg int32
	var fE, fF, fG, fH, n, dh, di, dj, dk, fI, fJ, fK, fL, fM, ba, dl int32
	var dm, fN, bb, dn, as, do, dp, dq, dr, Z, at, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, au, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, fO, fP, dN, fQ, fR, fS, fT, N, dO, dP, dQ, dR, fU, fV, bc int32
	var bd, dS, dT, aa, ab, dU, dV, f, g, h, i, av, dW, dX, dY, dZ int32
	var O, P, ac, aw, d0, d1, ax, d2, d3, d4, be, t, u, v, d5, d6 int32
	var C, D, d7, d8, ay, d9, ea, az, eb, ec, aA, ed, ee, aB, ef, eg int32
	var aC, eh, ei, ej, aD, fW, fX, fY, aE, ek, el, aF, em, en, aG, eo int32
	var ep, aH, eq, er, aI, es, et, eu, ad int32
	var ev, fZ, f0, f1 int64
	_, _, _ = eN, eQ, fY
	Q = 0
	ew = m.G0
	b = ew - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ev
	aJ = m.G1
	fZ = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	if l3 == Q {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto h
	}
	if aK == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 6534
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	eN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ax
	}
	bH = R + 6718
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 2 {
		goto az
	}
	bI = 5
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, R+124398, b)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		goto i
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = en
	if en != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aG == 0 {
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eo {
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ep
	if ep != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH == 0 {
		goto k
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eq {
		goto k
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = er
	if er != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aI == 0 {
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < es {
		goto l
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = et
	if et != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	eu = m.G1
	Fn3445(m, eu+6521, 998, eu+4445)
	a = m.M
	ad = 0
f:
	m.G0 = b + 128
	return ad
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aE == 0 {
		goto e
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ek {
		goto e
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = el
	if el != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 6534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 27538
	fW = m.G15
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aD+124398, b+32)
	a = m.M
	goto h
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bK + 1
aB:
	bL = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[4])))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a0, eS)
	a = m.M
	if U == 0 {
		goto aC
	}
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bM {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bM + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	x = U
aE:
	eW = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[5])))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bR == 0 {
		goto aF
	}
	eY = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, x, bQ)
	a = m.M
	o = eY
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	bS = 1004
	if o != 0 {
		goto aH
	}
	dU = 0
	dV = bS
aI:
	f = 0
	g = dU
	h = l
	i = dV
a:
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	if g == 0 {
		O = f
		P = h
		ac = i
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		O = f
		P = h
		ac = i
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		O = f
		P = h
		ac = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = f
	P = h
	ac = i
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw == 0 {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto n
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	d4 = m.G1
	Fn3445(m, d4+6521, ac, d4+4445)
	a = m.M
	be = 0
	if O == be {
		C = be
		D = P
		goto p
	}
	t = O
	u = be
	v = P
c:
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		C = u
		D = v
		goto p
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		C = u
		D = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = u
	D = v
p:
	if D == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aC == 0 {
		ad = C
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eh {
		ad = C
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei
	if ei != 0 {
		ad = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	ad = C
	goto f
K:
	aS = 0
	switch l2 + -2 {
	case 0:
		aT = Q
		aU = aS
		aV = aS
		goto R
	case 1:
		bw = aS
		bx = Q
		goto S
	case 2:
		bu = Q
		goto T
	case 3:
		goto aJ
	default:
		goto aw
	}
L:
	aQ = 0
	ex = m.G1
	ey = Fn3571(m, l3, l1+l2<<2, b+64, aQ, b+96, l2, aK, ex+6534, aQ)
	a = m.M
	if ey < aQ {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk != 0 {
		ae = bk
		goto aK
	}
	ez = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < bl {
		goto aL
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = bl + 1
aL:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	ae = bm
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn != 0 {
		af = bn
		goto aM
	}
	eB = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < bo {
		goto aN
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = bo + 1
aN:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	af = bp
aM:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		ag = bq
		goto aO
	}
	eD = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < br {
		goto aP
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = br + 1
aP:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	ag = bs
aO:
	if 1 < uint32(l2) {
		S = ag
		l = ae
		T = af
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if eF == 0 {
		ej = l2
		goto Q
	}
	aR = l2 + 1
	if aR == 2 {
		S = ag
		l = ae
		T = af
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b+96+aR<<2)))
	if eG == 0 {
		ej = aR
		goto Q
	}
	S = ag
	l = ae
	T = af
	goto b
M:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	goto L
N:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto M
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	goto N
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	goto O
av:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bf {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bf + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	goto P
R:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bz + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bA + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aU != 0 {
		aY = aU
		goto aX
	}
	eH = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bB {
		goto aY
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = bB + 1
aY:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	aY = bC
aX:
	if aV != 0 {
		aZ = aV
		goto aZ
	}
	eJ = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < bD {
		goto a0
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = bD + 1
a0:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	aZ = bE
aZ:
	if aT != 0 {
		S = aT
		l = aY
		T = aZ
		goto b
	}
	eL = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bF {
		goto a1
	}
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(eM))) = bF + 1
a1:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	S = bG
	l = aY
	T = aZ
	goto b
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = by + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	aT = bx
	aU = aj
	aV = bw
	goto R
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	bw = ai
	bx = bu
	goto S
aJ:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bt {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bt + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	bu = ah
	goto T
ax:
	bH = R + 7192
	goto ay
az:
	bI = 2
	goto aA
aC:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto U
	}
	eT = m.G22
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, bN, eU)
	a = m.M
	if eV != 0 {
		goto a5
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	bP = bO
a6:
	dU = bP
	dV = 1004
	goto aI
U:
	a1 = Fn3464(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 != 0 {
		x = a1
		goto aE
	}
	bP = 0
	goto a6
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aF:
	eZ = m.Env.PyObject_GetAttr(m, x, bQ)
	a = m.M
	o = eZ
	goto aG
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto V
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e1 = m.G12
	if e0 == e1 {
		goto a7
	}
	E = 0
	V = o
	bZ = b + 68
	b0 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	b1 = 0
	c = Fn3456(m, V, bZ, b0, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if E == b1 {
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto v
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	if c != 0 {
		goto a9
	}
	f = b6
	g = 0
	h = l
	i = bS
	goto a
a7:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
ba:
	bW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bW {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bW + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto X
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	E = a2
	V = al
	bZ = b + 64
	b0 = 2
	goto a8
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+87)))
	if e2&16 != 0 {
		goto bc
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	e3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[6])))
	cc = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if cc == ca {
		goto bd
	}
	e4 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, ak, cb)
	a = m.M
	p = e4
be:
	a3 = 0
	cd = 1007
	if p != 0 {
		goto bf
	}
	f = a3
	g = 0
	h = c
	i = cd
	goto a
d:
	f = 0
	g = aa
	h = c
	i = ab
	goto a
bc:
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cq + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fi
	s = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	if s == 0 {
		cy = w
		goto bh
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cs + 1
bi:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[9])))
	r = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483647), s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto aa
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if r != 0 {
		goto bj
	}
	cy = cx
bh:
	f = 0
	g = cy
	h = c
	i = 1008
	goto a
bd:
	e5 = m.Env.PyObject_GetAttr(m, ak, cb)
	a = m.M
	p = e5
	goto be
bf:
	e6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[10])))
	e7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cf == 0 {
		goto bk
	}
	e8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, p, ce)
	a = m.M
	q = e8
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q == 0 {
		f = a3
		g = p
		h = c
		i = cd
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	fa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[11])))
	fb = m.G5
	if a4 == fb {
		goto bm
	}
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	fd = m.G27
	if ci == fd {
		goto ac
	}
	if fc&268435456 == 0 {
		goto ac
	}
bm:
	fe = m.Env.PyNumber_Remainder(m, a4, q)
	a = m.M
	F = fe
bn:
	cj = 1006
	if F != 0 {
		goto bo
	}
	f = a3
	g = 0
	h = c
	i = cj
	goto a
bk:
	e9 = m.Env.PyObject_GetAttr(m, p, ce)
	a = m.M
	q = e9
	goto bl
ac:
	ff = m.Env.PyUnicode_Format(m, a4, q)
	a = m.M
	F = ff
	goto bn
bo:
	ck = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	G = Fn3456(m, fh, b+68, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto ae
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	if G == 0 {
		aa = W
		ab = cj
		goto d
	}
	am = 0
	Fn3493(m, G, am, am, am)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < co {
		goto af
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cp
	if cp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	O = am
	P = c
	ac = 1006
	goto g
bj:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[12])))
	y = m.Env.X_PyType_Lookup(m, cz, cA)
	a = m.M
	if y == 0 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fm)+136))
	if cB != 0 {
		goto bq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		e = y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cC + 1
	e = y
ag:
	fp = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[13])))
	z = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if z == 0 {
		goto br
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+136))
	if cH != 0 {
		goto bs
	}
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cI + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	cJ = cG
	A = z
bu:
	fr = m.G12
	if cJ == fr {
		goto bv
	}
	H = 0
	X = A
	cO = b + 68
	cP = -2147483648
bw:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	d = Fn3456(m, X, cO, cP, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	if H == a6 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto ah
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	if d == cU {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	a7 = fs
bx:
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	if B == 0 {
		goto by
	}
	ft = m.G5
	if B != ft {
		goto bz
	}
by:
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if cX != 0 {
		a7 = cX
		goto bx
	}
	a8 = 0
	ap = a8
	j = a8
	k = a8
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aq = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483646), int32(0))
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	if aq == c3 {
		goto bC
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ap
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c5
	if ar == c5 {
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	fx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[15])))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fy)+64))
	if dd != 0 {
		goto bD
	}
	fz = m.Env.PyObject_Call(m, e, dc, int32(0))
	a = m.M
	N = fz
ak:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dO {
		goto al
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	if dP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	if N != 0 {
		goto bE
	}
	f = d
	g = 0
	h = c
	i = 1008
	goto a
am:
	aa = 0
	ab = 1008
	goto d
bq:
	cD = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, y, r, cz)
	a = m.M
	if cD != 0 {
		e = cD
		goto ag
	}
	goto am
bp:
	fn = m.G4
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetObject(m, fo, cA)
	a = m.M
	goto am
x:
	bc = 0
	bd = 1008
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		aa = bc
		ab = bd
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		aa = bc
		ab = bd
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = bc
	ab = bd
	goto d
br:
	fU = m.G4
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetObject(m, fV, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto x
bs:
	an = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, z, r, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	if an == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = fq
	A = an
	goto bu
bv:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cK {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cK + 1
bF:
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cL {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cL + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	H = a5
	X = ao
	cO = b + 64
	cP = 1
	goto bw
bz:
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cY + 1
bH:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cZ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cZ + 1
bI:
	fu = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	ap = B
	j = a9
	k = fu
	goto bA
bD:
	fO = m.G1
	fP = m.Env.Py_EnterRecursiveCall(m, fO+12755)
	a = m.M
	if fP != 0 {
		goto ao
	}
	dN = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, e, dc, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dN != 0 {
		N = dN
		goto ak
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ != 0 {
		goto ao
	}
	fR = m.G1
	fS = m.G20
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	m.Env.PyErr_SetString(m, fT, fR+51292)
	a = m.M
ao:
	N = 0
	goto ak
bC:
	de = m.G1
	Fn3445(m, de+6521, 1009, de+4445)
	a = m.M
	Fn3446(m, Y, b+120, b+124, b+116)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if L == 0 {
		goto B
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fA)+64))
	if df != 0 {
		goto bJ
	}
	fB = m.Env.PyObject_Call(m, e, L, int32(0))
	a = m.M
	n = fB
ap:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if n == 0 {
		goto B
	}
	fI = m.G18
	if n == fI {
		goto as
	}
	fJ = m.G17
	if n == fJ {
		goto as
	}
	fK = m.G5
	if n != fK {
		goto bK
	}
as:
	fL = m.G18
	ba = base.B2i32(n == fL)
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	if ba < 0 {
		goto B
	}
	if ba != 0 {
		goto bM
	}
	fN = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3484(m, fN, I, J, K)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
B:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ap
	if as == 0 {
		goto C
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto C
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dp
	if dp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto D
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	Z = 0
	at = 1008
	if k == Z {
		f = d
		g = Z
		h = c
		i = at
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		f = d
		g = Z
		h = c
		i = at
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		f = d
		g = Z
		h = c
		i = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = d
	g = Z
	h = c
	i = at
	goto a
bM:
	if I == 0 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < du {
		goto E
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dv
	if dv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	if J == dw {
		goto F
	}
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dz
	if K == dz {
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dA {
		goto G
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	if dB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	au = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ap
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	if au == dD {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if k == 0 {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	dK = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < dL {
		t = d
		u = dK
		v = c
		goto c
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL + 1
	t = d
	u = dM
	v = c
	goto c
bJ:
	fC = m.G1
	fD = m.Env.Py_EnterRecursiveCall(m, fC+12755)
	a = m.M
	if fD != 0 {
		goto au
	}
	dg = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, e, L, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dg != 0 {
		n = dg
		goto ap
	}
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE != 0 {
		goto au
	}
	fF = m.G1
	fG = m.G20
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	m.Env.PyErr_SetString(m, fH, fF+51292)
	a = m.M
au:
	n = 0
	goto ap
bK:
	fM = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ba = fM
	goto bL
bE:
	dQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dQ {
		t = d
		u = aq
		v = c
		goto c
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dR
	if dR != 0 {
		t = d
		u = aq
		v = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = d
	u = aq
	v = c
	goto c
}
func Fn6205(m *base.Module, l0 int32) int32 {
	a := m.M
	var C0, b, C1, kO, C2, C3, C4, kP, kQ, gv, eg, kR, kS, kT, kU, kV int32
	var kW, iw, C5, C6, C7, C8, ix, iy, kX, C9, iz, Da, ah, iA, Db, kY int32
	var iB, kZ, k0, iC, k1, k2, iD, aA, fA, k3, k4, iE, Dc, Dd, eh, gw int32
	var c5, De, Df, k5, k6, Dg, k7, k8, iF, fB, Dh, Di, iG, iH, gx, iI int32
	var gy, gz, iJ, iK, gA, iL, Dj, Dk, k9, la, gB, Dl, gC, lb, lc, Dm int32
	var ld, le, iM, gD, lf, Dn, lg, lh, iN, li, lj, lk, ll, lm, iO, Do int32
	var Dp, Dq, ln, Dr, lo, fC, lp, lq, lr, ls, Ds, Dt, iP, Du, Dv, Dw int32
	var lt, fD, lu, lv, Dx, Dy, Dz, DA, DB, lw, iQ, DC, DD, DE, DF, iR int32
	var DG, DH, lx, ly, DI, DJ, lz, DK, lA, DL, lB, DM, lC, DN, lD, DO int32
	var lE, DP, lF, DQ, iS, e, DR, c6, ai, lG, DS, lH, ei, lI, DT, DU int32
	var DV, lJ, lK, lL, lM, lN, DW, iT, DX, c7, lO, DY, lP, ej, lQ, DZ int32
	var D0, D1, lR, lS, lT, lU, D2, lV, iU, c8, lW, D3, lX, ek, lY, D4 int32
	var D5, D6, lZ, l1, l2, l3, iV, D7, D8, iW, D9, bq, l4, l5, gE, l6 int32
	var el, l7, Ea, Eb, Ec, l8, l9, em, ma, Ed, Ee, Ef, mb, mc, md, me int32
	var iX, Eg, Eh, iY, Ei, br, mf, mg, gF, mh, en, mi, Ej, Ek, El, mj int32
	var mk, eo, ml, Em, En, Eo, mm, mn, mo, mp, fE, Ep, Eq, Er, Es, iZ int32
	var Et, D, gG, mq, mr, ms, cp, mt, ep, mu, Eu, Ev, Ew, mv, mw, eq int32
	var mx, Ex, Ey, Ez, my, mz, er, mA, EA, EB, EC, mB, mC, es, mD, ED int32
	var EE, EF, mE, mF, mG, mH, mI, EG, i0, EH, c9, mJ, EI, EJ, et, mK int32
	var mL, EK, EL, EM, mM, mN, mO, mP, i1, EN, EO, mQ, EP, da, mR, EQ int32
	var mS, eu, mT, ER, ES, ET, mU, mV, mW, mX, i2, EU, EV, mY, EW, db int32
	var mZ, EX, m0, ev, m1, EY, EZ, E0, m2, m3, m4, m5, E1, E2, bM, E3 int32
	var E4, E5, m6, E6, m7, m8, m9, cq, na, nb, E7, E8, E9, nc, nd, Fa int32
	var Fb, Fc, ne, nf, ng, cr, nh, ni, Fd, Fe, Ff, nj, nk, Fg, Fh, Fi int32
	var nl, nm, nn, bs, no, i3, Fj, Fk, Fl, np, Fm, Fn, Fo, nq, nr, Fp int32
	var Fq, Fr, ns, nt, nu, ao, nv, fF, Fs, Ft, Fu, nw, Fv, Fw, Fx, nx int32
	var Fy, Fz, FA, ny, FB, FC, FD, nz, nA, FE, FF, FG, nB, nC, nD, aU int32
	var nE, FH, FI, FJ, gH, i4, FK, FL, dc, FM, FN, FO, FP, FQ, nF, FR int32
	var nG, nH, nI, nJ, FS, FT, FU, nK, nL, nM, cs, nN, nO, FV, FW, FX int32
	var nP, nQ, FY, FZ, F0, nR, nS, F1, F2, dd, F3, q, nT, nU, i5, nV int32
	var F4, F5, de, F6, F7, F8, F9, Ga, nW, Gb, nX, nY, nZ, Gc, Gd, Ge int32
	var n0, Gf, Gg, Gh, n1, Gi, Gj, Gk, n2, Gl, Gm, Gn, n3, Go, Gp, Gq int32
	var n4, Gr, Gs, Gt, n5, n6, Gu, Gv, Gw, n7, n8, Gx, Gy, df, Gz, bt int32
	var n9, oa, gI, ob, GA, GB, dg, GC, GD, GE, GF, GG, oc, GH, od, oe int32
	var of, og, GI, GJ, GK, oh, oi, GL, GM, dh, GN, ap, oj, ok, di, ol int32
	var GO, GP, dj, GQ, GR, GS, GT, GU, om, GV, on, oo, op, GW, GX, dk int32
	var GY, GZ, G2, G4, Ha, oq, Hb, or, os, ot, ou, Hc, Hd, He, ov, ow int32
	var Hf, Hg, dl, Hh, aB, ox, oy, ew, i6, Hi, Hj, dm, Hk, Hl, Hm, Hn int32
	var Ho, oz, Hp, oA, oB, i7, Hq, Hr, dn, Hs, Ht, Hu, Hv, Hw, oC, Hx int32
	var oD, oE, oF, oG, Hy, Hz, HA, oH, oI, HB, HC, do, HD, aC, oJ, oK int32
	var ex, i8, HE, HF, dp, HG, HH, HI, HJ, HK, oL, HL, oM, oN, i9, HM int32
	var HN, dq, HO, HP, HQ, HR, HS, oO, HT, oP, oQ, oR, oS, HU, HV, HW int32
	var oT, oU, HX, HY, dr, HZ, aD, oV, oW, ey, ja, H0, H1, ds, H2, H3 int32
	var H4, H5, H6, oX, H7, oY, oZ, jb, H8, H9, dt, Ia, Ib, Ic, Id, Ie int32
	var o0, If, o1, o2, o3, o4, Ig, Ih, Ii, o5, o6, Ij, Ik, ez, o7, o8 int32
	var Il, Im, In, o9, pa, Io, Ip, du, Iq, bu, pb, pc, gJ, pd, Ir, Is int32
	var dv, It, Iu, Iv, Iw, Ix, pe, Iy, pf, pg, ph, pi, Iz, IA, IB, pj int32
	var pk, IC, ID, dw, IE, aE, pl, pm, eA, jc, IF, IG, dx, IH, II, IJ int32
	var IK, IL, pn, IM, po, pp, jd, IN, IO, dy, IP, IQ, IR, IS, IT, pq int32
	var IU, pr, ps, pt, pu, IV, IW, IX, pv, pw, px, aq, py, pz, IY, IZ int32
	var I0, pA, I1, I2, I3, gK, je, I4, I5, dz, I6, I7, I8, I9, Ja, pB int32
	var Jb, pC, pD, pE, pF, Jc, Jd, Je, pG, pH, Jf, Jg, dA, Jh, bv, pI int32
	var pJ, gL, pK, Ji, Jj, dB, Jk, Jl, Jm, Jn, Jo, pL, Jp, pM, pN, pO int32
	var pP, Jq, Jr, Js, pQ, pR, Jt, Ju, dC, Jv, bw, pS, pT, gM, pU, Jw int32
	var Jx, dD, Jy, Jz, JA, JB, JC, pV, JD, pW, pX, pY, pZ, JE, JF, JG int32
	var p0, p1, JH, JI, eB, p2, p3, JJ, JK, JL, p4, p5, JM, JN, eC, p6 int32
	var p7, JO, JP, JQ, p8, p9, JR, JS, dE, JT, bx, qa, qb, gN, qc, JU int32
	var JV, dF, JW, JX, JY, JZ, J0, qd, J1, qe, qf, qg, qh, J2, J3, J4 int32
	var qi, qj, J5, J6, dG, J7, by, qk, ql, gO, qm, J8, J9, dH, Ka, Kb int32
	var Kc, Kd, Ke, qn, Kf, qo, qp, qq, qr, Kg, Kh, Ki, qs, qt, Kj, Kk int32
	var eD, qu, qv, Kl, Km, Kn, qw, qx, Ko, Kp, eE, qy, qz, Kq, Kr, Ks int32
	var qA, qB, Kt, Ku, eF, qC, qD, Kv, Kw, Kx, qE, qF, qG, ct, qH, qI int32
	var Ky, Kz, KA, qJ, qK, KB, KC, KD, qL, qM, qN, r, qO, eG, KE, KF int32
	var KG, qP, KH, KI, KJ, qQ, KK, KL, KM, qR, KN, KO, KP, qS, KQ, KR int32
	var KS, qT, KT, KU, KV, jf, qU, KW, KX, dI, gP, gQ, gR, gS, KY, KZ int32
	var K0, K1, K2, qV, K3, qW, qX, qY, qZ, K4, K5, K6, q0, q1, q2, K7 int32
	var K8, fG, K9, jg, eH, q3, q4, E, q5, q6, La, Lb, Lc, q7, q8, Ld int32
	var Le, eI, Lf, Lg, g, q9, ra, Lh, Li, eJ, w, Lj, Lk, i, rb, rc int32
	var rd, Ll, Lm, eK, x, Ln, Lo, k, re, rf, Lp, Lq, eL, z, Lr, Ls int32
	var n, rg, rh, Lt, Lu, eM, C, Lv, Lw, p, ri, rj, Lx, Ly, eN, Lz int32
	var LA, c, rk, rl, LB, LC, eO, rm, rn, LD, LE, d, aj, ro, rp, LF int32
	var LG, eP, LH, LI, f, ar, rq, rr, LJ, LK, eQ, LL, LM, h, aF, rs int32
	var rt, LN, LO, eR, LP, LQ, j, aV, ru, rv, LR, LS, eS, LT, LU, l int32
	var bg, rw, rx, LV, LW, eT, LX, LY, o, bz, ry, rz, LZ, L0, eU, L3 int32
	var L5, s, bN, rA, rB, L7, Ma, eV, Mb, Mc, u, cu, rC, rD, Md, Me int32
	var eW, Mf, Mg, A, dJ, rE, rF, Mh, Mi, eX, Mj, Mk, F, eY, rG, rH int32
	var Ml, Mm, eZ, Mn, Mo, as, fH, rI, rJ, Mp, Mq, e0, Mr, Ms, aW, gT int32
	var rK, rL, Mt, Mu, e1, Mv, Mw, bA, jh, rM, rN, Mx, My, e2, Mz, MA int32
	var cv, rO, rP, rQ, MB, MC, e3, MD, ME, e4, rR, rS, e5, rT, rU, rV int32
	var rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int32
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int32
	var ss, st, su, sv, sw, sx, sy, sz, sA, MF, MG, MH, sB, sC, gU, MI int32
	var MJ, aX, sD, MK, ML, sE, sF, sG, sH, gV, fI, MM, sI, fJ, MN, gW int32
	var ji, gX, gY, sJ, gZ, fK, t, bO, MO, MP, sK, MQ, jj, sL, jk, sM int32
	var jl, sN, jm, sO, sP, MR, MS, MT, ak, sQ, sR, jn, bP, sS, sT, MU int32
	var MV, MW, sU, sV, MX, MY, MZ, jo, fL, M0, M1, M2, M3, cw, M4, fM int32
	var sW, sX, M5, M6, M7, aY, sY, sZ, jp, bQ, s0, s1, M8, M9, Na, s2 int32
	var s3, Nb, Nc, Nd, jq, fN, Ne, Nf, Ng, Nh, cx, Ni, fO, s4, s5, Nj int32
	var Nk, Nl, al, s6, s7, jr, bR, s8, s9, Nm, Nn, No, ta, tb, Np, Nq int32
	var Nr, js, fP, Ns, Nt, Nu, Nv, cy, Nw, fQ, tc, td, Nx, Ny, Nz, aZ int32
	var te, tf, NA, NB, dK, tg, cz, th, ti, NC, ND, NE, jt, fR, NF, NG int32
	var NH, NI, dL, NJ, fS, tj, e6, tk, tl, tm, tn, to, tp, tq, NK, NL int32
	var NM, a0, tr, ts, tt, bB, tu, tv, NN, NO, NP, tw, tx, NQ, NR, NS int32
	var ty, tz, NT, NU, NV, ju, fT, NW, NX, NY, NZ, cA, N0, fU, tA, tB int32
	var N1, N2, N3, tC, tD, bh, tE, jv, tF, N4, N5, N6, tG, tH, N7, N8 int32
	var N9, tI, fV, Oa, Ob, Oc, Od, cB, e7, Oe, fW, tJ, tK, Of, Og, Oh int32
	var a1, tL, tM, tN, bi, tO, tP, Oi, Oj, Ok, tQ, tR, Ol, Om, On, tS int32
	var tT, Oo, Op, Oq, tU, tV, Or, Os, Ot, jw, fX, Ou, Ov, Ow, Ox, cC int32
	var Oy, fY, tW, tX, Oz, OA, OB, tY, tZ, e8, dM, t0, t1, OC, OD, OE int32
	var t2, t3, t4, cD, jx, cE, t5, t6, t7, t8, t9, ua, ub, uc, ud, g0 int32
	var ue, dN, uf, dO, ug, uh, ui, uj, uk, ul, um, un, fZ, uo, bC, jy int32
	var am, jz, a2, jA, at, G, g1, up, OF, OG, uq, ur, g2, us, OH, ut int32
	var jB, uu, uv, f0, OI, OJ, OK, OL, jC, uw, ux, uy, OM, ON, OO, g3 int32
	var uz, jD, uA, uB, jE, uC, f1, f2, uD, uE, a3, uF, uG, OP, jF, dP int32
	var f3, uH, OQ, OR, bj, uI, uJ, uK, uL, uM, bD, bS, uN, uO, OS, OT int32
	var OU, a4, uP, uQ, uR, uS, OV, OW, OX, aG, uT, uU, OY, OZ, a5, aH int32
	var uV, O0, O1, uW, uX, uY, uZ, g4, f4, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, O2, va, e9, O3, g5, g6, g7, jG, vb, g8, f5, au, bT int32
	var O4, O5, vc, O6, jH, vd, jI, ve, jJ, vf, jK, vg, vh, O7, O8, O9 int32
	var a6, vi, vj, fa, g9, vk, vl, Pa, Pb, Pc, f6, vm, vn, vo, Pd, Pe int32
	var fb, Pf, Pg, fc, bk, a7, bE, vp, vq, vr, vs, vt, Ph, Pi, f7, bl int32
	var Pj, Pk, ha, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG int32
	var vH, vI, vJ, vK, vL, vM, a8, vN, vO, vP, vQ, vR, vS, vT, vU, vV int32
	var vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr int32
	var ws, wt, wu, wv, ww, wx, wy, wz, hb, wA, wB, wC, Pl, wD, wE, Pm int32
	var Pn, Po, aI, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, jL, jM, hv, bU, fd, f8, f9, ga, wF, wG int32
	var wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW int32
	var wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc int32
	var xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs int32
	var xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY int32
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu int32
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK int32
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0 int32
	var y1, y2, y3, gb, gc, gd, y4, y5, y6, y7, hw, y8, y9, za, zb, zc int32
	var zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, ge, aJ, aK, hx int32
	var cF, cG, cH, gf, gg, gh, gi, jN, bF, bG, bH, bI, bV, zp, zq, zr int32
	var hy, hz, hA, cI, cJ, cK, cL, cM, zs, bW, bX, bY, zt, a9, ba, v int32
	var bb, Pp, Pq, Pr, Ps, bJ, bK, bL, y, gj, gk, gl, dQ, dR, dS, dT int32
	var dU, aL, aM, aN, aO, aP, jO, bm, bn, bo, zu, zv, zw, zx, fe, bc int32
	var bd, be, bf, gm, jP, jQ, jR, jS, hB, aQ, aR, zy, ff, fg, fh, fi int32
	var av, aw, ax, ay, az, zz, gn, gp, gq, gr, gs, gt, gu, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, zA, zB, zC, zD, zE, zF, zG, zH, zI, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, zJ, zK, zL, zM, zN, zO int32
	var zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4 int32
	var z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak int32
	var Al, Am, An, Ao, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, kk, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA int32
	var AB, AC, AD, AE, AF, cN, B, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, AG int32
	var AH, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, AI, AJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, aS, aT, AK, bp, AL, AM int32
	var AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2 int32
	var A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, dV int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, Bi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im int32
	var in, io, ip, kJ, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, BE, Pt, Pu, Pv, kK, BF, BG int32
	var BH, iq, ir, ag, c3, c4, an, BI, BJ, BK, BL, BM, BN, BO, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6 int32
	var B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, is, dW, cn, dX, it, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, iu, ed int32
	var ee, ef, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu int32
	var Cv, Cw, Cx, Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK int32
	var CL, CM, CN, CO, CP, CQ, CR, CS, CT, CU, Pw, CV, Px, Py, kL, CW int32
	var iv, Pz, CX, CY, PA, PB, PC, PD, co, PE, PF, CZ, kM, kN int32
	_, _, _, _, _, _, _, _, _, _, _ = C9, M4, Ni, Nw, NJ, N0, Oe, Oy, OL, OO, Po
	C0 = m.G0
	b = C0 - 304
	m.G0 = b
	C1 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[16])))
	if kO == 0 {
		goto d5
	}
	if kO != l0 {
		goto d6
	}
	kM = 0
	kN = b
aF:
	m.G0 = kN + 304
	return kM
d5:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kP {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kP + 1
d7:
	kQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[16]))) = l0
	gv = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[17]))) = gv
	eg = 1
	if gv == 0 {
		goto M
	}
	kR = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < kR {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = kR + 1
d8:
	kS = m.G1
	kT = m.Env.PyImport_AddModuleRef(m, kS+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[18]))) = kT
	if kT == 0 {
		goto M
	}
	kU = m.G1
	kV = m.Env.PyImport_AddModuleRef(m, kU+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[19]))) = kV
	if kV == 0 {
		goto M
	}
	kW = 0
	iw = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[16])))
	C6 = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[18])))
	C7 = m.Env.PyObject_SetAttrString(m, C5, iw+95542, C6)
	a = m.M
	if C7 < kW {
		c3 = kW
		c4 = eg
		goto q
	}
	C8 = m.G7
	ix = *(*int32)(unsafe.Add(a, uint32(C8)))
	if ix&-65536 == 51314688 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = int32(uint32(ix) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+84))) = int32(uint32(ix)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 64424509443
	iy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iy + 74520
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iy + 54148
	kX = b + 96
	C9 = m.Env.PyOS_snprintf(m, kX, int32(200), iy+72410, b+64)
	a = m.M
	iz = 0
	Da = m.Env.PyErr_WarnEx(m, iz, kX, int32(1))
	a = m.M
	if iz <= Da {
		goto aG
	}
	ah = 0
	BI = iz
	BJ = ah
	BK = 1
	BL = ah
	BM = ah
	BN = ah
	BO = ah
	BP = ah
	BQ = ah
	BR = ah
	BS = ah
	BT = ah
	BU = ah
	BV = ah
	BW = ah
	BX = ah
	BY = ah
d9:
	BZ = BI
	B0 = BJ
	B1 = BK
	B2 = BL
	B3 = BM
	B4 = BN
	B5 = BO
	B6 = BP
	B7 = BQ
	B8 = BR
	B9 = BS
	Ca = BT
	Cb = BU
	Cc = BV
	Cd = BW
	Ce = BX
	Cf = BY
	Cg = 0
ea:
	is = 0
	dW = BZ
	cn = b
	dX = B0
	it = B1
	dY = B2
	dZ = B3
	d0 = B4
	d1 = B5
	d2 = B6
	d3 = B7
	d4 = B8
	d5 = B9
	d6 = Ca
	d7 = Cb
	d8 = Cc
	d9 = Cd
	ea = Ce
	eb = Cf
	ec = Cg
	iu = is
	ed = is
	ee = is
	ef = is
N:
	if ef == 0 {
		goto O
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < Ch {
		goto O
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = Ci
	if Ci != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
O:
	if ed == 0 {
		goto P
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Cj {
		goto P
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Ck
	if Ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
P:
	if ee == 0 {
		goto Q
	}
	Cl = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Cl {
		goto Q
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Cm
	if Cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
Q:
	if ec == 0 {
		goto R
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Cn {
		goto R
	}
	Co = Cn + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Co
	if Co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
R:
	if dW == 0 {
		goto S
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Cp {
		goto S
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Cq
	if Cq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
S:
	if dX == 0 {
		goto T
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Cr {
		goto T
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Cs
	if Cs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
T:
	if dY == 0 {
		goto U
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Ct {
		goto U
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Cu
	if Cu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
U:
	if dZ == 0 {
		goto V
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Cv {
		goto V
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = Cw
	if Cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
V:
	if d0 == 0 {
		goto W
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Cx {
		goto W
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Cy
	if Cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
W:
	if d1 == 0 {
		goto X
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Cz {
		goto X
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = CA
	if CA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
X:
	if d2 == 0 {
		goto Y
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < CB {
		goto Y
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = CC
	if CC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
Y:
	if d3 == 0 {
		goto Z
	}
	CD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < CD {
		goto Z
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = CE
	if CE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
Z:
	if d4 == 0 {
		goto aa
	}
	CF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CF {
		goto aa
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CG
	if CG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
aa:
	if d5 == 0 {
		goto ab
	}
	CH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < CH {
		goto ab
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = CI
	if CI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ab:
	if d6 == 0 {
		goto ac
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CJ {
		goto ac
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CK
	if CK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ac:
	if d7 == 0 {
		goto ad
	}
	CL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < CL {
		goto ad
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = CM
	if CM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ad:
	if d8 == 0 {
		goto ae
	}
	CN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < CN {
		goto ae
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = CO
	if CO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ae:
	if d9 == 0 {
		goto af
	}
	CP = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < CP {
		goto af
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = CQ
	if CQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
af:
	if ea == 0 {
		goto ag
	}
	CR = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < CR {
		goto ag
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = CS
	if CS != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ag:
	if eb == 0 {
		goto ah
	}
	CT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < CT {
		goto ah
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = CU
	if CU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ah:
	Pw = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[16])))
	if CV == 0 {
		goto eb
	}
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[17])))
	if iu^1|base.B2i32(Py == 0) != 0 {
		iv = CV
		goto ec
	}
	kL = m.G1
	Fn6224(m, kL+74515, it, kL+3705)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[16])))
	if CW == 0 {
		co = cn
		goto r
	}
	iv = CW
ec:
	Pz = m.G1
	*(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[16]))) = 0
	CX = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < CX {
		co = cn
		goto r
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = CY
	if CY != 0 {
		co = cn
		goto r
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
	co = cn
r:
	PE = m.G1
	PF = *(*int32)(unsafe.Add(a, uint32(PE)+uint32(_consts[16])))
	if PF != 0 {
		goto ed
	}
	CZ = -1
ee:
	kM = CZ
	kN = co
	goto aF
d6:
	C2 = m.G1
	C3 = m.G6
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)))
	m.Env.PyErr_SetString(m, C4, C2+124003)
	a = m.M
	kM = -1
	kN = b
	goto aF
q:
	an = 0
	BI = c3
	BJ = an
	BK = c4
	BL = an
	BM = an
	BN = an
	BO = an
	BP = an
	BQ = an
	BR = an
	BS = an
	BT = an
	BU = an
	BV = an
	BW = an
	BX = an
	BY = an
	goto d9
M:
	c3 = 0
	c4 = eg
	goto q
aG:
	iA = 0
	Db = m.G1
	kY = m.Env.PyTuple_New(m, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[20]))) = kY
	if kY == iA {
		c3 = iA
		c4 = eg
		goto q
	}
	iB = 0
	kZ = m.G1
	k0 = m.Env.PyBytes_FromStringAndSize(m, kZ+124857, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[21]))) = k0
	if k0 == iB {
		c3 = iB
		c4 = eg
		goto q
	}
	iC = 0
	k1 = m.G1
	k2 = m.Env.PyUnicode_FromStringAndSize(m, k1+124857, iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[22]))) = k2
	if k2 == iC {
		c3 = iC
		c4 = eg
		goto q
	}
	iD = 0
	aA = m.Env.PyBytes_FromStringAndSize(m, iD, int32(4584))
	a = m.M
	if aA == iD {
		c3 = iD
		c4 = eg
		goto q
	}
	fA = aA + 16
	k3 = 0
	k4 = k3
	iE = k3
ef:
	Dc = m.G1
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(Dc+440480+iE))))
	eh = k4
	gw = Dd | 65280
	c5 = iE + 1
eg:
	if gw&1 == 0 {
		goto eh
	}
	De = m.G1
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(De+440480+c5))))
	*(*uint8)(unsafe.Add(a, uint32(fA+eh))) = uint8(Df)
	k5 = 1
	gy = eh + k5
	gz = c5 + k5
ei:
	if 4584 <= uint32(gy) {
		goto ej
	}
	if gw&512 == 0 {
		k4 = gy
		iE = gz
		goto ef
	}
	eh = gy
	gw = int32(uint32(gw) >> 1)
	c5 = gz
	goto eg
ej:
	if gz != 3314 {
		goto ek
	}
	iJ = 0
	iK = iJ
	gA = iJ
	iL = iJ
el:
	Dj = m.G1
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(Dj+439424+gA))))
	k9 = Dk & 127
	la = 0
	gB = m.Env.PyUnicode_DecodeUTF8(m, fA+iK, k9, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gB
	if gB == la {
		gC = gB
		goto aH
	}
	if uint32(iL) < 39 {
		gC = gB
		goto aH
	}
	m.Env.PyUnicode_InternInPlace(m, b+96)
	a = m.M
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gC = Dl
aH:
	if gC != 0 {
		goto em
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lb {
		goto ai
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lc
	if lc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ai:
	c3 = 0
	c4 = 1
	goto q
eh:
	k6 = c5 + 2
	Dg = m.G1
	k7 = Dg + 440480 + c5
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(k7))))
	iF = k8 & 255
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(k7+1))))
	if k8 <= -1 {
		goto en
	}
	iG = k6
	iH = iF
	gx = fB
aI:
	iI = gx + 3
	if iI == 0 {
		goto eo
	}
	base.MemoryCopy(m, fA+eh, fA+(eh-(iH+gx))+-3, iI)
eo:
	gy = iI + eh
	gz = iG
	goto ei
en:
	if !(base.I32_extend8_s(fB) < 0) {
		iG = k6
		iH = fB<<2&384 + iF
		gx = fB & 31
		goto aI
	}
	Dh = m.G1
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(Dh+440480+c5+2))))
	iG = c5 + 3
	iH = fB<<7&16256 + iF
	gx = Di
	goto aI
E:
	ag = 0
	BZ = ag
	B0 = ag
	B1 = iq
	B2 = ag
	B3 = ag
	B4 = ag
	B5 = ag
	B6 = ag
	B7 = ag
	B8 = ag
	B9 = ag
	Ca = ag
	Cb = ag
	Cc = ag
	Cd = ag
	Ce = ag
	Cf = ag
	Cg = ir
	goto ea
aJ:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	c3 = 0
	c4 = BH
	goto q
ek:
	Pt = m.G1
	Pu = m.G6
	Pv = *(*int32)(unsafe.Add(a, uint32(Pu)))
	m.Env.PyErr_SetString(m, Pv, Pt+71391)
	a = m.M
	kK = 1
	BF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < BF {
		iq = kK
		ir = 0
		goto E
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = BG
	if BG != 0 {
		iq = kK
		ir = 0
		goto E
	}
	BH = kK
	goto aJ
ep:
	iM = ld
	gD = -40
eq:
	lf = m.G1
	Dn = int32(*(*uint16)(unsafe.Add(a, uint32(lf+440432+gD+40))))
	lg = Dn & 1023
	lh = m.Env.PyBytes_FromStringAndSize(m, fA+iM, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lf+1003732+gD+1300))) = lh
	if lh != 0 {
		goto er
	}
	iN = 1
	li = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < li {
		iq = iN
		ir = 0
		goto E
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lj
	if lj != 0 {
		iq = iN
		ir = 0
		goto E
	}
	BH = iN
	goto aJ
em:
	Dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Dm+1003732+gA+264))) = gC
	ld = iK + k9
	le = iL + 1
	if le != 249 {
		iK = ld
		gA = gA + 4
		iL = le
		goto el
	}
	goto ep
es:
	ll = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ll {
		goto aK
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lm
	if lm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	iO = 264
et:
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do+1003732+iO)))
	Dq = m.Env.PyObject_Hash(m, Dp)
	a = m.M
	if Dq == -1 {
		goto ai
	}
	ln = iO + 4
	if ln != 1300 {
		iO = ln
		goto et
	}
	Dr = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dr
	lo = 1
	fC = m.Env.PyTuple_Pack(m, lo, b+48)
	a = m.M
	if fC == 0 {
		goto eu
	}
	lp = m.G1
	lq = Fn6206(m, 0, lp+856624, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[23]))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lr {
		iP = lq
		goto ev
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = ls
	if ls != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
ew:
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[23])))
	iP = Dt
ev:
	if iP != 0 {
		lt = iP
		goto aL
	}
eu:
	Du = m.Env.PyErr_Occurred(m)
	a = m.M
	if Du == 0 {
		goto ex
	}
	AL = 0
	AM = lo
ey:
	AN = 0
	AO = AN
	AP = AL
	AQ = AM
	AR = AN
ez:
	AS = AO
	AT = AP
	AU = AQ
	AV = AR
	AW = 0
eA:
	AX = AS
	AY = AT
	AZ = AU
	A0 = AV
	A1 = AW
	A2 = 0
eB:
	A3 = AX
	A4 = AY
	A5 = AZ
	A6 = A0
	A7 = A1
	A8 = A2
	A9 = 0
eC:
	Ba = A3
	Bb = A4
	Bc = A5
	Bd = A6
	Be = A7
	Bf = A8
	Bg = A9
	Bh = 0
eD:
	dV = 0
	cO = Ba
	cP = Bb
	cQ = Bc
	cR = Bd
	cS = Be
	cT = Bf
	cU = Bg
	cV = Bh
	cW = dV
	cX = dV
	cY = dV
	cZ = dV
	c0 = dV
	c1 = dV
	c2 = dV
u:
	Bi = 0
	fj = cO
	fk = cP
	fl = cQ
	fm = cR
	fn = cS
	fo = cT
	fp = cU
	fq = cV
	fr = cW
	fs = cX
	ft = cY
	fu = cZ
	fv = c0
	fw = c1
	fx = c2
	fy = Bi
	fz = Bi
y:
	h7 = fj
	h8 = fk
	h9 = fl
	ia = fm
	ib = fn
	ic = fo
	id = fp
	ie = fq
	ig = fr
	ih = fs
	ii = ft
	ij = fu
	ik = fv
	il = fw
	im = fx
	in = fy
	io = fz
	ip = 0
aj:
	kJ = 0
	Bj = h7
	Bk = b
	Bl = h8
	Bm = h9
	Bn = ia
	Bo = ib
	Bp = ic
	Bq = id
	Br = ie
	Bs = ig
	Bt = ih
	Bu = ii
	Bv = ij
	Bw = ik
	Bx = il
	By = im
	Bz = in
	BA = io
	BB = ip
	BC = kJ
	BD = kJ
	BE = kJ
eE:
	dW = Bj
	cn = Bk
	dX = Bl
	it = Bm
	dY = Bn
	dZ = Bo
	d0 = Bp
	d1 = Bq
	d2 = Br
	d3 = Bs
	d4 = Bt
	d5 = Bu
	d6 = Bv
	d7 = Bw
	d8 = Bx
	d9 = By
	ea = Bz
	eb = BA
	ec = BB
	iu = 1
	ed = BC
	ee = BD
	ef = BE
	goto N
er:
	lk = gD + 4
	if lk != 0 {
		iM = iM + lg
		gD = lk
		goto eq
	}
	goto es
aL:
	fD = 0
	lu = m.G1
	lv = Fn6206(m, lt, lu+856712, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[24]))) = lv
	if lv != 0 {
		goto eF
	}
	Dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dx != 0 {
		bp = fD
		goto k
	}
eF:
	Dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dy != 0 {
		bp = fD
		goto k
	}
	Dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if Dz != 0 {
		bp = fD
		goto k
	}
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[25])))
	if DB == 0 {
		goto aM
	}
	lw = 0
	iQ = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[16])))
	DD = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[26])))
	DE = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[27])))
	DF = m.Env.PyObject_SetAttr(m, DC, DD, DE)
	a = m.M
	if lw <= DF {
		goto aM
	}
	aS = 1
	aT = lw
g:
	AK = 0
	AO = AK
	AP = AK
	AQ = aS
	AR = aT
	goto ez
ex:
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[23])))
	lt = Dw
	goto aL
k:
	AL = bp
	AM = 1
	goto ey
aM:
	iR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iR == 0 {
		bp = fD
		goto k
	}
	DG = m.G1
	DH = m.Env.PyDict_GetItemString(m, iR, DG+74520)
	a = m.M
	if DH != 0 {
		goto eG
	}
	lx = 0
	ly = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[16])))
	DJ = m.Env.PyDict_SetItemString(m, iR, ly+74520, DI)
	a = m.M
	if DJ < lx {
		bp = lx
		goto k
	}
eG:
	lz = 0
	DK = Fn6207(m)
	a = m.M
	if DK < lz {
		bp = lz
		goto k
	}
	lA = 0
	DL = Fn6208(m)
	a = m.M
	if DL < lA {
		bp = lA
		goto k
	}
	lB = 0
	DM = Fn6209(m)
	a = m.M
	if DM < lB {
		bp = lB
		goto k
	}
	lC = 0
	DN = Fn6210(m)
	a = m.M
	if DN < lC {
		bp = lC
		goto k
	}
	lD = 0
	DO = Fn6211(m)
	a = m.M
	if DO < lD {
		bp = lD
		goto k
	}
	lE = 0
	DP = Fn6212(m)
	a = m.M
	if DP < lE {
		bp = lE
		goto k
	}
	lF = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DQ
	iS = 0
	e = 1
	DR = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[29])))
	c6 = Fn6213(m, DR, b+96, e, iS, iS)
	a = m.M
	if c6 != 0 {
		goto eH
	}
	ai = 0
	hc = ai
	hd = iS
	he = 3
	hf = ai
	hg = ai
	hh = ai
	hi = ai
	hj = ai
	hk = ai
	hl = ai
	hm = ai
	hn = ai
	ho = ai
	hp = ai
	hq = ai
	hr = ai
	hs = ai
	ht = e
ak:
	hu = 0
	dW = hc
	cn = b
	dX = hd
	it = he
	dY = hf
	dZ = hg
	d0 = hh
	d1 = hi
	d2 = hj
	d3 = hk
	d4 = hl
	d5 = hm
	d6 = hn
	d7 = ho
	d8 = hp
	d9 = hq
	ea = hr
	eb = hs
	ec = hu
	iu = ht
	ed = hu
	ee = hu
	ef = hu
	goto N
F:
	dW = hM
	cn = hK
	dX = hN
	it = hL
	dY = hO
	dZ = hP
	d0 = h5
	d1 = h6
	d2 = hQ
	d3 = hR
	d4 = hS
	d5 = hT
	d6 = hU
	d7 = hV
	d8 = hW
	d9 = hX
	ea = hY
	eb = hZ
	ec = h0
	iu = h1
	ed = h2
	ee = h3
	ef = h4
	goto N
v:
	AI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < AI {
		hK = b0
		hL = b1
		hM = b2
		hN = b3
		hO = b4
		hP = b5
		hQ = b6
		hR = b7
		hS = b8
		hT = b9
		hU = ca
		hV = cb
		hW = cc
		hX = cd
		hY = ce
		hZ = cf
		h0 = cg
		h1 = ch
		h2 = ci
		h3 = cj
		h4 = ck
		h5 = cl
		h6 = cm
		goto F
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = AJ
	if AJ != 0 {
		hK = b0
		hL = b1
		hM = b2
		hN = b3
		hO = b4
		hP = b5
		hQ = b6
		hR = b7
		hS = b8
		hT = b9
		hU = ca
		hV = cb
		hW = cc
		hX = cd
		hY = ce
		hZ = cf
		h0 = cg
		h1 = ch
		h2 = ci
		h3 = cj
		h4 = ck
		h5 = cl
		h6 = cm
		goto F
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	hK = b0
	hL = b1
	hM = b2
	hN = b3
	hO = b4
	hP = b5
	hQ = b6
	hR = b7
	hS = b8
	hT = b9
	hU = ca
	hV = cb
	hW = cc
	hX = cd
	hY = ce
	hZ = cf
	h0 = cg
	h1 = ch
	h2 = ci
	h3 = cj
	h4 = ck
	h5 = cl
	h6 = cm
	goto F
aN:
	if kl == 0 {
		hK = km
		hL = kn
		hM = ko
		hN = kp
		hO = kq
		hP = kr
		hQ = ks
		hR = kt
		hS = ku
		hT = kv
		hU = kw
		hV = kx
		hW = ky
		hX = kz
		hY = kA
		hZ = kB
		h0 = kC
		h1 = kD
		h2 = kE
		h3 = kF
		h4 = kG
		h5 = kH
		h6 = kI
		goto F
	}
	bZ = kl
	b0 = km
	b1 = kn
	b2 = ko
	b3 = kp
	b4 = kq
	b5 = kr
	b6 = ks
	b7 = kt
	b8 = ku
	b9 = kv
	ca = kw
	cb = kx
	cc = ky
	cd = kz
	ce = kA
	cf = kB
	cg = kC
	ch = kD
	ci = kE
	cj = kF
	ck = kG
	cl = kH
	cm = kI
	goto v
a:
	AG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < AG {
		goto aO
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = AH
	if AH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	kl = ab
	km = H
	kn = J
	ko = K
	kp = L
	kq = N
	kr = O
	ks = P
	kt = Q
	ku = R
	kv = S
	kw = T
	kx = U
	ky = V
	kz = W
	kA = X
	kB = Y
	kC = Z
	kD = aa
	kE = ac
	kF = ad
	kG = I
	kH = ae
	kI = af
	goto aN
aP:
	cN = 0
	B = Ap
	H = Aq
	I = Ar
	J = As
	K = cN
	L = cN
	N = cN
	O = cN
	P = cN
	Q = cN
	R = At
	S = Au
	T = Av
	U = Aw
	V = Ax
	W = Ay
	X = Az
	Y = AA
	Z = AB
	aa = AC
	ab = AD
	ac = AE
	ad = AF
	ae = cN
	af = cN
	goto a
al:
	Ap = j5
	Aq = j6
	Ar = j7
	As = j8
	At = 0
	Au = j9
	Av = ka
	Aw = kb
	Ax = kc
	Ay = kd
	Az = ke
	AA = kf
	AB = kg
	AC = kh
	AD = ki
	AE = kj
	AF = kk
	goto aP
aQ:
	j5 = Aa
	j6 = Ab
	j7 = Ac
	j8 = Ad
	j9 = 0
	ka = Ae
	kb = Af
	kc = Ag
	kd = Ah
	ke = Ai
	kf = Aj
	kg = Ak
	kh = Al
	ki = Am
	kj = An
	kk = Ao
	goto al
aR:
	Aa = zW
	Ab = zX
	Ac = zY
	Ad = zZ
	Ae = 0
	Af = z0
	Ag = z1
	Ah = z2
	Ai = z3
	Aj = z4
	Ak = z5
	Al = z6
	Am = z7
	An = z8
	Ao = z9
	goto aQ
aS:
	zW = zJ
	zX = zK
	zY = zL
	zZ = zM
	z0 = 0
	z1 = zN
	z2 = zO
	z3 = zP
	z4 = zQ
	z5 = zR
	z6 = zS
	z7 = zT
	z8 = zU
	z9 = zV
	goto aR
am:
	zJ = jT
	zK = jU
	zL = jV
	zM = jW
	zN = 0
	zO = jX
	zP = jY
	zQ = jZ
	zR = j0
	zS = j1
	zT = j2
	zU = j3
	zV = j4
	goto aS
aT:
	jT = zA
	jU = b
	jV = zB
	jW = zC
	jX = 0
	jY = zD
	jZ = zE
	j0 = zF
	j1 = e
	j2 = zG
	j3 = zH
	j4 = zI
	goto am
G:
	zA = hC
	zB = hD
	zC = hE
	zD = 0
	zE = hF
	zF = hG
	zG = hH
	zH = hI
	zI = hJ
	goto aT
z:
	hC = gn
	hD = gp
	hE = gq
	hF = 0
	hG = gr
	hH = gs
	hI = gt
	hJ = gu
	goto G
b:
	zz = 0
	gn = av
	gp = aw
	gq = ax
	gr = zz
	gs = ay
	gt = az
	gu = zz
	goto z
x:
	av = ff
	aw = fg
	ax = fh
	ay = fi
	az = 0
	goto b
c:
	zy = 0
	ff = aQ
	fg = zy
	fh = aR
	fi = zy
	goto x
an:
	hB = 0
	hC = jP
	hD = hB
	hE = jQ
	hF = jR
	hG = hB
	hH = jS
	hI = hB
	hJ = hB
	goto G
h:
	gm = 0
	zA = bc
	zB = gm
	zC = bd
	zD = be
	zE = gm
	zF = gm
	zG = bf
	zH = gm
	zI = gm
	goto aT
aU:
	fe = 0
	jT = zu
	jU = b
	jV = fe
	jW = zv
	jX = zw
	jY = fe
	jZ = fe
	j0 = fe
	j1 = e
	j2 = zx
	j3 = fe
	j4 = fe
	goto am
l:
	zu = bm
	zv = bn
	zw = bo
	zx = 0
	goto aU
d:
	jO = 0
	AS = jO
	AT = jO
	AU = aO
	AV = jO
	AW = aP
	goto eA
e:
	ff = aL
	fg = aM
	fh = aN
	fi = 0
	goto x
w:
	dU = 0
	zJ = dQ
	zK = b
	zL = dU
	zM = dR
	zN = dS
	zO = dU
	zP = dU
	zQ = dU
	zR = dU
	zS = e
	zT = dT
	zU = dU
	zV = dU
	goto aS
A:
	dQ = gj
	dR = gk
	dS = gl
	dT = 0
	goto w
m:
	y = 0
	bZ = bJ
	b0 = b
	b1 = bK
	b2 = bL
	b3 = y
	b4 = y
	b5 = y
	b6 = y
	b7 = y
	b8 = y
	b9 = y
	ca = y
	cb = y
	cc = y
	cd = y
	ce = y
	cf = y
	cg = y
	ch = e
	ci = y
	cj = y
	ck = y
	cl = y
	cm = y
	goto v
i:
	Pp = m.G1
	Pq = m.G15
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)))
	m.Env.PyErr_SetString(m, Pr, Pp+62409)
	a = m.M
	Ps = m.G5
	bJ = Ps
	bK = bb
	bL = 0
	goto m
j:
	v = 0
	kl = a9
	km = b
	kn = ba
	ko = v
	kp = v
	kq = v
	kr = v
	ks = v
	kt = v
	ku = v
	kv = v
	kw = v
	kx = v
	ky = v
	kz = v
	kA = v
	kB = v
	kC = v
	kD = e
	kE = v
	kF = v
	kG = v
	kH = v
	kI = v
	goto aN
o:
	zt = 0
	av = bW
	aw = zt
	ax = bX
	ay = zt
	az = bY
	goto b
aV:
	bW = aB
	bX = ew
	bY = zs
	goto o
s:
	cM = 0
	zW = cI
	zX = b
	zY = cM
	zZ = cJ
	z0 = cK
	z1 = cM
	z2 = cM
	z3 = cM
	z4 = cM
	z5 = cM
	z6 = e
	z7 = cL
	z8 = cM
	z9 = cM
	goto aR
H:
	cI = hy
	cJ = hz
	cK = hA
	cL = 0
	goto s
aW:
	bW = aC
	bX = ex
	bY = zr
	goto o
aX:
	bW = aD
	bX = ey
	bY = zq
	goto o
aY:
	bW = aE
	bX = eA
	bY = zp
	goto o
n:
	bV = 0
	Aa = bF
	Ab = b
	Ac = bV
	Ad = bG
	Ae = bH
	Af = bV
	Ag = bV
	Ah = bV
	Ai = bV
	Aj = bV
	Ak = bV
	Al = e
	Am = bI
	An = bV
	Ao = bV
	goto aQ
B:
	jN = 0
	gn = gf
	gp = jN
	gq = gg
	gr = jN
	gs = gh
	gt = jN
	gu = gi
	goto z
t:
	gf = cF
	gg = cG
	gh = 0
	gi = cH
	goto B
f:
	hx = 0
	AX = hx
	AY = hx
	AZ = aJ
	A0 = hx
	A1 = hx
	A2 = aK
	goto eB
aZ:
	ge = 0
	j5 = zg
	j6 = b
	j7 = zh
	j8 = zi
	j9 = zj
	ka = ge
	kb = ge
	kc = ge
	kd = ge
	ke = ge
	kf = zk
	kg = zl
	kh = e
	ki = zm
	kj = zn
	kk = zo
	goto al
a0:
	zg = y8
	zh = y9
	zi = za
	zj = zb
	zk = 0
	zl = zc
	zm = zd
	zn = ze
	zo = zf
	goto aZ
a1:
	hw = 0
	y8 = y4
	y9 = hw
	za = y5
	zb = y6
	zc = hw
	zd = y7
	ze = hw
	zf = hw
	goto a0
C:
	y4 = gb
	y5 = gc
	y6 = gd
	y7 = 0
	goto a1
a2:
	gn = yY
	gp = yZ
	gq = y0
	gr = y1
	gs = y2
	gt = y3
	gu = 0
	goto z
a3:
	yY = yT
	yZ = yU
	y0 = yV
	y1 = yW
	y2 = yX
	y3 = 0
	goto a2
a4:
	yT = yP
	yU = g
	yV = yQ
	yW = yR
	yX = yS
	goto a3
a5:
	bZ = i
	b0 = b
	b1 = yz
	b2 = yA
	b3 = yB
	b4 = yC
	b5 = yD
	b6 = yE
	b7 = yF
	b8 = yG
	b9 = yH
	ca = yI
	cb = yJ
	cc = yK
	cd = yL
	ce = yM
	cf = 0
	cg = p
	ch = e
	ci = k
	cj = n
	ck = g
	cl = yN
	cm = yO
	goto v
a6:
	yz = yk
	yA = yl
	yB = ym
	yC = yn
	yD = yo
	yE = yp
	yF = yq
	yG = yr
	yH = ys
	yI = yt
	yJ = yu
	yK = yv
	yL = yw
	yM = 0
	yN = yx
	yO = yy
	goto a5
a7:
	yk = x6
	yl = x7
	ym = x8
	yn = x9
	yo = ya
	yp = yb
	yq = yc
	yr = yd
	ys = ye
	yt = yf
	yu = yg
	yv = yh
	yw = 0
	yx = yi
	yy = yj
	goto a6
a8:
	x6 = xT
	x7 = xU
	x8 = xV
	x9 = xW
	ya = xX
	yb = xY
	yc = xZ
	yd = x0
	ye = x1
	yf = x2
	yg = x3
	yh = 0
	yi = x4
	yj = x5
	goto a7
a9:
	xT = xH
	xU = xI
	xV = xJ
	xW = xK
	xX = xL
	xY = xM
	xZ = xN
	x0 = xO
	x1 = xP
	x2 = xQ
	x3 = 0
	x4 = xR
	x5 = xS
	goto a8
ba:
	xH = xw
	xI = xx
	xJ = xy
	xK = xz
	xL = xA
	xM = xB
	xN = xC
	xO = xD
	xP = xE
	xQ = 0
	xR = xF
	xS = xG
	goto a9
bb:
	xw = xm
	xx = xn
	xy = xo
	xz = xp
	xA = xq
	xB = xr
	xC = xs
	xD = xt
	xE = 0
	xF = xu
	xG = xv
	goto ba
bc:
	xm = xd
	xn = xe
	xo = xf
	xp = xg
	xq = xh
	xr = xi
	xs = xj
	xt = 0
	xu = xk
	xv = xl
	goto bb
bd:
	xd = w5
	xe = w6
	xf = w7
	xg = w8
	xh = w9
	xi = xa
	xj = 0
	xk = xb
	xl = xc
	goto bc
be:
	w5 = wY
	w6 = wZ
	w7 = w0
	w8 = w1
	w9 = w2
	xa = 0
	xb = w3
	xc = w4
	goto bd
bf:
	wY = wS
	wZ = wT
	w0 = wU
	w1 = wV
	w2 = wW
	w3 = wX
	w4 = 0
	goto be
bg:
	wS = wN
	wT = wO
	wU = wP
	wV = wQ
	wW = wR
	wX = 0
	goto bf
bh:
	wN = wJ
	wO = wK
	wP = wL
	wQ = wM
	wR = 0
	goto bg
bi:
	wJ = wG
	wK = wH
	wL = wI
	wM = 0
	goto bh
D:
	wF = 0
	yT = f8
	yU = wF
	yV = f9
	yW = ga
	yX = wF
	goto a3
p:
	fd = 0
	A3 = fd
	A4 = fd
	A5 = bU
	A6 = fd
	A7 = fd
	A8 = fd
	A9 = fd
	goto eC
ao:
	hv = 0
	hC = G
	hD = hv
	hE = jL
	hF = t
	hG = jM
	hH = hv
	hI = hv
	hJ = hv
	goto G
eH:
	lG = 3
	DS = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[28])))
	ei = Fn6214(m, c6, lH)
	a = m.M
	if ei == 0 {
		aQ = c6
		aR = lG
		goto c
	}
	lI = 0
	DT = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[17])))
	DV = m.Env.PyDict_SetItem(m, DU, lH, ei)
	a = m.M
	if !(lI <= DV) {
		jP = c6
		jQ = lG
		jR = lI
		jS = ei
		goto an
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < lJ {
		goto bj
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = lK
	if lK != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bj:
	lL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lL {
		goto bk
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lM
	if lM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bk:
	lN = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = DW
	iT = 0
	DX = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[31])))
	c7 = Fn6213(m, DX, b+96, 1, iT, iT)
	a = m.M
	if c7 == 0 {
		aS = 4
		aT = iT
		goto g
	}
	lO = 4
	DY = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[30])))
	ej = Fn6214(m, c7, lP)
	a = m.M
	if ej == 0 {
		aQ = c7
		aR = lO
		goto c
	}
	lQ = 0
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[17])))
	D1 = m.Env.PyDict_SetItem(m, D0, lP, ej)
	a = m.M
	if !(lQ <= D1) {
		jP = c7
		jQ = lO
		jR = lQ
		jS = ej
		goto an
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < lR {
		goto bl
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = lS
	if lS != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bl:
	lT = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lT {
		goto bm
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lU
	if lU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bm:
	D2 = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lV
	iU = 0
	c8 = Fn6213(m, lV, b+96, 1, iU, iU)
	a = m.M
	if c8 == 0 {
		aS = 5
		aT = iU
		goto g
	}
	lW = 5
	D3 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[32])))
	ek = Fn6214(m, c8, lX)
	a = m.M
	if ek == 0 {
		aQ = c8
		aR = lW
		goto c
	}
	lY = 0
	D4 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[17])))
	D6 = m.Env.PyDict_SetItem(m, D5, lX, ek)
	a = m.M
	if !(lY <= D6) {
		jP = c8
		jQ = lW
		jR = lY
		jS = ek
		goto an
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < lZ {
		goto bn
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = l1
	if l1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bn:
	l2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < l2 {
		goto bo
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = l3
	if l3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bo:
	iV = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D7
	D8 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D8
	iW = 0
	D9 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[35])))
	bq = Fn6213(m, D9, b+96, 2, iW, iW)
	a = m.M
	if bq == 0 {
		aS = 6
		aT = iW
		goto g
	}
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[34])))
	gE = 6
	l6 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[33])))
	el = Fn6214(m, bq, l6)
	a = m.M
	if el == 0 {
		aQ = bq
		aR = gE
		goto c
	}
	l7 = 0
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[17])))
	Ec = m.Env.PyDict_SetItem(m, Eb, l6, el)
	a = m.M
	if !(l7 <= Ec) {
		bc = bq
		bd = gE
		be = l7
		bf = el
		goto h
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < l8 {
		goto bp
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = l9
	if l9 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bp:
	em = Fn6214(m, bq, l5)
	a = m.M
	if em == 0 {
		aQ = bq
		aR = gE
		goto c
	}
	ma = 0
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[17])))
	Ef = m.Env.PyDict_SetItem(m, Ee, l5, em)
	a = m.M
	if !(ma <= Ef) {
		bc = bq
		bd = gE
		be = ma
		bf = em
		goto h
	}
	mb = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mb {
		goto bq
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = mc
	if mc != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bq:
	md = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < md {
		goto br
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = me
	if me != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
br:
	iX = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Eh
	iY = 0
	Ei = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[38])))
	br = Fn6213(m, Ei, b+96, 2, iY, iY)
	a = m.M
	if br == 0 {
		aS = 7
		aT = iY
		goto g
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[37])))
	gF = 7
	mh = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[36])))
	en = Fn6214(m, br, mh)
	a = m.M
	if en == 0 {
		aQ = br
		aR = gF
		goto c
	}
	mi = 0
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[17])))
	El = m.Env.PyDict_SetItem(m, Ek, mh, en)
	a = m.M
	if !(mi <= El) {
		bc = br
		bd = gF
		be = mi
		bf = en
		goto h
	}
	mj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < mj {
		goto bs
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = mk
	if mk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bs:
	eo = Fn6214(m, br, mg)
	a = m.M
	if eo == 0 {
		aQ = br
		aR = gF
		goto c
	}
	ml = 0
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[17])))
	Eo = m.Env.PyDict_SetItem(m, En, mg, eo)
	a = m.M
	if !(ml <= Eo) {
		bc = br
		bd = gF
		be = ml
		bf = eo
		goto h
	}
	mm = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < mm {
		goto bt
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = mn
	if mn != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bt:
	mo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mo {
		goto bu
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mp
	if mp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bu:
	fE = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ep
	Eq = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Eq
	Er = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Er
	Es = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Es
	iZ = 0
	Et = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[43])))
	D = Fn6213(m, Et, b+96, 4, iZ, iZ)
	a = m.M
	if D == 0 {
		aS = 9
		aT = iZ
		goto g
	}
	gG = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[42])))
	mr = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[41])))
	ms = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[40])))
	cp = 9
	mt = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[39])))
	ep = Fn6214(m, D, mt)
	a = m.M
	if ep == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mu = 0
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[17])))
	Ew = m.Env.PyDict_SetItem(m, Ev, mt, ep)
	a = m.M
	if !(mu <= Ew) {
		bc = D
		bd = cp
		be = mu
		bf = ep
		goto h
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mv {
		goto bv
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = mw
	if mw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bv:
	eq = Fn6214(m, D, ms)
	a = m.M
	if eq == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mx = 0
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[17])))
	Ez = m.Env.PyDict_SetItem(m, Ey, ms, eq)
	a = m.M
	if !(mx <= Ez) {
		bc = D
		bd = cp
		be = mx
		bf = eq
		goto h
	}
	my = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < my {
		goto bw
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = mz
	if mz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bw:
	er = Fn6214(m, D, mr)
	a = m.M
	if er == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mA = 0
	EA = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[17])))
	EC = m.Env.PyDict_SetItem(m, EB, mr, er)
	a = m.M
	if !(mA <= EC) {
		bc = D
		bd = cp
		be = mA
		bf = er
		goto h
	}
	mB = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < mB {
		goto bx
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = mC
	if mC != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bx:
	es = Fn6214(m, D, mq)
	a = m.M
	if es == 0 {
		aQ = D
		aR = cp
		goto c
	}
	mD = 0
	ED = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[17])))
	EF = m.Env.PyDict_SetItem(m, EE, mq, es)
	a = m.M
	if !(mD <= EF) {
		bc = D
		bd = cp
		be = mD
		bf = es
		goto h
	}
	mE = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mE {
		goto by
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = mF
	if mF != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
by:
	mG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mG {
		goto bz
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mH
	if mH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bz:
	mI = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = EG
	i0 = 0
	EH = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[43])))
	c9 = Fn6213(m, EH, b+96, 1, i0, i0)
	a = m.M
	if c9 == 0 {
		aS = 10
		aT = i0
		goto g
	}
	mJ = 10
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[44])))
	et = Fn6214(m, c9, EJ)
	a = m.M
	if et == 0 {
		aQ = c9
		aR = mJ
		goto c
	}
	mK = 0
	mL = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[17])))
	EL = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[45])))
	EM = m.Env.PyDict_SetItem(m, EK, EL, et)
	a = m.M
	if !(mK <= EM) {
		bc = c9
		bd = mJ
		be = mK
		bf = et
		goto h
	}
	mM = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mM {
		goto bA
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = mN
	if mN != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bA:
	mO = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mO {
		goto bB
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = mP
	if mP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bB:
	i1 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = EN
	EO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[47])))
	mQ = 1
	EP = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[48])))
	da = Fn6213(m, EO, b+96, mQ, EP, mQ)
	a = m.M
	if da == 0 {
		aS = 12
		aT = 0
		goto g
	}
	mR = 12
	EQ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[46])))
	eu = Fn6214(m, da, mS)
	a = m.M
	if eu == 0 {
		aQ = da
		aR = mR
		goto c
	}
	mT = 0
	ER = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[17])))
	ET = m.Env.PyDict_SetItem(m, ES, mS, eu)
	a = m.M
	if !(mT <= ET) {
		bc = da
		bd = mR
		be = mT
		bf = eu
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < mU {
		goto bC
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = mV
	if mV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bC:
	mW = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mW {
		goto bD
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mX
	if mX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bD:
	i2 = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = EU
	EV = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[50])))
	mY = 1
	EW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[51])))
	db = Fn6213(m, EV, b+96, mY, EW, mY)
	a = m.M
	if db == 0 {
		aS = 13
		aT = 0
		goto g
	}
	mZ = 13
	EX = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[49])))
	ev = Fn6214(m, db, m0)
	a = m.M
	if ev == 0 {
		aL = db
		aM = 0
		aN = mZ
		goto e
	}
	m1 = 0
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[17])))
	E0 = m.Env.PyDict_SetItem(m, EZ, m0, ev)
	a = m.M
	if !(m1 <= E0) {
		bc = db
		bd = mZ
		be = m1
		bf = ev
		goto h
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < m2 {
		goto bE
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = m3
	if m3 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bE:
	m4 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < m4 {
		goto bF
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = m5
	if m5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bF:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[36])))
	bM = Fn6215(m, E2)
	a = m.M
	if bM == 0 {
		aS = 15
		aT = 0
		goto g
	}
	E3 = m.G18
	if bM == E3 {
		goto ap
	}
	E4 = m.G17
	if bM == E4 {
		goto ap
	}
	E5 = m.G5
	if bM == E5 {
		goto ap
	}
	m6 = 0
	E6 = m.Env.PyObject_IsTrue(m, bM)
	a = m.M
	if !(m6 <= E6) {
		aL = bM
		aM = m6
		aN = 15
		goto e
	}
ap:
	m7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < m7 {
		goto bG
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = m8
	if m8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bG:
	m9 = 0
	cq = m.Env.PySet_New(m, m9)
	a = m.M
	if cq == 0 {
		aS = 18
		aT = m9
		goto g
	}
	na = 0
	nb = 18
	E7 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[52])))
	E9 = m.Env.PySet_Add(m, cq, E8)
	a = m.M
	if !(na <= E9) {
		bc = cq
		bd = nb
		be = na
		bf = 0
		goto h
	}
	nc = 0
	nd = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[17])))
	Fb = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[53])))
	Fc = m.Env.PyDict_SetItem(m, Fa, Fb, cq)
	a = m.M
	if Fc < nc {
		bm = cq
		bn = nb
		bo = nc
		goto l
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ne {
		goto bH
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nf
	if nf != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bH:
	ng = 0
	cr = m.Env.PySet_New(m, ng)
	a = m.M
	if cr == 0 {
		aS = 19
		aT = ng
		goto g
	}
	nh = 0
	ni = 19
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[54])))
	Ff = m.Env.PySet_Add(m, cr, Fe)
	a = m.M
	if Ff < nh {
		bm = cr
		bn = ni
		bo = nh
		goto l
	}
	nj = 0
	nk = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[17])))
	Fh = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[55])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, cr)
	a = m.M
	if Fi < nj {
		bm = cr
		bn = ni
		bo = nj
		goto l
	}
	nl = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nl {
		goto bI
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nm
	if nm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bI:
	nn = 0
	bs = m.Env.PySet_New(m, nn)
	a = m.M
	if bs == 0 {
		aS = 20
		aT = nn
		goto g
	}
	no = 0
	i3 = 20
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[56])))
	Fl = m.Env.PySet_Add(m, bs, Fk)
	a = m.M
	if Fl < no {
		bm = bs
		bn = i3
		bo = no
		goto l
	}
	np = 0
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[57])))
	Fo = m.Env.PySet_Add(m, bs, Fn)
	a = m.M
	if Fo < np {
		bm = bs
		bn = i3
		bo = np
		goto l
	}
	nq = 0
	nr = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[17])))
	Fq = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[58])))
	Fr = m.Env.PyDict_SetItem(m, Fp, Fq, bs)
	a = m.M
	if Fr < nq {
		bm = bs
		bn = i3
		bo = nq
		goto l
	}
	ns = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ns {
		goto bJ
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nt
	if nt != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bJ:
	nu = 0
	ao = m.Env.PySet_New(m, nu)
	a = m.M
	if ao == 0 {
		aO = 21
		aP = nu
		goto d
	}
	nv = 0
	fF = 21
	Fs = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[59])))
	Fu = m.Env.PySet_Add(m, ao, Ft)
	a = m.M
	if Fu < nv {
		bm = ao
		bn = fF
		bo = nv
		goto l
	}
	nw = 0
	Fv = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[60])))
	Fx = m.Env.PySet_Add(m, ao, Fw)
	a = m.M
	if Fx < nw {
		bm = ao
		bn = fF
		bo = nw
		goto l
	}
	nx = 0
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[61])))
	FA = m.Env.PySet_Add(m, ao, Fz)
	a = m.M
	if FA < nx {
		bm = ao
		bn = fF
		bo = nx
		goto l
	}
	ny = 0
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[62])))
	FD = m.Env.PySet_Add(m, ao, FC)
	a = m.M
	if FD < ny {
		bm = ao
		bn = fF
		bo = ny
		goto l
	}
	nz = 0
	nA = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[17])))
	FF = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[63])))
	FG = m.Env.PyDict_SetItem(m, FE, FF, ao)
	a = m.M
	if FG < nz {
		bm = ao
		bn = fF
		bo = nz
		goto l
	}
	nB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nB {
		goto bK
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nC
	if nC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bK:
	nD = 0
	aU = m.Env.PySet_New(m, nD)
	a = m.M
	if aU == 0 {
		aO = 22
		aP = nD
		goto d
	}
	nE = 0
	FH = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[64])))
	FJ = m.Env.PySet_Add(m, aU, FI)
	a = m.M
	if !(nE <= FJ) {
		bJ = aU
		bK = 22
		bL = nE
		goto m
	}
	gH = 22
	i4 = 0
	FK = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[63])))
	dc = Fn6215(m, FL)
	a = m.M
	if dc == i4 {
		aL = aU
		aM = i4
		aN = gH
		goto e
	}
	FM = m.G5
	if dc == FM {
		FN = m.G1
		FO = m.G15
		FP = *(*int32)(unsafe.Add(a, uint32(FO)))
		m.Env.PyErr_SetString(m, FP, FN+62409)
		a = m.M
		FQ = m.G5
		ff = aU
		fg = i4
		fh = gH
		fi = FQ
		goto x
	}
	nF = 0
	FR = Fn6216(m, aU, dc)
	a = m.M
	if !(nF <= FR) {
		zu = aU
		zv = gH
		zw = nF
		zx = dc
		goto aU
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nG {
		goto bL
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nH
	if nH != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bL:
	nI = 0
	nJ = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[17])))
	FT = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[65])))
	FU = m.Env.PyDict_SetItem(m, FS, FT, aU)
	a = m.M
	if FU < nI {
		gj = aU
		gk = gH
		gl = nI
		goto A
	}
	nK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nK {
		goto bM
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nL
	if nL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bM:
	nM = 0
	cs = m.Env.PySet_New(m, nM)
	a = m.M
	if cs == 0 {
		aO = 23
		aP = nM
		goto d
	}
	nN = 0
	nO = 23
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[66])))
	FX = m.Env.PySet_Add(m, cs, FW)
	a = m.M
	if FX < nN {
		gj = cs
		gk = nO
		gl = nN
		goto A
	}
	nP = 0
	nQ = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[17])))
	FZ = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[67])))
	F0 = m.Env.PyDict_SetItem(m, FY, FZ, cs)
	a = m.M
	if F0 < nP {
		gj = cs
		gk = nO
		gl = nP
		goto A
	}
	nR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nR {
		goto bN
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nS
	if nS != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bN:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[58])))
	dd = Fn6215(m, F2)
	a = m.M
	if dd == 0 {
		aO = 26
		aP = 0
		goto d
	}
	F3 = m.G5
	if dd == F3 {
		bb = 26
		goto i
	}
	q = m.Env.PySet_New(m, dd)
	a = m.M
	if q == 0 {
		a9 = dd
		ba = 25
		goto j
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nT {
		goto bO
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nU
	if nU != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bO:
	i5 = 27
	nV = 0
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[53])))
	de = Fn6215(m, F5)
	a = m.M
	if de == 0 {
		aL = q
		aM = nV
		aN = i5
		goto e
	}
	F6 = m.G5
	if de == F6 {
		F7 = m.G1
		F8 = m.G15
		F9 = *(*int32)(unsafe.Add(a, uint32(F8)))
		m.Env.PyErr_SetString(m, F9, F7+62409)
		a = m.M
		Ga = m.G5
		ff = q
		fg = nV
		fh = i5
		fi = Ga
		goto x
	}
	nW = 0
	Gb = Fn6216(m, q, de)
	a = m.M
	if !(nW <= Gb) {
		dQ = q
		dR = i5
		dS = nW
		dT = de
		goto w
	}
	nX = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nX {
		goto bP
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nY
	if nY != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bP:
	nZ = 0
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[68])))
	Ge = m.Env.PySet_Add(m, q, Gd)
	a = m.M
	if !(nZ <= Ge) {
		aL = q
		aM = nZ
		aN = 28
		goto e
	}
	n0 = 0
	Gf = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[69])))
	Gh = m.Env.PySet_Add(m, q, Gg)
	a = m.M
	if !(n0 <= Gh) {
		aL = q
		aM = n0
		aN = 29
		goto e
	}
	n1 = 0
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[70])))
	Gk = m.Env.PySet_Add(m, q, Gj)
	a = m.M
	if !(n1 <= Gk) {
		aL = q
		aM = n1
		aN = 30
		goto e
	}
	n2 = 0
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[71])))
	Gn = m.Env.PySet_Add(m, q, Gm)
	a = m.M
	if !(n2 <= Gn) {
		aL = q
		aM = n2
		aN = 31
		goto e
	}
	n3 = 0
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[72])))
	Gq = m.Env.PySet_Add(m, q, Gp)
	a = m.M
	if !(n3 <= Gq) {
		aL = q
		aM = n3
		aN = 32
		goto e
	}
	n4 = 0
	Gr = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[73])))
	Gt = m.Env.PySet_Add(m, q, Gs)
	a = m.M
	if !(n4 <= Gt) {
		aL = q
		aM = n4
		aN = 33
		goto e
	}
	n5 = 0
	n6 = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[17])))
	Gv = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[74])))
	Gw = m.Env.PyDict_SetItem(m, Gu, Gv, q)
	a = m.M
	if !(n5 <= Gw) {
		aL = q
		aM = n5
		aN = 25
		goto e
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < n7 {
		goto bQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = n8
	if n8 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bQ:
	Gx = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[58])))
	df = Fn6215(m, Gy)
	a = m.M
	if df == 0 {
		aO = 35
		aP = 0
		goto d
	}
	Gz = m.G5
	if df == Gz {
		bb = 35
		goto i
	}
	bt = m.Env.PySet_New(m, df)
	a = m.M
	if bt == 0 {
		a9 = df
		ba = 35
		goto j
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < n9 {
		goto bR
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oa
	if oa != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bR:
	gI = 35
	ob = 0
	GA = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[53])))
	dg = Fn6215(m, GB)
	a = m.M
	if dg == 0 {
		aL = bt
		aM = ob
		aN = gI
		goto e
	}
	GC = m.G5
	if dg == GC {
		GD = m.G1
		GE = m.G15
		GF = *(*int32)(unsafe.Add(a, uint32(GE)))
		m.Env.PyErr_SetString(m, GF, GD+62409)
		a = m.M
		GG = m.G5
		ff = bt
		fg = ob
		fh = gI
		fi = GG
		goto x
	}
	oc = 0
	GH = Fn6216(m, bt, dg)
	a = m.M
	if !(oc <= GH) {
		dQ = bt
		dR = gI
		dS = oc
		dT = dg
		goto w
	}
	od = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < od {
		goto bS
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oe
	if oe != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bS:
	of = 0
	og = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[17])))
	GJ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[75])))
	GK = m.Env.PyDict_SetItem(m, GI, GJ, bt)
	a = m.M
	if !(of <= GK) {
		gj = bt
		gk = gI
		gl = of
		goto A
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oh {
		goto bT
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oi
	if oi != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bT:
	GL = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[58])))
	dh = Fn6215(m, GM)
	a = m.M
	if dh == 0 {
		aO = 37
		aP = 0
		goto d
	}
	GN = m.G5
	if dh == GN {
		bb = 37
		goto i
	}
	ap = m.Env.PySet_New(m, dh)
	a = m.M
	if ap == 0 {
		a9 = dh
		ba = 37
		goto j
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oj {
		goto bU
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ok
	if ok != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bU:
	di = 37
	ol = 0
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[53])))
	dj = Fn6215(m, GP)
	a = m.M
	if dj == 0 {
		aL = ap
		aM = ol
		aN = di
		goto e
	}
	GQ = m.G5
	if dj == GQ {
		GR = m.G1
		GS = m.G15
		GT = *(*int32)(unsafe.Add(a, uint32(GS)))
		m.Env.PyErr_SetString(m, GT, GR+62409)
		a = m.M
		GU = m.G5
		ff = ap
		fg = ol
		fh = di
		fi = GU
		goto x
	}
	om = 0
	GV = Fn6216(m, ap, dj)
	a = m.M
	if !(om <= GV) {
		dQ = ap
		dR = di
		dS = om
		dT = dj
		goto w
	}
	on = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < on {
		goto bV
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = oo
	if oo != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bV:
	op = 0
	GW = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[55])))
	dk = Fn6215(m, GX)
	a = m.M
	if dk == 0 {
		bW = ap
		bX = di
		bY = op
		goto o
	}
	GY = m.G5
	if dk == GY {
		GZ = m.G1
		G2 = m.G15
		G4 = *(*int32)(unsafe.Add(a, uint32(G2)))
		m.Env.PyErr_SetString(m, G4, GZ+62409)
		a = m.M
		Ha = m.G5
		av = ap
		aw = 0
		ax = di
		ay = Ha
		az = op
		goto b
	}
	oq = 0
	Hb = Fn6216(m, ap, dk)
	a = m.M
	if !(oq <= Hb) {
		dQ = ap
		dR = di
		dS = oq
		dT = dk
		goto w
	}
	or = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < or {
		goto bW
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = os
	if os != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bW:
	ot = 0
	ou = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[17])))
	Hd = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[76])))
	He = m.Env.PyDict_SetItem(m, Hc, Hd, ap)
	a = m.M
	if !(ot <= He) {
		gj = ap
		gk = di
		gl = ot
		goto A
	}
	ov = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ov {
		goto bX
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ow
	if ow != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bX:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[58])))
	dl = Fn6215(m, Hg)
	a = m.M
	if dl == 0 {
		aO = 38
		aP = 0
		goto d
	}
	Hh = m.G5
	if dl == Hh {
		bb = 38
		goto i
	}
	aB = m.Env.PySet_New(m, dl)
	a = m.M
	if aB == 0 {
		a9 = dl
		ba = 38
		goto j
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ox {
		goto bY
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = oy
	if oy != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bY:
	ew = 38
	i6 = 0
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[53])))
	dm = Fn6215(m, Hj)
	a = m.M
	if dm == i6 {
		zs = i6
		goto aV
	}
	Hk = m.G5
	if dm == Hk {
		Hl = m.G1
		Hm = m.G15
		Hn = *(*int32)(unsafe.Add(a, uint32(Hm)))
		m.Env.PyErr_SetString(m, Hn, Hl+62409)
		a = m.M
		Ho = m.G5
		av = aB
		aw = 0
		ax = ew
		ay = Ho
		az = i6
		goto b
	}
	oz = 0
	Hp = Fn6216(m, aB, dm)
	a = m.M
	if !(oz <= Hp) {
		dQ = aB
		dR = ew
		dS = oz
		dT = dm
		goto w
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oA {
		goto bZ
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = oB
	if oB != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bZ:
	i7 = 0
	Hq = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[55])))
	dn = Fn6215(m, Hr)
	a = m.M
	if dn == i7 {
		zs = i7
		goto aV
	}
	Hs = m.G5
	if dn == Hs {
		Ht = m.G1
		Hu = m.G15
		Hv = *(*int32)(unsafe.Add(a, uint32(Hu)))
		m.Env.PyErr_SetString(m, Hv, Ht+62409)
		a = m.M
		Hw = m.G5
		av = aB
		aw = 0
		ax = ew
		ay = Hw
		az = i7
		goto b
	}
	oC = 0
	Hx = Fn6216(m, aB, dn)
	a = m.M
	if !(oC <= Hx) {
		dQ = aB
		dR = ew
		dS = oC
		dT = dn
		goto w
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < oD {
		goto b0
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = oE
	if oE != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
b0:
	oF = 0
	oG = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[17])))
	Hz = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[77])))
	HA = m.Env.PyDict_SetItem(m, Hy, Hz, aB)
	a = m.M
	if !(oF <= HA) {
		hy = aB
		hz = ew
		hA = oF
		goto H
	}
	oH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < oH {
		goto b1
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = oI
	if oI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
b1:
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[58])))
	do = Fn6215(m, HC)
	a = m.M
	if do == 0 {
		aO = 39
		aP = 0
		goto d
	}
	HD = m.G5
	if do == HD {
		bb = 39
		goto i
	}
	aC = m.Env.PySet_New(m, do)
	a = m.M
	if aC == 0 {
		a9 = do
		ba = 39
		goto j
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < oJ {
		goto b2
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = oK
	if oK != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b2:
	ex = 39
	i8 = 0
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[53])))
	dp = Fn6215(m, HF)
	a = m.M
	if dp == i8 {
		zr = i8
		goto aW
	}
	HG = m.G5
	if dp == HG {
		HH = m.G1
		HI = m.G15
		HJ = *(*int32)(unsafe.Add(a, uint32(HI)))
		m.Env.PyErr_SetString(m, HJ, HH+62409)
		a = m.M
		HK = m.G5
		av = aC
		aw = 0
		ax = ex
		ay = HK
		az = i8
		goto b
	}
	oL = 0
	HL = Fn6216(m, aC, dp)
	a = m.M
	if !(oL <= HL) {
		cI = aC
		cJ = ex
		cK = oL
		cL = dp
		goto s
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oM {
		goto b3
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oN
	if oN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
b3:
	i9 = 0
	HM = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[55])))
	dq = Fn6215(m, HN)
	a = m.M
	if dq == i9 {
		zr = i9
		goto aW
	}
	HO = m.G5
	if dq == HO {
		HP = m.G1
		HQ = m.G15
		HR = *(*int32)(unsafe.Add(a, uint32(HQ)))
		m.Env.PyErr_SetString(m, HR, HP+62409)
		a = m.M
		HS = m.G5
		av = aC
		aw = 0
		ax = ex
		ay = HS
		az = i9
		goto b
	}
	oO = 0
	HT = Fn6216(m, aC, dq)
	a = m.M
	if !(oO <= HT) {
		cI = aC
		cJ = ex
		cK = oO
		cL = dq
		goto s
	}
	oP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oP {
		goto b4
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oQ
	if oQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
b4:
	oR = 0
	oS = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[17])))
	HV = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[78])))
	HW = m.Env.PyDict_SetItem(m, HU, HV, aC)
	a = m.M
	if !(oR <= HW) {
		hy = aC
		hz = ex
		hA = oR
		goto H
	}
	oT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oT {
		goto b5
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oU
	if oU != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b5:
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[58])))
	dr = Fn6215(m, HY)
	a = m.M
	if dr == 0 {
		aO = 40
		aP = 0
		goto d
	}
	HZ = m.G5
	if dr == HZ {
		bb = 40
		goto i
	}
	aD = m.Env.PySet_New(m, dr)
	a = m.M
	if aD == 0 {
		a9 = dr
		ba = 40
		goto j
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oV {
		goto b6
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = oW
	if oW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
b6:
	ey = 40
	ja = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[53])))
	ds = Fn6215(m, H1)
	a = m.M
	if ds == ja {
		zq = ja
		goto aX
	}
	H2 = m.G5
	if ds == H2 {
		H3 = m.G1
		H4 = m.G15
		H5 = *(*int32)(unsafe.Add(a, uint32(H4)))
		m.Env.PyErr_SetString(m, H5, H3+62409)
		a = m.M
		H6 = m.G5
		av = aD
		aw = 0
		ax = ey
		ay = H6
		az = ja
		goto b
	}
	oX = 0
	H7 = Fn6216(m, aD, ds)
	a = m.M
	if !(oX <= H7) {
		cI = aD
		cJ = ey
		cK = oX
		cL = ds
		goto s
	}
	oY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < oY {
		goto b7
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = oZ
	if oZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
b7:
	jb = 0
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[55])))
	dt = Fn6215(m, H9)
	a = m.M
	if dt == jb {
		zq = jb
		goto aX
	}
	Ia = m.G5
	if dt == Ia {
		Ib = m.G1
		Ic = m.G15
		Id = *(*int32)(unsafe.Add(a, uint32(Ic)))
		m.Env.PyErr_SetString(m, Id, Ib+62409)
		a = m.M
		Ie = m.G5
		av = aD
		aw = 0
		ax = ey
		ay = Ie
		az = jb
		goto b
	}
	o0 = 0
	If = Fn6216(m, aD, dt)
	a = m.M
	if !(o0 <= If) {
		cI = aD
		cJ = ey
		cK = o0
		cL = dt
		goto s
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < o1 {
		goto b8
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = o2
	if o2 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
b8:
	o3 = 0
	o4 = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[17])))
	Ih = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[79])))
	Ii = m.Env.PyDict_SetItem(m, Ig, Ih, aD)
	a = m.M
	if !(o3 <= Ii) {
		hy = aD
		hz = ey
		hA = o3
		goto H
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < o5 {
		goto b9
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = o6
	if o6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b9:
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[58])))
	ez = Fn6215(m, Ik)
	a = m.M
	if ez == 0 {
		aO = 41
		aP = 0
		goto d
	}
	o7 = 0
	o8 = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[17])))
	Im = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[80])))
	In = m.Env.PyDict_SetItem(m, Il, Im, ez)
	a = m.M
	if !(o7 <= In) {
		bW = ez
		bX = 41
		bY = o7
		goto o
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < o9 {
		goto ca
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = pa
	if pa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
ca:
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[58])))
	du = Fn6215(m, Ip)
	a = m.M
	if du == 0 {
		aO = 42
		aP = 0
		goto d
	}
	Iq = m.G5
	if du == Iq {
		bb = 42
		goto i
	}
	bu = m.Env.PySet_New(m, du)
	a = m.M
	if bu == 0 {
		a9 = du
		ba = 42
		goto j
	}
	pb = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pb {
		goto cb
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pc
	if pc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cb:
	gJ = 42
	pd = 0
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[55])))
	dv = Fn6215(m, Is)
	a = m.M
	if dv == 0 {
		bW = bu
		bX = gJ
		bY = pd
		goto o
	}
	It = m.G5
	if dv == It {
		Iu = m.G1
		Iv = m.G15
		Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
		m.Env.PyErr_SetString(m, Iw, Iu+62409)
		a = m.M
		Ix = m.G5
		av = bu
		aw = 0
		ax = gJ
		ay = Ix
		az = pd
		goto b
	}
	pe = 0
	Iy = Fn6216(m, bu, dv)
	a = m.M
	if !(pe <= Iy) {
		cI = bu
		cJ = gJ
		cK = pe
		cL = dv
		goto s
	}
	pf = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pf {
		goto cc
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pg
	if pg != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cc:
	ph = 0
	pi = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[17])))
	IA = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[81])))
	IB = m.Env.PyDict_SetItem(m, Iz, IA, bu)
	a = m.M
	if !(ph <= IB) {
		hy = bu
		hz = gJ
		hA = ph
		goto H
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pj {
		goto cd
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pk
	if pk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cd:
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[65])))
	dw = Fn6215(m, ID)
	a = m.M
	if dw == 0 {
		aO = 44
		aP = 0
		goto d
	}
	IE = m.G5
	if dw == IE {
		bb = 44
		goto i
	}
	aE = m.Env.PySet_New(m, dw)
	a = m.M
	if aE == 0 {
		a9 = dw
		ba = 44
		goto j
	}
	pl = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pl {
		goto ce
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pm
	if pm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
ce:
	eA = 44
	jc = 0
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[67])))
	dx = Fn6215(m, IG)
	a = m.M
	if dx == jc {
		zp = jc
		goto aY
	}
	IH = m.G5
	if dx == IH {
		II = m.G1
		IJ = m.G15
		IK = *(*int32)(unsafe.Add(a, uint32(IJ)))
		m.Env.PyErr_SetString(m, IK, II+62409)
		a = m.M
		IL = m.G5
		av = aE
		aw = 0
		ax = eA
		ay = IL
		az = jc
		goto b
	}
	pn = 0
	IM = Fn6216(m, aE, dx)
	a = m.M
	if !(pn <= IM) {
		cI = aE
		cJ = eA
		cK = pn
		cL = dx
		goto s
	}
	po = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < po {
		goto cf
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = pp
	if pp != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cf:
	jd = 0
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[53])))
	dy = Fn6215(m, IO)
	a = m.M
	if dy == jd {
		zp = jd
		goto aY
	}
	IP = m.G5
	if dy == IP {
		IQ = m.G1
		IR = m.G15
		IS = *(*int32)(unsafe.Add(a, uint32(IR)))
		m.Env.PyErr_SetString(m, IS, IQ+62409)
		a = m.M
		IT = m.G5
		av = aE
		aw = 0
		ax = eA
		ay = IT
		az = jd
		goto b
	}
	pq = 0
	IU = Fn6216(m, aE, dy)
	a = m.M
	if !(pq <= IU) {
		cI = aE
		cJ = eA
		cK = pq
		cL = dy
		goto s
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < pr {
		goto cg
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ps
	if ps != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cg:
	pt = 0
	pu = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[17])))
	IW = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[82])))
	IX = m.Env.PyDict_SetItem(m, IV, IW, aE)
	a = m.M
	if !(pt <= IX) {
		bF = aE
		bG = eA
		bH = pt
		bI = 0
		goto n
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pv {
		goto ch
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pw
	if pw != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ch:
	px = 0
	aq = m.Env.PySet_New(m, px)
	a = m.M
	if aq == 0 {
		aO = 45
		aP = px
		goto d
	}
	py = 0
	pz = 45
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[83])))
	I0 = m.Env.PySet_Add(m, aq, IZ)
	a = m.M
	if I0 < py {
		bJ = aq
		bK = pz
		bL = py
		goto m
	}
	pA = 0
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[84])))
	I3 = m.Env.PySet_Add(m, aq, I2)
	a = m.M
	if I3 < pA {
		bJ = aq
		bK = pz
		bL = pA
		goto m
	}
	gK = 45
	je = 0
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[82])))
	dz = Fn6215(m, I5)
	a = m.M
	if dz == je {
		bW = aq
		bX = gK
		bY = je
		goto o
	}
	I6 = m.G5
	if dz == I6 {
		I7 = m.G1
		I8 = m.G15
		I9 = *(*int32)(unsafe.Add(a, uint32(I8)))
		m.Env.PyErr_SetString(m, I9, I7+62409)
		a = m.M
		Ja = m.G5
		av = aq
		aw = 0
		ax = gK
		ay = Ja
		az = je
		goto b
	}
	pB = 0
	Jb = Fn6216(m, aq, dz)
	a = m.M
	if !(pB <= Jb) {
		bF = aq
		bG = gK
		bH = pB
		bI = dz
		goto n
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pC {
		goto ci
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pD
	if pD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
ci:
	pE = 0
	pF = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[17])))
	Jd = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[85])))
	Je = m.Env.PyDict_SetItem(m, Jc, Jd, aq)
	a = m.M
	if !(pE <= Je) {
		bF = aq
		bG = gK
		bH = pE
		bI = 0
		goto n
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < pG {
		goto cj
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = pH
	if pH != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cj:
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[65])))
	dA = Fn6215(m, Jg)
	a = m.M
	if dA == 0 {
		aJ = 46
		aK = 0
		goto f
	}
	Jh = m.G5
	if dA == Jh {
		bb = 46
		goto i
	}
	bv = m.Env.PySet_New(m, dA)
	a = m.M
	if bv == 0 {
		a9 = dA
		ba = 46
		goto j
	}
	pI = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pI {
		goto ck
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pJ
	if pJ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ck:
	gL = 46
	pK = 0
	Ji = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[53])))
	dB = Fn6215(m, Jj)
	a = m.M
	if dB == 0 {
		bW = bv
		bX = gL
		bY = pK
		goto o
	}
	Jk = m.G5
	if dB == Jk {
		Jl = m.G1
		Jm = m.G15
		Jn = *(*int32)(unsafe.Add(a, uint32(Jm)))
		m.Env.PyErr_SetString(m, Jn, Jl+62409)
		a = m.M
		Jo = m.G5
		av = bv
		aw = 0
		ax = gL
		ay = Jo
		az = pK
		goto b
	}
	pL = 0
	Jp = Fn6216(m, bv, dB)
	a = m.M
	if !(pL <= Jp) {
		bF = bv
		bG = gL
		bH = pL
		bI = dB
		goto n
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pM {
		goto cl
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = pN
	if pN != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cl:
	pO = 0
	pP = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[17])))
	Jr = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[86])))
	Js = m.Env.PyDict_SetItem(m, Jq, Jr, bv)
	a = m.M
	if !(pO <= Js) {
		bF = bv
		bG = gL
		bH = pO
		bI = 0
		goto n
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pQ {
		goto cm
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pR
	if pR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cm:
	Jt = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[65])))
	dC = Fn6215(m, Ju)
	a = m.M
	if dC == 0 {
		aJ = 47
		aK = 0
		goto f
	}
	Jv = m.G5
	if dC == Jv {
		bb = 47
		goto i
	}
	bw = m.Env.PySet_New(m, dC)
	a = m.M
	if bw == 0 {
		a9 = dC
		ba = 47
		goto j
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < pS {
		goto cn
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = pT
	if pT != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cn:
	gM = 47
	pU = 0
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[53])))
	dD = Fn6215(m, Jx)
	a = m.M
	if dD != 0 {
		goto eI
	}
	gP = bw
	gQ = gM
	gR = pU
aq:
	gS = 0
	gn = gP
	gp = gS
	gq = gQ
	gr = gS
	gs = gS
	gt = gS
	gu = gR
	goto z
eJ:
	KY = m.G5
	if dI != KY {
		goto eK
	}
	KZ = m.G1
	K0 = m.G15
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)))
	m.Env.PyErr_SetString(m, K1, KZ+62409)
	a = m.M
	K2 = m.G5
	gf = r
	gg = jf
	gh = K2
	gi = qU
	goto B
eI:
	Jy = m.G5
	if dD == Jy {
		Jz = m.G1
		JA = m.G15
		JB = *(*int32)(unsafe.Add(a, uint32(JA)))
		m.Env.PyErr_SetString(m, JB, Jz+62409)
		a = m.M
		JC = m.G5
		gf = bw
		gg = gM
		gh = JC
		gi = pU
		goto B
	}
	pV = 0
	JD = Fn6216(m, bw, dD)
	a = m.M
	if !(pV <= JD) {
		bF = bw
		bG = gM
		bH = pV
		bI = dD
		goto n
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < pW {
		goto co
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = pX
	if pX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
co:
	pY = 0
	pZ = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[17])))
	JF = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[87])))
	JG = m.Env.PyDict_SetItem(m, JE, JF, bw)
	a = m.M
	if !(pY <= JG) {
		bF = bw
		bG = gM
		bH = pY
		bI = 0
		goto n
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < p0 {
		goto cp
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = p1
	if p1 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cp:
	JH = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[53])))
	eB = Fn6215(m, JI)
	a = m.M
	if eB == 0 {
		aJ = 48
		aK = 0
		goto f
	}
	p2 = 0
	p3 = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[17])))
	JK = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[88])))
	JL = m.Env.PyDict_SetItem(m, JJ, JK, eB)
	a = m.M
	if !(p2 <= JL) {
		cF = eB
		cG = 48
		cH = p2
		goto t
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < p4 {
		goto cq
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = p5
	if p5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
cq:
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[53])))
	eC = Fn6215(m, JN)
	a = m.M
	if eC == 0 {
		aJ = 49
		aK = 0
		goto f
	}
	p6 = 0
	p7 = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[17])))
	JP = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[89])))
	JQ = m.Env.PyDict_SetItem(m, JO, JP, eC)
	a = m.M
	if !(p6 <= JQ) {
		cF = eC
		cG = 49
		cH = p6
		goto t
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < p8 {
		goto cr
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = p9
	if p9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cr:
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[63])))
	dE = Fn6215(m, JS)
	a = m.M
	if dE == 0 {
		aJ = 51
		aK = 0
		goto f
	}
	JT = m.G5
	if dE == JT {
		bb = 51
		goto i
	}
	bx = m.Env.PySet_New(m, dE)
	a = m.M
	if bx == 0 {
		a9 = dE
		ba = 51
		goto j
	}
	qa = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < qa {
		goto cs
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = qb
	if qb != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cs:
	gN = 51
	qc = 0
	JU = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[53])))
	dF = Fn6215(m, JV)
	a = m.M
	if dF == 0 {
		gP = bx
		gQ = gN
		gR = qc
		goto aq
	}
	JW = m.G5
	if dF == JW {
		JX = m.G1
		JY = m.G15
		JZ = *(*int32)(unsafe.Add(a, uint32(JY)))
		m.Env.PyErr_SetString(m, JZ, JX+62409)
		a = m.M
		J0 = m.G5
		gf = bx
		gg = gN
		gh = J0
		gi = qc
		goto B
	}
	qd = 0
	J1 = Fn6216(m, bx, dF)
	a = m.M
	if !(qd <= J1) {
		bF = bx
		bG = gN
		bH = qd
		bI = dF
		goto n
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qe {
		goto ct
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = qf
	if qf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
ct:
	qg = 0
	qh = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[17])))
	J3 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[90])))
	J4 = m.Env.PyDict_SetItem(m, J2, J3, bx)
	a = m.M
	if !(qg <= J4) {
		bF = bx
		bG = gN
		bH = qg
		bI = 0
		goto n
	}
	qi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qi {
		goto cu
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qj
	if qj != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cu:
	J5 = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[65])))
	dG = Fn6215(m, J6)
	a = m.M
	if dG == 0 {
		aJ = 52
		aK = 0
		goto f
	}
	J7 = m.G5
	if dG == J7 {
		bb = 52
		goto i
	}
	by = m.Env.PySet_New(m, dG)
	a = m.M
	if by == 0 {
		a9 = dG
		ba = 52
		goto j
	}
	qk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < qk {
		goto cv
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ql
	if ql != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cv:
	gO = 52
	qm = 0
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[53])))
	dH = Fn6215(m, J9)
	a = m.M
	if dH == 0 {
		gP = by
		gQ = gO
		gR = qm
		goto aq
	}
	Ka = m.G5
	if dH == Ka {
		Kb = m.G1
		Kc = m.G15
		Kd = *(*int32)(unsafe.Add(a, uint32(Kc)))
		m.Env.PyErr_SetString(m, Kd, Kb+62409)
		a = m.M
		Ke = m.G5
		gf = by
		gg = gO
		gh = Ke
		gi = qm
		goto B
	}
	qn = 0
	Kf = Fn6216(m, by, dH)
	a = m.M
	if !(qn <= Kf) {
		bF = by
		bG = gO
		bH = qn
		bI = dH
		goto n
	}
	qo = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < qo {
		goto cw
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = qp
	if qp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cw:
	qq = 0
	qr = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[17])))
	Kh = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[91])))
	Ki = m.Env.PyDict_SetItem(m, Kg, Kh, by)
	a = m.M
	if !(qq <= Ki) {
		gb = by
		gc = gO
		gd = qq
		goto C
	}
	qs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qs {
		goto cx
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qt
	if qt != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cx:
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[53])))
	eD = Fn6215(m, Kk)
	a = m.M
	if eD == 0 {
		aJ = 53
		aK = 0
		goto f
	}
	qu = 0
	qv = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[17])))
	Km = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[92])))
	Kn = m.Env.PyDict_SetItem(m, Kl, Km, eD)
	a = m.M
	if !(qu <= Kn) {
		cF = eD
		cG = 53
		cH = qu
		goto t
	}
	qw = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < qw {
		goto cy
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = qx
	if qx != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
cy:
	Ko = m.G1
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[53])))
	eE = Fn6215(m, Kp)
	a = m.M
	if eE == 0 {
		aJ = 54
		aK = 0
		goto f
	}
	qy = 0
	qz = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[17])))
	Kr = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[93])))
	Ks = m.Env.PyDict_SetItem(m, Kq, Kr, eE)
	a = m.M
	if !(qy <= Ks) {
		cF = eE
		cG = 54
		cH = qy
		goto t
	}
	qA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < qA {
		goto cz
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = qB
	if qB != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cz:
	Kt = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[53])))
	eF = Fn6215(m, Ku)
	a = m.M
	if eF == 0 {
		aJ = 55
		aK = 0
		goto f
	}
	qC = 0
	qD = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[17])))
	Kw = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[94])))
	Kx = m.Env.PyDict_SetItem(m, Kv, Kw, eF)
	a = m.M
	if !(qC <= Kx) {
		cF = eF
		cG = 55
		cH = qC
		goto t
	}
	qE = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < qE {
		goto cA
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = qF
	if qF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
cA:
	qG = 0
	ct = m.Env.PySet_New(m, qG)
	a = m.M
	if ct == 0 {
		aJ = 57
		aK = qG
		goto f
	}
	qH = 0
	qI = 57
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[95])))
	KA = m.Env.PySet_Add(m, ct, Kz)
	a = m.M
	if KA < qH {
		gb = ct
		gc = qI
		gd = qH
		goto C
	}
	qJ = 0
	qK = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[17])))
	KC = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[96])))
	KD = m.Env.PyDict_SetItem(m, KB, KC, ct)
	a = m.M
	if KD < qJ {
		gb = ct
		gc = qI
		gd = qJ
		goto C
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qL {
		goto cB
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = qM
	if qM != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cB:
	qN = 0
	r = m.Env.PySet_New(m, qN)
	a = m.M
	if r == 0 {
		aJ = 59
		aK = qN
		goto f
	}
	qO = 0
	eG = 59
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[57])))
	KG = m.Env.PySet_Add(m, r, KF)
	a = m.M
	if KG < qO {
		bJ = r
		bK = eG
		bL = qO
		goto m
	}
	qP = 0
	KH = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[97])))
	KJ = m.Env.PySet_Add(m, r, KI)
	a = m.M
	if KJ < qP {
		bJ = r
		bK = eG
		bL = qP
		goto m
	}
	qQ = 0
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[98])))
	KM = m.Env.PySet_Add(m, r, KL)
	a = m.M
	if KM < qQ {
		bJ = r
		bK = eG
		bL = qQ
		goto m
	}
	qR = 0
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[99])))
	KP = m.Env.PySet_Add(m, r, KO)
	a = m.M
	if KP < qR {
		bJ = r
		bK = eG
		bL = qR
		goto m
	}
	qS = 0
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[100])))
	KS = m.Env.PySet_Add(m, r, KR)
	a = m.M
	if KS < qS {
		bJ = r
		bK = eG
		bL = qS
		goto m
	}
	qT = 0
	KT = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[101])))
	KV = m.Env.PySet_Add(m, r, KU)
	a = m.M
	if KV < qT {
		bJ = r
		bK = eG
		bL = qT
		goto m
	}
	jf = 65
	qU = 0
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[53])))
	dI = Fn6215(m, KX)
	a = m.M
	if dI != 0 {
		goto eJ
	}
	gP = r
	gQ = jf
	gR = qU
	goto aq
eK:
	qV = 0
	K3 = Fn6216(m, r, dI)
	a = m.M
	if !(qV <= K3) {
		y4 = r
		y5 = jf
		y6 = qV
		y7 = dI
		goto a1
	}
	qW = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < qW {
		goto cC
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = qX
	if qX != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cC:
	qY = 0
	qZ = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[17])))
	K5 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[102])))
	K6 = m.Env.PyDict_SetItem(m, K4, K5, r)
	a = m.M
	if !(qY <= K6) {
		cF = r
		cG = 58
		cH = qY
		goto t
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < q0 {
		goto cD
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = q1
	if q1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cD:
	q2 = 68
	K7 = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[28])))
	fG = Fn6215(m, K8)
	a = m.M
	if fG == 0 {
		aJ = q2
		aK = 0
		goto f
	}
	K9 = m.G55
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K9
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jg
	eH = Fn6217(m, fG, b+100, -2147483647, jg)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < q3 {
		goto cE
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = q4
	if q4 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cE:
	if eH == 0 {
		E = 0
		h7 = E
		h8 = E
		h9 = q2
		ia = E
		ib = E
		ic = E
		id = E
		ie = E
		ig = E
		ih = E
		ii = E
		ij = E
		ik = E
		il = E
		im = E
		in = E
		io = E
		ip = jg
		goto aj
	}
	q5 = 0
	q6 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[17])))
	Lb = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[103])))
	Lc = m.Env.PyDict_SetItem(m, La, Lb, eH)
	a = m.M
	if !(q5 <= Lc) {
		cF = eH
		cG = 68
		cH = q5
		goto t
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < q7 {
		goto cF
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = q8
	if q8 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
cF:
	Ld = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[74])))
	eI = Fn6215(m, Le)
	a = m.M
	if eI == 0 {
		aJ = 71
		aK = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eI
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lg
	g = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if g == 0 {
		cF = eI
		cG = 71
		cH = 0
		goto t
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < q9 {
		goto cG
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ra
	if ra != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cG:
	Lh = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[75])))
	eJ = Fn6215(m, Li)
	a = m.M
	if eJ == 0 {
		w = 0
		Bj = w
		Bk = b
		Bl = w
		Bm = 72
		Bn = w
		Bo = w
		Bp = w
		Bq = w
		Br = w
		Bs = w
		Bt = w
		Bu = w
		Bv = w
		Bw = w
		Bx = w
		By = w
		Bz = w
		BA = w
		BB = w
		BC = w
		BD = w
		BE = g
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eJ
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lk
	i = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if i == 0 {
		rb = 0
		yP = eJ
		yQ = 72
		yR = rb
		yS = rb
		goto a4
	}
	rc = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < rc {
		goto cH
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = rd
	if rd != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cH:
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[76])))
	eK = Fn6215(m, Lm)
	a = m.M
	if eK == 0 {
		x = 0
		bZ = i
		b0 = b
		b1 = 73
		b2 = x
		b3 = x
		b4 = x
		b5 = x
		b6 = x
		b7 = x
		b8 = x
		b9 = x
		ca = x
		cb = x
		cc = x
		cd = x
		ce = x
		cf = x
		cg = x
		ch = e
		ci = x
		cj = x
		ck = g
		cl = x
		cm = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	Ln = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lo
	k = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if k == 0 {
		yP = eK
		yQ = 73
		yR = 0
		yS = i
		goto a4
	}
	re = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < re {
		goto cI
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = rf
	if rf != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cI:
	Lp = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[77])))
	eL = Fn6215(m, Lq)
	a = m.M
	if eL == 0 {
		z = 0
		bZ = i
		b0 = b
		b1 = 74
		b2 = z
		b3 = z
		b4 = z
		b5 = z
		b6 = z
		b7 = z
		b8 = z
		b9 = z
		ca = z
		cb = z
		cc = z
		cd = z
		ce = z
		cf = z
		cg = z
		ch = e
		ci = k
		cj = z
		ck = g
		cl = z
		cm = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eL
	Lr = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ls
	n = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if n == 0 {
		yY = eL
		yZ = g
		y0 = 74
		y1 = 0
		y2 = i
		y3 = k
		goto a2
	}
	rg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rg {
		goto cJ
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rh
	if rh != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cJ:
	Lt = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[78])))
	eM = Fn6215(m, Lu)
	a = m.M
	if eM == 0 {
		C = 0
		bZ = i
		b0 = b
		b1 = 75
		b2 = C
		b3 = C
		b4 = C
		b5 = C
		b6 = C
		b7 = C
		b8 = C
		b9 = C
		ca = C
		cb = C
		cc = C
		cd = C
		ce = C
		cf = C
		cg = C
		ch = e
		ci = k
		cj = n
		ck = g
		cl = C
		cm = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eM
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lw
	p = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if p == 0 {
		gn = eM
		gp = g
		gq = 75
		gr = 0
		gs = i
		gt = k
		gu = n
		goto z
	}
	ri = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ri {
		goto cK
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = rj
	if rj != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cK:
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[79])))
	eN = Fn6215(m, Ly)
	a = m.M
	if eN != 0 {
		goto eL
	}
	rm = 76
	rn = 0
eM:
	wG = rm
	wH = rn
	wI = 0
	goto bi
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eO
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LE
	d = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if d != 0 {
		goto eO
	}
	aj = 0
	B = eO
	H = b
	I = g
	J = 77
	K = c
	L = aj
	N = aj
	O = aj
	P = aj
	Q = aj
	R = aj
	S = aj
	T = aj
	U = aj
	V = aj
	W = aj
	X = aj
	Y = aj
	Z = p
	aa = e
	ab = i
	ac = k
	ad = n
	ae = aj
	af = aj
	goto a
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eN
	Lz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LA
	c = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if c == 0 {
		hC = eN
		hD = g
		hE = 76
		hF = 0
		hG = p
		hH = i
		hI = k
		hJ = n
		goto G
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rk {
		goto cL
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rl
	if rl != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cL:
	LB = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[80])))
	eO = Fn6215(m, LC)
	a = m.M
	if eO != 0 {
		goto eN
	}
	rm = 77
	rn = c
	goto eM
eO:
	ro = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ro {
		goto cM
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = rp
	if rp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cM:
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[82])))
	eP = Fn6215(m, LG)
	a = m.M
	if eP == 0 {
		wG = 78
		wH = c
		wI = d
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	LH = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(LH)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LI
	f = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if f == 0 {
		ar = 0
		B = eP
		H = b
		I = g
		J = 78
		K = c
		L = d
		N = ar
		O = ar
		P = ar
		Q = ar
		R = ar
		S = ar
		T = ar
		U = ar
		V = ar
		W = ar
		X = ar
		Y = ar
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = ar
		af = ar
		goto a
	}
	rq = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rq {
		goto cN
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rr
	if rr != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cN:
	LJ = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[87])))
	eQ = Fn6215(m, LK)
	a = m.M
	if eQ == 0 {
		wJ = 79
		wK = c
		wL = d
		wM = f
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eQ
	LL = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LM
	h = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if h == 0 {
		aF = 0
		B = eQ
		H = b
		I = g
		J = 79
		K = c
		L = d
		N = f
		O = aF
		P = aF
		Q = aF
		R = aF
		S = aF
		T = aF
		U = aF
		V = aF
		W = aF
		X = aF
		Y = aF
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = aF
		af = aF
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < rs {
		goto cO
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = rt
	if rt != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cO:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[90])))
	eR = Fn6215(m, LO)
	a = m.M
	if eR == 0 {
		wN = 80
		wO = c
		wP = d
		wQ = f
		wR = h
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eR
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LQ
	j = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if j == 0 {
		aV = 0
		B = eR
		H = b
		I = g
		J = 80
		K = c
		L = d
		N = f
		O = h
		P = aV
		Q = aV
		R = aV
		S = aV
		T = aV
		U = aV
		V = aV
		W = aV
		X = aV
		Y = aV
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = aV
		af = aV
		goto a
	}
	ru = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ru {
		goto cP
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = rv
	if rv != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cP:
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[91])))
	eS = Fn6215(m, LS)
	a = m.M
	if eS == 0 {
		wS = 81
		wT = c
		wU = d
		wV = f
		wW = h
		wX = j
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eS
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LU
	l = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if l == 0 {
		bg = 0
		B = eS
		H = b
		I = g
		J = 81
		K = c
		L = d
		N = f
		O = h
		P = bg
		Q = bg
		R = bg
		S = bg
		T = bg
		U = bg
		V = bg
		W = bg
		X = bg
		Y = bg
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = bg
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < rw {
		goto cQ
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = rx
	if rx != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
cQ:
	LV = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[53])))
	eT = Fn6215(m, LW)
	a = m.M
	if eT == 0 {
		wY = 82
		wZ = c
		w0 = d
		w1 = f
		w2 = h
		w3 = j
		w4 = l
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eT
	LX = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LY
	o = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if o == 0 {
		bz = 0
		B = eT
		H = b
		I = g
		J = 82
		K = c
		L = d
		N = f
		O = h
		P = bz
		Q = bz
		R = bz
		S = bz
		T = bz
		U = bz
		V = bz
		W = bz
		X = bz
		Y = bz
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	ry = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ry {
		goto cR
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = rz
	if rz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cR:
	LZ = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[96])))
	eU = Fn6215(m, L0)
	a = m.M
	if eU == 0 {
		w5 = 83
		w6 = c
		w7 = d
		w8 = f
		w9 = h
		xa = o
		xb = j
		xc = l
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eU
	L3 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L5
	s = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if s == 0 {
		bN = 0
		B = eU
		H = b
		I = g
		J = 83
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = bN
		R = bN
		S = bN
		T = bN
		U = bN
		V = bN
		W = bN
		X = bN
		Y = bN
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < rA {
		goto cS
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = rB
	if rB != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cS:
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[102])))
	eV = Fn6215(m, Ma)
	a = m.M
	if eV == 0 {
		xd = 84
		xe = c
		xf = d
		xg = f
		xh = h
		xi = o
		xj = s
		xk = j
		xl = l
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eV
	Mb = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mc
	u = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if u == 0 {
		cu = 0
		B = eV
		H = b
		I = g
		J = 84
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = cu
		S = cu
		T = cu
		U = cu
		V = cu
		W = cu
		X = cu
		Y = cu
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rC = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < rC {
		goto cT
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = rD
	if rD != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cT:
	Md = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[88])))
	eW = Fn6215(m, Me)
	a = m.M
	if eW == 0 {
		xm = 85
		xn = c
		xo = d
		xp = f
		xq = h
		xr = o
		xs = s
		xt = u
		xu = j
		xv = l
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eW
	Mf = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mg
	A = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if A == 0 {
		dJ = 0
		B = eW
		H = b
		I = g
		J = 85
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = dJ
		T = dJ
		U = dJ
		V = dJ
		W = dJ
		X = dJ
		Y = dJ
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < rE {
		goto cU
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = rF
	if rF != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
cU:
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[89])))
	eX = Fn6215(m, Mi)
	a = m.M
	if eX == 0 {
		xw = 86
		xx = c
		xy = d
		xz = f
		xA = h
		xB = o
		xC = s
		xD = u
		xE = A
		xF = j
		xG = l
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eX
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mk
	F = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if F == 0 {
		eY = 0
		B = eX
		H = b
		I = g
		J = 86
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = eY
		U = eY
		V = eY
		W = eY
		X = eY
		Y = eY
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < rG {
		goto cV
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = rH
	if rH != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cV:
	Ml = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[92])))
	eZ = Fn6215(m, Mm)
	a = m.M
	if eZ == 0 {
		xH = 87
		xI = c
		xJ = d
		xK = f
		xL = h
		xM = o
		xN = s
		xO = u
		xP = A
		xQ = F
		xR = j
		xS = l
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eZ
	Mn = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mo
	as = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if as == 0 {
		fH = 0
		B = eZ
		H = b
		I = g
		J = 87
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = fH
		V = fH
		W = fH
		X = fH
		Y = fH
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rI = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rI {
		goto cW
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = rJ
	if rJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cW:
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[93])))
	e0 = Fn6215(m, Mq)
	a = m.M
	if e0 == 0 {
		xT = 88
		xU = c
		xV = d
		xW = f
		xX = h
		xY = o
		xZ = s
		x0 = u
		x1 = A
		x2 = F
		x3 = as
		x4 = j
		x5 = l
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e0
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ms
	aW = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if aW == 0 {
		gT = 0
		B = e0
		H = b
		I = g
		J = 88
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = gT
		W = gT
		X = gT
		Y = gT
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < rK {
		goto cX
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = rL
	if rL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cX:
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[85])))
	e1 = Fn6215(m, Mu)
	a = m.M
	if e1 == 0 {
		x6 = 89
		x7 = c
		x8 = d
		x9 = f
		ya = h
		yb = o
		yc = s
		yd = u
		ye = A
		yf = F
		yg = as
		yh = aW
		yi = j
		yj = l
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e1
	Mv = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Mw
	bA = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if bA == 0 {
		jh = 0
		B = e1
		H = b
		I = g
		J = 89
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = aW
		W = jh
		X = jh
		Y = jh
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < rM {
		goto cY
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = rN
	if rN != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cY:
	Mx = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[94])))
	e2 = Fn6215(m, My)
	a = m.M
	if e2 == 0 {
		yk = 90
		yl = c
		ym = d
		yn = f
		yo = h
		yp = o
		yq = s
		yr = u
		ys = A
		yt = F
		yu = as
		yv = aW
		yw = bA
		yx = j
		yy = l
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e2
	Mz = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = MA
	cv = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if cv == 0 {
		rO = 0
		B = e2
		H = b
		I = g
		J = 90
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = aW
		W = bA
		X = rO
		Y = rO
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < rP {
		goto cZ
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = rQ
	if rQ != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cZ:
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[86])))
	e3 = Fn6215(m, MC)
	a = m.M
	if e3 == 0 {
		yz = 91
		yA = c
		yB = d
		yC = f
		yD = h
		yE = o
		yF = s
		yG = u
		yH = A
		yI = F
		yJ = as
		yK = aW
		yL = bA
		yM = cv
		yN = j
		yO = l
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e3
	MD = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ME
	e4 = m.Env.PyTuple_FromArray(m, b+96, int32(2))
	a = m.M
	if e4 == 0 {
		B = e3
		H = b
		I = g
		J = 91
		K = c
		L = d
		N = f
		O = h
		P = o
		Q = s
		R = u
		S = A
		T = F
		U = as
		V = aW
		W = bA
		X = cv
		Y = 0
		Z = p
		aa = e
		ab = i
		ac = k
		ad = n
		ae = j
		af = l
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < rR {
		goto c0
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = rS
	if rS != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	e5 = Fn6218(m, b+96, 21)
	a = m.M
	if e5 == 0 {
		bZ = i
		b0 = b
		b1 = 70
		b2 = c
		b3 = d
		b4 = f
		b5 = h
		b6 = o
		b7 = s
		b8 = u
		b9 = A
		ca = F
		cb = as
		cc = aW
		cd = bA
		ce = cv
		cf = e4
		cg = p
		ch = e
		ci = k
		cj = n
		ck = g
		cl = j
		cm = l
		goto v
	}
	rT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < rT {
		goto c1
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = rU
	if rU != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c1:
	rV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < rV {
		goto c2
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = rW
	if rW != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c2:
	rX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rX {
		goto c3
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rY
	if rY != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c3:
	rZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < rZ {
		goto c4
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = r0
	if r0 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c4:
	r1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r1 {
		goto c5
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = r2
	if r2 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c5:
	r3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r3 {
		goto c6
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r4
	if r4 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c6:
	r5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r5 {
		goto c7
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r6
	if r6 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c7:
	r7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r7 {
		goto c8
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r8
	if r8 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c8:
	r9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r9 {
		goto c9
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = sa
	if sa != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c9:
	sb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < sb {
		goto da
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = sc
	if sc != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
da:
	sd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < sd {
		goto db
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = se
	if se != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
db:
	sf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sf {
		goto dc
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sg
	if sg != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
dc:
	sh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < sh {
		goto dd
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = si
	if si != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dd:
	sj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sj {
		goto de
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = sk
	if sk != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
de:
	sl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < sl {
		goto df
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = sm
	if sm != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
df:
	sn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < sn {
		goto dg
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = so
	if so != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dg:
	sp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < sp {
		goto dh
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = sq
	if sq != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
dh:
	sr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < sr {
		goto di
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ss
	if ss != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
di:
	st = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < st {
		goto dj
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = su
	if su != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dj:
	sv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < sv {
		goto dk
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = sw
	if sw != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
dk:
	sx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < sx {
		goto dl
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = sy
	if sy != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dl:
	sz = 0
	sA = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[17])))
	MG = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[125])))
	MH = m.Env.PyDict_SetItem(m, MF, MG, e5)
	a = m.M
	if !(sz <= MH) {
		f8 = e5
		f9 = 70
		ga = sz
		goto D
	}
	sB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < sB {
		goto dm
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = sC
	if sC != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dm:
	gU = 94
	MI = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[125])))
	aX = Fn6215(m, MJ)
	a = m.M
	if aX == 0 {
		bU = gU
		goto p
	}
	sD = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	MK = m.G14
	if sD == MK {
		goto eP
	}
	ML = m.G13
	if sD != ML {
		goto eQ
	}
eP:
	sE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if sE <= 1073741823 {
		goto eR
	}
	gZ = 0
	fK = 0
	t = aX
ar:
	bO = gZ
as:
	if fK != 0 {
		goto eS
	}
	MO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	MP = m.G14
	sK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if MO != MP {
		goto eT
	}
	if sK <= bO {
		goto I
	}
	MQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(MQ+bO<<2)))
	sL = *(*int32)(unsafe.Add(a, uint32(jj)))
	if sL < 1073741824 {
		jl = jj
		sN = sL
		goto dn
	}
	jm = jj
do:
	G = jm
	g1 = bO + 1
eU:
	up = *(*int32)(unsafe.Add(a, uint32(G)+4))
	OF = m.G13
	if up == OF {
		goto eV
	}
	OG = m.G14
	if up != OG {
		goto eW
	}
	uq = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uq != 2 {
		f0 = uq
		goto dp
	}
	ur = *(*int32)(unsafe.Add(a, uint32(G)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(ur)))
	us = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < us {
		ut = ur
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = us + 1
	OH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ut = OH
eX:
	jB = *(*int32)(unsafe.Add(a, uint32(ut)+4))
	uu = *(*int32)(unsafe.Add(a, uint32(jB)))
	if uu <= 1073741823 {
		uB = uu
		jE = jB
		uC = g2
		goto dq
	}
	f1 = jB
	f2 = g2
dr:
	uD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uD {
		bD = f1
		bS = f2
		goto J
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = uE
	if uE == 0 {
		uK = G
		uL = f1
		uM = f2
		goto ds
	}
	bD = f1
	bS = f2
J:
	uN = 0
	uO = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[17])))
	OT = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[126])))
	OU = m.Env.PyDict_SetItem(m, OS, OT, bS)
	a = m.M
	if uN <= OU {
		goto eY
	}
	a4 = 0
	fj = a4
	fk = a4
	fl = gU
	fm = a4
	fn = a4
	fo = a4
	fp = a4
	fq = a4
	fr = a4
	fs = uN
	ft = a4
	fu = a4
	fv = a4
	fw = a4
	fx = bD
	fy = bS
	fz = t
	goto y
dt:
	if 1073741823 < ji {
		gZ = gW
		fK = gX
		t = gY
		goto ar
	}
	sJ = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = sJ
	if sJ != 0 {
		gZ = gW
		fK = gX
		t = gY
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	gZ = gW
	fK = gX
	t = gY
	goto ar
eQ:
	sH = 0
	gV = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	if gV != 0 {
		goto eZ
	}
	fI = 0
	y8 = aX
	y9 = fI
	za = 94
	zb = sH
	zc = fI
	zd = fI
	ze = fI
	zf = fI
	goto a0
eR:
	sF = sE + 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = sF
	sG = 0
	gW = sG
	ji = sF
	gX = sG
	gY = aX
	goto dt
eZ:
	MM = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(MM)+112))
	if sI == 0 {
		fJ = 0
		zg = aX
		zh = fJ
		zi = 94
		zj = sH
		zk = gV
		zl = fJ
		zm = fJ
		zn = fJ
		zo = fJ
		goto aZ
	}
	MN = *(*int32)(unsafe.Add(a, uint32(aX)))
	gW = -1
	ji = MN
	gX = sI
	gY = gV
	goto dt
du:
	wB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < wB {
		goto dv
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = wC
	if wC != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dv:
	Pl = Fn6223(m)
	a = m.M
	if Pl != 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = wA
	wD = m.G1
	if dP != 0 {
		goto e1
	}
	wE = 27538
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = wD + wE
	Pm = m.G9
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)))
	Po = m.Env.PyErr_Format(m, Pn, wD+52812, b+32)
	a = m.M
e0:
	aI = 0
	hc = aI
	hd = aI
	he = 94
	hf = aI
	hg = aI
	hh = aI
	hi = 0
	hj = aI
	hk = aI
	hl = aI
	hm = aI
	hn = aI
	ho = aI
	hp = aI
	hq = aI
	hr = dP
	hs = t
	ht = 1
	goto ak
dw:
	hb = 0
	Ap = wp
	Aq = b
	Ar = wq
	As = wr
	At = ws
	Au = hb
	Av = hb
	Aw = hb
	Ax = hb
	Ay = wt
	Az = wu
	AA = wv
	AB = ww
	AC = e
	AD = wx
	AE = wy
	AF = wz
	goto aP
dx:
	fj = wc
	fk = wd
	fl = 95
	fm = we
	fn = wf
	fo = wg
	fp = wh
	fq = 0
	fr = wi
	fs = wj
	ft = wk
	fu = wl
	fv = wm
	fw = wn
	fx = wo
	fy = 0
	fz = t
	goto y
dy:
	fj = vZ
	fk = v0
	fl = 96
	fm = v1
	fn = v2
	fo = v3
	fp = v4
	fq = v5
	fr = vo
	fs = v6
	ft = v7
	fu = v8
	fv = v9
	fw = wa
	fx = au
	fy = wb
	fz = t
	goto y
dz:
	vZ = vN
	v0 = vO
	v1 = vP
	v2 = vQ
	v3 = vR
	v4 = vS
	v5 = vT
	v6 = vU
	v7 = vV
	v8 = vW
	v9 = vX
	wa = vY
	wb = 0
	goto dy
dA:
	a8 = 0
	vN = a8
	vO = a8
	vP = a8
	vQ = a8
	vR = a8
	vS = a8
	vT = a8
	vU = a8
	vV = a8
	vW = a8
	vX = a8
	vY = a8
	goto dz
e3:
	vN = vC
	vO = vD
	vP = vE
	vQ = vF
	vR = vG
	vS = vH
	vT = vI
	vU = vJ
	vV = vK
	vW = vL
	vX = vM
	vY = fb
	goto dz
K:
	bT = g8
at:
	if f5 != 0 {
		goto e4
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	O5 = m.G14
	vc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if O4 != O5 {
		goto e5
	}
	if vc <= bT {
		goto L
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(O6+bT<<2)))
	vd = *(*int32)(unsafe.Add(a, uint32(jH)))
	if vd < 1073741824 {
		jJ = jH
		vf = vd
		goto dB
	}
	jK = jH
dC:
	fa = jK
	g9 = bT + 1
e6:
	vk = 0
	vl = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[17])))
	Pb = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[127])))
	Pc = m.Env.PyDict_SetItem(m, Pa, Pb, fa)
	a = m.M
	if vk <= Pc {
		goto e7
	}
	f6 = 0
	jT = fa
	jU = b
	jV = f6
	jW = 95
	jX = au
	jY = f6
	jZ = t
	j0 = vk
	j1 = e
	j2 = f6
	j3 = f6
	j4 = f6
	goto am
dD:
	if 1073741823 < jG {
		g8 = g5
		f5 = g6
		au = g7
		goto K
	}
	vb = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = vb
	if vb != 0 {
		g8 = g5
		f5 = g6
		au = g7
		goto K
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	g8 = g5
	f5 = g6
	au = g7
	goto K
e8:
	O2 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	va = *(*int32)(unsafe.Add(a, uint32(O2)+112))
	if va != 0 {
		goto e9
	}
	e9 = 0
	wp = a5
	wq = e9
	wr = 95
	ws = uZ
	wt = g4
	wu = e9
	wv = t
	ww = e9
	wx = e9
	wy = e9
	wz = e9
	goto dw
dE:
	u9 = 0
	wp = u0
	wq = u1
	wr = u2
	ws = u3
	wt = u9
	wu = u9
	wv = u4
	ww = u5
	wx = u6
	wy = u7
	wz = u8
	goto dw
I:
	sQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sQ {
		goto dF
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sR
	if sR != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dF:
	jn = 99
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP == 0 {
		bU = jn
		goto p
	}
	sS = 0
	sT = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[128])))
	MV = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[37])))
	MW = m.Env.PyDict_SetItem(m, bP, MU, MV)
	a = m.M
	if MW < sS {
		jA = sS
		goto au
	}
	sU = 0
	sV = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[129])))
	MY = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[37])))
	MZ = m.Env.PyDict_SetItem(m, bP, MX, MY)
	a = m.M
	if MZ < sU {
		jA = sU
		goto au
	}
	jo = 0
	fL = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[130])))
	M1 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[131])))
	M2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[17])))
	M3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[132])))
	cw = Fn6220(m, fL+856512, M0, jo, M1, M2, M3)
	a = m.M
	if cw == jo {
		jA = jo
		goto au
	}
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = bP
	fM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fM {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fM + 1
	if fM == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fM
	if fM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
av:
	sW = 0
	sX = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[17])))
	M6 = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[130])))
	M7 = m.Env.PyDict_SetItem(m, M5, M6, cw)
	a = m.M
	if sW <= M7 {
		goto fa
	}
	aY = 0
	cO = aY
	cP = aY
	cQ = jn
	cR = aY
	cS = aY
	cT = aY
	cU = aY
	cV = sW
	cW = aY
	cX = aY
	cY = aY
	cZ = aY
	c0 = aY
	c1 = aY
	c2 = cw
	goto u
eS:
	sO = m.T0[fK].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if sO != 0 {
		G = sO
		g1 = bO
		goto eU
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP == 0 {
		goto I
	}
	MR = m.G25
	MS = *(*int32)(unsafe.Add(a, uint32(MR)))
	MT = Fn6219(m, sP, MS)
	a = m.M
	if MT != 0 {
		goto fb
	}
	ak = 0
	hc = ak
	hd = ak
	he = gU
	hf = ak
	hg = ak
	hh = ak
	hi = ak
	hj = ak
	hk = ak
	hl = ak
	hm = ak
	hn = ak
	ho = ak
	hp = ak
	hq = ak
	hr = ak
	hs = t
	ht = 1
	goto ak
dn:
	*(*int32)(unsafe.Add(a, uint32(jl))) = sN + 1
	jm = jl
	goto do
eT:
	if sK <= bO {
		goto I
	}
	jk = *(*int32)(unsafe.Add(a, uint32(t+16+bO<<2)))
	sM = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < sM {
		jm = jk
		goto do
	}
	jl = jk
	sN = sM
	goto dn
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
au:
	at = 0
	fj = at
	fk = at
	fl = jn
	fm = at
	fn = at
	fo = at
	fp = at
	fq = at
	fr = at
	fs = jA
	ft = at
	fu = at
	fv = at
	fw = at
	fx = at
	fy = at
	fz = bP
	goto y
fa:
	sY = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sY {
		goto dG
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sZ
	if sZ != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dG:
	jp = 105
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		bU = jp
		goto p
	}
	s0 = 0
	s1 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[133])))
	M9 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[37])))
	Na = m.Env.PyDict_SetItem(m, bQ, M8, M9)
	a = m.M
	if Na < s0 {
		jz = s0
		goto aw
	}
	s2 = 0
	s3 = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[129])))
	Nc = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[134])))
	Nd = m.Env.PyDict_SetItem(m, bQ, Nb, Nc)
	a = m.M
	if Nd < s2 {
		jz = s2
		goto aw
	}
	jq = 0
	fN = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[135])))
	Nf = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[131])))
	Ng = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[17])))
	Nh = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[136])))
	cx = Fn6220(m, fN+856528, Ne, jq, Nf, Ng, Nh)
	a = m.M
	if cx == jq {
		jz = jq
		goto aw
	}
	Ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = bQ
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fO + 1
	if fO == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fO
	if fO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ax:
	s4 = 0
	s5 = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[17])))
	Nk = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[135])))
	Nl = m.Env.PyDict_SetItem(m, Nj, Nk, cx)
	a = m.M
	if s4 <= Nl {
		goto fc
	}
	al = 0
	h7 = al
	h8 = al
	h9 = jp
	ia = al
	ib = al
	ic = al
	id = al
	ie = al
	ig = al
	ih = al
	ii = al
	ij = al
	ik = al
	il = al
	im = al
	in = al
	io = cx
	ip = s4
	goto aj
aw:
	a2 = 0
	cO = a2
	cP = a2
	cQ = jp
	cR = a2
	cS = a2
	cT = a2
	cU = a2
	cV = jz
	cW = a2
	cX = a2
	cY = a2
	cZ = a2
	c0 = a2
	c1 = a2
	c2 = bQ
	goto u
fc:
	s6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < s6 {
		goto dH
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = s7
	if s7 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dH:
	jr = 114
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		bU = jr
		goto p
	}
	s8 = 0
	s9 = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[137])))
	Nn = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[138])))
	No = m.Env.PyDict_SetItem(m, bR, Nm, Nn)
	a = m.M
	if No < s8 {
		jy = s8
		goto ay
	}
	ta = 0
	tb = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[129])))
	Nq = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[138])))
	Nr = m.Env.PyDict_SetItem(m, bR, Np, Nq)
	a = m.M
	if Nr < ta {
		jy = ta
		goto ay
	}
	js = 0
	fP = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[139])))
	Nt = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[131])))
	Nu = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[17])))
	Nv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[140])))
	cy = Fn6220(m, fP+856544, Ns, js, Nt, Nu, Nv)
	a = m.M
	if cy == js {
		jy = js
		goto ay
	}
	Nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = bR
	fQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ + 1
	if fQ == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fQ
	if fQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
az:
	tc = 0
	td = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[17])))
	Ny = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[139])))
	Nz = m.Env.PyDict_SetItem(m, Nx, Ny, cy)
	a = m.M
	if tc <= Nz {
		goto fd
	}
	aZ = 0
	cO = aZ
	cP = aZ
	cQ = jr
	cR = aZ
	cS = aZ
	cT = aZ
	cU = aZ
	cV = tc
	cW = aZ
	cX = aZ
	cY = aZ
	cZ = aZ
	c0 = aZ
	c1 = aZ
	c2 = cy
	goto u
ay:
	am = 0
	h7 = am
	h8 = am
	h9 = jr
	ia = am
	ib = am
	ic = am
	id = am
	ie = am
	ig = am
	ih = am
	ii = am
	ij = am
	ik = am
	il = am
	im = am
	in = am
	io = bR
	ip = jy
	goto aj
fd:
	te = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < te {
		goto dI
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = tf
	if tf != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dI:
	NA = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+uint32(_consts[33])))
	dK = Fn6215(m, NB)
	a = m.M
	if dK == 0 {
		bU = 152
		goto p
	}
	tg = 152
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		f8 = dK
		f9 = tg
		ga = 0
		goto D
	}
	th = 0
	ti = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[129])))
	ND = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[141])))
	NE = m.Env.PyDict_SetItem(m, cz, NC, ND)
	a = m.M
	if NE < th {
		uo = th
		goto dJ
	}
	jt = 0
	fR = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[142])))
	NG = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[131])))
	NH = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[17])))
	NI = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[143])))
	dL = Fn6220(m, fR+856560, NF, jt, NG, NH, NI)
	a = m.M
	if dL == jt {
		uo = jt
		goto dJ
	}
	NJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = cz
	fS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS + 1
	if fS == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fS
	if fS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aA:
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = tj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dL
	e6 = Fn6217(m, dK, b+100, -2147483647, tj)
	a = m.M
	tk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tk {
		goto dK
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tl
	if tl != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dK:
	tm = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tm {
		goto dL
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tn
	if tn != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dL:
	to = 152
	if e6 == 0 {
		bU = to
		goto p
	}
	tp = 0
	tq = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[17])))
	NL = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[142])))
	NM = m.Env.PyDict_SetItem(m, NK, NL, e6)
	a = m.M
	if tp <= NM {
		goto fe
	}
	a0 = 0
	cO = a0
	cP = a0
	cQ = to
	cR = a0
	cS = a0
	cT = a0
	cU = a0
	cV = tp
	cW = a0
	cX = a0
	cY = a0
	cZ = a0
	c0 = a0
	c1 = a0
	c2 = e6
	goto u
dJ:
	bC = 0
	j5 = dK
	j6 = b
	j7 = bC
	j8 = tg
	j9 = uo
	ka = cz
	kb = bC
	kc = bC
	kd = bC
	ke = bC
	kf = bC
	kg = bC
	kh = e
	ki = bC
	kj = bC
	kk = bC
	goto al
fe:
	tr = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < tr {
		goto dM
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = ts
	if ts != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dM:
	tt = 174
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		bU = tt
		goto p
	}
	tu = 0
	tv = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[133])))
	NO = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[37])))
	NP = m.Env.PyDict_SetItem(m, bB, NN, NO)
	a = m.M
	if NP < tu {
		uf = tu
		goto dN
	}
	tw = 0
	tx = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[144])))
	NR = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[39])))
	NS = m.Env.PyDict_SetItem(m, bB, NQ, NR)
	a = m.M
	if NS < tw {
		uf = tw
		goto dN
	}
	ty = 0
	tz = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[129])))
	NU = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[145])))
	NV = m.Env.PyDict_SetItem(m, bB, NT, NU)
	a = m.M
	if NV < ty {
		ue = ty
		goto dO
	}
	ju = 0
	fT = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[146])))
	NX = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[131])))
	NY = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[17])))
	NZ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[147])))
	cA = Fn6220(m, fT+856576, NW, ju, NX, NY, NZ)
	a = m.M
	if cA == ju {
		ue = ju
		goto dO
	}
	N0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = bB
	fU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fU + 1
	if fU == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fU
	if fU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aB:
	tA = 0
	tB = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[17])))
	N2 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[146])))
	N3 = m.Env.PyDict_SetItem(m, N1, N2, cA)
	a = m.M
	if tA <= N3 {
		goto ff
	}
	f8 = cA
	f9 = 174
	ga = tA
	goto D
dP:
	fZ = 0
	cO = ug
	cP = uh
	cQ = tt
	cR = ui
	cS = uj
	cT = uk
	cU = ul
	cV = um
	cW = un
	cX = fZ
	cY = fZ
	cZ = fZ
	c0 = fZ
	c1 = fZ
	c2 = bB
	goto u
dN:
	dO = 0
	ug = dO
	uh = dO
	ui = dO
	uj = dO
	uk = dO
	ul = dO
	um = uf
	un = dO
	goto dP
dO:
	dN = 0
	ug = dN
	uh = dN
	ui = dN
	uj = dN
	uk = dN
	ul = dN
	um = dN
	un = ue
	goto dP
ff:
	tC = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < tC {
		goto dQ
	}
	tD = tC + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = tD
	if tD != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
dQ:
	bh = m.Env.PyDict_New(m)
	a = m.M
	if bh == 0 {
		bU = 351
		goto p
	}
	tE = 0
	jv = 351
	tF = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[137])))
	N5 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[138])))
	N6 = m.Env.PyDict_SetItem(m, bh, N4, N5)
	a = m.M
	if N6 < tE {
		gb = bh
		gc = jv
		gd = tE
		goto C
	}
	tG = 0
	tH = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[129])))
	N8 = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[148])))
	N9 = m.Env.PyDict_SetItem(m, bh, N7, N8)
	a = m.M
	if N9 < tG {
		gb = bh
		gc = jv
		gd = tG
		goto C
	}
	tI = 0
	fV = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[149])))
	Ob = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[131])))
	Oc = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[17])))
	Od = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[150])))
	cB = Fn6220(m, fV+856592, Oa, tI, Ob, Oc, Od)
	a = m.M
	if cB == 0 {
		e7 = 0
		u0 = bh
		u1 = e7
		u2 = jv
		u3 = tI
		u4 = e7
		u5 = e7
		u6 = e7
		u7 = e7
		u8 = e7
		goto dE
	}
	Oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = bh
	fW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fW + 1
	if fW == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fW
	if fW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aC:
	tJ = 0
	tK = m.G1
	Of = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[17])))
	Og = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[149])))
	Oh = m.Env.PyDict_SetItem(m, Of, Og, cB)
	a = m.M
	if !(tJ <= Oh) {
		a1 = 0
		cO = a1
		cP = a1
		cQ = 351
		cR = a1
		cS = a1
		cT = a1
		cU = tJ
		cV = a1
		cW = a1
		cX = a1
		cY = a1
		cZ = a1
		c0 = a1
		c1 = a1
		c2 = cB
		goto u
	}
	tL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < tL {
		goto dR
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = tM
	if tM != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dR:
	tN = 396
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		bU = tN
		goto p
	}
	tO = 0
	tP = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[151])))
	Oj = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[152])))
	Ok = m.Env.PyDict_SetItem(m, bi, Oi, Oj)
	a = m.M
	if Ok < tO {
		jx = tO
		goto aD
	}
	tQ = 0
	tR = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[153])))
	Om = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[154])))
	On = m.Env.PyDict_SetItem(m, bi, Ol, Om)
	a = m.M
	if On < tQ {
		jx = tQ
		goto aD
	}
	tS = 0
	tT = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[155])))
	Op = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[37])))
	Oq = m.Env.PyDict_SetItem(m, bi, Oo, Op)
	a = m.M
	if Oq < tS {
		jx = tS
		goto aD
	}
	tU = 0
	tV = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[129])))
	Os = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[156])))
	Ot = m.Env.PyDict_SetItem(m, bi, Or, Os)
	a = m.M
	if Ot < tU {
		t4 = tU
		goto dS
	}
	jw = 0
	fX = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[157])))
	Ov = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[131])))
	Ow = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[17])))
	Ox = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[158])))
	cC = Fn6220(m, fX+856608, Ou, jw, Ov, Ow, Ox)
	a = m.M
	if cC == jw {
		t4 = jw
		goto dS
	}
	Oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = bi
	fY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fY {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY + 1
	if fY == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aE:
	tW = 0
	tX = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[17])))
	OA = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[157])))
	OB = m.Env.PyDict_SetItem(m, Oz, OA, cC)
	a = m.M
	if tW <= OB {
		goto fg
	}
	f8 = cC
	f9 = 396
	ga = tW
	goto D
dT:
	g0 = 0
	cO = t5
	cP = t6
	cQ = tN
	cR = t7
	cS = t8
	cT = t9
	cU = ua
	cV = ub
	cW = uc
	cX = ud
	cY = g0
	cZ = g0
	c0 = g0
	c1 = g0
	c2 = bi
	goto u
aD:
	cE = 0
	t5 = cE
	t6 = cE
	t7 = cE
	t8 = cE
	t9 = cE
	ua = cE
	ub = cE
	uc = jx
	ud = cE
	goto dT
dS:
	cD = 0
	t5 = cD
	t6 = cD
	t7 = cD
	t8 = cD
	t9 = cD
	ua = cD
	ub = cD
	uc = cD
	ud = t4
	goto dT
fg:
	tY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < tY {
		goto dU
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = tZ
	if tZ != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
dU:
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		dM = 0
		Ba = dM
		Bb = dM
		Bc = 1
		Bd = dM
		Be = dM
		Bf = dM
		Bg = dM
		Bh = dM
		goto eD
	}
	t0 = 0
	t1 = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[17])))
	OD = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[159])))
	OE = m.Env.PyDict_SetItem(m, OC, OD, e8)
	a = m.M
	if !(t0 <= OE) {
		f8 = e8
		f9 = 1
		ga = t0
		goto D
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < t2 {
		co = b
		goto r
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = t3
	if t3 != 0 {
		co = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
	co = b
	goto r
ds:
	m.Env.X_Py_Dealloc(m, uK)
	a = m.M
	bD = uL
	bS = uM
	goto J
fh:
	uF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uF {
		goto dV
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = uG
	if uG != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dV:
	OP = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(OP)+112))
	dP = m.T0[jF].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	if dP != 0 {
		goto fi
	}
	wA = 0
	goto du
dW:
	jL = 94
	jM = 0
	goto ao
eW:
	a3 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if a3 != 0 {
		goto fh
	}
	goto dW
dq:
	*(*int32)(unsafe.Add(a, uint32(jE))) = uB + 1
	f1 = jE
	f2 = uC
	goto dr
fj:
	g3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	uz = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < uz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = uz + 1
fk:
	jD = *(*int32)(unsafe.Add(a, uint32(G)+20))
	uA = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741824 <= uA {
		f1 = jD
		f2 = g3
		goto dr
	}
	uB = uA
	jE = jD
	uC = g3
	goto dq
dp:
	if f0 < 3 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	OI = m.G1
	OJ = m.G9
	OK = *(*int32)(unsafe.Add(a, uint32(OJ)))
	OL = m.Env.PyErr_Format(m, OK, OI+124482, b)
	a = m.M
	goto dW
eV:
	uv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uv == 2 {
		goto fj
	}
	f0 = uv
	goto dp
fl:
	jC = 0
	uw = 94
	if f0 < jC {
		jL = uw
		jM = jC
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f0
	ux = m.G1
	if f0 == 1 {
		goto fm
	}
	uy = 27538
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ux + uy
	OM = m.G9
	ON = *(*int32)(unsafe.Add(a, uint32(OM)))
	OO = m.Env.PyErr_Format(m, ON, ux+52812, b+16)
	a = m.M
	jL = uw
	jM = jC
	goto ao
fm:
	uy = 124857
	goto fn
fi:
	f3 = m.T0[jF].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	if f3 == 0 {
		wA = 1
		goto du
	}
	uH = 0
	OQ = m.T0[jF].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	OR = Fn6221(m, OQ)
	a = m.M
	if !(uH <= OR) {
		bj = 0
		hc = bj
		hd = bj
		he = 94
		hf = bj
		hg = bj
		hh = bj
		hi = uH
		hj = bj
		hk = bj
		hl = bj
		hm = bj
		hn = bj
		ho = bj
		hp = a3
		hq = f3
		hr = dP
		hs = t
		ht = 1
		goto ak
	}
	uI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < uI {
		bD = f3
		bS = dP
		goto J
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = uJ
	if uJ != 0 {
		bD = f3
		bS = dP
		goto J
	}
	uK = a3
	uL = f3
	uM = dP
	goto ds
eY:
	uP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < uP {
		goto dX
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = uQ
	if uQ != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dX:
	uR = 0
	uS = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[17])))
	OW = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[160])))
	OX = m.Env.PyDict_SetItem(m, OV, OW, bD)
	a = m.M
	if !(uR <= OX) {
		aG = 0
		fj = aG
		fk = aG
		fl = gU
		fm = aG
		fn = aG
		fo = aG
		fp = aG
		fq = aG
		fr = aG
		fs = uR
		ft = aG
		fu = aG
		fv = aG
		fw = aG
		fx = bD
		fy = aG
		fz = t
		goto y
	}
	uT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < uT {
		goto dY
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = uU
	if uU != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dY:
	OY = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[126])))
	a5 = Fn6215(m, OZ)
	a = m.M
	if a5 == 0 {
		aH = 0
		wc = aH
		wd = aH
		we = aH
		wf = aH
		wg = aH
		wh = aH
		wi = aH
		wj = aH
		wk = aH
		wl = aH
		wm = aH
		wn = aH
		wo = aH
		goto dx
	}
	uV = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	O0 = m.G14
	if uV == O0 {
		goto fo
	}
	O1 = m.G13
	if uV != O1 {
		goto fp
	}
fo:
	uW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uW <= 1073741823 {
		goto fq
	}
	g8 = 0
	f5 = 0
	au = a5
	goto K
fp:
	uZ = 0
	g4 = m.Env.PyObject_GetIter(m, a5)
	a = m.M
	if g4 != 0 {
		goto e8
	}
	f4 = 0
	u0 = a5
	u1 = f4
	u2 = 95
	u3 = uZ
	u4 = t
	u5 = f4
	u6 = f4
	u7 = f4
	u8 = f4
	goto dE
fq:
	uX = uW + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uX
	uY = 0
	g5 = uY
	g6 = uY
	g7 = a5
	jG = uX
	goto dD
e9:
	O3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g5 = -1
	g6 = va
	g7 = g4
	jG = O3
	goto dD
L:
	vi = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < vi {
		bO = g1
		goto as
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = vj
	if vj != 0 {
		bO = g1
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	bO = g1
	goto as
e4:
	vg = m.T0[f5].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if vg != 0 {
		fa = vg
		g9 = bT
		goto e6
	}
	vh = m.Env.PyErr_Occurred(m)
	a = m.M
	if vh == 0 {
		goto L
	}
	O7 = m.G25
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	O9 = Fn6219(m, vh, O8)
	a = m.M
	if O9 != 0 {
		goto fr
	}
	a6 = 0
	wc = a6
	wd = a6
	we = a6
	wf = a6
	wg = a6
	wh = a6
	wi = a6
	wj = a6
	wk = a6
	wl = a6
	wm = a6
	wn = a6
	wo = au
	goto dx
dB:
	*(*int32)(unsafe.Add(a, uint32(jJ))) = vf + 1
	jK = jJ
	goto dC
e5:
	if vc <= bT {
		goto L
	}
	jI = *(*int32)(unsafe.Add(a, uint32(au+16+bT<<2)))
	ve = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < ve {
		jK = jI
		goto dC
	}
	jJ = jI
	vf = ve
	goto dB
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
e7:
	vm = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < vm {
		goto dZ
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = vn
	if vn != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dZ:
	vo = 0
	Pd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[103])))
	fb = Fn6215(m, Pe)
	a = m.M
	if fb == vo {
		goto dA
	}
	Pf = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[127])))
	fc = Fn6215(m, Pg)
	a = m.M
	if fc != 0 {
		goto fs
	}
	bk = 0
	vC = bk
	vD = bk
	vE = bk
	vF = bk
	vG = bk
	vH = bk
	vI = bk
	vJ = bk
	vK = bk
	vL = bk
	vM = bk
ft:
	goto e3
fs:
	a7 = Fn6222(m, fb, fc)
	a = m.M
	if a7 == 0 {
		bE = 0
		vC = bE
		vD = bE
		vE = bE
		vF = bE
		vG = bE
		vH = bE
		vI = bE
		vJ = bE
		vK = bE
		vL = bE
		vM = fc
		goto ft
	}
	vp = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < vp {
		goto d0
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = vq
	if vq != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
d0:
	vr = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < vr {
		goto d1
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = vs
	if vs != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
d1:
	vt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vt {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = vt + 1
fu:
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[160])))
	f7 = Fn6215(m, Pi)
	a = m.M
	if f7 == 0 {
		bl = 0
		vZ = bl
		v0 = bl
		v1 = bl
		v2 = bl
		v3 = bl
		v4 = bl
		v5 = bl
		v6 = bl
		v7 = bl
		v8 = a7
		v9 = bl
		wa = bl
		wb = a7
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f7
	Pj = m.G1
	Pk = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	ha = m.Env.PyObject_VectorcallMethod(m, Pk, b+96, int32(-2147483646), int32(0))
	a = m.M
	vu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vu {
		goto d2
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vv
	if vv != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
d2:
	vw = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < vw {
		goto d3
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = vx
	if vx != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
d3:
	vy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vy {
		goto d4
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vz
	if vz != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
d4:
	if ha == 0 {
		goto dA
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < vA {
		bT = g9
		goto at
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = vB
	if vB != 0 {
		bT = g9
		goto at
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
	bT = g9
	goto at
e1:
	wE = 124857
	goto e2
eb:
	PA = m.Env.PyErr_Occurred(m)
	a = m.M
	if PA != 0 {
		co = cn
		goto r
	}
	PB = m.G1
	PC = m.G3
	PD = *(*int32)(unsafe.Add(a, uint32(PC)))
	m.Env.PyErr_SetString(m, PD, PB+74515)
	a = m.M
	co = cn
	goto r
ed:
	CZ = 0
	goto ee
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var eh, Df, b, m5, ei, m6, Dg, m7, m8, bY, Dh, Di, m9, na, nb, nc int32
	var nd, ne, l, Dj, Dk, Dl, Dm, nf, ng, nh, ni, Dn, Do, cI, s, nj int32
	var nk, ej, ek, el, gx, nl, Dp, Dq, nm, nn, gy, no, Dr, gz, gA, np int32
	var Ds, nq, gB, nr, ns, cJ, Dt, Du, Dv, Dw, gC, nt, nu, nv, Dx, Dy int32
	var Dz, em, nw, gD, nx, gE, ny, cK, nz, nA, aa, nB, nC, DA, DB, en int32
	var bZ, nD, DC, nE, DD, nF, DE, DF, gF, nG, nH, nI, nJ, f, g, gG int32
	var e, nK, DG, gH, DH, cL, nL, nM, DI, DJ, DK, nN, gI, nO, DL, gJ int32
	var nP, gK, gL, b0, DM, aL, nQ, DN, nR, nS, DO, DP, nT, DQ, DR, DS int32
	var DT, nU, nV, nW, nX, DU, DV, DW, nY, eo, ep, nZ, n0, n1, n2, n3 int32
	var n4, gM, n5, n6, n7, n8, gN, cM, DX, n9, DY, DZ, oa, D0, eq, ob int32
	var oc, od, oe, bl, of, og, D1, D2, D3, oh, oi, gO, oj, ok, gP, er int32
	var ol, om, gQ, cN, D4, D5, D6, on, D7, oo, op, oq, es, gR, D8, D9 int32
	var Ea, or, os, Eb, Ec, aY, gS, ot, ou, cO, et, Ed, ov, Ee, ow, Ef int32
	var Eg, gT, ox, oy, cP, gU, Eh, Ei, gV, gW, oz, oA, gX, gY, gZ, oB int32
	var oC, eu, ev, Ej, Ek, El, ew, oD, oE, oF, oG, g0, oH, oI, g1, oJ int32
	var aZ, cQ, cR, oK, oL, oM, oN, oO, oP, g2, g3, oQ, g4, g5, g6, g7 int32
	var g8, g9, oR, oS, oT, oU, oV, oW, oX, oY, oZ, T, ex, Em, o0, En int32
	var o1, Eo, Ep, a0, o2, ha, o3, o4, Eq, Er, hb, hc, o5, o6, o7, o8 int32
	var o9, cS, pa, Es, pb, d, ey, pc, pd, hd, pe, pf, pg, Et, he, Eu int32
	var ez, ph, pi, Ev, Ew, Ex, hf, pj, Ey, pk, Ez, pl, EA, EB, hg, hh int32
	var EC, ED, hi, cT, pm, pn, hj, hk, hl, po, pp, a1, eA, eB, EE, EF int32
	var bm, pq, EG, h, pr, ps, hm, pt, pu, pv, pw, hn, px, py, pz, pA int32
	var EH, pB, EI, pC, EJ, EK, i, pD, U, EL, pE, EM, pF, EN, EO, bn int32
	var pG, EP, EQ, ER, pH, pI, eC, ES, ET, EU, EV, EW, EX, EY, EZ, E0 int32
	var E1, pJ, eD, E2, pK, aM, E3, E4, E5, E6, E7, E8, pL, ho, E9, Fa int32
	var Fb, Fc, Fd, Fe, Ff, Fg, Fh, pM, Fi, Fj, Fk, pN, pO, pP, pQ, Fl int32
	var hp, Fm, cU, pR, pS, Fn, Fo, Fp, pT, pU, ax, bo, Fq, Fr, Fs, pV int32
	var pW, pX, pY, eE, hq, Ft, Fu, Fv, pZ, p0, Fw, Fx, hr, p1, p2, Fy int32
	var cV, hs, ht, Fz, p3, FA, p4, FB, FC, aN, hu, p5, p6, p7, p8, FD int32
	var FE, hv, hw, p9, qa, qb, qc, cW, hx, qd, qe, FF, FG, hy, qf, qg int32
	var qh, qi, qj, FH, FI, FJ, hz, hA, qk, ql, qm, qn, qo, qp, cX, FK int32
	var FL, FM, FN, qq, c, FO, hB, qr, qs, qt, qu, qv, hC, FP, FQ, cY int32
	var hD, FR, FS, hE, cZ, qw, qx, hF, hG, hH, qy, qz, c0, eF, eG, qA int32
	var FT, k, hI, qB, qC, eH, hJ, FU, qD, FV, qE, FW, FX, j, Y, FY int32
	var FZ, b1, qF, qG, qH, qI, qJ, qK, F0, F1, c1, F2, F3, F4, hK, bp int32
	var F5, qL, qM, qN, F6, qO, eI, F7, F8, b2, F9, qP, qQ, qR, qS, qT int32
	var qU, Ga, Gb, c2, hL, hM, Gc, qV, Gd, qW, Ge, Gf, hN, hO, qX, qY int32
	var qZ, Gg, Gh, c3, Gi, Gj, hP, c4, q0, q1, hQ, hR, hS, q2, q3, c5 int32
	var eJ, eK, Gk, Gl, Gm, Gn, hT, q4, q5, q6, Go, hU, Gp, Gq, hV, c6 int32
	var q7, q8, hW, hX, hY, q9, ra, bq, eL, eM, Gr, rb, Gs, c7, rc, Gt int32
	var rd, Gu, eN, hZ, re, rf, h0, rg, rh, h1, ri, rj, h2, rk, rl, Gv int32
	var rm, Gw, rn, Gx, Gy, br, h3, eO, Gz, GA, GB, ro, rp, rq, rr, GC int32
	var b3, GD, GE, GF, rs, rt, GG, eP, ru, rv, rw, GH, GI, b4, rx, GJ int32
	var ry, GK, rz, GL, GM, rA, rB, h4, rC, rD, h5, eQ, rE, GN, rF, GO int32
	var rG, GP, GQ, rH, rI, h6, rJ, rK, eR, GR, GS, c8, c9, GT, rL, GU int32
	var rM, GV, GW, h7, h8, rN, rO, rP, h9, GX, GY, ia, da, rQ, rR, ib int32
	var ic, id, rS, rT, b5, eS, eT, GZ, G2, db, rU, G3, rV, G7, G8, ie int32
	var rW, rX, rY, ig, rZ, r0, r1, ih, Ha, r2, Hb, r3, Hc, Hd, r4, r5 int32
	var ii, r6, r7, r8, He, r9, Hf, sa, Hg, Hh, bs, sb, sc, Hi, sd, ij int32
	var Hj, Hk, Hl, Hm, ik, se, sf, sg, eU, sh, si, Hn, Ho, Hp, Hq, sj int32
	var sk, sl, sm, sn, Hr, so, Hs, sp, Ht, Hu, sq, sr, il, im, eV, Hv int32
	var Hw, ss, in, st, su, sv, Hx, sw, io, Hy, sx, Hz, HA, ip, iq, sy int32
	var sz, eW, HB, HC, HD, sA, ir, sB, sC, HE, eX, HF, HG, HH, bt, sD int32
	var HI, HJ, HK, HL, sE, sF, sG, dc, eY, sH, is, sI, HM, HN, dd, sJ int32
	var sK, HO, bb, HP, HQ, HR, HS, sL, sM, sN, de, HT, HU, HV, HW, sO int32
	var sP, sQ, HX, it, iu, iv, sR, iw, sS, sT, HY, b6, HZ, H0, H1, sU int32
	var sV, H2, eZ, sW, sX, sY, ix, iy, H3, sZ, H4, H5, iz, iA, H6, H7 int32
	var b7, H8, s0, s1, e0, e1, s2, s3, ab, iB, iC, s4, s5, H9, bu, s6 int32
	var ay, Ia, Ib, s7, s8, az, iD, aA, s9, Ic, Id, Ie, If, ta, tb, Ig int32
	var Ih, Ii, tc, Ij, Ik, Il, Im, e2, In, td, Io, te, Ip, Iq, tf, tg int32
	var th, ti, Ir, tj, Is, tk, It, Iu, Iv, Iw, tl, tm, e3, Ix, Iy, tn int32
	var to, a2, tp, df, b8, Iz, n, o, aO, IA, IB, iE, tq, b9, tr, IC int32
	var ts, iF, ID, IE, IF, IG, e4, e5, tt, tu, tv, tw, IH, II, IJ, IK int32
	var tx, ty, tz, iG, IL, IM, tA, e6, IN, IO, bc, IP, IQ, dg, dh, tB int32
	var tC, iH, iI, tD, tE, bv, e7, di, e8, tF, IR, tG, tH, IS, iJ, IT int32
	var IU, iK, iL, tI, tJ, iM, iN, iO, tK, tL, e9, fa, IV, IW, IX, tM int32
	var bw, IY, iP, tN, tO, iQ, tP, tQ, tR, IZ, tS, I0, tT, I1, I2, tU int32
	var tV, tW, tX, I3, I4, I5, a3, I6, I7, tY, I8, I9, dj, tZ, dk, Ja int32
	var Jb, iR, iS, t0, t1, iT, iU, iV, t2, t3, fb, fc, Jc, iW, Jd, fd int32
	var Je, iX, t4, t5, ca, t6, t7, p, dl, Jf, Jg, dm, iY, Jh, Ji, iZ int32
	var i0, t8, t9, i1, i2, i3, ua, ub, fe, ff, Jj, Jk, dn, uc, Jl, ud int32
	var Jm, V, Jn, i4, ue, uf, i5, ug, uh, ui, fg, fh, fi, uj, uk, ul int32
	var um, i6, un, Jo, Jp, do, Jq, Jr, i7, i8, uo, up, i9, ja, jb, uq int32
	var ur, fj, fk, Js, Jt, dp, us, Ju, ut, Jv, fl, Jw, jc, uu, uv, jd int32
	var uw, ux, je, uy, uz, Jx, uA, Jy, uB, Jz, JA, aD, uC, fm, JB, JC int32
	var JD, JE, uD, uE, uF, uG, uH, jf, JF, JG, dq, uI, JH, JI, jg, jh int32
	var uJ, uK, ji, jj, jk, uL, uM, fn, fo, JJ, fp, JK, jl, JL, jm, uN int32
	var uO, uP, JM, fq, dr, JN, JO, bd, JP, JQ, jn, ds, uQ, uR, jo, jp int32
	var uS, uT, bx, fr, fs, JR, JS, ft, JT, JU, uU, uV, JV, aP, uW, uX int32
	var JW, JX, JY, uY, uZ, JZ, J0, J1, u0, u1, J2, J3, J4, jq, dt, J5 int32
	var J6, J7, J8, jr, du, js, J9, Ka, jt, ju, u2, u3, jv, jw, jx, u4 int32
	var u5, fu, fv, Kb, Kc, Kd, u6, dv, Ke, jy, u7, u8, jz, u9, va, jA int32
	var Kf, vb, Kg, vc, Kh, Ki, vd, ve, vf, vg, Kj, Kk, by, Kl, vh, Km int32
	var vi, Kn, Ko, vj, vk, jB, vl, vm, Z, Kp, vn, Kq, vo, Kr, Ks, jC int32
	var jD, vp, Kt, vq, Ku, vr, Kv, Kw, fw, fx, vs, vt, jE, vu, vv, vw int32
	var vx, vy, Kx, jF, vz, Ky, Kz, a4, KA, vA, KB, vB, KC, KD, vC, vD int32
	var vE, vF, a5, vG, KE, vH, KF, vI, KG, KH, cb, jG, cc, KI, vJ, KJ int32
	var vK, KK, KL, jH, jI, vL, vM, jJ, KM, vN, vO, KN, KO, KP, vP, KQ int32
	var KR, vQ, jK, vR, vS, fy, KS, vT, KT, vU, fz, fA, KU, KV, jL, jM int32
	var dw, KW, vV, KX, vW, KY, KZ, fB, K0, jN, vX, vY, K1, jO, vZ, v0 int32
	var v1, K2, v2, K3, v3, K4, K5, v4, v5, v6, v7, K6, v8, K7, v9, K8 int32
	var K9, aE, jP, wa, La, Lb, Lc, Ld, wb, wc, wd, we, wf, jQ, Le, Lf int32
	var dx, Lg, Lh, jR, jS, wg, wh, jT, jU, jV, wi, wj, fC, fD, Li, jW int32
	var Lj, fE, Lk, jX, wk, wl, wm, wn, wo, jY, Ll, Lm, dy, Ln, Lo, jZ int32
	var j0, wp, wq, j1, j2, j3, wr, ws, fF, fG, Lp, Lq, Lr, dz, wt, Ls int32
	var wu, Lt, fH, Lu, j4, wv, ww, j5, wx, wy, wz, wA, wB, wC, Lv, wD int32
	var Lw, wE, Lx, Ly, aF, j6, Lz, LA, LB, LC, wF, wG, wH, wI, wJ, wK int32
	var wL, LD, LE, wM, j7, LF, LG, dA, wN, LH, LI, j8, j9, wO, wP, ka int32
	var kb, kc, wQ, wR, fI, fJ, LJ, kd, LK, fK, LL, ke, wS, wT, wU, wV int32
	var wW, a6, LM, LN, be, LO, fL, LP, wX, LQ, wY, LR, LS, kf, wZ, w0 int32
	var w1, cd, LT, LU, LV, w2, w3, kg, w4, w5, w6, w7, kh, w8, w9, xa int32
	var xb, ce, xc, xd, xe, xf, xg, xh, xi, dB, dC, ki, kj, kk, a7, a8 int32
	var kl, fM, bz, bA, xj, xk, xl, km, kn, ko, kp, xm, kq, kr, fN, fO int32
	var xn, xo, xp, xq, xr, xs, xt, ks, xu, xv, dD, aG, xw, LW, xx, xy int32
	var LX, xz, dE, fP, xA, xB, LY, fQ, xC, LZ, xD, kt, xE, xF, aQ, xG int32
	var L0, xH, xI, Ma, xJ, Mb, xK, Mc, Md, fR, Me, Mf, xL, ku, Mg, xM int32
	var fS, xN, xO, xP, Mh, Mi, Mj, xQ, kv, xR, kw, xS, xT, kx, fT, Mk int32
	var xU, Ml, xV, Mm, Mn, aR, ky, kz, kA, Mo, xW, Mp, Mq, Mr, Ms, Mt int32
	var Mu, Mv, Mw, Mx, My, Mz, MA, dF, kB, xX, xY, MB, MC, MD, fU, xZ int32
	var ME, x0, MF, x1, MG, MH, aS, x2, kC, MI, x3, MJ, MK, ML, MM, MN int32
	var MO, MP, MQ, MR, MS, MT, MU, dG, dH, bf, kD, x4, x5, x6, kE, fV int32
	var fW, MV, MW, MX, MY, MZ, M0, M1, x7, x8, kF, kG, kH, kI, x9, ya int32
	var yb, yc, fX, kJ, yd, ye, kK, yf, yg, yh, yi, M2, kL, M3, t, cf int32
	var yj, yk, M4, M5, yl, ym, kM, fY, yn, M6, yo, aH, kN, fZ, M7, M8 int32
	var yp, f0, M9, kO, yq, kP, yr, kQ, ys, f1, Na, kR, yt, Nb, Nc, Nd int32
	var yu, yv, Ne, Nf, Ng, ac, kS, kT, yw, yx, Nh, Ni, Nj, aT, yy, yz int32
	var Nk, Nl, Nm, yA, yB, yC, yD, a9, yE, yF, X, yG, yH, Nn, No, Np int32
	var yI, yJ, yK, kU, yL, kV, Nq, Nr, kW, yM, yN, yO, dI, kX, yP, yQ int32
	var yR, dJ, yS, yT, Ns, Nt, yU, yV, kY, f2, yW, Nu, yX, aI, kZ, f3 int32
	var Nv, Nw, yY, f4, Nx, k0, yZ, k1, y0, k2, y1, f5, Ny, k3, y2, Nz int32
	var NA, NB, y3, y4, k4, k5, bB, y5, NC, ND, y6, k6, y7, y8, y9, za int32
	var zb, NE, NF, NG, aU, dK, k7, zc, zd, ze, NH, zf, NI, zg, NJ, NK int32
	var ad, f6, k8, k9, NL, zh, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV int32
	var NW, f7, zi, zj, NX, NY, NZ, aV, zk, la, lb, N0, N1, N2, N3, N4 int32
	var zl, zm, zn, zo, zp, zq, zr, zs, zt, lc, zu, zv, zw, zx, zy, N5 int32
	var zz, ld, zA, zB, le, zC, zD, cg, zE, N6, zF, N7, zG, N8, N9, f8 int32
	var Oa, Ob, dL, dM, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS int32
	var zT, zU, zV, zW, zX, zY, zZ, lf, lg, lh, li, lj, lk, ll, lm, ba int32
	var Oc, Od, z0, ln, z1, Oe, Of, bg, bh, bi, bj, ch, Og, Oh, Oi, dN int32
	var Oj, f9, ci, z2, z3, ga, gb, gc, gd, ge, gf, gg, z4, z5, z6, z7 int32
	var z8, z9, Aa, lo, lp, lq, lr, ls, lt, lu, lv, Ab, Ac, Ad, Ae, Af int32
	var Ag, Ah, Ai, Aj, Ak, Al, lw, dO, dP, Am, An, Ao, Ap, bk, lx, ly int32
	var dQ, lz, lA, lB, lC, lD, lE, lF, dR, lG, lH, Aq, Ar, As, At, Au int32
	var lI, Av, Aw, Ax, Ay, Az, AA, AB, cj, AC, AD, lJ, lK, AE, aJ, aK int32
	var AF, AG, AH, AI, AJ, AK, aW, aX, bC, gh, gi, lL, AL, AM, bD, AN int32
	var ck, cl, AO, AP, AQ, AR, aB, lM, AS, AT, dS, dT, dU, AU, AV, AW int32
	var AX, AY, AZ, A0, A1, A2, gj, gk, gl, gm, gn, gp, ae, A3, A4, A5 int32
	var A6, W, A7, A8, A9, Ba, Bb, u, lN, lO, Bc, Bd, Ok, Ol, Om, On int32
	var Oo, lP, lQ, lR, lS, lT, lU, lV, Be, cm, Bf, Bg, gq, Bh, Bi, Bj int32
	var Bk, Bl, Bm, dV, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By int32
	var aC, lW, lX, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, lY, cx, cy int32
	var cz, bE, cA, cB, cC, cD, cE, cF, cG, cH, Bz, BA, lZ, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN int32
	var BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3 int32
	var B4, B5, B6, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, gr, v, w, x int32
	var y, z, A, B, C, q, D, r, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, gs, B7, B8, gt, B9, Ca, Cb, Cc, gu, Cd int32
	var Ce, Cf, Cg, Ch, Ci, dW, dX, Cj, Ck, dY, dZ, Cl, Cm, Cn, d0, Co int32
	var d1, d2, Cp, Cq, Cr, Cs, d3, d4, d5, d6, d7, Ct, Cu, Cv, Cw, Cx int32
	var Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN int32
	var CO, CP, CQ, d8, CR, d9, ea, gv, eb, ec, ed, ee, ef, eg, gw, CS int32
	var CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8 int32
	var C9, Da, Db, Dc, Dd int32
	var De int64
	_, _, _, _, _, _, _ = Dh, Dw, Dz, DT, Fh, KP, Oo
	eh = 0
	Df = m.G0
	b = Df - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	m5 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[162])))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[163])))
	if m6 < 1 {
		goto aZ
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	if Dg != 20 {
		goto aZ
	}
	m7 = m.G1
	m8 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[163]))) = m8
	bY = *(*int32)(unsafe.Add(a, uint32(m7+1006468+m8<<2)+2236))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = 0
	De = 0
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = De
	*(*int64)(unsafe.Add(a, uint32(bY))) = De
	Dh = m.Env.PyObject_Init(m, bY, ei)
	a = m.M
	m.Env.PyObject_GC_Track(m, bY)
	a = m.M
	l = bY
dX:
	Dj = m.G18
	if l3 == Dj {
		goto a0
	}
	Dk = m.G17
	if l3 == Dk {
		goto a0
	}
	Dl = m.G5
	if l3 != Dl {
		goto dY
	}
a0:
	Dm = m.G18
	nh = base.B2i32(l3 == Dm)
dZ:
	if nh == 0 {
		goto d0
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ni {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ni + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	cI = 0
	s = m.Env.PyObject_VectorcallMethod(m, Do, b+112, int32(-2147483646), cI)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < nj {
		goto a1
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = nk
	if nk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a1:
	if s != 0 {
		goto d2
	}
	ej = l
	ek = cI
	el = 117
E:
	gx = 0
	g4 = gx
	g5 = ej
	g6 = ek
	g7 = el
	g8 = gx
	g9 = gx
a2:
	oR = 0
	oS = oR
	oT = g4
	oU = g5
	oV = g6
	oW = g7
	oX = g8
	oY = g9
	oZ = oR
d3:
	T = 0
	v = oS
	w = T
	x = T
	y = T
	z = T
	A = T
	B = oT
	C = oU
	q = oV
	D = oW
	r = oX
	E = oY
	F = T
	G = T
	H = T
	I = T
	J = oZ
	K = T
	L = T
	N = T
	O = T
	P = T
	Q = T
	R = T
	S = T
a:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gs == 0 {
		goto F
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < B7 {
		goto F
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = B8
	if B8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
F:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gt == 0 {
		goto G
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < B9 {
		goto G
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Ca
	if Ca != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Cb {
		goto H
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Cc
	if Cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gu == 0 {
		goto I
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Cd {
		goto I
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Ce
	if Ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Cf {
		goto J
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Cg
	if Cg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	Ch = m.G1
	Fn6524(m, Ch+86667, D, Ch+2958)
	a = m.M
	Ci = v
	dW = w
	dX = x
	Cj = 0
	Ck = y
	dY = z
	dZ = A
	Cl = B
	Cm = C
	Cn = E
	d0 = F
	Co = G
	d1 = H
	d2 = I
	Cp = J
	Cq = K
	Cr = L
	Cs = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
d4:
	if d0 == 0 {
		goto K
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Ct {
		goto K
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Cu
	if Cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
K:
	if d2 == 0 {
		goto L
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Cv {
		goto L
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Cw
	if Cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
L:
	if d1 == 0 {
		goto M
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Cx {
		goto M
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Cy
	if Cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
M:
	if dY == 0 {
		goto N
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Cz {
		goto N
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = CA
	if CA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
N:
	if d7 == 0 {
		goto O
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < CB {
		goto O
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = CC
	if CC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
O:
	if d6 == 0 {
		goto P
	}
	CD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CD {
		goto P
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CE
	if CE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
P:
	if d5 == 0 {
		goto Q
	}
	CF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < CF {
		goto Q
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = CG
	if CG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
Q:
	if dX == 0 {
		goto R
	}
	CH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < CH {
		goto R
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = CI
	if CI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
R:
	if dW == 0 {
		goto S
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < CJ {
		goto S
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = CK
	if CK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
S:
	if d4 == 0 {
		goto T
	}
	CL = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CL {
		goto T
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CM
	if CM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
T:
	if d3 == 0 {
		goto U
	}
	CN = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < CN {
		goto U
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = CO
	if CO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
U:
	if dZ == 0 {
		goto V
	}
	CP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CP {
		goto V
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CQ
	if CQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
V:
	d8 = Ci
	CR = Cj
	d9 = Ck
	ea = Cl
	gv = Cm
	eb = Cn
	ec = Co
	ed = Cp
	ee = Cq
	ef = Cr
	eg = Cs
d5:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gw == 0 {
		goto W
	}
	CS = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < CS {
		goto W
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = CT
	if CT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
W:
	if eg == 0 {
		goto X
	}
	CU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < CU {
		goto X
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = CV
	if CV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
X:
	if ef == 0 {
		goto Y
	}
	CW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < CW {
		goto Y
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = CX
	if CX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
Y:
	if d9 == 0 {
		goto Z
	}
	CY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < CY {
		goto Z
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = CZ
	if CZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
Z:
	if ee == 0 {
		goto aa
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < C0 {
		goto aa
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = C1
	if C1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aa:
	if ec == 0 {
		goto ab
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < C2 {
		goto ab
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = C3
	if C3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ab:
	if ed == 0 {
		goto ac
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < C4 {
		goto ac
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = C5
	if C5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ac:
	if d8 == 0 {
		goto ad
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < C6 {
		goto ad
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = C7
	if C7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ad:
	if eb == 0 {
		goto ae
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < C8 {
		goto ae
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = C9
	if C9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ae:
	if ea == 0 {
		goto af
	}
	Da = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Da {
		goto af
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Db
	if Db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
af:
	Dc = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < Dc {
		goto a3
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Dd
	if Dd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
a3:
	m.G0 = b + 176
	return CR
ag:
	gr = 0
	v = mL
	w = mM
	x = mN
	y = mO
	z = mP
	A = gr
	B = mQ
	C = l
	q = mR
	D = mS
	r = mT
	E = mU
	F = mV
	G = mW
	H = mX
	I = mY
	J = mZ
	K = m0
	L = m1
	N = gr
	O = gr
	P = gr
	Q = m2
	R = m3
	S = m4
	goto a
f:
	mL = bF
	mM = bG
	mN = bH
	mO = bI
	mP = bJ
	mQ = bK
	mR = bL
	mS = bM
	mT = bN
	mU = bO
	mV = bP
	mW = bQ
	mX = bR
	mY = bS
	mZ = bT
	m0 = bU
	m1 = 0
	m2 = bV
	m3 = bW
	m4 = bX
	goto ag
b:
	bF = af
	bG = ag
	bH = ah
	bI = 0
	bJ = ai
	bK = aj
	bL = ak
	bM = al
	bN = am
	bO = an
	bP = ao
	bQ = ap
	bR = aq
	bS = ar
	bT = as
	bU = at
	bV = au
	bW = av
	bX = aw
	goto f
a4:
	B6 = 0
	af = BQ
	ag = BR
	ah = BS
	ai = BT
	aj = BU
	ak = BV
	al = BW
	am = BX
	an = BY
	ao = BZ
	ap = B6
	aq = B0
	ar = B1
	as = B2
	at = B6
	au = B3
	av = B4
	aw = B5
	goto b
a5:
	BQ = BB
	BR = BC
	BS = BD
	BT = BE
	BU = BF
	BV = BG
	BW = BH
	BX = BI
	BY = BJ
	BZ = BK
	B0 = BL
	B1 = BM
	B2 = 0
	B3 = BN
	B4 = BO
	B5 = BP
	goto a4
ah:
	BB = 0
	BC = mx
	BD = my
	BE = mz
	BF = mA
	BG = mB
	BH = mC
	BI = mD
	BJ = mE
	BK = mF
	BL = mG
	BM = mH
	BN = mI
	BO = mJ
	BP = mK
	goto a5
ai:
	mx = mk
	my = ml
	mz = mm
	mA = mn
	mB = mo
	mC = mp
	mD = mq
	mE = 0
	mF = mr
	mG = ms
	mH = mt
	mI = mu
	mJ = mv
	mK = mw
	goto ah
aj:
	mk = lZ
	ml = l9
	mm = ma
	mn = 0
	mo = mb
	mp = mc
	mq = md
	mr = me
	ms = mf
	mt = mg
	mu = mh
	mv = mi
	mw = mj
	goto ai
i:
	Bz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Bz {
		goto a6
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = BA
	if BA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	lZ = cx
	l9 = cy
	ma = cz
	mb = cI
	mc = cA
	md = cC
	me = cB
	mf = cD
	mg = cE
	mh = cF
	mi = cG
	mj = cH
	goto aj
h:
	lY = 0
	cx = lY
	cy = lY
	cz = co
	bE = cp
	cA = cq
	cB = cr
	cC = lY
	cD = cs
	cE = ct
	cF = cu
	cG = cv
	cH = cw
	goto i
ak:
	cn = 0
	co = cn
	cp = s
	cq = lW
	cr = lX
	cs = cn
	ct = cn
	cu = cn
	cv = cn
	cw = cn
	goto h
a7:
	aC = 0
	v = Bn
	w = aC
	x = aC
	y = aC
	z = Bp
	A = aC
	B = Bq
	C = l
	q = Br
	D = Bs
	r = Bt
	E = Bu
	F = Bo
	G = Bv
	H = Bw
	I = Bx
	J = By
	K = aC
	L = aC
	N = aC
	O = aC
	P = aC
	Q = aC
	R = aC
	S = aC
	goto a
a8:
	Bl = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Bl {
		goto a9
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Bm
	if Bm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a9:
	dV = 0
	Bn = dV
	Bo = Bf
	Bp = Bg
	Bq = dV
	Br = cI
	Bs = Bh
	Bt = Bi
	Bu = dV
	Bv = dV
	Bw = Bj
	Bx = Bk
	By = dV
	goto a7
ba:
	Be = 0
	if lS != 0 {
		Bf = lQ
		Bg = lR
		gq = lS
		Bh = lT
		Bi = Be
		Bj = lU
		Bk = lV
		goto a8
	}
	cm = 0
	Bn = cm
	Bo = lQ
	Bp = lR
	Bq = cm
	Br = cm
	Bs = lT
	Bt = cm
	Bu = cm
	Bv = Be
	Bw = lU
	Bx = lV
	By = cm
	goto a7
al:
	Bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Bc {
		goto bb
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Bd
	if Bd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	Ok = Fn6645(m)
	a = m.M
	if Ok != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lN
	Ol = m.G1
	Om = m.G9
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	Oo = m.Env.PyErr_Format(m, On, Ol+52812, b+80)
	a = m.M
d6:
	lP = 0
	lQ = 0
	lR = lP
	lS = bZ
	lT = 117
	lU = lP
	lV = lP
	goto ba
bc:
	u = 0
	v = u
	w = u
	x = u
	y = u
	z = u
	A = u
	B = u
	C = l
	q = A9
	D = Ba
	r = Bb
	E = u
	F = f
	G = u
	H = e
	I = g
	J = u
	K = u
	L = u
	N = u
	O = u
	P = u
	Q = u
	R = u
	S = u
	goto a
bd:
	A9 = A7
	Ba = A8
	Bb = 0
	goto bc
be:
	Em = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[165])))
	En = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(En)+72))
	if o1 == 0 {
		goto d7
	}
	Eo = m.T0[o1].(func(*base.Module, int32, int32) int32)(m, ex, o0)
	a = m.M
	a0 = Eo
d8:
	o2 = 119
	if a0 != 0 {
		goto d9
	}
	A7 = 0
	A8 = o2
	goto bd
d0:
	DL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gJ
	nP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nP {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = nP + 1
ea:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gK
	gL = gK
	b0 = gK
eb:
	DM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aL = *(*int32)(unsafe.Add(a, uint32(DM+gL<<2+16)))
	nQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nQ {
		nR = gL
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = nQ + 1
	DN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nR = DN
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nR + 1
	nS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	DO = m.G27
	if nS == DO {
		goto bf
	}
	DP = m.G5
	if aL == DP {
		goto bf
	}
	nT = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(nS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nT + 27978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = DQ
	DR = m.G15
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	DT = m.Env.PyErr_Format(m, DS, nT+27439, b)
	a = m.M
	nU = 0
	g4 = b0
	g5 = l
	g6 = nU
	g7 = 271
	g8 = aL
	g9 = nU
	goto a2
d2:
	nl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Dp = m.G13
	if nl == Dp {
		goto ed
	}
	Dq = m.G14
	if nl != Dq {
		goto ee
	}
	nm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nm != 3 {
		cJ = nm
		goto bg
	}
	nn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < no {
		gz = nn
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = no + 1
	Dr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gz = Dr
ef:
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	np = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < np {
		nq = gz
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = np + 1
	Ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	nq = Ds
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < nr {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = nr + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gB
	cK = gy
bh:
	nz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nz {
		f = cK
		goto p
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nA
	if nA == 0 {
		nI = s
		nJ = cK
		goto bi
	}
	f = cK
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gG
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gG
	nK = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[167])))
	gH = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[168])))
	DH = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, DG, gH, DH)
	a = m.M
	if cL == gG {
		goto ei
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nL {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = nL + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	ex = cL
	goto be
aZ:
	Di = *(*int32)(unsafe.Add(a, uint32(ei)+152))
	m9 = m.T0[Di].(func(*base.Module, int32, int32) int32)(m, ei, 0)
	a = m.M
	if m9 != 0 {
		l = m9
		goto dX
	}
	na = 0
	nb = 89
	nc = m.G5
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < nd {
		ej = nc
		ek = na
		el = nb
		goto E
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = nd + 1
	ej = ne
	ek = na
	el = nb
	goto E
dY:
	nf = 0
	ng = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if nf <= ng {
		nh = ng
		goto dZ
	}
	ej = l
	ek = nf
	el = 116
	goto E
bi:
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
	f = nJ
	goto p
ek:
	nB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nB {
		goto bj
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nC
	if nC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	en = *(*int32)(unsafe.Add(a, uint32(DB)+112))
	bZ = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if bZ != 0 {
		goto el
	}
	lN = DA + 27538
	lO = 0
	goto al
bk:
	lW = 117
	lX = 0
	goto ak
ee:
	aa = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aa != 0 {
		goto ek
	}
	goto bk
em:
	em = *(*int32)(unsafe.Add(a, uint32(s)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nw {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = nw + 1
en:
	gD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	nx = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < nx {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = nx + 1
eo:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	ny = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < ny {
		cK = em
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = ny + 1
	cK = em
	goto bh
bg:
	if cJ < 4 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	Dt = m.G1
	Du = m.G9
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dw = m.Env.PyErr_Format(m, Dv, Dt+124482, b+48)
	a = m.M
	goto bk
ed:
	ns = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ns == 3 {
		goto em
	}
	cJ = ns
	goto bg
ep:
	gC = 0
	nt = 117
	if cJ < gC {
		lW = nt
		lX = gC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	nu = m.G1
	if cJ == 1 {
		goto eq
	}
	nv = 27538
er:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nu + nv
	Dx = m.G9
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	Dz = m.Env.PyErr_Format(m, Dy, nu+52812, b+64)
	a = m.M
	lW = nt
	lX = gC
	goto ak
eq:
	nv = 124857
	goto er
el:
	nD = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nD
	DC = m.G1
	if nD == 0 {
		lN = DC + 124857
		lO = 1
		goto al
	}
	nE = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nE
	DD = m.G1
	if nE == 0 {
		lN = DD + 27538
		lO = 2
		goto al
	}
	nF = 0
	DE = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	DF = Fn6635(m, DE, 3)
	a = m.M
	if !(nF <= DF) {
		gF = 0
		Bf = gF
		Bg = nF
		gq = bZ
		Bh = 117
		Bi = aa
		Bj = gF
		Bk = gF
		goto a8
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nG {
		f = bZ
		goto p
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nH
	if nH != 0 {
		f = bZ
		goto p
	}
	nI = aa
	nJ = bZ
	goto bi
ei:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto bl
	}
	DI = m.G22
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = m.Env.PyErr_GivenExceptionMatches(m, nM, DJ)
	a = m.M
	if DK != 0 {
		goto es
	}
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nN
	nO = nN
et:
	A7 = nO
	A8 = 119
	goto bd
bl:
	gI = Fn6527(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gI
	if gI != 0 {
		ex = gI
		goto be
	}
	nO = 0
	goto et
es:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
am:
	oQ = 0
	g4 = aL
	g5 = l
	g6 = oQ
	g7 = g2
	g8 = oQ
	g9 = g3
	goto a2
eu:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n5 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < n5 {
		goto bm
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = n6
	if n6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bm:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l4
	n8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < n8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = n8 + 1
ev:
	gN = 276
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		cQ = gN
		cR = n7
		goto j
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	n9 = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[170])))
	oa = 0
	D0 = m.Env.PyObject_VectorcallMethod(m, DZ, b+112, int32(-2147483645), oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eq == oa {
		goto an
	}
	ob = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ob {
		goto an
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = oc
	if oc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bn:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bl != 0 {
		goto ew
	}
	g2 = gN
	g3 = 0
	goto am
bf:
	if b0 == 0 {
		goto ao
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nV {
		goto ao
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nW
	if nW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l4
	nX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < nX {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = nX + 1
ex:
	DU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = DU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[171])))
	nY = 0
	eo = m.Env.PyObject_VectorcallMethod(m, DW, b+112, int32(-2147483645), nY)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ep == nY {
		goto ap
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nZ {
		goto ap
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = n0
	if n0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ap:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n1
	if eo == 0 {
		g2 = 272
		g3 = n1
		goto am
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < n2 {
		goto bo
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = n3
	if n3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bo:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if n4 < 3 {
		gL = n4
		b0 = aL
		goto eb
	}
	goto eu
bp:
	oP = 0
	oS = oP
	oT = aL
	oU = l
	oV = oL
	oW = oM
	oX = oN
	oY = oP
	oZ = oO
	goto d3
j:
	oK = 0
	oL = oK
	oM = cQ
	oN = oK
	oO = cR
	goto bp
ew:
	of = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < of {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = of + 1
ey:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = og
	D1 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	D3 = m.Env.PyObject_VectorcallMethod(m, D2, b+112, int32(-2147483647), og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D3
	oh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oh {
		goto bq
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oi
	if oi != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bq:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oj = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < oj {
		goto br
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = ok
	if ok != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
br:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	er = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if er == gP {
		cQ = gN
		cR = gP
		goto j
	}
	ol = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ol {
		goto bs
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = om
	if om != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bs:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cN
	if cN == 0 {
		D4 = m.G1
		D5 = m.G6
		D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
		m.Env.PyErr_SetString(m, D6, D4+51173)
		a = m.M
		g2 = 277
		g3 = gQ
		goto am
	}
	on = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < on {
		oo = cN
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = on + 1
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oo = D7
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	op = b + 116
	oq = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[173])))
	gR = *(*int32)(unsafe.Add(a, uint32(es)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[174])))
	if gR != D8 {
		goto eA
	}
	or = 24
eB:
	os = *(*int32)(unsafe.Add(a, uint32(es+or)))
	if os == 0 {
		goto bt
	}
	Eb = m.T0[os].(func(*base.Module, int32, int32, int32, int32) int32)(m, es, op, -2147483646, 0)
	a = m.M
	aY = Eb
eC:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ot = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ot {
		goto bu
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = ou
	if ou != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bu:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	et = 277
	if aY == cO {
		cQ = et
		cR = cO
		goto j
	}
	Ed = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[175])))
	Ee = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Ee)+72))
	if ow == 0 {
		goto eD
	}
	Ef = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aY, ov)
	a = m.M
	gT = Ef
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gT
	if gT != 0 {
		goto eF
	}
	oL = 0
	oM = et
	oN = aY
	oO = cO
	goto bp
bt:
	Ec = m.Env.PyObject_VectorcallDict(m, es, op, int32(-2147483646), int32(0))
	a = m.M
	aY = Ec
	goto eC
eA:
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+85)))
	if D9&8 == 0 {
		goto bt
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(gR)+28))
	or = Ea
	goto eB
eD:
	Eg = m.Env.PyObject_GetAttr(m, aY, ov)
	a = m.M
	gT = Eg
	goto eE
eF:
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto bv
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bv:
	cP = m.Env.PyDict_Copy(m, l8)
	a = m.M
	if cP == 0 {
		cQ = et
		cR = cO
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Eh = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	Ei = m.G12
	if Eh == Ei {
		goto eG
	}
	eu = -2147483644
	ev = b + 112 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+160))
	El = m.Env.PyObject_VectorcallDict(m, Ek, ev, eu, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = El
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto ar
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oD {
		goto ar
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oE
	if oE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oF {
		goto bw
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oG
	if oG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oH = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < oH {
		goto bx
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = oI
	if oI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bx:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g1
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if oJ == g1 {
		cQ = et
		cR = g1
		goto j
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	d8 = aZ
	CR = oJ
	d9 = aZ
	ea = aL
	gv = l
	eb = aZ
	ec = aZ
	ed = aZ
	ee = aZ
	ef = aZ
	eg = aZ
	goto d5
eG:
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < oz {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = oz + 1
eH:
	oA = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < oA {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = oA + 1
eI:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gW
	gY = 5
	gZ = b + 112
	oB = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < oB {
		eu = gY
		ev = gZ
		goto aq
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = oC
	if oC != 0 {
		eu = gY
		ev = gZ
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	eu = gY
	ev = gZ
	goto aq
d7:
	Ep = m.Env.PyObject_GetAttr(m, ex, o0)
	a = m.M
	a0 = Ep
	goto d8
d9:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o3 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < o3 {
		goto by
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = o4
	if o4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Eq = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Er = m.G12
	if Eq == Er {
		goto eJ
	}
	o9 = b + 112 | 4
	cS = a0
	pa = -2147483645
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Es = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Es
	pb = 0
	d = Fn6515(m, cS, o9, pa, pb)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ey == pb {
		goto as
	}
	pc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pc {
		goto as
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = pd
	if pd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
as:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hd
	pe = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < pe {
		goto bz
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = pf
	if pf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bz:
	if d != 0 {
		goto eL
	}
	A9 = 0
	Ba = o2
	Bb = hd
	goto bc
eJ:
	hb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < o5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = o5 + 1
eM:
	o6 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < o6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = o6 + 1
eN:
	o7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < o7 {
		goto bA
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = o8
	if o8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bA:
	o9 = b + 112
	cS = hc
	pa = 4
	goto eK
eL:
	pg = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[167])))
	he = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[176])))
	Eu = *(*int32)(unsafe.Add(a, uint32(he)+12))
	ez = m.Env.X_PyDict_GetItem_KnownHash(m, Et, he, Eu)
	a = m.M
	if ez == 0 {
		goto eO
	}
	ph = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ph {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ph + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
eQ:
	Ey = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[177])))
	Ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(Ez)+72))
	if pl == 0 {
		goto eR
	}
	EA = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, d, pk)
	a = m.M
	hg = EA
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hg
	if hg != 0 {
		goto eT
	}
	A3 = 122
eU:
	A4 = 0
	A5 = A3
	A6 = hd
eV:
	W = 0
	v = W
	w = W
	x = W
	y = W
	z = d
	A = W
	B = W
	C = l
	q = A4
	D = A5
	r = A6
	E = W
	F = f
	G = W
	H = e
	I = g
	J = W
	K = W
	L = W
	N = W
	O = W
	P = W
	Q = W
	R = W
	S = W
	goto a
eO:
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi == 0 {
		goto bB
	}
	Ev = m.G22
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	Ex = m.Env.PyErr_GivenExceptionMatches(m, pi, Ew)
	a = m.M
	if Ex != 0 {
		goto eW
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	A4 = hf
	A5 = 120
	A6 = hf
	goto eV
bB:
	pj = Fn6527(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pj
	if pj != 0 {
		goto eQ
	}
	A3 = 120
	goto eU
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
eR:
	EB = m.Env.PyObject_GetAttr(m, d, pk)
	a = m.M
	hg = EB
	goto eS
eT:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	EC = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	ED = m.G12
	if EC == ED {
		goto eX
	}
	a1 = 0
	eA = -2147483646
	eB = b + 112 | 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	EE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = EE
	EF = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[178])))
	if bm == 0 {
		pA = a1
		goto eY
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pq {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = pq + 1
eZ:
	EG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h = m.Env.PyObject_Vectorcall(m, EG, eB, eA, bm)
	a = m.M
	if a1 == 0 {
		goto au
	}
	pr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pr {
		goto au
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ps
	if ps != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pt = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pt {
		goto bC
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pu
	if pu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pv {
		goto bD
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pw
	if pw != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bD:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	px = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < px {
		goto bE
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = py
	if py != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bE:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pz
	if h != 0 {
		goto e0
	}
	pA = pz
eY:
	lQ = f
	lR = d
	lS = pA
	lT = 120
	lU = e
	lV = g
	goto ba
eX:
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pm {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pm + 1
e1:
	pn = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pn {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = pn + 1
e2:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hi
	hk = 3
	hl = b + 112
	po = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < po {
		a1 = cT
		eA = hk
		eB = hl
		goto at
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = pp
	if pp != 0 {
		a1 = cT
		eA = hk
		eB = hl
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
	a1 = cT
	eA = hk
	eB = hl
	goto at
e0:
	EH = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[179])))
	EI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(EI)+72))
	if pC == 0 {
		goto e3
	}
	EJ = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, h, pB)
	a = m.M
	i = EJ
e4:
	pD = 0
	if i != 0 {
		goto e5
	}
	U = 0
	v = U
	w = U
	x = U
	y = U
	z = d
	A = U
	B = U
	C = l
	q = U
	D = 126
	r = pD
	E = U
	F = f
	G = U
	H = e
	I = g
	J = U
	K = U
	L = U
	N = U
	O = U
	P = U
	Q = U
	R = U
	S = h
	goto a
e3:
	EK = m.Env.PyObject_GetAttr(m, h, pB)
	a = m.M
	i = EK
	goto e4
e5:
	EL = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[180])))
	EM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(EM)+72))
	if pF == 0 {
		goto e6
	}
	EN = m.T0[pF].(func(*base.Module, int32, int32) int32)(m, d, pE)
	a = m.M
	bn = EN
e7:
	if bn != 0 {
		goto e8
	}
	dS = 129
	dT = pD
	dU = e
q:
	AU = 0
	AV = dS
	AW = dT
	AX = dU
e9:
	AY = 0
	AZ = AU
	A0 = AV
	A1 = AW
	A2 = AX
fa:
	gj = AY
	gk = AZ
	gl = A0
	gm = A1
	gn = 0
	gp = A2
av:
	ae = 0
	v = ae
	w = ae
	x = ae
	y = ae
	z = d
	A = ae
	B = gj
	C = l
	q = gk
	D = gl
	r = gm
	E = gn
	F = f
	G = ae
	H = gp
	I = g
	J = ae
	K = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
	R = i
	S = h
	goto a
e6:
	EO = m.Env.PyObject_GetAttr(m, d, pE)
	a = m.M
	bn = EO
	goto e7
e8:
	pG = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[181])))
	ER = m.Env.PyObject_SetItem(m, l4, EQ, bn)
	a = m.M
	if !(pG <= ER) {
		co = d
		cp = bn
		cq = 129
		cr = f
		cs = e
		ct = g
		cu = pG
		cv = i
		cw = h
		goto h
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pH {
		goto bF
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pI
	if pI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bF:
	eC = 0
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[182])))
	EU = m.Env.PyObject_SetItem(m, l4, ET, g)
	a = m.M
	if !(eC <= EU) {
		dS = 130
		dT = eC
		dU = e
		goto q
	}
	EV = m.G5
	if e == EV {
		EW = m.G1
		EX = m.G15
		EY = *(*int32)(unsafe.Add(a, uint32(EX)))
		m.Env.PyErr_SetString(m, EY, EW+62359)
		a = m.M
		EZ = m.G5
		dS = 131
		dT = eC
		dU = EZ
		goto q
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E1 = m.G16
	if E0 != E1 {
		goto fb
	}
	pJ = m.Env.PyDict_Copy(m, e)
	a = m.M
	if pJ != 0 {
		aM = pJ
		goto bG
	}
	AT = eC
fc:
	dS = 131
	dT = AT
	dU = e
	goto q
bG:
	E3 = m.G5
	if i != E3 {
		goto fd
	}
	E4 = m.G1
	E5 = m.G15
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	m.Env.PyErr_SetString(m, E6, E4+62359)
	a = m.M
	E7 = m.G5
	co = d
	cp = aM
	cq = 131
	cr = f
	cs = e
	ct = g
	cu = 0
	cv = E7
	cw = h
	goto h
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eD
	E2 = m.G16
	pK = Fn6515(m, E2, b+116, -2147483647, eD)
	a = m.M
	if pK == eD {
		AT = eD
		goto fc
	}
	aM = pK
	goto bG
fd:
	E8 = m.Env.PyDict_Update(m, aM, i)
	a = m.M
	if -1 < E8 {
		goto fe
	}
	pL = 131
	ho = 0
	E9 = m.G4
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	Fb = m.Env.PyErr_ExceptionMatches(m, Fa)
	a = m.M
	if Fb == ho {
		co = d
		cp = aM
		cq = pL
		cr = f
		cs = e
		ct = g
		cu = ho
		cv = i
		cw = h
		goto h
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Fd
	Fe = m.G1
	Ff = m.G15
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fh = m.Env.PyErr_Format(m, Fg, Fe+55268, b+16)
	a = m.M
	co = d
	cp = aM
	cq = pL
	cr = f
	cs = e
	ct = g
	cu = ho
	cv = i
	cw = h
	goto h
fe:
	pM = 0
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[183])))
	Fk = m.Env.PyObject_SetItem(m, l4, Fj, aM)
	a = m.M
	if !(pM <= Fk) {
		co = d
		cp = aM
		cq = 131
		cr = f
		cs = e
		ct = g
		cu = pM
		cv = i
		cw = h
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pN {
		goto bH
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pO
	if pO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pP
	pQ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[167])))
	hp = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[184])))
	Fm = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, Fl, hp, Fm)
	a = m.M
	if cU == pP {
		goto ff
	}
	pR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pR {
		ax = cU
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = pR + 1
	ax = cU
bI:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bo != 0 {
		goto fg
	}
	Fq = m.G1
	Fr = m.G6
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	m.Env.PyErr_SetString(m, Fs, Fq+51173)
	a = m.M
	pV = 0
	AY = pV
	AZ = pV
	A0 = 133
	A1 = ax
	A2 = e
	goto fa
ff:
	pS = m.Env.PyErr_Occurred(m)
	a = m.M
	if pS == 0 {
		goto bJ
	}
	Fn = m.G22
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	Fp = m.Env.PyErr_GivenExceptionMatches(m, pS, Fo)
	a = m.M
	if Fp != 0 {
		goto fh
	}
	pT = 0
	AU = pT
	AV = 133
	AW = pT
	AX = e
	goto e9
bJ:
	pU = Fn6527(m, hp)
	a = m.M
	if pU != 0 {
		ax = pU
		goto bI
	}
	dS = 133
	dT = 0
	dU = e
	goto q
fh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
fg:
	pW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pW {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pW + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pX = b + 116
	pY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[173])))
	hq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	Ft = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[174])))
	if hq != Ft {
		goto fj
	}
	pZ = 24
fk:
	p0 = *(*int32)(unsafe.Add(a, uint32(eE+pZ)))
	if p0 == 0 {
		goto bK
	}
	Fw = m.T0[p0].(func(*base.Module, int32, int32, int32, int32) int32)(m, eE, pX, -2147483646, 0)
	a = m.M
	hr = Fw
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hr
	p1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < p1 {
		cV = hr
		goto fm
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = p2
	if p2 != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
fn:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cV = Fy
fm:
	hs = 0
	ht = 133
	if cV == hs {
		lM = hs
		goto aw
	}
	Fz = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[175])))
	FA = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(FA)+72))
	if p4 == 0 {
		goto fo
	}
	FB = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, cV, p3)
	a = m.M
	aN = FB
fp:
	if aN == 0 {
		lM = hs
		goto aw
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	p5 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < p5 {
		goto bL
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = p6
	if p6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bL:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p7
	p8 = m.Env.PyDict_Copy(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p8
	if p8 != 0 {
		goto fq
	}
	gj = 0
	gk = aN
	gl = ht
	gm = ax
	gn = p7
	gp = e
	goto av
bK:
	Fx = m.Env.PyObject_VectorcallDict(m, eE, pX, int32(-2147483646), int32(0))
	a = m.M
	hr = Fx
	goto fl
fj:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+85)))
	if Fu&8 == 0 {
		goto bK
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(hq)+28))
	pZ = Fv
	goto fk
aw:
	AS = 0
	gj = AS
	gk = AS
	gl = ht
	gm = ax
	gn = lM
	gp = e
	goto av
fo:
	FC = m.Env.PyObject_GetAttr(m, cV, p3)
	a = m.M
	aN = FC
	goto fp
fq:
	FD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	FE = m.G12
	if FD == FE {
		goto fr
	}
	cW = aN
	hx = 0
	qd = -2147483644
	qe = b + 112 | 4
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hx
	FF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	FG = Fn6515(m, cW, qe, qd, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FG
	Fn6500(m, hx)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qf {
		goto bM
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qg
	if qg != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bM:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qi {
		goto bN
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qj
	if qj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bN:
	FH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if FH == 0 {
		lM = qh
		goto aw
	}
	FI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	FJ = m.G12
	if FI == FJ {
		goto ft
	}
	qo = b + 116
	qp = -2147483646
	cX = ax
fu:
	FK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FK
	FL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = FL
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FN
	qq = 0
	c = Fn6515(m, cX, qo, qp, qq)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6500(m, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qq
	hB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qr = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < qr {
		goto bO
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = qs
	if qs != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qt {
		goto bP
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qu
	if qu != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bP:
	qv = 0
	if c != 0 {
		goto fv
	}
	hC = 0
	gj = hC
	gk = hC
	gl = ht
	gm = hC
	gn = qv
	gp = e
	goto av
fr:
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	p9 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < p9 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = p9 + 1
fw:
	qa = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qa {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = qa + 1
fx:
	qb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qb {
		goto bQ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qc
	if qc != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bQ:
	cW = hv
	hx = hw
	qd = 5
	qe = b + 112
	goto fs
ft:
	hz = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < qk {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = qk + 1
fy:
	ql = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ql {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = ql + 1
fz:
	qm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qm {
		goto bR
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qn
	if qn != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bR:
	qo = b + 112
	qp = 3
	cX = hA
	goto fu
fv:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[186])))
	cY = Fn6514(m, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	if cY != 0 {
		goto fA
	}
	hD = 0
	AO = hD
	AP = hD
	AQ = hD
	AR = qv
fB:
	aB = 0
	v = aB
	w = aB
	x = aB
	y = aB
	z = d
	A = aB
	B = AO
	C = l
	q = AP
	D = 134
	r = AQ
	E = AR
	F = f
	G = aB
	H = e
	I = g
	J = aB
	K = aB
	L = aB
	N = aB
	O = aB
	P = aB
	Q = c
	R = i
	S = h
	goto a
fA:
	FR = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	FS = m.G12
	if FR == FS {
		goto fC
	}
	c0 = 0
	eF = b + 116
	eG = -2147483648
ax:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	FT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k = Fn6515(m, FT, eF, eG, qA)
	a = m.M
	Fn6500(m, c0)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qB = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qB {
		goto bS
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = qC
	if qC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
bS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	if k != 0 {
		goto fD
	}
	hJ = 0
	AO = hJ
	AP = hJ
	AQ = eH
	AR = hJ
	goto fB
fC:
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qw {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qw + 1
fE:
	qx = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qx {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qx + 1
fF:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hE
	hG = 1
	hH = b + 112
	qy = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < qy {
		c0 = cZ
		eF = hH
		eG = hG
		goto ax
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = qz
	if qz != 0 {
		c0 = cZ
		eF = hH
		eG = hG
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	c0 = cZ
	eF = hH
	eG = hG
	goto ax
fD:
	FU = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[187])))
	FV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(FV)+72))
	if qE == 0 {
		goto fG
	}
	FW = m.T0[qE].(func(*base.Module, int32, int32) int32)(m, c, qD)
	a = m.M
	j = FW
fH:
	if j != 0 {
		goto fI
	}
	Y = 0
	v = Y
	w = Y
	x = k
	y = Y
	z = d
	A = Y
	B = Y
	C = l
	q = Y
	D = 136
	r = eH
	E = Y
	F = f
	G = Y
	H = e
	I = g
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
	Q = c
	R = i
	S = h
	goto a
fG:
	FX = m.Env.PyObject_GetAttr(m, c, qD)
	a = m.M
	j = FX
	goto fH
fI:
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[188])))
	b1 = Fn6514(m, FZ)
	a = m.M
	if b1 != 0 {
		goto fJ
	}
	ck = 137
	cl = eH
k:
	lZ = j
	l9 = k
	ma = d
	mb = 0
	mc = ck
	md = cl
	me = f
	mf = e
	mg = g
	mh = c
	mi = i
	mj = h
	goto aj
fJ:
	qF = 0
	qG = m.Env.PySequence_Contains(m, j, b1)
	a = m.M
	if !(qF <= qG) {
		cx = j
		cy = k
		cz = d
		bE = b1
		cA = 137
		cB = f
		cC = qF
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qH {
		goto bT
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qI
	if qI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bT:
	if qG != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qJ {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qJ + 1
fK:
	qK = 137
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[188])))
	c1 = Fn6514(m, F1)
	a = m.M
	if c1 == 0 {
		AN = qK
		goto bU
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F2
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	hK = 0
	bp = m.Env.PyObject_VectorcallMethod(m, F4, b+112, int32(-2147483646), hK)
	a = m.M
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, F5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hK
	qL = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qL {
		goto bV
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qM
	if qM != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bV:
	if bp == 0 {
		AL = qK
		AM = hK
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	qN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qN {
		qO = j
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qN + 1
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qO = F6
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qO
	eI = 0
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[189])))
	b2 = m.Env.PyObject_VectorcallMethod(m, F8, b+112, int32(-2147483646), eI)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, F9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	qP = 137
	if b2 == eI {
		cx = j
		cy = k
		cz = d
		bE = bp
		cA = qP
		cB = f
		cC = eI
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	qQ = Fn6636(m, bp, b2)
	a = m.M
	if 0 <= qQ {
		goto fM
	}
	cx = j
	cy = k
	cz = d
	bE = bp
	cA = qP
	cB = f
	cC = b2
	cD = e
	cE = g
	cF = c
	cG = i
	cH = h
	goto i
bU:
	ck = AN
	cl = 0
	goto k
bW:
	bD = 0
	af = bD
	ag = j
	ah = k
	ai = d
	aj = bD
	ak = bD
	al = AL
	am = bD
	an = bD
	ao = f
	ap = bD
	aq = e
	ar = g
	as = AM
	at = bD
	au = c
	av = i
	aw = h
	goto b
r:
	lL = 0
	mx = j
	my = k
	mz = d
	mA = lL
	mB = lL
	mC = gh
	mD = lL
	mE = gi
	mF = f
	mG = e
	mH = g
	mI = c
	mJ = i
	mK = h
	goto ah
d:
	bC = 0
	af = bC
	ag = j
	ah = k
	ai = d
	aj = bC
	ak = bC
	al = aW
	am = bC
	an = bC
	ao = f
	ap = aX
	aq = e
	ar = g
	as = bC
	at = bC
	au = c
	av = i
	aw = h
	goto b
bX:
	AK = 0
	BB = AG
	BC = j
	BD = k
	BE = d
	BF = AK
	BG = AH
	BH = AI
	BI = AJ
	BJ = AK
	BK = f
	BL = e
	BM = g
	BN = c
	BO = i
	BP = h
	goto a5
c:
	AF = 0
	AG = aJ
	AH = AF
	AI = aK
	AJ = AF
	goto bX
bY:
	if sn == 0 {
		goto fN
	}
	Hr = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[190])))
	Hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(Hs)+76))
	if sp == 0 {
		goto fO
	}
	Ht = m.T0[sp].(func(*base.Module, int32, int32, int32) int32)(m, c, so, l5)
	a = m.M
	sq = Ht
fP:
	sr = 0
	if sr <= sq {
		goto s
	}
	ck = 155
	cl = sr
	goto k
fQ:
	sl = 0
	sm = 138
	if bq != 0 {
		cx = j
		cy = k
		cz = d
		bE = bq
		cA = sm
		cB = f
		cC = sl
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	aW = sm
	aX = sl
	goto d
l:
	Gv = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[191])))
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if rn == 0 {
		goto fR
	}
	Gx = m.T0[rn].(func(*base.Module, int32, int32) int32)(m, c, rm)
	a = m.M
	br = Gx
fS:
	h3 = 0
	eO = 146
	if br == h3 {
		gh = eO
		gi = h3
		goto r
	}
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[192])))
	GB = m.G17
	ro = Fn6637(m, br, GA, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ro
	if ro != 0 {
		goto fT
	}
	rp = 0
	mx = j
	my = k
	mz = d
	mA = rp
	mB = rp
	mC = eO
	mD = br
	mE = h3
	mF = f
	mG = e
	mH = g
	mI = c
	mJ = i
	mK = h
	goto ah
fM:
	qR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qR {
		goto bZ
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qS
	if qS != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bZ:
	qT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qT {
		goto b0
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qU
	if qU != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b0:
	if qQ == 0 {
		goto l
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[193])))
	c2 = Fn6514(m, Gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c2
	hL = 0
	hM = 138
	if c2 == hL {
		gh = hM
		gi = hL
		goto r
	}
	Gc = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[194])))
	Gd = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(Gd)+72))
	if qW == 0 {
		goto fU
	}
	Ge = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, c2, qV)
	a = m.M
	hN = Ge
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hN
	if hN == 0 {
		gh = hM
		gi = hL
		goto r
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qX {
		goto b1
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qY
	if qY != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
b1:
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qZ
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[195])))
	c3 = Fn6514(m, Gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	if c3 != 0 {
		goto fW
	}
	gh = 139
	gi = qZ
	goto r
fU:
	Gf = m.Env.PyObject_GetAttr(m, c2, qV)
	a = m.M
	hN = Gf
	goto fV
fW:
	Gi = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	Gj = m.G12
	if Gi == Gj {
		goto fX
	}
	c5 = 0
	eJ = b + 116
	eK = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gl
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Gn = Fn6515(m, Gm, eJ, eK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Gn
	Fn6500(m, c5)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q4 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < q4 {
		goto b2
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = q5
	if q5 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
b2:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q6
	Go = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Go != 0 {
		goto fY
	}
	AL = 139
	AM = q6
	goto bW
fX:
	hP = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < q0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = q0 + 1
fZ:
	q1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < q1 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = q1 + 1
f0:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hR = 2
	hS = b + 112
	q2 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < q2 {
		c5 = c4
		eJ = hS
		eK = hR
		goto ay
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = q3
	if q3 != 0 {
		c5 = c4
		eJ = hS
		eK = hR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	c5 = c4
	eJ = hS
	eK = hR
	goto ay
fY:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Gp = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Gq = m.G12
	if Gp == Gq {
		goto f1
	}
	bq = 0
	eL = -2147483647
	eM = b + 116
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gr
	rb = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Gs
	c7 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	if c7 == 0 {
		goto fQ
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rc {
		rd = c7
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = rc + 1
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rd = Gt
f2:
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eN = m.Env.PyObject_Vectorcall(m, Gu, eM, eL, rd)
	a = m.M
	Fn6500(m, bq)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	re = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < re {
		goto b3
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = rf
	if rf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rg = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rg {
		goto b4
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = rh
	if rh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ri = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < ri {
		goto b5
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = rj
	if rj != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
b5:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	if eN == h2 {
		aW = hM
		aX = h2
		goto d
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rk {
		goto l
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rl
	if rl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	goto l
f1:
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < q7 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = q7 + 1
f3:
	q8 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < q8 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = q8 + 1
f4:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV
	hX = 2
	hY = b + 112
	q9 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < q9 {
		bq = c6
		eL = hX
		eM = hY
		goto az
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = ra
	if ra != 0 {
		bq = c6
		eL = hX
		eM = hY
		goto az
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	bq = c6
	eL = hX
	eM = hY
	goto az
fR:
	Gy = m.Env.PyObject_GetAttr(m, c, rm)
	a = m.M
	br = Gy
	goto fS
fT:
	rq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rq {
		goto b6
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rr
	if rr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b6:
	GC = m.G18
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if GC == b3 {
		goto b7
	}
	GD = m.G17
	if b3 == GD {
		goto b7
	}
	GE = m.G5
	if b3 != GE {
		goto f5
	}
b7:
	GF = m.G18
	eP = b3
	ru = base.B2i32(b3 != GF)
f6:
	rv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rv {
		goto b8
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rw
	if rw != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
b8:
	GH = m.G17
	GI = m.G18
	if ru != 0 {
		goto f7
	}
	b4 = GH
f8:
	rx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rx {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = rx + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	GJ = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[199])))
	GK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(GK)+76))
	if rz == 0 {
		goto ga
	}
	GL = m.T0[rz].(func(*base.Module, int32, int32, int32) int32)(m, c, ry, b4)
	a = m.M
	rA = GL
gb:
	rB = 0
	if rA < rB {
		aW = eO
		aX = rB
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rC = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rC {
		goto b9
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = rD
	if rD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
b9:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h5
	eQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	rE = 148
	if eQ == h5 {
		aJ = h5
		aK = rE
		goto c
	}
	GN = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[200])))
	GO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(GO)+76))
	if rG == 0 {
		goto gc
	}
	GP = m.T0[rG].(func(*base.Module, int32, int32, int32) int32)(m, c, rF, eQ)
	a = m.M
	rH = GP
gd:
	rI = 0
	if rH < rI {
		aW = rE
		aX = rI
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < rJ {
		goto ca
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = rK
	if rK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
ca:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[201])))
	c8 = Fn6514(m, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c8
	c9 = 150
	if c8 == eR {
		aJ = eR
		aK = c9
		goto c
	}
	GT = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[202])))
	GU = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(GU)+72))
	if rM == 0 {
		goto ge
	}
	GV = m.T0[rM].(func(*base.Module, int32, int32) int32)(m, c8, rL)
	a = m.M
	h7 = GV
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h7
	if h7 == 0 {
		aJ = eR
		aK = c9
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rN = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < rN {
		goto cb
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = rO
	if rO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
cb:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rP
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	GX = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	GY = m.G12
	if GX == GY {
		goto gg
	}
	b5 = rP
	eS = -2147483647
	eT = b + 116
aA:
	GZ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = GZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	G2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	if db != 0 {
		goto gh
	}
	ck = c9
	cl = b5
	goto k
f5:
	rs = 0
	rt = m.Env.PyObject_IsTrue(m, b3)
	a = m.M
	if rt < rs {
		aJ = rs
		aK = eO
		goto c
	}
	GG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eP = GG
	ru = base.B2i32(rt == 0)
	goto f6
f7:
	b4 = GI
	goto f8
ga:
	GM = m.Env.PyObject_SetAttr(m, c, ry, b4)
	a = m.M
	rA = GM
	goto gb
gc:
	GQ = m.Env.PyObject_SetAttr(m, c, rF, eQ)
	a = m.M
	rH = GQ
	goto gd
ge:
	GW = m.Env.PyObject_GetAttr(m, c8, rL)
	a = m.M
	h7 = GW
	goto gf
gg:
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	da = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rQ {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = rQ + 1
gi:
	rR = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < rR {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = rR + 1
gj:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ia
	ic = 2
	id = b + 112
	rS = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rS {
		b5 = da
		eS = ic
		eT = id
		goto aA
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rT
	if rT != 0 {
		b5 = da
		eS = ic
		eT = id
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	b5 = da
	eS = ic
	eT = id
	goto aA
gh:
	rU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rU {
		rV = db
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = rU + 1
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rV = G3
gk:
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G8 = m.Env.PyObject_Vectorcall(m, G7, eT, eS, rV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G8
	Fn6500(m, b5)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rW = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rW {
		goto cc
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = rX
	if rX != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
cc:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rY
	ig = *(*int32)(unsafe.Add(a, uint32(b)+168))
	rZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rZ {
		goto cd
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = r0
	if r0 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
cd:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r1
	ih = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ih == r1 {
		ck = c9
		cl = rY
		goto k
	}
	Ha = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[204])))
	Hb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(Hb)+76))
	if r3 == 0 {
		goto gl
	}
	Hc = m.T0[r3].(func(*base.Module, int32, int32, int32) int32)(m, c, r2, ih)
	a = m.M
	r4 = Hc
gm:
	r5 = 0
	if r4 < r5 {
		aW = c9
		aX = r5
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < r6 {
		goto ce
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = r7
	if r7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
ce:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r8
	He = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[204])))
	Hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(Hf)+72))
	if sa == r8 {
		goto gn
	}
	Hg = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, c, r9)
	a = m.M
	bs = Hg
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	sb = 151
	if bs == 0 {
		AN = sb
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	sc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < sc {
		sd = bs
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = sc + 1
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sd = Hi
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sd
	ij = 0
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[205])))
	Hl = m.Env.PyObject_VectorcallMethod(m, Hk, b+112, int32(-2147483646), ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Hl
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, Hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(b)+160))
	se = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < se {
		goto cf
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = sf
	if sf != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
cf:
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sg
	eU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eU == sg {
		aW = sb
		aX = ij
		goto d
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sh {
		goto cg
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = si
	if si != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Hn = m.G18
	if l5 == Hn {
		goto ch
	}
	Ho = m.G17
	if l5 == Ho {
		goto ch
	}
	Hp = m.G5
	if l5 != Hp {
		goto gr
	}
ch:
	Hq = m.G18
	sn = base.B2i32(l5 == Hq)
	goto bY
gl:
	Hd = m.Env.PyObject_SetAttr(m, c, r2, ih)
	a = m.M
	r4 = Hd
	goto gm
gn:
	Hh = m.Env.PyObject_GetAttr(m, c, r9)
	a = m.M
	bs = Hh
	goto gp
gr:
	sj = 0
	sk = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if sj <= sk {
		sn = sk
		goto bY
	}
	ck = 154
	cl = sj
	goto k
aB:
	AE = 0
	mk = j
	ml = k
	mm = d
	mn = lJ
	mo = AE
	mp = lK
	mq = AE
	mr = f
	ms = e
	mt = g
	mu = c
	mv = i
	mw = h
	goto ai
ci:
	lJ = 0
	lK = AD
	goto aB
cj:
	lJ = AC
	lK = 159
	goto aB
ck:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xu = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < xu {
		goto cl
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = xv
	if xv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
cl:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	aG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dD
	xw = 163
	LW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	xx = m.Env.PySequence_Contains(m, LW, ab)
	a = m.M
	if xx < dD {
		lG = dD
		lH = xw
		goto aC
	}
	if xx != 1 {
		goto cm
	}
	xy = 0
	LX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	xz = m.Env.PySequence_Contains(m, LX, ab)
	a = m.M
	if xy <= xz {
		goto gs
	}
	dE = 0
	Av = dE
	Aw = dE
	Ax = dE
	Ay = xw
	Az = dE
	AA = dE
	AB = xy
gt:
	cj = 0
	v = Av
	w = j
	x = k
	y = cj
	z = d
	A = cj
	B = Aw
	C = l
	q = Ax
	D = Ay
	r = Az
	E = AA
	F = f
	G = cj
	H = e
	I = g
	J = AB
	K = cj
	L = cj
	N = cj
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
cn:
	AG = xt
	AH = 0
	AI = iD
	AJ = aA
	goto bX
s:
	Ir = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[206])))
	Is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(Is)+76))
	if tk == 0 {
		goto gu
	}
	It = m.G17
	Iu = m.T0[tk].(func(*base.Module, int32, int32, int32) int32)(m, c, tj, It)
	a = m.M
	tl = Iu
gv:
	tm = 0
	if tm <= tl {
		goto gw
	}
	lJ = tm
	lK = 202
	goto aB
fN:
	il = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = il
	im = 0
	eV = 157
	if il == im {
		aJ = im
		aK = eV
		goto c
	}
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[190])))
	ss = Fn6637(m, c, Hw, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ss
	if ss == 0 {
		aJ = im
		aK = eV
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+164))
	st = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < st {
		goto co
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = su
	if su != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
co:
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sv
	Hx = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[170])))
	io = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Hy = *(*int32)(unsafe.Add(a, uint32(io)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(Hy)+72))
	if sx == sv {
		goto gx
	}
	Hz = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, io, sw)
	a = m.M
	ip = Hz
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ip
	if ip == 0 {
		AD = eV
		goto ci
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sy = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < sy {
		goto cp
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = sz
	if sz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cp:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	HD = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[207])))
	sA = Fn6558(m, HC, HD, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sA
	if sA == eW {
		aW = eV
		aX = eW
		goto d
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sB = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < sB {
		goto cq
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = sC
	if sC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cq:
	HE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = HE
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eX
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[208])))
	HH = m.G5
	bt = Fn6637(m, c, HG, HH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
	sD = 158
	if bt == eX {
		aJ = eX
		aK = sD
		goto c
	}
	HI = m.G18
	if bt == HI {
		goto cr
	}
	HJ = m.G17
	if bt == HJ {
		goto cr
	}
	HK = m.G5
	if bt != HK {
		goto gz
	}
cr:
	HL = m.G18
	sG = base.B2i32(bt == HL)
gA:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if sG != 0 {
		goto gB
	}
	if 1073741823 < eY {
		goto cs
	}
	sH = eY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = sH
	if sH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(l)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < sI {
		bb = is
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = sI + 1
	HM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = HM
ct:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	HP = m.G18
	if bb == HP {
		goto cu
	}
	HQ = m.G17
	if bb == HQ {
		goto cu
	}
	HR = m.G5
	if bb != HR {
		goto gC
	}
cu:
	HS = m.G18
	sN = base.B2i32(bb == HS)
gD:
	if sN == 0 {
		goto aD
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+16))
	HT = m.G18
	if de == HT {
		goto cv
	}
	HU = m.G17
	if de == HU {
		goto cv
	}
	HV = m.G5
	if de != HV {
		goto gE
	}
cv:
	HW = m.G18
	sQ = base.B2i32(de == HW)
gF:
	if sQ == 0 {
		goto aD
	}
	HX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	it = Fn6638(m, l, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = it
	iu = 0
	iv = 159
	if it == iu {
		aJ = iu
		aK = iv
		goto c
	}
	sR = Fn6639(m, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sR
	if sR == 0 {
		aJ = iu
		aK = iv
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sS = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < sS {
		goto cw
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = sT
	if sT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	HY = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if HY == b6 {
		goto cx
	}
	HZ = m.G17
	if b6 == HZ {
		goto cx
	}
	H0 = m.G5
	if b6 != H0 {
		goto gG
	}
cx:
	H1 = m.G18
	eZ = b6
	sW = base.B2i32(b6 != H1)
gH:
	sX = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < sX {
		goto cy
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sY
	if sY != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cy:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ix
	if sW == ix {
		goto aD
	}
	iy = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H3
	sZ = 160
	H4 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[210])))
	H5 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[211])))
	iz = Fn6512(m, H4, b+112, 1, H5, 2)
	a = m.M
	if iz == 0 {
		aJ = ix
		aK = sZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iz
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iA
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[209])))
	b7 = Fn6513(m, iz, H7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	if b7 == iA {
		aW = sZ
		aX = iA
		goto d
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if H8 != 0 {
		e0 = b7
		e1 = 0
		goto cz
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if s0 <= 1073741823 {
		goto gI
	}
	ab = b7
aE:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	s4 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < s4 {
		goto cA
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = s5
	if s5 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	H9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = Fn6640(m, l, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	s6 = 162
	if bu != 0 {
		goto gJ
	}
	ay = 0
	v = iB
	w = j
	x = k
	y = ay
	z = d
	A = ay
	B = ay
	C = l
	q = ay
	D = s6
	r = ay
	E = ay
	F = f
	G = ay
	H = e
	I = g
	J = ay
	K = ay
	L = ay
	N = ay
	O = ay
	P = ab
	Q = c
	R = i
	S = h
	goto a
fO:
	Hu = m.Env.PyObject_SetAttr(m, c, so, l5)
	a = m.M
	sq = Hu
	goto fP
gx:
	HA = m.Env.PyObject_GetAttr(m, io, sw)
	a = m.M
	ip = HA
	goto gy
gz:
	sE = 0
	sF = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	if sF < sE {
		aW = sD
		aX = sE
		goto d
	}
	sG = sF
	goto gA
gB:
	if 1073741823 < eY {
		dd = dc
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eY + 1
	HN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dd = HN
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	sJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < sJ {
		goto cB
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = sK
	if sK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	HO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bb = HO
	goto ct
gC:
	sL = 0
	sM = m.Env.PyObject_IsTrue(m, bb)
	a = m.M
	if sM < sL {
		AC = sL
		goto cj
	}
	sN = sM
	goto gD
aD:
	iD = 197
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		AD = iD
		goto ci
	}
	s9 = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[212])))
	Ie = m.G5
	If = m.Env.PyDict_SetItem(m, aA, Id, Ie)
	a = m.M
	if If < s9 {
		xt = s9
		goto cn
	}
	ta = 0
	tb = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[213])))
	Ih = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[214])))
	Ii = m.Env.PyDict_SetItem(m, aA, Ig, Ih)
	a = m.M
	if Ii < ta {
		xt = ta
		goto cn
	}
	tc = 0
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[215])))
	Il = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Im = m.Env.PyDict_SetItem(m, aA, Ik, Il)
	a = m.M
	if tc <= Im {
		goto gL
	}
	e2 = 0
	BQ = e2
	BR = j
	BS = k
	BT = d
	BU = e2
	BV = e2
	BW = iD
	BX = aA
	BY = e2
	BZ = f
	B0 = e
	B1 = g
	B2 = tc
	B3 = c
	B4 = i
	B5 = h
	goto a4
gE:
	sO = 0
	sP = m.Env.PyObject_IsTrue(m, de)
	a = m.M
	if sP < sO {
		AC = sO
		goto cj
	}
	sQ = sP
	goto gF
gG:
	sU = 0
	sV = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if sV < sU {
		aW = iv
		aX = sU
		goto d
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eZ = H2
	sW = base.B2i32(sV == 0)
	goto gH
cz:
	s2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < s2 {
		ab = e1
		goto aE
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = s3
	if s3 != 0 {
		ab = e1
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	ab = e1
	goto aE
gI:
	*(*int32)(unsafe.Add(a, uint32(b7))) = s0 + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e0 = s1
	e1 = s1
	goto cz
gJ:
	Ia = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Ib = m.G13
	if Ia != Ib {
		goto gM
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < s7 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = s7 + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	goto ck
gM:
	s8 = m.Env.PySequence_Tuple(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s8
	if s8 != 0 {
		goto ck
	}
	az = 0
	v = iB
	w = j
	x = k
	y = az
	z = d
	A = az
	B = az
	C = l
	q = az
	D = s6
	r = az
	E = az
	F = f
	G = az
	H = e
	I = g
	J = az
	K = az
	L = az
	N = az
	O = az
	P = ab
	Q = c
	R = i
	S = h
	goto a
gL:
	In = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[190])))
	Io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	te = *(*int32)(unsafe.Add(a, uint32(Io)+76))
	if te == 0 {
		goto gO
	}
	Ip = m.T0[te].(func(*base.Module, int32, int32, int32) int32)(m, c, td, aA)
	a = m.M
	tf = Ip
gP:
	tg = 0
	if tg <= tf {
		goto gQ
	}
	mk = j
	ml = k
	mm = d
	mn = tg
	mo = 0
	mp = 196
	mq = aA
	mr = f
	ms = e
	mt = g
	mu = c
	mv = i
	mw = h
	goto ai
gO:
	Iq = m.Env.PyObject_SetAttr(m, c, td, aA)
	a = m.M
	tf = Iq
	goto gP
gQ:
	th = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < th {
		goto s
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ti
	if ti != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto s
gu:
	Iv = m.G17
	Iw = m.Env.PyObject_SetAttr(m, c, tj, Iv)
	a = m.M
	tl = Iw
	goto gv
gw:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e3
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[216])))
	tn = Fn6641(m, i, e3, Iy, b+96, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tn
	to = 206
	if tn == e3 {
		aJ = e3
		aK = to
		goto c
	}
	a2 = b + 116
	tp = b + 112 | 4
	df = 0
	Fn6500(m, df)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = df
	o = df
gR:
	aO = 0
	IA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	IB = Fn6642(m, b8, IA, b+156, b+168, b+164, Iz)
	a = m.M
	switch IB + 1 {
	case 0:
		v = aO
		w = j
		x = k
		y = aO
		z = d
		A = aO
		B = aO
		C = l
		q = df
		D = to
		r = b8
		E = aO
		F = f
		G = n
		H = e
		I = g
		J = aO
		K = o
		L = aO
		N = aO
		O = aO
		P = aO
		Q = c
		R = i
		S = h
		goto a
	case 1:
		goto gS
	default:
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, o)
	a = m.M
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tq
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6500(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tr {
		ts = b9
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = tr + 1
	IC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ts = IC
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ts
	iF = 0
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[217])))
	IF = m.Env.PyObject_VectorcallMethod(m, IE, b+112, int32(-2147483645), iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, IG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e4 != 0 {
		goto gU
	}
	e5 = 0
	af = e5
	ag = j
	ah = k
	ai = d
	aj = iF
	ak = e5
	al = 207
	am = b8
	an = e5
	ao = f
	ap = b9
	aq = e
	ar = g
	as = e5
	at = iE
	au = c
	av = i
	aw = h
	goto b
gS:
	tv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tv {
		goto cC
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tw
	if tw != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cC:
	IH = m.G18
	if l6 == IH {
		goto cD
	}
	II = m.G17
	if l6 == II {
		goto cD
	}
	IJ = m.G5
	if l6 != IJ {
		goto gV
	}
cD:
	IK = m.G18
	tz = base.B2i32(l6 == IK)
gW:
	if tz == 0 {
		goto t
	}
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iG
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[218])))
	tA = Fn6514(m, IM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tA
	e6 = 210
	if tA == iG {
		goto cE
	}
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[219])))
	bc = Fn6514(m, IO)
	a = m.M
	if bc == 0 {
		goto cE
	}
	IP = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	IQ = m.G12
	if IP == IQ {
		goto gX
	}
	bv = bc
	e7 = -2147483648
	di = 0
	e8 = a2
aF:
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	IR = Fn6515(m, bv, e8, e7, tF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = IR
	Fn6500(m, di)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tG {
		goto cF
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tH
	if tH != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cF:
	IS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if IS != 0 {
		goto gY
	}
	kq = 0
	kr = e6
cG:
	fN = 0
	xn = fN
	xo = kq
	xp = fN
	xq = kr
	xr = fN
	xs = fN
gZ:
	af = xn
	ag = j
	ah = k
	ai = d
	aj = xo
	ak = xp
	al = xq
	am = xr
	an = xs
	ao = f
	ap = n
	aq = e
	ar = g
	as = 0
	at = o
	au = c
	av = i
	aw = h
	goto b
gU:
	tt = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < tt {
		goto cH
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = tu
	if tu != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	n = b9
	o = iE
	goto gR
cE:
	fO = 0
	xn = iG
	xo = fO
	xp = fO
	xq = e6
	xr = fO
	xs = fO
	goto gZ
gV:
	tx = 0
	ty = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if tx <= ty {
		tz = ty
		goto gW
	}
	kq = tx
	kr = 209
	goto cG
g0:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = un
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[220])))
	do = Fn6514(m, Jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	if do == un {
		goto cI
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(do)+4))
	Jr = m.G12
	if Jq != Jr {
		fj = -2147483647
		fk = tp
		goto aG
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < uo {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = uo + 1
g1:
	up = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < up {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = up + 1
g2:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i8
	ja = 2
	jb = b + 112
	uq = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < uq {
		fj = ja
		fk = jb
		goto aG
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ur
	if ur != 0 {
		fj = ja
		fk = jb
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	fj = ja
	fk = jb
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Js = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Js
	Jt = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	if dp == 0 {
		goto cI
	}
	us = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < us {
		ut = dp
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = us + 1
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ut = Ju
g3:
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fl = m.Env.PyObject_Vectorcall(m, Jv, fk, fj, ut)
	a = m.M
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uu = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < uu {
		goto cJ
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = uv
	if uv != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	uw = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < uw {
		goto cK
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = ux
	if ux != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fl != 0 {
		goto g4
	}
cI:
	je = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = je
	ak = je
	al = 217
	am = ui
	an = je
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
cL:
	i6 = 0
	af = i6
	ag = j
	ah = k
	ai = d
	aj = i6
	ak = uj
	al = uk
	am = ul
	an = i6
	ao = f
	ap = n
	aq = e
	ar = g
	as = um
	at = o
	au = c
	av = i
	aw = h
	goto b
u:
	uj = fg
	uk = fh
	ul = 0
	um = fi
	goto cL
t:
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[222])))
	I5 = m.G5
	a3 = Fn6637(m, c, I4, I5)
	a = m.M
	if a3 != 0 {
		goto g5
	}
	kq = 0
	kr = 211
	goto cG
gX:
	dg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tB {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = tB + 1
g6:
	tC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tC {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = tC + 1
g7:
	iH = 1
	iI = b + 112
	tD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < tD {
		bv = dg
		e7 = iH
		di = dh
		e8 = iI
		goto aF
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = tE
	if tE != 0 {
		bv = dg
		e7 = iH
		di = dh
		e8 = iI
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bv = dg
	e7 = iH
	di = dh
	e8 = iI
	goto aF
gY:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	IT = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	IU = m.G12
	if IT != IU {
		e9 = -2147483647
		fa = a2
		goto aH
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < tI {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = tI + 1
g8:
	tJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < tJ {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = tJ + 1
g9:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iL
	iN = 2
	iO = b + 112
	tK = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < tK {
		e9 = iN
		fa = iO
		goto aH
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = tL
	if tL != 0 {
		e9 = iN
		fa = iO
		goto aH
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
	e9 = iN
	fa = iO
aH:
	IV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = IV
	IW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = IW
	IX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tM = 0
	bw = Fn6515(m, IX, fa, e9, tM)
	a = m.M
	IY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6500(m, IY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tM
	iP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	tN = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < tN {
		goto cM
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = tO
	if tO != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tP = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < tP {
		goto cN
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = tQ
	if tQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
cN:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tR
	if bw == 0 {
		fg = 0
		fh = e6
		fi = tR
		goto u
	}
	IZ = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[222])))
	I0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(I0)+76))
	if tT == 0 {
		goto ha
	}
	I1 = m.T0[tT].(func(*base.Module, int32, int32, int32) int32)(m, c, tS, bw)
	a = m.M
	tU = I1
hb:
	tV = 0
	if tV <= tU {
		goto hc
	}
	uj = 0
	uk = e6
	ul = bw
	um = tV
	goto cL
ha:
	I2 = m.Env.PyObject_SetAttr(m, c, tS, bw)
	a = m.M
	tU = I2
	goto hb
hc:
	tW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tW {
		goto t
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tX
	if tX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto t
g5:
	I6 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(I6)+87)))
	if I7&32 != 0 {
		goto hd
	}
	p = a3
aI:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[223])))
	dm = Fn6514(m, Jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	iY = 215
	if dm == dl {
		fg = dl
		fh = iY
		fi = p
		goto u
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	Ji = m.G12
	if Jh != Ji {
		fe = -2147483648
		ff = a2
		goto aJ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < t8 {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = t8 + 1
he:
	t9 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < t9 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = t9 + 1
hf:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i0
	i2 = 1
	i3 = b + 112
	ua = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ua {
		fe = i2
		ff = i3
		goto aJ
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ub
	if ub != 0 {
		fe = i2
		ff = i3
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	fe = i2
	ff = i3
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jj
	Jk = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	if dn == 0 {
		fg = dl
		fh = iY
		fi = p
		goto u
	}
	uc = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uc {
		ud = dn
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = uc + 1
	Jl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ud = Jl
hg:
	Jm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = m.Env.PyObject_Vectorcall(m, Jm, ff, fe, ud)
	a = m.M
	Jn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6500(m, Jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ue = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ue {
		goto cO
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = uf
	if uf != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ug = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ug {
		goto cP
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = uh
	if uh != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
cP:
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ui
	if V != 0 {
		goto g0
	}
	fg = dl
	fh = iY
	fi = p
	goto u
hd:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tY
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[225])))
	dj = Fn6514(m, I9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dj
	tZ = 213
	if dj == 0 {
		dk = 0
		bF = dk
		bG = j
		bH = k
		bI = tY
		bJ = d
		bK = dk
		bL = dk
		bM = tZ
		bN = dk
		bO = dk
		bP = f
		bQ = n
		bR = e
		bS = g
		bT = a3
		bU = o
		bV = c
		bW = i
		bX = h
		goto f
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	Jb = m.G12
	if Ja != Jb {
		fb = -2147483647
		fc = a2
		goto aK
	}
	iR = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	t0 = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < t0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = t0 + 1
hh:
	t1 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < t1 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = t1 + 1
hi:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iS
	iU = 2
	iV = b + 112
	t2 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < t2 {
		fb = iU
		fc = iV
		goto aK
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = t3
	if t3 != 0 {
		fb = iU
		fc = iV
		goto aK
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
	fb = iU
	fc = iV
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jc
	iW = 0
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fd = Fn6515(m, Jd, fc, fb, iW)
	a = m.M
	Je = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, Je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t4 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < t4 {
		goto cQ
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = t5
	if t5 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if fd == 0 {
		ca = 0
		mL = ca
		mM = j
		mN = k
		mO = ca
		mP = d
		mQ = ca
		mR = ca
		mS = tZ
		mT = ca
		mU = ca
		mV = f
		mW = n
		mX = e
		mY = g
		mZ = a3
		m0 = o
		m1 = iW
		m2 = c
		m3 = i
		m4 = h
		goto ag
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < t6 {
		p = fd
		goto aI
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = t7
	if t7 != 0 {
		p = fd
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	p = fd
	goto aI
g4:
	uy = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < uy {
		goto cR
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = uz
	if uz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
cR:
	Jx = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[183])))
	Jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Jy)+72))
	if uB == 0 {
		goto hj
	}
	Jz = m.T0[uB].(func(*base.Module, int32, int32) int32)(m, c, uA)
	a = m.M
	aD = Jz
hk:
	uC = 221
	if aD != 0 {
		goto hl
	}
	fm = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = fm
	ak = fm
	al = uC
	am = fm
	an = fm
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hj:
	JA = m.Env.PyObject_GetAttr(m, c, uA)
	a = m.M
	aD = JA
	goto hk
hl:
	JB = m.G18
	if aD == JB {
		goto cS
	}
	JC = m.G17
	if aD == JC {
		goto cS
	}
	JD = m.G5
	if aD != JD {
		goto hm
	}
cS:
	JE = m.G18
	uF = base.B2i32(aD == JE)
hn:
	uG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uG {
		goto cT
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = uH
	if uH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cT:
	if uF != 0 {
		goto ho
	}
	Z = 0
v:
	Kp = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[226])))
	Kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(Kq)+72))
	if vo == 0 {
		goto hp
	}
	Kr = m.T0[vo].(func(*base.Module, int32, int32) int32)(m, c, vn)
	a = m.M
	jC = Kr
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	jD = 0
	vp = 239
	if jC == jD {
		a7 = jD
		a8 = vp
		goto e
	}
	Kt = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[226])))
	Ku = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vr = *(*int32)(unsafe.Add(a, uint32(Ku)+72))
	if vr == 0 {
		goto hr
	}
	Kv = m.T0[vr].(func(*base.Module, int32, int32) int32)(m, k, vq)
	a = m.M
	fw = Kv
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fw
	if fw == 0 {
		a7 = jD
		a8 = vp
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vs = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < vs {
		goto cU
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = vt
	if vt != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vu = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < vu {
		goto cV
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = vv
	if vv != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fx != fw {
		goto ht
	}
	vw = m.G5
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	if 1073741823 < vx {
		a4 = vw
		goto aL
	}
	vy = m.G5
	*(*int32)(unsafe.Add(a, uint32(vy))) = vx + 1
	a4 = vy
aL:
	KA = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[227])))
	KB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(KB)+76))
	if vB == 0 {
		goto hu
	}
	KC = m.T0[vB].(func(*base.Module, int32, int32, int32) int32)(m, c, vA, a4)
	a = m.M
	vC = KC
hv:
	vD = 0
	if vD <= vC {
		goto hw
	}
	af = V
	ag = j
	ah = k
	ai = d
	aj = vD
	ak = 0
	al = 238
	am = a4
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
aM:
	xm = 0
	bF = V
	bG = j
	bH = k
	bI = km
	bJ = d
	bK = xm
	bL = kn
	bM = ko
	bN = kp
	bO = xm
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hm:
	uD = 0
	uE = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if uD <= uE {
		uF = uE
		goto hn
	}
	km = uD
	kn = 0
	ko = uC
	kp = aD
	goto aM
cW:
	km = xj
	kn = xk
	ko = xl
	kp = 0
	goto aM
g:
	xj = bz
	xk = 0
	xl = bA
	goto cW
w:
	xj = fM
	xk = aP
	xl = dr
	goto cW
ho:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jf
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[228])))
	dq = Fn6514(m, JG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dq
	uI = 222
	if dq == jf {
		bz = jf
		bA = uI
		goto g
	}
	JH = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	JI = m.G12
	if JH != JI {
		fn = -2147483646
		fo = a2
		goto aN
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uJ {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = uJ + 1
hx:
	uK = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < uK {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = uK + 1
hy:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jh
	jj = 3
	jk = b + 112
	uL = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < uL {
		fn = jj
		fo = jk
		goto aN
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = uM
	if uM != 0 {
		fn = jj
		fo = jk
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
	fn = jj
	fo = jk
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JJ
	fp = 0
	JK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jl = Fn6515(m, JK, fo, fn, fp)
	a = m.M
	JL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6500(m, JL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fp
	jm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uN = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < uN {
		goto cX
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = uO
	if uO != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
cX:
	uP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uP
	if jl == uP {
		bz = fp
		bA = uI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = jl
	JM = m.G5
	if jl == JM {
		goto hz
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fq
	dr = 226
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[229])))
	bd = Fn6514(m, JO)
	a = m.M
	if bd == fq {
		bz = fq
		bA = dr
		goto g
	}
	JP = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	JQ = m.G12
	if JP == JQ {
		goto hA
	}
	bx = bd
	fr = -2147483647
	fs = a2
aO:
	JR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JR
	JS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = JS
	ft = 0
	JT = Fn6515(m, bx, fs, fr, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = JT
	JU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	uU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uU {
		goto cY
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uV
	if uV != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cY:
	JV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if JV == 0 {
		bz = ft
		bA = dr
		goto g
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		bz = ft
		bA = dr
		goto g
	}
	uW = 0
	uX = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[230])))
	JX = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[231])))
	JY = m.Env.PyDict_SetItem(m, aP, JW, JX)
	a = m.M
	if JY < uW {
		fM = uW
		goto w
	}
	uY = 0
	uZ = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[232])))
	J0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[233])))
	J1 = m.Env.PyDict_SetItem(m, aP, JZ, J0)
	a = m.M
	if J1 < uY {
		fM = uY
		goto w
	}
	u0 = 0
	u1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[234])))
	J3 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[235])))
	J4 = m.Env.PyDict_SetItem(m, aP, J2, J3)
	a = m.M
	if J4 < u0 {
		fM = u0
		goto w
	}
	jq = 0
	dt = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[236])))
	J6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[237])))
	J7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[167])))
	J8 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[238])))
	jr = Fn6519(m, dt+863728, jq, J5, l, J6, J7, J8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jr
	if jr == jq {
		fM = jq
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(jr)+76)) = aP
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = du + 1
	if du == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = du
	if du != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	js = *(*int32)(unsafe.Add(a, uint32(b)+164))
	J9 = *(*int32)(unsafe.Add(a, uint32(js)+4))
	Ka = m.G12
	if J9 != Ka {
		fu = -2147483647
		fv = a2
		goto aQ
	}
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(js)+8))
	u2 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < u2 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = u2 + 1
hB:
	u3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < u3 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = u3 + 1
hC:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ju
	jw = 2
	jx = b + 112
	u4 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < u4 {
		fu = jw
		fv = jx
		goto aQ
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = u5
	if u5 != 0 {
		fu = jw
		fv = jx
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	fu = jw
	fv = jx
aQ:
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u6 = 0
	dv = Fn6515(m, Kd, fv, fu, u6)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6500(m, Ke)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u6
	jy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u7 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < u7 {
		goto cZ
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = u8
	if u8 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < u9 {
		goto c0
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = va
	if va != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
c0:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jA
	if dv == jA {
		bz = jA
		bA = dr
		goto g
	}
	Kf = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[226])))
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(Kg)+76))
	if vc == 0 {
		goto hD
	}
	Kh = m.T0[vc].(func(*base.Module, int32, int32, int32) int32)(m, c, vb, dv)
	a = m.M
	vd = Kh
hE:
	ve = 0
	if ve <= vd {
		Z = dv
		goto v
	}
	vf = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = ve
	ak = vf
	al = 234
	am = vf
	an = dv
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hz:
	vg = 236
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[239])))
	by = Fn6514(m, Kk)
	a = m.M
	if by == 0 {
		bz = fp
		bA = vg
		goto g
	}
	Kl = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[226])))
	Km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(Km)+76))
	if vi == 0 {
		goto hF
	}
	Kn = m.T0[vi].(func(*base.Module, int32, int32, int32) int32)(m, c, vh, by)
	a = m.M
	vj = Kn
hG:
	vk = 0
	if vk <= vj {
		goto hH
	}
	km = vk
	kn = 0
	ko = vg
	kp = by
	goto aM
hA:
	jn = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jn
	ds = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < uQ {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = uQ + 1
hI:
	uR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < uR {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = uR + 1
hJ:
	jo = 2
	jp = b + 112
	uS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < uS {
		bx = ds
		fr = jo
		fs = jp
		goto aO
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = uT
	if uT != 0 {
		bx = ds
		fr = jo
		fs = jp
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bx = ds
	fr = jo
	fs = jp
	goto aO
hD:
	Ki = m.Env.PyObject_SetAttr(m, c, vb, dv)
	a = m.M
	vd = Ki
	goto hE
hF:
	Ko = m.Env.PyObject_SetAttr(m, c, vh, by)
	a = m.M
	vj = Ko
	goto hG
hH:
	jB = 0
	vl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vl {
		Z = jB
		goto v
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vm
	if vm != 0 {
		Z = jB
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	Z = jB
	goto v
hp:
	Ks = m.Env.PyObject_GetAttr(m, c, vn)
	a = m.M
	jC = Ks
	goto hq
e:
	kl = 0
	bF = V
	bG = j
	bH = k
	bI = a7
	bJ = d
	bK = kl
	bL = kl
	bM = a8
	bN = kl
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hr:
	Kw = m.Env.PyObject_GetAttr(m, k, vq)
	a = m.M
	fw = Kw
	goto hs
ht:
	Kx = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[226])))
	vz = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < vz {
		a4 = jF
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(jF))) = vz + 1
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[226])))
	a4 = Kz
	goto aL
hu:
	KD = m.Env.PyObject_SetAttr(m, c, vA, a4)
	a = m.M
	vC = KD
	goto hv
hw:
	vE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < vE {
		goto c1
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = vF
	if vF != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c1:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 != 0 {
		goto hK
	}
	dB = 0
	dC = 244
x:
	ki = dB
	kj = 0
	kk = dC
c2:
	Fn6500(m, kj)
	a = m.M
	Fn6500(m, ki)
	a = m.M
	af = V
	ag = j
	ah = k
	ai = d
	aj = 0
	ak = 0
	al = kk
	am = a5
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hK:
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vG
	KE = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[204])))
	KF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(KF)+72))
	if vI == vG {
		goto hL
	}
	KG = m.T0[vI].(func(*base.Module, int32, int32) int32)(m, c, vH)
	a = m.M
	cb = KG
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	jG = 0
	cc = 245
	if cb == jG {
		dB = jG
		dC = cc
		goto x
	}
	KI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[240])))
	KJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(KJ)+72))
	if vK == 0 {
		goto hN
	}
	KK = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, cb, vJ)
	a = m.M
	jH = KK
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jH
	if jH == 0 {
		dB = jG
		dC = cc
		goto x
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vL = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < vL {
		goto c3
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = vM
	if vM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
c3:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jJ
	KM = m.G5
	vN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if KM != vN {
		goto hP
	}
	vO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = vO + 20011
	KN = m.G4
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	KP = m.Env.PyErr_Format(m, KO, vO+124562, b+32)
	a = m.M
	dB = jJ
	dC = cc
	goto x
hL:
	KH = m.Env.PyObject_GetAttr(m, c, vH)
	a = m.M
	cb = KH
	goto hM
hN:
	KL = m.Env.PyObject_GetAttr(m, cb, vJ)
	a = m.M
	jH = KL
	goto hO
hP:
	vP = 0
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[216])))
	vQ = Fn6641(m, vN, vP, KR, b+156, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vQ
	if vQ == vP {
		dB = jJ
		dC = cc
		goto x
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vR = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < vR {
		goto c4
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = vS
	if vS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
c4:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fy
	KS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, KS)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fy
	KT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	vU = vT
	fz = fy
	fA = fy
hQ:
	KU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	KV = Fn6642(m, vU, KU, b+96, b+164, b+160, KT)
	a = m.M
	switch KV + 1 {
	case 0:
		ki = fz
		kj = fA
		kk = cc
		goto c2
	case 1:
		goto hR
	default:
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6500(m, fA)
	a = m.M
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jM
	dw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6500(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jM
	KW = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[241])))
	KX = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(KX)+72))
	if vW == jM {
		goto hS
	}
	KY = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, dw, vV)
	a = m.M
	fB = KY
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fB
	if fB == 0 {
		goto c5
	}
	K0 = m.Env.PyDict_SetItem(m, a5, jL, fB)
	a = m.M
	if K0 != 0 {
		goto c5
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vX = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < vX {
		goto c6
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = vY
	if vY != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vU = K1
	fz = dw
	fA = jL
	goto hQ
c5:
	ki = dw
	kj = jL
	kk = cc
	goto c2
hR:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vZ = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < vZ {
		goto c7
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = v0
	if v0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
c7:
	v1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v1
	Fn6500(m, fA)
	a = m.M
	Fn6500(m, fz)
	a = m.M
	K2 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[242])))
	K3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(K3)+76))
	if v3 == v1 {
		goto hU
	}
	K4 = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, c, v2, a5)
	a = m.M
	v4 = K4
hV:
	v5 = 0
	if v5 <= v4 {
		goto hW
	}
	af = V
	ag = j
	ah = k
	ai = d
	aj = v5
	ak = 0
	al = 244
	am = a5
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hS:
	KZ = m.Env.PyObject_GetAttr(m, dw, vV)
	a = m.M
	fB = KZ
	goto hT
hU:
	K5 = m.Env.PyObject_SetAttr(m, c, v2, a5)
	a = m.M
	v4 = K5
	goto hV
hW:
	v6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < v6 {
		goto c8
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = v7
	if v7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c8:
	K6 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[243])))
	K7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v9 = *(*int32)(unsafe.Add(a, uint32(K7)+72))
	if v9 == 0 {
		goto hX
	}
	K8 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, d, v8)
	a = m.M
	aE = K8
hY:
	jP = 0
	wa = 248
	if aE == jP {
		a7 = jP
		a8 = wa
		goto e
	}
	La = m.G18
	if aE == La {
		goto c9
	}
	Lb = m.G17
	if aE == Lb {
		goto c9
	}
	Lc = m.G5
	if aE != Lc {
		goto hZ
	}
c9:
	Ld = m.G18
	wd = base.B2i32(aE == Ld)
h0:
	we = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < we {
		goto da
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = wf
	if wf != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
da:
	if wd == 0 {
		goto h1
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jQ
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[244])))
	dx = Fn6514(m, Lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dx
	if dx == jQ {
		xc = jQ
		goto db
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	Lh = m.G12
	if Lg != Lh {
		fC = -2147483647
		fD = a2
		goto aR
	}
	jR = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	wg = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < wg {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = wg + 1
h2:
	wh = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < wh {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = wh + 1
h3:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jS
	jU = 2
	jV = b + 112
	wi = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < wi {
		fC = jU
		fD = jV
		goto aR
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = wj
	if wj != 0 {
		fC = jU
		fD = jV
		goto aR
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	fC = jU
	fD = jV
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Li = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Li
	jW = 0
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fE = Fn6515(m, Lj, fD, fC, jW)
	a = m.M
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, Lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wk = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < wk {
		goto dc
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = wl
	if wl != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
dc:
	wm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wm
	if fE == wm {
		xc = jW
		goto db
	}
	wn = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < wn {
		goto y
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = wo
	if wo == 0 {
		wC = fE
		goto dd
	}
y:
	Lv = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[245])))
	Lw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(Lw)+72))
	if wE == 0 {
		goto h4
	}
	Lx = m.T0[wE].(func(*base.Module, int32, int32) int32)(m, d, wD)
	a = m.M
	aF = Lx
h5:
	j6 = 261
	if aF == 0 {
		a7 = jP
		a8 = j6
		goto e
	}
	Lz = m.G18
	if aF == Lz {
		goto de
	}
	LA = m.G17
	if aF == LA {
		goto de
	}
	LB = m.G5
	if aF != LB {
		goto h6
	}
de:
	LC = m.G18
	wI = base.B2i32(aF == LC)
h7:
	wJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < wJ {
		goto df
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = wK
	if wK != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
df:
	if wI == 0 {
		goto z
	}
	wL = 0
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[246])))
	wM = m.Env.PySequence_Contains(m, l4, LE)
	a = m.M
	if wM < wL {
		a7 = wL
		a8 = j6
		goto e
	}
	if wM != 0 {
		goto z
	}
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j7
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[247])))
	dA = Fn6514(m, LG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	wN = 262
	if dA == j7 {
		a7 = j7
		a8 = wN
		goto e
	}
	LH = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	LI = m.G12
	if LH != LI {
		fI = -2147483646
		fJ = a2
		goto aS
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < wO {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = wO + 1
h8:
	wP = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < wP {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = wP + 1
h9:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j9
	kb = 3
	kc = b + 112
	wQ = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < wQ {
		fI = kb
		fJ = kc
		goto aS
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = wR
	if wR != 0 {
		fI = kb
		fJ = kc
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
	fI = kb
	fJ = kc
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = LJ
	kd = 0
	LK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fK = Fn6515(m, LK, fJ, fI, kd)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < wS {
		goto dg
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = wT
	if wT != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
dg:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wU
	if fK == wU {
		a7 = kd
		a8 = wN
		goto e
	}
	wV = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < wV {
		goto z
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = wW
	if wW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
z:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	LM = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[173])))
	be = Fn6515(m, LN, b+116, -2147483646, a6)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6500(m, LO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	fL = 267
	if be == a6 {
		a7 = a6
		a8 = fL
		goto e
	}
	LP = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[248])))
	LQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	wY = *(*int32)(unsafe.Add(a, uint32(LQ)+72))
	if wY == 0 {
		goto ia
	}
	LR = m.T0[wY].(func(*base.Module, int32, int32) int32)(m, be, wX)
	a = m.M
	kf = LR
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	if kf != 0 {
		goto ic
	}
	wZ = 0
	bF = V
	bG = j
	bH = k
	bI = a6
	bJ = d
	bK = wZ
	bL = wZ
	bM = fL
	bN = be
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hX:
	K9 = m.Env.PyObject_GetAttr(m, d, v8)
	a = m.M
	aE = K9
	goto hY
dh:
	xi = 0
	mL = V
	mM = j
	mN = k
	mO = xi
	mP = d
	mQ = xi
	mR = xe
	mS = xf
	mT = xg
	mU = Z
	mV = f
	mW = n
	mX = e
	mY = g
	mZ = p
	m0 = o
	m1 = xh
	m2 = c
	m3 = i
	m4 = h
	goto ag
hZ:
	wb = 0
	wc = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if wb <= wc {
		wd = wc
		goto h0
	}
	xe = 0
	xf = wa
	xg = aE
	xh = wb
	goto dh
db:
	xd = 0
	xe = xd
	xf = 249
	xg = xd
	xh = xc
	goto dh
dd:
	m.Env.X_Py_Dealloc(m, wC)
	a = m.M
	goto y
h1:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jY
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[249])))
	dy = Fn6514(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	if dy == jY {
		goto di
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Lo = m.G12
	if Ln != Lo {
		fF = -2147483645
		fG = tp
		goto aT
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	wp = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < wp {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = wp + 1
id:
	wq = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < wq {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = wq + 1
ie:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j0
	j2 = 4
	j3 = b + 112
	wr = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < wr {
		fF = j2
		fG = j3
		goto aT
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = ws
	if ws != 0 {
		fF = j2
		fG = j3
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	fF = j2
	fG = j3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l7
	Lp = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lp
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Lq
	Lr = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	if dz == 0 {
		goto di
	}
	wt = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wt {
		wu = dz
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = wt + 1
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wu = Ls
ig:
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fH = m.Env.PyObject_Vectorcall(m, Lt, fG, fF, wu)
	a = m.M
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6500(m, Lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wv = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < wv {
		goto dj
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = ww
	if ww != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	wx = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < wx {
		goto dk
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = wy
	if wy != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fH != 0 {
		goto ih
	}
di:
	wz = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = wz
	ak = jY
	al = 253
	am = wz
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
ih:
	wA = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < wA {
		goto y
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = wB
	if wB != 0 {
		goto y
	}
	wC = fH
	goto dd
h4:
	Ly = m.Env.PyObject_GetAttr(m, d, wD)
	a = m.M
	aF = Ly
	goto h5
h6:
	wF = 0
	wG = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if wF <= wG {
		wI = wG
		goto h7
	}
	wH = 0
	bF = V
	bG = j
	bH = k
	bI = wF
	bJ = d
	bK = wH
	bL = wH
	bM = j6
	bN = aF
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
ia:
	LS = m.Env.PyObject_GetAttr(m, be, wX)
	a = m.M
	kf = LS
	goto ib
ic:
	w0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < w0 {
		goto dl
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = w1
	if w1 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dl:
	cd = m.Env.PyDict_Copy(m, l8)
	a = m.M
	if cd == 0 {
		a7 = a6
		a8 = fL
		goto e
	}
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	LV = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[214])))
	w2 = Fn6558(m, LU, LV, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w2
	if w2 == 0 {
		w3 = 0
		bF = V
		bG = j
		bH = k
		bI = a6
		bJ = d
		bK = w3
		bL = w3
		bM = fL
		bN = cd
		bO = Z
		bP = f
		bQ = n
		bR = e
		bS = g
		bT = p
		bU = o
		bV = c
		bW = i
		bX = h
		goto f
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < w4 {
		goto dm
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = w5
	if w5 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < w6 {
		goto dn
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = w7
	if w7 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dn:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < w8 {
		goto do
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = w9
	if w9 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
do:
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xb {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xb + 1
ii:
	ce = 0
	Ci = V
	dW = j
	dX = k
	Cj = c
	Ck = ce
	dY = d
	dZ = ce
	Cl = xa
	Cm = l
	Cn = Z
	d0 = f
	Co = n
	d1 = e
	d2 = g
	Cp = p
	Cq = o
	Cr = ce
	Cs = ce
	d3 = ce
	d4 = ce
	d5 = c
	d6 = i
	d7 = h
	goto d4
dp:
	lI = 0
	Av = lI
	Aw = Ar
	Ax = As
	Ay = At
	Az = Au
	AA = lI
	AB = lI
	goto gt
aC:
	Aq = 0
	Ar = lG
	As = Aq
	At = lH
	Au = Aq
	goto dp
aU:
	dR = 0
	v = lz
	w = j
	x = k
	y = dR
	z = d
	A = fT
	B = lA
	C = l
	q = lB
	D = lC
	r = lD
	E = lE
	F = f
	G = dR
	H = e
	I = g
	J = lF
	K = dR
	L = dR
	N = dR
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
aV:
	dQ = 0
	lz = lx
	lA = dQ
	lB = dQ
	lC = ly
	lD = dQ
	lE = dQ
	lF = dQ
	goto aU
dq:
	bk = 0
	v = bk
	w = j
	x = k
	y = bk
	z = d
	A = bk
	B = Am
	C = l
	q = An
	D = Ao
	r = Ap
	E = bk
	F = f
	G = bk
	H = e
	I = g
	J = bk
	K = bk
	L = bk
	N = t
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
m:
	Fn6500(m, dO)
	a = m.M
	Am = 0
	An = cf
	Ao = 179
	Ap = dP
	goto dq
dr:
	lw = 0
	v = Ac
	w = j
	x = k
	y = Ad
	z = d
	A = Ae
	B = Af
	C = l
	q = Ag
	D = Ah
	r = Ai
	E = Aj
	F = f
	G = lw
	H = e
	I = g
	J = lw
	K = lw
	L = Ak
	N = Al
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
aW:
	Ab = 0
	Ac = lo
	Ad = lp
	Ae = lq
	Af = Ab
	Ag = lr
	Ah = ls
	Ai = lt
	Aj = Ab
	Ak = lu
	Al = lv
	goto dr
ds:
	Aa = 0
	lo = z4
	lp = z5
	lq = z6
	lr = Aa
	ls = z7
	lt = Aa
	lu = z8
	lv = z9
	goto aW
A:
	gg = 0
	Ac = gg
	Ad = ga
	Ae = gb
	Af = gc
	Ag = gg
	Ah = gd
	Ai = gg
	Aj = gg
	Ak = ge
	Al = gf
	goto dr
n:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	Og = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Og
	Oh = m.G15
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)))
	dN = Fn6515(m, Oi, b+92, -2147483647, ch)
	a = m.M
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6500(m, Oj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	f9 = 194
	if dN == ch {
		z4 = ch
		z5 = bg
		z6 = bh
		z7 = f9
		z8 = bi
		z9 = bj
		goto ds
	}
	ci = 0
	Fn6557(m, dN, ci, ci, ci)
	a = m.M
	z2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < z2 {
		ga = bg
		gb = bh
		gc = ci
		gd = f9
		ge = bi
		gf = bj
		goto A
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = z3
	if z3 != 0 {
		ga = bg
		gb = bh
		gc = ci
		gd = f9
		ge = bi
		gf = bj
		goto A
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	ga = bg
	gb = bh
	gc = ci
	gd = f9
	ge = bi
	gf = bj
	goto A
cm:
	M3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = m.Env.PyNumber_Add(m, M3, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	if t != 0 {
		goto ij
	}
	lG = dD
	lH = 178
	goto aC
gs:
	if xz != 0 {
		goto cm
	}
	fP = 0
	xA = m.Env.PyList_New(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xA
	if xA == fP {
		kv = fP
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	xB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xB {
		fQ = aG
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xB + 1
	LY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fQ = LY
ik:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xC
	LZ = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if LZ < 1 {
		xM = xC
		fS = fQ
		goto il
	}
	xD = 0
	kt = xD
	xE = fQ
	xF = xD
im:
	aQ = *(*int32)(unsafe.Add(a, uint32(xE+kt<<2+16)))
	xG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < xG {
		xH = kt
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = xG + 1
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xH = L0
in:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn6500(m, xF)
	a = m.M
	xI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xI
	Ma = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[251])))
	Mb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(Mb)+72))
	if xK == xI {
		goto io
	}
	Mc = m.T0[xK].(func(*base.Module, int32, int32) int32)(m, aQ, xJ)
	a = m.M
	fR = Mc
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	if fR == 0 {
		kv = aQ
		goto aX
	}
	Me = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Mf = Fn6643(m, Me, fR)
	a = m.M
	if Mf != 0 {
		kv = aQ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	xL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Mg = *(*int32)(unsafe.Add(a, uint32(ku)+8))
	if xL < Mg {
		kt = xL
		xE = ku
		xF = aQ
		goto im
	}
	xM = aQ
	fS = ku
il:
	xN = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < xN {
		goto dt
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = xO
	if xO != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dt:
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xP
	Fn6500(m, xM)
	a = m.M
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[252])))
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xQ = m.Env.PyUnicode_Join(m, Mi, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xQ
	if xQ == 0 {
		lG = xP
		lH = 171
		goto aC
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xS = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xS {
		goto du
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = xT
	if xT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
du:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kx
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kx
	Mk = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[251])))
	Ml = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xV = *(*int32)(unsafe.Add(a, uint32(Ml)+72))
	if xV == kx {
		goto iq
	}
	Mm = m.T0[xV].(func(*base.Module, int32, int32) int32)(m, c, xU)
	a = m.M
	aR = Mm
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	ky = 0
	kz = 173
	if aR == ky {
		lx = ky
		ly = kz
		goto aV
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Mo = m.G27
	if kA != Mo {
		goto is
	}
	xW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if xW < 1073741824 {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
iu:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xX = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < xX {
		goto dv
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = xY
	if xY != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	MB = m.G5
	if fT != MB {
		fU = fT
		goto iv
	}
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[253])))
	fU = MD
iv:
	xZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < xZ {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = xZ + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fU
	ME = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[251])))
	MF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(MF)+72))
	if x1 == 0 {
		goto ix
	}
	MG = m.T0[x1].(func(*base.Module, int32, int32) int32)(m, c, x0)
	a = m.M
	aS = MG
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	x2 = 0
	if aS != 0 {
		goto iz
	}
	lx = x2
	ly = 175
	goto aV
aX:
	Fn6500(m, kv)
	a = m.M
	xR = 0
	Ar = xR
	As = fP
	At = 171
	Au = xR
	goto dp
io:
	Md = m.Env.PyObject_GetAttr(m, aQ, xJ)
	a = m.M
	fR = Md
	goto ip
iq:
	Mn = m.Env.PyObject_GetAttr(m, c, xU)
	a = m.M
	aR = Mn
	goto ir
B:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	if dF == 0 {
		lx = ky
		ly = kz
		goto aV
	}
	goto iu
is:
	Mq = m.G26
	if kA != Mq {
		goto iA
	}
	Mr = m.G26
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+44))
	Mt = m.T0[Ms].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	dF = Mt
	goto B
it:
	*(*int32)(unsafe.Add(a, uint32(aR))) = xW + 1
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dF = Mp
	goto B
iA:
	Mu = m.G10
	if kA == Mu {
		Mv = m.G10
		Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+44))
		Mx = m.T0[Mw].(func(*base.Module, int32) int32)(m, aR)
		a = m.M
		dF = Mx
		goto B
	}
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[254])))
	MA = m.Env.PyObject_Format(m, aR, Mz)
	a = m.M
	dF = MA
	goto B
ix:
	MH = m.Env.PyObject_GetAttr(m, c, x0)
	a = m.M
	aS = MH
	goto iy
iz:
	kC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	MI = m.G27
	if kC != MI {
		goto iB
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < x3 {
		bf = aS
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = x3 + 1
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dG = MJ
aY:
	if dG != 0 {
		bf = dG
		goto dw
	}
	dH = 0
	lz = x2
	lA = dH
	lB = dH
	lC = 175
	lD = dH
	lE = dH
	lF = dH
	goto aU
dw:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x4 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < x4 {
		goto dx
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = x5
	if x5 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
dx:
	x6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x6
	kE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kE
	fV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fV
	fW = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = MV
	MW = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = MW
	MX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = MX
	MY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = MY
	MZ = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	M0 = *(*int32)(unsafe.Add(a, uint32(kE)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	M1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	x7 = M0 + MZ<<1 + M1 + 179
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x7
	x8 = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	kF = 25
	kG = 31
	kH = 2
	kI = 7
	x9 = *(*int32)(unsafe.Add(a, uint32(kE)+16))
	ya = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	yb = x8<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(x8)>>(uint(kH)%32))&kI | (x9<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(x9)>>(uint(kH)%32))&kI) | (ya<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(ya)>>(uint(kH)%32))&kI)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yb
	yc = Fn6626(m, b+112, 8, x7, yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yc
	if yc != 0 {
		goto iC
	}
	fX = 0
	lz = fX
	lA = fX
	lB = fX
	lC = kz
	lD = bf
	lE = fX
	lF = x6
	goto aU
iB:
	MK = m.G26
	if kC == MK {
		ML = m.G26
		MM = *(*int32)(unsafe.Add(a, uint32(ML)+44))
		MN = m.T0[MM].(func(*base.Module, int32) int32)(m, aS)
		a = m.M
		dG = MN
		goto aY
	}
	MO = m.G10
	if kC == MO {
		MP = m.G10
		MQ = *(*int32)(unsafe.Add(a, uint32(MP)+44))
		MR = m.T0[MQ].(func(*base.Module, int32) int32)(m, aS)
		a = m.M
		dG = MR
		goto aY
	}
	MS = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[254])))
	MU = m.Env.PyObject_Format(m, aS, MT)
	a = m.M
	dG = MU
	goto aY
iC:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	yd = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < yd {
		goto dy
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ye
	if ye != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	yf = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < yf {
		goto dz
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = yg
	if yg != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	yh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < yh {
		goto dA
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = yi
	if yi != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dA:
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = M2
	kL = 0
	bg = kL
	bh = fT
	bi = kL
	bj = kL
	goto n
ij:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	yj = m.Env.PyList_New(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yj
	if yj == cf {
		dO = cf
		dP = cf
		goto m
	}
	yk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	M4 = m.G14
	if yk == M4 {
		goto iD
	}
	M5 = m.G13
	if yk != M5 {
		goto iE
	}
iD:
	yl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < yl {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = yl + 1
iF:
	ym = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ym
	aH = t
	kN = ym
iG:
	fZ = 0
iH:
	if kN != 0 {
		goto iI
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	M8 = m.G14
	yp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if M7 != M8 {
		goto iJ
	}
	if yp <= f0 {
		goto C
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(M9+f0<<2)))
	yq = *(*int32)(unsafe.Add(a, uint32(kO)))
	if yq < 1073741824 {
		kQ = kO
		ys = yq
		goto dB
	}
	f1 = kO
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f1
	Na = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Na + 1
	ba = f1
iK:
	Fn6500(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Oc = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	Od = m.G27
	if Oc != Od {
		goto iL
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < z0 {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = z0 + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	z1 = ba
iN:
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Of = Fn6643(m, Oe, z1)
	a = m.M
	if Of != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fZ = ba
	goto iH
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	kM = 0
	fY = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if fY == kM {
		dO = kM
		dP = kM
		goto m
	}
	yn = 0
	M6 = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	yo = *(*int32)(unsafe.Add(a, uint32(M6)+112))
	if yo == yn {
		dO = yn
		dP = fY
		goto m
	}
	aH = fY
	kN = yo
	goto iG
iO:
	dO = ba
	dP = aH
	goto m
C:
	yu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yu {
		goto dE
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yv
	if yv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dE:
	Fn6500(m, fZ)
	a = m.M
	Ne = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[252])))
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ac = m.Env.PyUnicode_Join(m, Nf, Ng)
	a = m.M
	if ac != 0 {
		goto iP
	}
	kS = 0
	Am = kS
	An = kS
	Ao = 179
	Ap = kS
	goto dq
iI:
	kR = m.T0[kN].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kR
	if kR != 0 {
		ba = kR
		goto iK
	}
	yt = m.Env.PyErr_Occurred(m)
	a = m.M
	if yt == 0 {
		goto C
	}
	Nb = m.G25
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
	Nd = Fn6546(m, yt, Nc)
	a = m.M
	if Nd != 0 {
		goto iQ
	}
	dO = fZ
	dP = aH
	goto m
dB:
	*(*int32)(unsafe.Add(a, uint32(kQ))) = ys + 1
	f1 = kQ
	goto dC
iJ:
	if yp <= f0 {
		goto C
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aH+16+f0<<2)))
	yr = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < yr {
		f1 = kP
		goto dC
	}
	kQ = kP
	ys = yr
	goto dB
iQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
iP:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yw = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < yw {
		goto dF
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = yx
	if yx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Nh = m.G5
	if ac != Nh {
		aT = ac
		goto iR
	}
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[253])))
	aT = Nj
iR:
	yy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < yy {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = yy + 1
iS:
	yz = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nk
	Nl = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Nl
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	Nm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	yA = Nm + 16
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yA
	yB = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	yC = yB<<25>>31 + int32(uint32(yB)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yC
	yD = Fn6626(m, b+96, 3, yA, yC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yD
	if yD == 0 {
		a9 = 0
		v = a9
		w = j
		x = k
		y = a9
		z = d
		A = ac
		B = a9
		C = l
		q = a9
		D = 180
		r = aT
		E = a9
		F = f
		G = a9
		H = e
		I = g
		J = a9
		K = a9
		L = a9
		N = t
		O = aG
		P = ab
		Q = c
		R = i
		S = h
		goto a
	}
	yE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < yE {
		goto dG
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = yF
	if yF != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dG:
	X = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	yH = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nn
	No = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = No
	Np = *(*int32)(unsafe.Add(a, uint32(X)+8))
	yI = Np + 75
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yI
	yJ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	yK = yJ<<25>>31 + int32(uint32(yJ)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yK
	kU = Fn6626(m, b+96, 3, yI, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU != 0 {
		goto iT
	}
	yL = 0
	zP = yG
	zQ = yL
	zR = 182
	zS = yL
iU:
	zT = 0
	zU = zT
	zV = zP
	zW = zQ
	zX = zR
	zY = zS
	zZ = zT
iV:
	lf = zU
	lg = zV
	lh = zW
	li = zX
	lj = zY
	lk = zZ
	ll = 0
dH:
	lm = 0
	v = lf
	w = j
	x = k
	y = lm
	z = d
	A = ac
	B = lg
	C = l
	q = lh
	D = li
	r = lj
	E = lk
	F = f
	G = lm
	H = e
	I = g
	J = ll
	K = lm
	L = X
	N = t
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
iT:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kU
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[188])))
	kW = Fn6514(m, Nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kW
	yM = 185
	if kW == kV {
		zH = kV
		zI = yM
		goto dI
	}
	yN = 0
	yO = m.Env.PySequence_Contains(m, l3, kW)
	a = m.M
	if yN <= yO {
		goto iW
	}
	dI = 0
	lf = dI
	lg = dI
	lh = dI
	li = yM
	lj = dI
	lk = dI
	ll = yN
	goto dH
dJ:
	zO = 0
	zU = zK
	zV = zO
	zW = zL
	zX = zM
	zY = zN
	zZ = zO
	goto iV
dI:
	zJ = 0
	zK = zH
	zL = zJ
	zM = zI
	zN = zJ
	goto dJ
iW:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yP = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < yP {
		goto dK
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = yQ
	if yQ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
dK:
	yR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yR
	if yO != 0 {
		bg = yR
		bh = ac
		bi = X
		bj = t
		goto n
	}
	dJ = 0
	yS = m.Env.PyList_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yS
	if yS == dJ {
		dL = dJ
		dM = dJ
		goto o
	}
	yT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ns = m.G14
	if yT == Ns {
		goto iX
	}
	Nt = m.G13
	if yT != Nt {
		goto iY
	}
iX:
	yU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < yU {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = yU + 1
iZ:
	yV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yV
	aI = l3
	kZ = yV
i0:
	f3 = 0
i1:
	if kZ != 0 {
		goto i2
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Nw = m.G14
	yY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Nv != Nw {
		goto i3
	}
	if yY <= f4 {
		goto D
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(Nx+f4<<2)))
	yZ = *(*int32)(unsafe.Add(a, uint32(k0)))
	if yZ < 1073741824 {
		k2 = k0
		y1 = yZ
		goto dL
	}
	f5 = k0
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f5
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Ny + 1
	cg = f5
i4:
	Fn6500(m, f3)
	a = m.M
	zE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zE
	N6 = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[251])))
	N7 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(N7)+72))
	if zG == zE {
		goto i5
	}
	N8 = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, cg, zF)
	a = m.M
	f8 = N8
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f8
	if f8 == 0 {
		goto dN
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Ob = Fn6643(m, Oa, f8)
	a = m.M
	if Ob != 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	f3 = cg
	goto i1
o:
	Fn6500(m, dL)
	a = m.M
	zP = 0
	zQ = dJ
	zR = 190
	zS = dM
	goto iU
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	kY = 0
	f2 = m.Env.PyObject_GetIter(m, l3)
	a = m.M
	if f2 == kY {
		dL = kY
		dM = kY
		goto o
	}
	yW = 0
	Nu = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	yX = *(*int32)(unsafe.Add(a, uint32(Nu)+112))
	if yX == yW {
		dL = yW
		dM = f2
		goto o
	}
	aI = f2
	kZ = yX
	goto i0
i7:
	dL = cg
	dM = aI
	goto o
D:
	y3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < y3 {
		goto dO
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = y4
	if y4 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dO:
	Fn6500(m, f3)
	a = m.M
	k4 = 0
	k5 = 190
	bB = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bB == k4 {
		zH = k4
		zI = k5
		goto dI
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y5 {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = y5 + 1
i8:
	NC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(NC))) = X
	ND = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y6 = m.Env.PyNumber_Add(m, ND, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y6
	if y6 != 0 {
		goto i9
	}
	zK = k4
	zL = 0
	zM = k5
	zN = bB
	goto dJ
i2:
	k3 = m.T0[kZ].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k3
	if k3 != 0 {
		cg = k3
		goto i4
	}
	y2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y2 == 0 {
		goto D
	}
	Nz = m.G25
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	NB = Fn6546(m, y2, NA)
	a = m.M
	if NB != 0 {
		goto ja
	}
	dL = f3
	dM = aI
	goto o
dL:
	*(*int32)(unsafe.Add(a, uint32(k2))) = y1 + 1
	f5 = k2
	goto dM
i3:
	if yY <= f4 {
		goto D
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aI+16+f4<<2)))
	y0 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < y0 {
		f5 = k1
		goto dM
	}
	k2 = k1
	y1 = y0
	goto dL
ja:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
i9:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < y7 {
		goto dP
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = y8
	if y8 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
dP:
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < za {
		goto dQ
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = zb
	if zb != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dQ:
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[252])))
	NG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = m.Env.PyUnicode_Join(m, NF, NG)
	a = m.M
	if aU == 0 {
		dK = 0
		lf = dK
		lg = dK
		lh = dK
		li = k5
		lj = dK
		lk = dK
		ll = y9
		goto dH
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	zc = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < zc {
		goto dR
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = zd
	if zd != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dR:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ze
	NH = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[251])))
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(NI)+72))
	if zg == ze {
		goto jb
	}
	NJ = m.T0[zg].(func(*base.Module, int32, int32) int32)(m, c, zf)
	a = m.M
	ad = NJ
jc:
	f6 = 0
	k8 = 192
	if ad == f6 {
		z4 = f6
		z5 = aU
		z6 = ac
		z7 = k8
		z8 = X
		z9 = t
		goto ds
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	NL = m.G27
	if k9 != NL {
		goto jd
	}
	zh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zh {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = zh + 1
je:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
jf:
	zi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zi {
		goto dS
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zj
	if zj != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dS:
	NX = m.G5
	if aU != NX {
		aV = aU
		goto jg
	}
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[253])))
	aV = NZ
jg:
	zk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zk {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = zk + 1
jh:
	la = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = la
	lb = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N2
	N3 = *(*int32)(unsafe.Add(a, uint32(la)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	N4 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	zl = N3 + N4 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	zn = 25
	zo = 31
	zp = 2
	zq = 7
	zr = *(*int32)(unsafe.Add(a, uint32(la)+16))
	zs = zm<<(uint(zn)%32)>>(uint(zo)%32) + int32(uint32(zm)>>(uint(zp)%32))&zq | (zr<<(uint(zn)%32)>>(uint(zo)%32) + int32(uint32(zr)>>(uint(zp)%32))&zq)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = zs
	zt = Fn6626(m, b+112, 5, zl, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zt
	if zt != 0 {
		goto ji
	}
	lo = f6
	lp = aU
	lq = ac
	lr = 0
	ls = k8
	lt = aV
	lu = X
	lv = t
	goto aW
jb:
	NK = m.Env.PyObject_GetAttr(m, c, zf)
	a = m.M
	ad = NK
	goto jc
jd:
	NM = m.G26
	if k9 != NM {
		goto jj
	}
	NN = m.G26
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+44))
	NP = m.T0[NO].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	f7 = NP
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	if f7 != 0 {
		goto jf
	}
	lo = f6
	lp = aU
	lq = ac
	lr = 0
	ls = k8
	lt = ad
	lu = X
	lv = t
	goto aW
jj:
	NQ = m.G10
	if k9 == NQ {
		NR = m.G10
		NS = *(*int32)(unsafe.Add(a, uint32(NR)+44))
		NT = m.T0[NS].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		f7 = NT
		goto dT
	}
	NU = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[254])))
	NW = m.Env.PyObject_Format(m, ad, NV)
	a = m.M
	f7 = NW
	goto dT
ji:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	zu = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < zu {
		goto dU
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = zv
	if zv != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
dU:
	zw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zx {
		goto dV
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = zy
	if zy != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dV:
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	zz = Fn6644(m, b+172, N5)
	a = m.M
	if zz == 0 {
		ga = aU
		gb = ac
		gc = zw
		gd = 191
		ge = X
		gf = t
		goto A
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+168))
	zA = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < zA {
		goto dW
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = zB
	if zB != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = zz
	zC = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < zC {
		bg = aU
		bh = ac
		bi = X
		bj = t
		goto n
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = zD
	if zD != 0 {
		bg = aU
		bh = ac
		bi = X
		bj = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	bg = aU
	bh = ac
	bi = X
	bj = t
	goto n
i5:
	N9 = m.Env.PyObject_GetAttr(m, cg, zF)
	a = m.M
	f8 = N9
	goto i6
dN:
	goto i7
dD:
	goto iO
iL:
	ln = m.Env.PyObject_Str(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ln
	if ln == 0 {
		goto dD
	}
	z1 = ln
	goto iN
a6:
	lZ = cx
	l9 = cy
	ma = cz
	mb = cI
	mc = cA
	md = cC
	me = cB
	mf = cD
	mg = cE
	mh = cF
	mi = cG
	mj = cH
	goto aj
}
