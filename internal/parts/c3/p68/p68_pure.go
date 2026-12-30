//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p67"
	"unsafe"
)

func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f0, b, bF, f1, bG, bH, cA, bI, cB, bJ, cC, bK, cD, bL, f2, f3 int32
	var cE, f4, cF, f5, cG, ak, f6, bM, f7, bN, f8, aM, cH, bO, bP, cI int32
	var bQ, cJ, bR, cK, f9, cL, ga, cM, al, gb, cN, cO, gc, gd, ge, p int32
	var R, K, cP, e, cQ, cR, gf, gg, c, cS, cT, cU, cV, cW, gh, gi int32
	var d, cX, cY, cZ, c0, gj, c1, gk, c2, gl, c3, gm, gn, A, c4, c5 int32
	var gp, gq, gr, gs, c6, c7, c8, c9, da, gt, db, dc, gu, gv, B, dd int32
	var de, gw, gx, gy, gz, df, dg, dh, di, dj, gA, gB, gC, dk, gD, dl int32
	var gE, dm, dn, D, aN, g, do, gF, gG, dp, dq, dr, aO, gH, ds, u int32
	var af, aP, h, dt, du, dv, dw, dx, gI, gJ, dy, dz, dA, aQ, gK, dB int32
	var q, bS, aR, E, F, gL, gM, dC, gN, bT, dD, bU, dE, bV, dF, bW int32
	var dG, dH, gO, gP, gQ, dI, dJ, aS, ag, dK, dL, dM, dN, v, aT, dO int32
	var dP, dQ, gR, bX, dR, gS, gT, r, aU, bY, G, H, gU, gV, dS, gW int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, dX, gX, gY, gZ, dY, dZ, am, i int32
	var d0, g0, g1, d1, d2, d3, aV, g2, d4, s, b3, aW, I, J, g3, g4 int32
	var d5, g5, b4, d6, b5, d7, b6, d8, b7, d9, ea, g6, g7, g8, eb, ec int32
	var aX, aY, ed, ee, ef, eg, w, aZ, eh, ei, ej, g9, b8, ek, ha, hb int32
	var x, a0, el, em, b9, en, hc, ca, eo, hd, he, ep, eq, f, C, er int32
	var a1, cb, es, et, hf, eu, a2, an, cc, L, ev, hg, y, ew, ex, ey int32
	var ez, eA, hh, hi, S, eB, eC, cd, ce, eD, hj, hk, ah, eE, eF, hl int32
	var T, eG, hm, hn, ai, eH, eI, eJ, eK, eL, eM, eN, eO, cf, eP, eQ int32
	var eR, eS, eT, ho, eU, hp, eV, hq, hr, eW, cg, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ch, ci int32
	var fg, fh, j, k, l, n, o, a3, a4, a5, a6, t, a7, aj, a8, a9 int32
	var ba, bb, bc, bd, be, bf, fi, fj, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, bg, bh, bi, bj, bk, bl, bm, bn, bo, fk, fl, ao, ap, aq, ar int32
	var as, U, bp, at, au, V, W, fm, fn, fo, fp, fq, fr, fs, cs, av int32
	var aw, ax, ay, az, aA, aB, aC, ft, fu, X, Y, Z, aa, ab, ac, ad int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, N, O, P, Q, hs, aD, ct int32
	var cu, cv, fE, cw, cx, bq, cy, ht, br, aE, aF, bs, aG, fF, aH, aI int32
	var aJ, bt, bu, bv, fG, fH, z, ae, bw, fI, fJ, bx, fK, fL, by, fM int32
	var fN, bz, fO, fP, cz, bA, hu, hv, hw, bB, fQ, fR, bC, fS, fT, bD int32
	var fU, fV, bE, fW, fX, fY, aK, aL int32
	var fZ, hx, hy int64
	_, _, _ = gb, ge, hw
	f0 = m.G0
	b = f0 - 112
	m.G0 = b
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fZ
	bF = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	hx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	if l3 == 0 {
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto n
	}
	if bG == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 58770
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 20997
	gb = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aL
	}
	cN = al + 4790
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 3 {
		goto aN
	}
	cO = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, al+99579, b)
	a = m.M
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bC == 0 {
		goto o
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
q:
	fY = m.G1
	Fn1535(m, fY+58741, 562, fY+1545)
	a = m.M
	aK = b
	aL = 0
f:
	m.G0 = aK + 112
	return aL
n:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fR
	if fR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 58770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA + 20997
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, bA+99579, b+32)
	a = m.M
	goto n
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cP + 1
aP:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ + 1
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, gg, b+64, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto T
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if c != 0 {
		goto aS
	}
	ct = 578
	cu = R
	cv = K
U:
	fE = m.G1
	Fn1535(m, fE+58741, ct, fE+1545)
	a = m.M
	cw = cu
	cx = b
	bq = cv
	cy = 0
aT:
	if bq == 0 {
		aH = cw
		aI = cx
		aJ = cy
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = ht
	aE = cw
	aF = cx
	bs = bq
	aG = cy
V:
	if 1073741823 < br {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	fF = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fF
	if fF != 0 {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aH = aE
	aI = aF
	aJ = aG
s:
	if aH == 0 {
		z = aI
		ae = aJ
		goto t
	}
	bt = aH
	bu = aI
	bv = aJ
aU:
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		z = bu
		ae = bv
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fH
	if fH != 0 {
		z = bu
		ae = bv
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	z = bu
	ae = bv
t:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if bw == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
u:
	bx = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bx == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if by == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if bz == 0 {
		aK = z
		aL = ae
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fO {
		aK = z
		aL = ae
		goto f
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fP
	if fP != 0 {
		aK = z
		aL = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aK = z
	aL = ae
	goto f
O:
	switch l2 + -3 {
	case 0:
		bO = 0
		goto W
	case 1:
		goto aV
	default:
		goto aK
	}
P:
	bL = 0
	f2 = m.G1
	f3 = Fn1673(m, l3, l1+l2<<2, b+64, bL, b+96, l2, bG, f2+58770, bL)
	a = m.M
	if f3 < bL {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cE != 0 {
		ak = cE
		goto aW
	}
	f4 = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cF {
		goto aX
	}
	f5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(f5))) = cF + 1
aX:
	cG = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	ak = cG
aW:
	if 2 < uint32(l2) {
		p = ak
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if f6 != 0 {
		goto aY
	}
	cz = l2
	goto r
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	goto P
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	goto Q
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	goto R
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto S
aY:
	bM = l2 + 1
	if bM == 3 {
		p = ak
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+96+bM<<2)))
	if f7 == 0 {
		cz = bM
		goto r
	}
	bN = l2 + 2
	if bN == 3 {
		p = ak
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b+96+bN<<2)))
	if f8 == 0 {
		cz = bN
		goto r
	}
	p = ak
	goto c
W:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cI + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	if bO != 0 {
		p = bO
		goto c
	}
	f9 = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cL {
		goto a6
	}
	ga = m.G10
	*(*int32)(unsafe.Add(a, uint32(ga))) = cL + 1
a6:
	cM = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	p = cM
	goto c
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	bO = aM
	goto W
aL:
	cN = al + 5543
	goto aM
aN:
	cO = 3
	goto aO
aS:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if d == 0 {
		ct = 579
		cu = c
		cv = K
		goto U
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	gj = m.G5
	if c != gj {
		goto a9
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	gk = m.G5
	if c1 <= 1073741823 {
		goto ba
	}
	bt = gk
	bu = b
	bv = d
	goto aU
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, gn, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if A != 0 {
		goto bc
	}
	aD = 582
g:
	ct = aD
	cu = c
	cv = d
	goto U
ba:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	gl = m.G5
	br = c2
	aE = gl
	aF = b
	bs = d
	aG = d
	goto V
bc:
	gp = m.G9
	if A == gp {
		goto ab
	}
	gq = m.G10
	if A == gq {
		goto ab
	}
	gr = m.G5
	if A != gr {
		goto bd
	}
ab:
	gs = m.G9
	c8 = base.B2i32(A == gs)
be:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	if c8 != 0 {
		goto bf
	}
	gt = m.G5
	if d != gt {
		goto bg
	}
bf:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bh:
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	br = hs
	aE = c
	aF = b
	bs = d
	aG = c
	goto V
b:
	cw = N
	cx = O
	bq = P
	cy = Q
	goto aT
ad:
	if fB == 0 {
		goto bi
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 1073741823 {
		goto bj
	}
	N = c
	O = b
	P = d
	Q = d
	goto b
h:
	if X == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ad == 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	N = Y
	O = Z
	P = ab
	Q = ac
	goto b
z:
	ft = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ft {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fu
	if fu != 0 {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	X = av
	Y = aw
	Z = ax
	aa = ay
	ab = az
	ac = aA
	ad = aB
	goto h
i:
	if U == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto A
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fo {
		goto B
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fp
	if fp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	fs = m.G1
	Fn1535(m, fs+58741, bp, fs+1545)
	a = m.M
	cs = 0
	if au == cs {
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		ac = cs
		ad = at
		goto h
	}
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = cs
	aB = at
	aC = au
	goto z
ae:
	fk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fk {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fl
	if fl != 0 {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ao = bg
	ap = c
	aq = b
	ar = bh
	as = d
	U = bi
	bp = bj
	at = bl
	au = bm
	V = bn
	W = bo
	goto i
af:
	if cn == 0 {
		ao = cj
		ap = c
		aq = b
		ar = ck
		as = d
		U = cl
		bp = cm
		at = co
		au = cp
		V = cq
		W = cr
		goto i
	}
	bg = cj
	bh = ck
	bi = cl
	bj = cm
	bk = cn
	bl = co
	bm = cp
	bn = cq
	bo = cr
	goto ae
j:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	cj = a8
	ck = a7
	cl = a9
	cm = ba
	cn = bb
	co = bd
	cp = be
	cq = bc
	cr = bf
	goto af
D:
	t = 0
	if a3 == t {
		cj = t
		ck = t
		cl = a4
		cm = a5
		cn = a6
		co = t
		cp = t
		cq = t
		cr = t
		goto af
	}
	a7 = t
	aj = a3
	a8 = t
	a9 = a4
	ba = a5
	bb = a6
	bc = t
	bd = t
	be = t
	bf = t
	goto j
bd:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto be
	}
	a3 = A
	a4 = c6
	a5 = 582
	a6 = 0
	goto D
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dc + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if B == 0 {
		aD = 584
		goto g
	}
	gw = m.G9
	if B == gw {
		goto ai
	}
	gx = m.G10
	if B == gx {
		goto ai
	}
	gy = m.G5
	if B != gy {
		goto bl
	}
ai:
	gz = m.G9
	dh = base.B2i32(B == gz)
bm:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	gA = m.G5
	gB = m.G10
	gC = m.G9
	dk = base.B2i32(p == gC) | (base.B2i32(p == gB) | base.B2i32(p == gA))
	if dh == 0 {
		goto bn
	}
	if dk == 0 {
		goto bo
	}
	gD = m.G9
	fB = base.B2i32(p == gD)
	goto ad
bl:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if df <= dg {
		dh = dg
		goto bm
	}
	a3 = B
	a4 = df
	a5 = 584
	a6 = 0
	goto D
bn:
	if dk == 0 {
		goto bp
	}
	gE = m.G9
	dn = base.B2i32(p == gE)
bq:
	if dn == 0 {
		goto br
	}
	D = 589
	aN = 0
	g = m.Env.PyList_New(m, aN)
	a = m.M
	if g != 0 {
		goto bs
	}
	dt = aN
	du = 0
	dv = D
bt:
	dw = 0
	j = dt
	k = dw
	l = du
	n = dv
	o = dw
a:
	Fn1505(m, j)
	a = m.M
	a3 = k
	a4 = l
	a5 = n
	a6 = o
	goto D
bo:
	dl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dl {
		fB = dl
		goto ad
	}
	aD = 585
	goto g
bp:
	dm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dm {
		dn = dm
		goto bq
	}
	aD = 588
	goto g
ak:
	fh = 0
	j = fg
	k = g
	l = fh
	n = D
	o = fh
	goto a
E:
	j = ch
	k = g
	l = 0
	n = D
	o = ci
	goto a
al:
	ff = 0
	a7 = e7
	aj = e8
	a8 = e9
	a9 = fa
	ba = fb
	bb = fc
	bc = ff
	bd = fd
	be = fe
	bf = ff
	goto j
am:
	e7 = e0
	e8 = e1
	e9 = e2
	fa = 0
	fb = e3
	fc = e4
	fd = e5
	fe = e6
	goto al
d:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bu
	}
	er = m.G1
	Fn1535(m, er+58741, 593, er+1545)
	a = m.M
	a1 = 0
	av = a1
	aw = c
	ax = b
	ay = a1
	az = d
	aA = a1
	aB = a1
	aC = f
	goto z
an:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	f = eq
	goto d
F:
	G = 0
	H = bY
G:
	if aU != 0 {
		goto bv
	}
	gU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gV = m.G31
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gU != gV {
		goto bw
	}
	if dS <= H {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gW+H<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dT < 1073741824 {
		b1 = bZ
		dV = dT
		goto ao
	}
	b2 = bZ
ap:
	x = b2
	a0 = H + 1
bx:
	if G == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	b9 = 0
	en = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if b9 <= en {
		goto by
	}
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = m.G31
	if dx == gI {
		goto bA
	}
	gJ = m.G32
	if dx != gJ {
		goto bB
	}
bA:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		q = c
		bS = dy
		aR = dy
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
	dA = 0
	q = c
	bS = dA
	aR = dA
aq:
	E = 0
	F = bS
I:
	if aR != 0 {
		goto bC
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gM = m.G31
	dC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gL != gM {
		goto bD
	}
	if dC <= F {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(gN+F<<2)))
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD < 1073741824 {
		bV = bT
		dF = dD
		goto ar
	}
	bW = bT
as:
	v = bW
	aT = F + 1
bE:
	if E == 0 {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dQ = m.Env.PySequence_Contains(m, d, v)
	a = m.M
	if 0 <= dQ {
		goto bF
	}
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
br:
	u = m.Env.PySequence_List(m, d)
	a = m.M
	if u != 0 {
		goto bG
	}
	aD = 591
	goto g
bs:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G31
	if do == gF {
		goto bH
	}
	gG = m.G32
	if do != gG {
		goto bI
	}
bH:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		r = d
		aU = dp
		bY = dp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
	dr = 0
	r = d
	aU = dr
	bY = dr
	goto F
bI:
	aO = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aO == 0 {
		fg = aN
		goto ak
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	if ds != 0 {
		r = aO
		aU = ds
		bY = -1
		goto F
	}
	ch = aN
	ci = aO
	goto E
bG:
	af = 591
	aP = 0
	h = m.Env.PyList_New(m, aP)
	a = m.M
	if h != 0 {
		goto bz
	}
	dt = aP
	du = u
	dv = af
	goto bt
bB:
	aQ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aQ == 0 {
		j = aP
		k = 0
		l = u
		n = af
		o = h
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gK)+112))
	if dB == 0 {
		j = aP
		k = aQ
		l = u
		n = af
		o = h
		goto a
	}
	q = aQ
	bS = -1
	aR = dB
	goto aq
bJ:
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
l:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	Fn1505(m, E)
	a = m.M
	aS = m.Env.PyNumber_Add(m, u, h)
	a = m.M
	if aS != 0 {
		goto bK
	}
	ag = 0
	bg = ag
	bh = ag
	bi = u
	bj = 591
	bk = h
	bl = ag
	bm = ag
	bn = ag
	bo = ag
	goto ae
bC:
	dG = m.T0[aR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dG != 0 {
		v = dG
		aT = F
		goto bE
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto l
	}
	gO = m.G27
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn1560(m, dH, gP)
	a = m.M
	if gQ == 0 {
		j = E
		k = q
		l = u
		n = af
		o = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ar:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dF + 1
	bW = bV
	goto as
bD:
	if dC <= F {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+16+F<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dE {
		bW = bU
		goto as
	}
	bV = bU
	dF = dE
	goto ar
bK:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		f = aS
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		f = aS
		goto d
	}
	ep = h
	eq = aS
	goto an
bF:
	if dQ != 0 {
		E = v
		F = aT
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gR <= bX {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bX + 1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gS+bX<<2))) = v
	E = v
	F = aT
	goto I
bL:
	gT = m.Env.PyList_Append(m, h, v)
	a = m.M
	if gT == 0 {
		E = v
		F = aT
		goto I
	}
	goto bJ
bN:
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
k:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	Fn1505(m, G)
	a = m.M
	am = 0
	i = m.Env.PyList_New(m, am)
	a = m.M
	if i == am {
		fg = am
		goto ak
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m.G31
	if d0 == g0 {
		goto bO
	}
	g1 = m.G32
	if d0 != g1 {
		goto bP
	}
bO:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		s = c
		b3 = d1
		aW = d1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
	d3 = 0
	s = c
	b3 = d3
	aW = d3
aw:
	I = 0
	J = b3
K:
	if aW != 0 {
		goto bQ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g4 = m.G31
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if g3 != g4 {
		goto bR
	}
	if d5 <= J {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g5+J<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d6 < 1073741824 {
		b6 = b4
		d8 = d6
		goto ax
	}
	b7 = b4
ay:
	w = b7
	aZ = J + 1
bS:
	if I == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	ej = m.Env.PySequence_Contains(m, d, w)
	a = m.M
	if 0 <= ej {
		goto bT
	}
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
bv:
	dW = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if dW != 0 {
		x = dW
		a0 = H
		goto bx
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto k
	}
	gX = m.G27
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = Fn1560(m, dX, gY)
	a = m.M
	if gZ == 0 {
		ch = G
		ci = r
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV + 1
	b2 = b1
	goto ap
bw:
	if dS <= H {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+16+H<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dU {
		b2 = b0
		goto ap
	}
	b1 = b0
	dV = dU
	goto ao
bP:
	aV = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aV == 0 {
		ch = am
		ci = i
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if d4 == 0 {
		j = am
		k = g
		l = aV
		n = D
		o = i
		goto a
	}
	s = aV
	b3 = -1
	aW = d4
	goto aw
bU:
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
m:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	Fn1505(m, I)
	a = m.M
	aX = m.Env.PyNumber_Add(m, g, i)
	a = m.M
	if aX != 0 {
		goto bV
	}
	aY = 0
	e0 = aY
	e1 = g
	e2 = aY
	e3 = 589
	e4 = i
	e5 = aY
	e6 = aY
	goto am
bQ:
	d9 = m.T0[aW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if d9 != 0 {
		w = d9
		aZ = J
		goto bS
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto m
	}
	g6 = m.G27
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = Fn1560(m, ea, g7)
	a = m.M
	if g8 == 0 {
		j = I
		k = g
		l = s
		n = D
		o = i
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ax:
	*(*int32)(unsafe.Add(a, uint32(b6))) = d8 + 1
	b7 = b6
	goto ay
bR:
	if d5 <= J {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s+16+J<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d7 {
		b7 = b5
		goto ay
	}
	b6 = b5
	d8 = d7
	goto ax
bV:
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		f = aX
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg == 0 {
		ep = i
		eq = aX
		goto an
	}
	f = aX
	goto d
bT:
	if ej != 1 {
		I = w
		J = aZ
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g9 <= b8 {
		goto bW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b8 + 1
	ha = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+b8<<2))) = w
	I = w
	J = aZ
	goto K
bW:
	hb = m.Env.PyList_Append(m, i, w)
	a = m.M
	if hb == 0 {
		I = w
		J = aZ
		goto K
	}
	goto bU
by:
	if en != 1 {
		G = x
		H = a0
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hc <= ca {
		goto bY
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ca + 1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hd+ca<<2))) = x
	G = x
	H = a0
	goto G
bY:
	he = m.Env.PyList_Append(m, g, x)
	a = m.M
	if he == 0 {
		G = x
		H = a0
		goto G
	}
	goto bN
bu:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		et = cb
		goto b0
	}
	es = cb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = es
b0:
	hf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= hf {
		goto b1
	}
	eu = 0
	eW = eu
	cg = et
	eX = eu
b2:
	if 1073741823 < cg {
		goto aB
	}
	eY = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eY
	if eY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ + 1
b3:
	av = C
	aw = c
	ax = b
	ay = eW
	az = d
	aA = C
	aB = eX
	aC = f
	goto z
b1:
	a2 = 0
	an = a2
	cc = a2
	L = a2
	ev = a2
b4:
	hg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(hg+cc)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ew + 1
b5:
	if an == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + 1
b6:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eA + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	cd = 595
	ce = 0
	if S != 0 {
		goto b8
	}
	e7 = y
	e8 = f
	e9 = C
	fa = e
	fb = cd
	fc = ce
	fd = L
	fe = f
	goto al
b9:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	eW = y
	cg = hr
	eX = ai
	goto b2
b8:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if ah == 0 {
		a7 = y
		aj = f
		a8 = C
		a9 = e
		ba = cd
		bb = ce
		bc = 0
		bd = L
		be = f
		bf = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	hl = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[6])))
	if T != 0 {
		goto cb
	}
	eP = e
	eQ = ah
	eR = S
cc:
	a7 = y
	aj = f
	a8 = C
	a9 = eP
	ba = cd
	bb = ce
	bc = eQ
	bd = L
	be = f
	bf = eR
	goto j
cd:
	if L == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ho = m.G5
	if ai == ho {
		goto aE
	}
	eU = 0
	hp = m.Env.PyDict_SetItem(m, C, y, ai)
	a = m.M
	if eU <= hp {
		goto aE
	}
	e0 = y
	e1 = f
	e2 = C
	e3 = 597
	e4 = eU
	e5 = ai
	e6 = f
	goto am
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eG + 1
ce:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[7])))
	ai = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), T)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	if ai != 0 {
		goto cd
	}
	cf = 0
	eP = cf
	eQ = cf
	eR = cf
	goto cc
aE:
	eV = ev + 1
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eV < hq {
		an = y
		cc = cc + 4
		L = ai
		ev = eV
		goto b4
	}
	goto b9
bi:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD <= 1073741823 {
		goto cf
	}
	N = c
	O = b
	P = d
	Q = c
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
	N = c
	O = b
	P = d
	Q = d
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
	N = c
	O = b
	P = d
	Q = c
	goto b
}
func Fn1787(m *base.Module) int32 {
	a := m.M
	var bC, b, ar, c, A, bD, bE, bF, bG, bH, as, B, bI, bJ, bK, bL int32
	var bM, at, C, bN, bO, bP, bQ, bR, au, j, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, av, D, b0, b1, b2, b3, b4, aw, E, b5, b6, b7, b8, b9 int32
	var ax, d, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, ay int32
	var F, cn, co, cp, cq, cr, az, G, cs, ct, cu, cv, cw, aA, H, cx int32
	var cy, cz, cA, cB, aB, I, cC, cD, cE, cF, cG, aC, J, cH, cI, cJ int32
	var cK, cL, aD, K, cM, cN, cO, cP, cQ, aE, L, cR, cS, cT, cU, cV int32
	var aF, N, cW, cX, cY, cZ, c0, aG, O, c1, c2, c3, c4, c5, aH, k int32
	var c6, c7, c8, c9, da, db, dc, dd, aI, r, de, df, dg, dh, di, dj int32
	var aJ, u, dk, dl, dm, dn, do, aK, v, dp, dq, dr, ds, dt, du, aL int32
	var f, dv, dw, dx, dy, dz, dA, dB, dC, dD, aM, P, dE, dF, dG, dH int32
	var dI, aN, Q, dJ, dK, dL, dM, dN, aO, R, dO, dP, dQ, dR, dS, aP int32
	var S, dT, dU, dV, dW, dX, aQ, T, dY, dZ, d0, d1, d2, aR, U, d3 int32
	var d4, d5, d6, d7, aS, V, d8, d9, ea, eb, ec, aT, W, ed, ee, ef int32
	var eg, eh, aU, X, ei, ej, ek, el, em, aV, Y, en, eo, ep, eq, er int32
	var aW, l, es, et, eu, ev, ew, ex, ey, ez, aX, s, eA, eB, eC, eD int32
	var eE, eF, eG, aY, Z, eH, eI, eJ, eK, eL, aZ, aa, eM, eN, eO, eP int32
	var eQ, a0, ab, eR, eS, eT, eU, eV, a1, ac, eW, eX, eY, eZ, e0, a2 int32
	var ad, e1, e2, e3, e4, e5, a3, ae, e6, e7, e8, e9, fa, a4, af, fb int32
	var fc, fd, fe, ff, a5, ag, fg, fh, fi, fj, fk, a6, ah, fl, fm, fn int32
	var fo, fp, a7, ai, fq, fr, fs, ft, fu, a8, aj, fv, fw, fx, fy, fz int32
	var a9, ak, fA, fB, fC, fD, fE, ba, al, fF, fG, fH, fI, fJ, bb, g int32
	var fK, fL, fM, bc, fN, fO, fP, fQ, fR, bd, e, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, be, n, f2, f3, f4, f5, f6, f7, f8, f9, bf int32
	var o, ga, gb, gc, gd, ge, gf, gg, gh, bg, p, gi, gj, gk, gl, gm int32
	var gn, gp, gq, bh, w, gr, gs, gt, gu, gv, gw, bi, x, gx, bj, gy int32
	var gz, gA, gB, bk, y, gC, bl, gD, gE, gF, gG, bm, am, gH, gI, gJ int32
	var gK, gL, bn, an, gM, gN, gO, gP, gQ, bo, z, gR, gS, gT, gU, gV int32
	var gW, bp, h, gX, gY, gZ, g0, bq, g1, g2, g3, g4, br, i, g5, g6 int32
	var g7, g8, bs, g9, ha, hb, hc, bt, q, hd, he, hf, hg, hh, hi, hj int32
	var hk, bu, t, hl, hm, bv, hn, ho, hp, hq, bw, bx, by, ap, bz, aq int32
	var bA, bB, ao int32
	var hr, hs int64
	bC = m.G0
	b = bC - 304
	m.G0 = b
	ar = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ao = ar
		goto b
	}
	A = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[11])))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	as = Fn1807(m, b+252, b+256, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13]))) = as
	if as == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	at = Fn1807(m, b+248, b+256, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	au = Fn1807(m, b+244, b+256, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	av = Fn1807(m, b+240, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[10])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	aw = Fn1807(m, b+236, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33]))) = aw
	if aw == 0 {
		goto a
	}
	E = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	ax = Fn1807(m, b+232, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))) = ax
	if ax == 0 {
		goto a
	}
	d = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	ay = Fn1807(m, b+228, b+256, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = ay
	if ay == 0 {
		goto a
	}
	F = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	az = Fn1807(m, b+224, b+256, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54]))) = az
	if az == 0 {
		goto a
	}
	G = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[10])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	aA = Fn1807(m, b+220, b+256, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58]))) = aA
	if aA == 0 {
		goto a
	}
	H = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	aB = Fn1807(m, b+216, b+256, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62]))) = aB
	if aB == 0 {
		goto a
	}
	I = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	aC = Fn1807(m, b+212, b+256, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66]))) = aC
	if aC == 0 {
		goto a
	}
	J = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	aD = Fn1807(m, b+208, b+256, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	cP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	aE = Fn1807(m, b+204, b+256, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[76])))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	aF = Fn1807(m, b+200, b+256, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[78]))) = aF
	if aF == 0 {
		goto a
	}
	N = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	aG = Fn1807(m, b+196, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[82]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[10])))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[84])))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[85])))
	aH = Fn1807(m, b+192, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[86]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	aI = Fn1807(m, b+188, b+256, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = de
	hr = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hr
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	di = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	aJ = Fn1807(m, b+184, b+256, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dk
	hs = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hs
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	do = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	aK = Fn1807(m, b+180, b+256, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = aK
	if aK == 0 {
		goto a
	}
	v = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	du = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	aL = Fn1807(m, b+176, b+256, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = aL
	if aL == 0 {
		goto a
	}
	f = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	aM = Fn1807(m, b+172, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = aM
	if aM == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[10])))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[115])))
	aN = Fn1807(m, b+168, b+256, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	aO = Fn1807(m, b+164, b+256, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[120]))) = aO
	if aO == 0 {
		goto a
	}
	R = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[10])))
	dR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[122])))
	dS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[119])))
	aP = Fn1807(m, b+160, b+256, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123]))) = aP
	if aP == 0 {
		goto a
	}
	S = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	dW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	dX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	aQ = Fn1807(m, b+156, b+256, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[130])))
	aR = Fn1807(m, b+152, b+256, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	aS = Fn1807(m, b+148, b+256, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[10])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[137])))
	ec = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	aT = Fn1807(m, b+144, b+256, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	eg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[141])))
	eh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[142])))
	aU = Fn1807(m, b+140, b+256, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[143]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[10])))
	el = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[146])))
	aV = Fn1807(m, b+136, b+256, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[147]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[10])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	aW = Fn1807(m, b+132, b+256, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	aX = Fn1807(m, b+128, b+256, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	aY = Fn1807(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160]))) = aY
	if aY == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[10])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[162])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[163])))
	aZ = Fn1807(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[164]))) = aZ
	if aZ == 0 {
		goto a
	}
	aa = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[166])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[167])))
	a0 = Fn1807(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[168]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	eU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[170])))
	eV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[171])))
	a1 = Fn1807(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[172]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[174])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[171])))
	a2 = Fn1807(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[177])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[178])))
	a3 = Fn1807(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[179]))) = a3
	if a3 == 0 {
		goto a
	}
	ae = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[10])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[181])))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	a4 = Fn1807(m, b+100, b+256, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[182]))) = a4
	if a4 == 0 {
		goto a
	}
	af = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	fe = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[184])))
	ff = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[185])))
	a5 = Fn1807(m, b+96, b+256, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[186]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[10])))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[185])))
	a6 = Fn1807(m, b+92, b+256, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189]))) = a6
	if a6 == 0 {
		goto a
	}
	ah = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	fo = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[191])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[192])))
	a7 = Fn1807(m, b+88, b+256, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[193]))) = a7
	if a7 == 0 {
		goto a
	}
	ai = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[10])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[195])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[196])))
	a8 = Fn1807(m, b+84, b+256, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[197]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[10])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[199])))
	fz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[200])))
	a9 = Fn1807(m, b+80, b+256, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[201]))) = a9
	if a9 == 0 {
		goto a
	}
	ak = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[203])))
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[204])))
	ba = Fn1807(m, b+76, b+256, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[205]))) = ba
	if ba == 0 {
		goto a
	}
	al = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	fI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[207])))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[208])))
	bb = Fn1807(m, b+72, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[209]))) = bb
	if bb == 0 {
		goto a
	}
	g = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fM
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bc
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	bd = Fn1807(m, b+68, b+256, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215]))) = bd
	if bd == 0 {
		goto a
	}
	e = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	be = Fn1807(m, b+64, b+256, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	bf = Fn1807(m, b+60, b+256, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224]))) = bf
	if bf == 0 {
		goto a
	}
	o = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	gg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	gh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	bg = Fn1807(m, b+56, b+256, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229]))) = bg
	if bg == 0 {
		goto a
	}
	p = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[233])))
	bh = Fn1807(m, b+52, b+256, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234]))) = bh
	if bh == 0 {
		goto a
	}
	w = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[237])))
	bi = Fn1807(m, b+48, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[238]))) = bi
	if bi == 0 {
		goto a
	}
	x = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[240])))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[241])))
	bk = Fn1807(m, b+44, b+256, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[242]))) = bk
	if bk == 0 {
		goto a
	}
	y = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gC
	bl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bl
	gD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[244])))
	gG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[245])))
	bm = Fn1807(m, b+40, b+256, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[246]))) = bm
	if bm == 0 {
		goto a
	}
	am = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[10])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[248])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[249])))
	bn = Fn1807(m, b+36, b+256, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[250]))) = bn
	if bn == 0 {
		goto a
	}
	an = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[10])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[252])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[253])))
	bo = Fn1807(m, b+32, b+256, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[254]))) = bo
	if bo == 0 {
		goto a
	}
	z = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	gV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[257])))
	gW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[258])))
	bp = Fn1807(m, b+28, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259]))) = bp
	if bp == 0 {
		goto a
	}
	h = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g0
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	br = Fn1807(m, b+24, b+256, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266]))) = br
	if br == 0 {
		goto a
	}
	i = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g8
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bs
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	bt = Fn1807(m, b+20, b+256, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273]))) = bt
	if bt == 0 {
		goto a
	}
	q = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	bu = Fn1807(m, b+16, b+256, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281]))) = bu
	if bu == 0 {
		goto a
	}
	t = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hm
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	hn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	hp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	hq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	bw = Fn1807(m, b+12, b+256, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285]))) = bw
	if bw == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		ao = 0
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	ap = 0
	if by == ap {
		bB = ap
		goto c
	}
	ao = ap
b:
	m.G0 = b + 304
	return ao
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bB
	goto b
a:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		ao = ar
		goto b
	}
	aq = -1
	bA = bz + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		ao = aq
		goto b
	}
	bB = aq
	goto c
}
func Fn2422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e5, b, j, ay, bT, e6, e7, e8, e9, bU, fa, bV, fb, fc, t, bW int32
	var bX, a9, bY, fd, fe, ba, c, bZ, bb, b0, b1, b2, b3, ff, b4, b5 int32
	var bc, b6, b7, ag, fg, b8, fh, fi, fj, fk, J, b9, fl, ah, bd, ca int32
	var be, cb, cc, cd, ce, ai, cf, bf, bg, bh, fm, fn, bi, cg, fo, bj int32
	var ch, fp, ci, cj, z, fq, fr, fs, ft, fu, az, ck, cl, fv, fw, fx int32
	var cm, fy, fz, cn, fA, fB, fC, fD, fE, co, fF, fG, fH, fI, A, fJ int32
	var fK, fL, fM, fN, aA, cp, cq, B, cr, fO, fP, bk, aj, cs, ct, aB int32
	var K, C, fQ, fR, cu, D, cv, fS, fT, fU, cw, fV, cx, fW, fX, cy int32
	var aC, cz, cA, cB, cC, cD, ak, d, E, cE, fY, fZ, f0, f1, cF, f2 int32
	var f3, f4, al, bl, cG, bm, cH, cI, cJ, cK, am, cL, bn, bo, bp, f5 int32
	var f6, bq, cM, f7, f8, br, f9, ga, an, cN, aD, cO, F, cP, gb, gc int32
	var gd, cQ, ge, cR, cS, gf, gg, cT, aE, cU, cV, cW, cX, bs, aF, cY int32
	var gh, gi, gj, gk, cZ, gl, c0, gm, gn, G, c1, gp, bt, gq, ao, c2 int32
	var c3, gr, gs, gt, c4, L, c5, x, c6, c7, c8, c9, gu, gv, gw, gx int32
	var da, db, dc, dd, de, df, dg, gy, gz, gA, gB, gC, N, O, dh, gD int32
	var gE, gF, di, dj, gG, gH, aG, dk, dl, dm, dn, aH, do, gI, gJ, gK int32
	var gL, dp, gM, dq, gN, gO, H, dr, gP, gQ, X, bu, y, ds, dt, du int32
	var dv, gR, gS, gT, gU, dw, dx, dy, dz, dA, dB, dC, gV, gW, gX, gY int32
	var gZ, P, Q, dD, g0, g1, g2, dE, dF, g3, g4, aI, dG, dH, dI, dJ int32
	var aJ, dK, g5, g6, g7, g8, dL, g9, dM, ha, hb, u, dN, dO, dP, hc int32
	var hd, dQ, aK, dR, bv, dS, dT, dU, dV, dW, dX, aL, aM, p, he, hf int32
	var dY, I, dZ, hg, hh, hi, d0, d1, d2, hj, hk, hl, d3, d4, d5, d6 int32
	var hm, hn, aN, d7, d8, d9, ea, eb, ec, ed, bw, bx, by, bz, bA, bB int32
	var bC, bD, ee, ef, eg, eh, ei, ej, ek, el, em, en, ho, hp, hq, hr int32
	var eo, l, s, v, q, k, r, n, o, hs, ht, hu, hv, ep, eq, er int32
	var es, hw, hx, hy, R, aO, et, hz, hA, hB, hC, eu, hD, ev, hE, hF int32
	var S, ew, bE, hG, ex, ey, ez, eA, aP, eB, hH, hI, hJ, hK, eC, hL int32
	var eD, hM, hN, w, eE, eF, hO, hP, hQ, aQ, eG, bF, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, aR, aS, aT, aU, aV, Y, aW, aX int32
	var eT, eU, bG, bH, bI, bJ, bK, bL, bM, Z, aa, ab, ac, ad, ap, ae int32
	var eV, eW, aY, aZ, a0, a1, a2, a3, aq, ar, as, at, au, av, eX, eY int32
	var e, f, g, h, i, eZ, bN, bO, bP, a4, bQ, hR, a5, a6, bR, a7 int32
	var bS, a8, e0, T, U, V, W, e1, e2, e3, e4, aw, ax int32
	var hS, hT, af float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fU, f0, gd, gj, gA, gF, gK, gX, g2, g7, hi, hl, hr, hy, hB
	_ = hJ
	e5 = m.G0
	b = e5 - 304
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ay != 0 {
		goto ah
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 45245
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, bT+54049, b)
	a = m.M
	bX = 1179
ai:
	a9 = 0
	e = a9
	f = b
	g = bX
	h = a9
	i = a9
a:
	eZ = m.G1
	Fn2794(m, eZ+42933, g, eZ+779)
	a = m.M
	bN = e
	bO = 0
	bP = f
	a4 = h
	bQ = i
aj:
	if a4 == 0 {
		T = bN
		U = bO
		V = bP
		W = bQ
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = bN
	a6 = bO
	bR = hR
	a7 = bP
	bS = a4
	a8 = bQ
ak:
	if 1073741823 < bR {
		T = a5
		U = a6
		V = a7
		W = a8
		goto p
	}
	e0 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e0
	if e0 != 0 {
		T = a5
		U = a6
		V = a7
		W = a8
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	T = a5
	U = a6
	V = a7
	W = a8
p:
	if T == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if W == 0 {
		aw = U
		ax = V
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		aw = U
		ax = V
		goto j
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		aw = U
		ax = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aw = U
	ax = V
j:
	m.G0 = ax + 304
	return aw
al:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = t
	ba = 0
	c = m.Env.PyObject_VectorcallMethod(m, fe, b+272, int32(-2147483646), ba)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto r
	}
	bb = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		b1 = bb
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0
an:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if c != 0 {
		goto ao
	}
	b3 = 0
	e = b3
	f = b
	g = bW
	h = b3
	i = ba
	goto a
ah:
	e9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[287])))
	fa = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bV == 0 {
		goto ap
	}
	fb = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, ay, bU)
	a = m.M
	t = fb
aq:
	bW = 1179
	if t != 0 {
		goto al
	}
	bX = bW
	goto ai
ap:
	fc = m.Env.PyObject_GetAttr(m, ay, bU)
	a = m.M
	t = fc
	goto aq
ao:
	ff = m.G5
	if c != ff {
		goto ar
	}
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		aw = b4
		ax = b
		goto j
	}
	bc = m.G5
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6
	b7 = 0
	a5 = b7
	a6 = bc
	bR = b6
	a7 = b
	bS = bc
	a8 = b7
	goto ak
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fg = m.G34
	if ag != fg {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G34
	if b8 != fh {
		goto at
	}
	hS = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	hT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(hS, hT) == 0 {
		goto f
	}
h:
	eo = 0
	l = eo
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = eo
b:
	hs = m.G9
	if q == hs {
		goto B
	}
	ht = m.G10
	if q == ht {
		goto B
	}
	hu = m.G5
	if q != hu {
		goto au
	}
B:
	hv = m.G9
	eq = base.B2i32(q == hv)
av:
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if er != 0 {
		goto ax
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = es + 43287
	hw = m.G16
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, es+54049, k+96)
	a = m.M
ay:
	e = l
	f = k
	g = 1213
	h = n
	i = o
	goto a
s:
	eX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eX {
		e = aq
		f = ar
		g = as
		h = at
		i = au
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eY
	if eY != 0 {
		e = aq
		f = ar
		g = as
		h = at
		i = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aq
	f = ar
	g = as
	h = at
	i = au
	goto a
t:
	if a3 == 0 {
		e = aY
		f = aZ
		g = a0
		h = a1
		i = a2
		goto a
	}
	aq = aY
	ar = aZ
	as = a0
	at = a1
	au = a2
	av = a3
	goto s
u:
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	if ae != 0 {
		aq = Z
		ar = aa
		as = ab
		at = ac
		au = ad
		av = ae
		goto s
	}
	e = Z
	f = aa
	g = ab
	h = ac
	i = ad
	goto a
C:
	if bL == 0 {
		aY = bG
		aZ = bH
		a0 = bI
		a1 = bJ
		a2 = bK
		a3 = bM
		goto t
	}
	Z = bG
	aa = bH
	ab = bI
	ac = bJ
	ad = bK
	ap = bL
	ae = bM
	goto u
k:
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	bG = aR
	bH = aS
	bI = aT
	bJ = aU
	bK = aW
	bL = aV
	bM = aX
	goto C
f:
	C = 0
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[288])))
	cu = Fn3025(m, c, fR)
	a = m.M
	if C <= cu {
		goto az
	}
	e = 0
	f = b
	g = 1188
	h = c
	i = C
	goto a
d:
	if K != 0 {
		goto h
	}
	goto f
l:
	K = base.B2i32(aB < 1)
	goto d
v:
	cs = 0
	if aj == cs {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = cs
		goto b
	}
	if ah&2 != 0 {
		goto aA
	}
	ct = aj
aB:
	aB = ct
	goto l
w:
	e = 0
	f = b
	g = 1185
	h = c
	i = bk
	goto a
E:
	bk = 0
	goto w
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = fO - fP
	goto v
e:
	cr = 0
	if B < cr {
		bk = cr
		goto w
	}
	K = B
	goto d
g:
	A = m.Env.PyObject_RichCompare(m, l2, c, int32(1))
	a = m.M
	if A == 0 {
		bk = ba
		goto w
	}
	fJ = m.G9
	if A == fJ {
		goto F
	}
	fK = m.G10
	if A == fK {
		goto F
	}
	fL = m.G5
	if A != fL {
		goto aD
	}
F:
	fM = m.G9
	aA = base.B2i32(A == fM)
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		B = aA
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		B = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = aA
	goto e
as:
	fk = m.G12
	if ag != fk {
		goto aF
	}
	J = 0
	if l2 != c {
		goto aG
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = 0
	goto b
at:
	fi = m.G12
	if b8 != fi {
		goto g
	}
	fj = Fn3034(m, l2, c)
	a = m.M
	B = fj
	goto e
aF:
	fv = m.G14
	if ag != fv {
		goto aH
	}
	if l2 == c {
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G14
	if fw != fx {
		goto g
	}
	cm = m.Env.PyUnicode_Compare(m, l2, c)
	a = m.M
	if cm != -1 {
		goto aI
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto E
	}
aI:
	K = base.B2i32(cm < 1)
	goto d
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G12
	if b9 != fl {
		goto aJ
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != bd {
		goto aK
	}
	ai = int32(uint32(ah) >> 3)
aL:
	if ai != 0 {
		goto aM
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = 0
	goto b
aJ:
	fo = m.G34
	if b9 != fo {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 15 < uint32(bj) {
		goto aN
	}
	ch = 0
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if base.F64_ge(af, base.F64_convert_i32_s(fp*(1-bj&3))) == ch {
		goto f
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ch
	goto b
aK:
	ca = 3
	be = ah & ca
	cb = bd & ca
	if !(uint32(be) <= uint32(cb)) {
		aB = -1
		goto l
	}
	if !(uint32(cb) <= uint32(be)) {
		aB = 1
		goto l
	}
	cc = 3
	cd = int32(uint32(ah) >> (uint(cc) % 32))
	ce = (cd - int32(uint32(bd)>>(uint(cc)%32))) * (1 - be)
	if ce != 0 {
		aB = ce
		goto l
	}
	ai = cd
	goto aL
aM:
	if ai == 1 {
		goto aC
	}
	cf = ai<<2 + 8
	bf = l2 + cf
	bg = ai
	bh = c + cf
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(bf)))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = fm - fn
	if uint32(bg) < 2 {
		aj = bi
		goto v
	}
	cg = -4
	if bi == 0 {
		bf = bf + cg
		bg = bg + -1
		bh = bh + cg
		goto aO
	}
	aj = bi
	goto v
aN:
	if uint64(base.I64_reinterpret_f64(af)<<1) < 18437736874454810624 {
		goto aP
	}
	ci = 0
	if base.F64_ge(af, float64(0)) == ci {
		goto f
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ci
	goto b
aP:
	cj = bj & 3
	if base.F64_ge(af, float64(0)) == 0 {
		goto aQ
	}
	if 1 < uint32(cj) {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = 0
		goto b
	}
	if base.F64_lt(af, float64(1.073741824e+09)) != 0 {
		goto f
	}
aR:
	z = m.Env.PyObject_RichCompare(m, l2, c, int32(1))
	a = m.M
	if z == 0 {
		goto E
	}
	fq = m.G9
	if z == fq {
		goto G
	}
	fr = m.G10
	if z == fr {
		goto G
	}
	fs = m.G5
	if z != fs {
		goto aS
	}
G:
	ft = m.G9
	az = base.B2i32(z == ft)
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		B = az
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		B = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = az
	goto e
aQ:
	if cj == 0 {
		goto f
	}
	if base.F64_gt(af, float64(-1.073741824e+09)) != 0 {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = 0
		goto b
	}
	goto aR
aS:
	fu = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	az = fu
	goto aT
aH:
	fz = m.G13
	if ag != fz {
		goto aU
	}
	if l2 == c {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = m.G13
	if cn != fA {
		goto aV
	}
	fB = Fn3035(m, l2, c)
	a = m.M
	K = fB
	goto d
aU:
	fE = m.G36
	if ag != fE {
		goto g
	}
	if l2 == c {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G36
	if co != fF {
		goto aW
	}
	fG = Fn3037(m, l2, c)
	a = m.M
	K = fG
	goto d
aV:
	fC = m.G36
	if cn != fC {
		goto g
	}
	fD = Fn3036(m, l2, c)
	a = m.M
	K = fD
	goto d
aW:
	fH = m.G13
	if co != fH {
		goto g
	}
	fI = Fn3038(m, l2, c)
	a = m.M
	K = fI
	goto d
aD:
	fN = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aA = fN
	goto aE
aA:
	ct = 0 - aj
	goto aB
az:
	if cu == 0 {
		goto aX
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if D != 0 {
		goto aY
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cv + 45245
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, cv+54049, b+256)
	a = m.M
	cB = C
aZ:
	e = 0
	f = b
	g = 1190
	h = c
	i = cB
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = em
	ho = m.G1
	hp = m.G16
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+54049, b+240)
	a = m.M
	aq = ek
	ar = b
	as = el
	at = c
	au = 0
	av = en
	goto s
I:
	e = d
	f = b
	g = 1198
	h = c
	i = ej
	goto a
J:
	e = d
	f = b
	g = ei
	h = c
	i = 0
	goto a
K:
	eh = 0
	aR = d
	aS = b
	aT = ee
	aU = c
	aV = eh
	Y = ef
	aW = eh
	aX = eg
	goto k
L:
	ee = 1199
	ef = G
	eg = 0
	goto K
x:
	l = bw
	s = bx
	v = by
	q = bz
	k = bA
	r = bB
	n = bC
	o = bD
	goto b
M:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	bw = eb
	bx = l1
	by = l2
	bz = l3
	bA = b
	bB = j
	bC = c
	bD = ed
	goto x
aX:
	d = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if d != 0 {
		goto a0
	}
	e = 0
	f = b
	g = 1196
	h = c
	i = C
	goto a
a1:
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	ak = 0
	if cD == ak {
		eb = ak
		ec = aC
		ed = ak
		goto M
	}
	l = ak
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ak
	goto b
aY:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cw + 1
a2:
	fV = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cx == 0 {
		ek = 0
		el = 1190
		em = fV + 66448
		en = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D
	cy = 0
	aC = m.Env.PyObject_VectorcallMethod(m, fX, b+272, int32(-2147483643), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if aC != 0 {
		goto a1
	}
	cB = cy
	goto aZ
a0:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		cE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE + 43226
		fY = m.G16
		fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
		f0 = m.Env.PyErr_Format(m, fZ, cE+54049, b+16)
		a = m.M
		e = d
		f = b
		g = 1197
		h = c
		i = C
		goto a
	}
	f1 = m.G5
	if E == f1 {
		goto O
	}
	if d == E {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G34
	if cF != f2 {
		goto a3
	}
	f3 = Fn3034(m, d, E)
	a = m.M
	br = f3
a4:
	if 0 <= br {
		cO = br
		goto P
	}
	ei = 1197
	goto J
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	d6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = I
	aN = m.Env.PyObject_VectorcallMethod(m, hn, b+272, int32(-2147483643), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto Q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if aN != 0 {
		goto a6
	}
	e = d
	f = b
	g = 1209
	h = c
	i = p
	goto a
R:
	Z = d
	aa = b
	ab = d3
	ac = c
	ad = d4
	ap = d5
	ae = 0
	goto u
c:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[288])))
	dY = Fn3028(m, l2, hf)
	a = m.M
	if 0 <= dY {
		goto a7
	}
	e = d
	f = b
	g = 1208
	h = c
	i = p
	goto a
n:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	p = aL
	goto c
a8:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aF != 0 {
		goto a9
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY + 45245
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cY+54049, b+32)
	a = m.M
	e = d
	f = b
	g = 1199
	h = c
	i = C
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if F != 0 {
		goto ba
	}
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cP + 45245
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, cP+54049, b+224)
	a = m.M
	ej = C
	goto I
P:
	if cO == 0 {
		goto a8
	}
	goto m
o:
	cO = base.B2i32(aD < 1)
	goto P
y:
	if an == 0 {
		goto m
	}
	if al&2 != 0 {
		goto bb
	}
	cN = an
bc:
	aD = cN
	goto o
bd:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(E)+12))
	an = f9 - ga
	goto y
O:
	f7 = m.Env.PyObject_RichCompare(m, d, E, int32(1))
	a = m.M
	f8 = Fn2917(m, f7)
	a = m.M
	br = f8
	goto a4
a3:
	f4 = m.G12
	if cF != f4 {
		goto O
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if al != bl {
		goto be
	}
	am = int32(uint32(al) >> 3)
bf:
	if am == 0 {
		goto m
	}
	if am == 1 {
		goto bd
	}
	cL = am<<2 + 8
	bn = am
	bo = d + cL
	bp = E + cL
bg:
	f5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = f5 - f6
	if uint32(bn) < 2 {
		an = bq
		goto y
	}
	cM = -4
	if bq == 0 {
		bn = bn + -1
		bo = bo + cM
		bp = bp + cM
		goto bg
	}
	an = bq
	goto y
be:
	cG = 3
	bm = al & cG
	cH = bl & cG
	if !(uint32(bm) <= uint32(cH)) {
		aD = -1
		goto o
	}
	if !(uint32(cH) <= uint32(bm)) {
		aD = 1
		goto o
	}
	cI = 3
	cJ = int32(uint32(al) >> (uint(cI) % 32))
	cK = (cJ - int32(uint32(bl)>>(uint(cI)%32))) * (1 - bm)
	if cK != 0 {
		aD = cK
		goto o
	}
	am = cJ
	goto bf
bb:
	cN = 0 - an
	goto bc
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ + 1
bh:
	ge = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cR == 0 {
		ek = d
		el = 1198
		em = ge + 498
		en = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	cS = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = F
	cT = 0
	aE = m.Env.PyObject_VectorcallMethod(m, gg, b+272, int32(-2147483643), cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto S
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if aE == 0 {
		ej = cT
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(cW <= 1073741823) {
		p = 0
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	bs = 0
	if cX == bs {
		aL = bs
		aM = aE
		goto n
	}
	p = bs
	goto c
a9:
	gk = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[290])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if c0 == 0 {
		goto bi
	}
	gm = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, aF, cZ)
	a = m.M
	G = gm
bj:
	if G != 0 {
		goto bk
	}
	e = d
	f = b
	g = 1199
	h = c
	i = C
	goto a
bi:
	gn = m.Env.PyObject_GetAttr(m, aF, cZ)
	a = m.M
	G = gn
	goto bj
bk:
	c1 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[291])))
	bt = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[292])))
	gq = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bt, gq)
	a = m.M
	if ao == 0 {
		goto bl
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		L = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2 + 1
	L = ao
T:
	c5 = 0
	x = Fn3024(m, G, L, c5)
	a = m.M
	if x != 0 {
		goto bm
	}
	aR = d
	aS = b
	aT = 1199
	aU = c
	aV = c5
	Y = G
	aW = 0
	aX = L
	goto k
bl:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bn
	}
	gr = m.G18
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, c3, gs)
	a = m.M
	if gt == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c4 = Fn2797(m, bt)
	a = m.M
	if c4 == 0 {
		goto L
	}
	L = c4
	goto T
bm:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	gu = m.G9
	if x == gu {
		goto W
	}
	gv = m.G10
	if x == gv {
		goto W
	}
	gw = m.G5
	if x != gw {
		goto bo
	}
W:
	gx = m.G9
	dc = base.B2i32(x == gx)
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if dc == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if df != 0 {
		goto br
	}
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dg + 498
	gy = m.G16
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dg+54049, b+192)
	a = m.M
bs:
	e = d
	f = b
	g = 1200
	h = c
	i = 0
	goto a
bo:
	da = 0
	db = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if da <= db {
		dc = db
		goto bp
	}
	bG = d
	bH = b
	bI = 1199
	bJ = c
	bK = 0
	bL = x
	bM = da
	goto C
bq:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aH != 0 {
		goto bt
	}
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 45245
	gI = m.G16
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, do+54049, b+48)
	a = m.M
bu:
	e = d
	f = b
	g = 1202
	h = c
	i = 0
	goto a
bv:
	O = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if O != 0 {
		goto bw
	}
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh + 45245
	gD = m.G16
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dh+54049, b+208)
	a = m.M
	e = d
	f = b
	g = 1201
	h = c
	i = N
	goto a
br:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[293])))
	N = m.Env.PyNumber_Add(m, df, gC)
	a = m.M
	if N != 0 {
		goto bv
	}
	goto bs
bw:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = di + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	dj = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
	aG = m.Env.PyObject_VectorcallMethod(m, gH, b+272, int32(-2147483643), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if aG == 0 {
		e = d
		f = b
		g = 1201
		h = c
		i = N
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dm {
		p = N
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dn
	if dn == 0 {
		aL = N
		aM = aG
		goto n
	}
	p = N
	goto c
by:
	dr = 1202
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[294])))
	X = Fn2776(m, gQ)
	a = m.M
	if X != 0 {
		goto bz
	}
	d3 = dr
	d4 = 0
	d5 = H
	goto R
bt:
	gL = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[290])))
	gM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dq == 0 {
		goto bA
	}
	gN = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, aH, dp)
	a = m.M
	H = gN
bB:
	if H != 0 {
		goto by
	}
	goto bu
bA:
	gO = m.Env.PyObject_GetAttr(m, aH, dp)
	a = m.M
	H = gO
	goto bB
bz:
	bu = 0
	y = Fn3024(m, H, X, bu)
	a = m.M
	if y == bu {
		Z = d
		aa = b
		ab = dr
		ac = c
		ad = bu
		ap = H
		ae = X
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto aa
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	gR = m.G9
	if y == gR {
		goto ab
	}
	gS = m.G10
	if y == gS {
		goto ab
	}
	gT = m.G5
	if y != gT {
		goto bC
	}
ab:
	gU = m.G9
	dy = base.B2i32(y == gU)
bD:
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if dy == 0 {
		goto bE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dB != 0 {
		goto bF
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC + 498
	gV = m.G16
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dC+54049, b+160)
	a = m.M
bG:
	e = d
	f = b
	g = 1203
	h = c
	i = 0
	goto a
bC:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bD
	}
	ee = 1202
	ef = y
	eg = dw
	goto K
bE:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aJ != 0 {
		goto bH
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dK + 45245
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, dK+54049, b+64)
	a = m.M
	e = d
	f = b
	g = 1206
	h = c
	i = 0
	goto a
bI:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if Q != 0 {
		goto bJ
	}
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dD + 45245
	g0 = m.G16
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, dD+54049, b+176)
	a = m.M
	e = d
	f = b
	g = 1204
	h = c
	i = P
	goto a
bF:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[295])))
	P = m.Env.PyNumber_Add(m, dB, gZ)
	a = m.M
	if P != 0 {
		goto bI
	}
	goto bG
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	dF = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Q
	aI = m.Env.PyObject_VectorcallMethod(m, g4, b+272, int32(-2147483643), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	if aI == 0 {
		e = d
		f = b
		g = 1204
		h = c
		i = P
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		p = P
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ == 0 {
		aL = P
		aM = aI
		goto n
	}
	p = P
	goto c
bH:
	g8 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[296])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dM == 0 {
		goto bL
	}
	ha = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, aJ, dL)
	a = m.M
	u = ha
bM:
	dN = 1206
	if u == 0 {
		ei = dN
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dO + 1
bN:
	dP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = u
	dQ = 0
	aK = m.Env.PyObject_VectorcallMethod(m, hd, b+272, int32(-2147483646), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto z
	}
	bv = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		dT = bv
		goto bO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS
bO:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if aK == 0 {
		e = d
		f = b
		g = dN
		h = c
		i = dQ
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dV <= 1073741823 {
		goto bP
	}
	p = 0
	goto c
bL:
	hb = m.Env.PyObject_GetAttr(m, aJ, dL)
	a = m.M
	u = hb
	goto bM
bP:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW
	dX = 0
	if dW != 0 {
		p = dX
		goto c
	}
	aL = dX
	aM = aK
	goto n
a7:
	if dY == 0 {
		bw = d
		bx = l1
		by = l2
		bz = l3
		bA = b
		bB = j
		bC = c
		bD = p
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if I == 0 {
		dZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 45245
		hg = m.G16
		hh = *(*int32)(unsafe.Add(a, uint32(hg)))
		hi = m.Env.PyErr_Format(m, hh, dZ+54049, b+128)
		a = m.M
		e = d
		f = b
		g = 1209
		h = c
		i = p
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d0 + 1
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if d1 != 0 {
		goto a5
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2 + 66448
	hj = m.G16
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, d2+54049, b+144)
	a = m.M
	d3 = 1209
	d4 = p
	d5 = I
	goto R
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		bw = d
		bx = l1
		by = l2
		bz = l3
		bA = b
		bB = j
		bC = c
		bD = p
		goto x
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		l = d
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = p
		goto b
	}
	eb = d
	ec = aN
	ed = p
	goto M
au:
	ep = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= ep {
		eq = ep
		goto av
	}
	e = l
	f = k
	g = 1212
	h = n
	i = o
	goto a
ae:
	aR = l
	aS = k
	aT = eR
	aU = n
	aV = 0
	Y = R
	aW = o
	aX = eS
	goto k
i:
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		eQ = eN
		goto bR
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO + 1
	eQ = eP
bR:
	bN = l
	bO = eQ
	bP = k
	a4 = n
	bQ = o
	goto aj
af:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	goto i
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aP != 0 {
		goto bS
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = eB + 45245
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eB+54049, k+80)
	a = m.M
	e = l
	f = k
	g = 1215
	h = n
	i = o
	goto a
bT:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aO != 0 {
		goto bU
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = et + 45245
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, et+54049, k+112)
	a = m.M
	eR = 1213
	eS = 0
	goto ae
ax:
	R = Fn2993(m, v, er)
	a = m.M
	if R != 0 {
		goto bT
	}
	goto ay
bU:
	hC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[287])))
	hD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if ev == 0 {
		goto bV
	}
	hE = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, aO, eu)
	a = m.M
	S = hE
bW:
	ew = 1213
	bE = 0
	if S == bE {
		eR = ew
		eS = bE
		goto ae
	}
	hG = m.Env.PyObject_SetItem(m, S, s, R)
	a = m.M
	if hG < 0 {
		aR = l
		aS = k
		aT = ew
		aU = n
		aV = S
		Y = R
		aW = o
		aX = bE
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA == 0 {
		eM = R
		goto af
	}
	goto i
bV:
	hF = m.Env.PyObject_GetAttr(m, aO, eu)
	a = m.M
	S = hF
	goto bW
bS:
	hK = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[287])))
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eD == 0 {
		goto bX
	}
	hM = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aP, eC)
	a = m.M
	w = hM
bY:
	eE = 1215
	if w != 0 {
		goto bZ
	}
	e = l
	f = k
	g = eE
	h = n
	i = o
	goto a
bX:
	hN = m.Env.PyObject_GetAttr(m, aP, eC)
	a = m.M
	w = hN
	goto bY
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eF + 1
b0:
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = hO
	*(*int32)(unsafe.Add(a, uint32(k)+276)) = s
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(k)+272)) = w
	aQ = m.Env.PyObject_VectorcallMethod(m, hQ, k+272, int32(-2147483645), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto A
	}
	bF = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		eI = bF
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto A
	}
	eI = eH
b1:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aQ == 0 {
		e = l
		f = k
		g = eE
		h = n
		i = o
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto i
	}
	eM = aQ
	goto af
}
func Fn5578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, cC, gc, aX, cD, bH, cE, bI, cF, bJ, gd, ge, bK, cG, bL int32
	var cH, aY, gf, gg, gh, bM, gi, gj, cI, bN, bO, cJ, gk, cK, cL, bP int32
	var Y, Z, gl, gm, gn, gp, cM, P, cN, d, cO, gq, bQ, gr, aj, cP int32
	var cQ, gs, gt, gu, cR, y, gv, gw, bR, bS, cS, cT, cU, cV, cW, ak int32
	var aa, cX, cY, j, cZ, c0, c1, c2, aZ, c3, c4, c5, gx, bT, gy, al int32
	var c6, c7, gz, gA, gB, c8, k, bU, c9, f, bV, da, am, gC, gD, l int32
	var db, dc, dd, de, df, dg, dh, di, gE, gF, dj, dk, dl, a0, dm, gG int32
	var dn, do, gH, bW, a1, a2, a3, dp, a4, n, an, dq, p, q, Q, gI int32
	var gJ, dr, gK, bX, ds, bY, dt, du, bZ, b0, dv, dw, gL, gM, gN, b1 int32
	var dx, dy, dz, dA, dB, dC, gO, gP, ao, ap, dD, dE, b2, b3, dF, dG int32
	var R, B, a5, a6, dH, c, dI, dJ, dK, dL, dM, dN, a7, gQ, gR, gS int32
	var gT, dO, dP, dQ, dR, gU, dS, gV, dT, gW, gX, r, b4, gY, gZ, g0 int32
	var g1, dU, dV, dW, dX, dY, g2, dZ, g3, d0, g4, g5, s, d1, d2, g6 int32
	var g7, d3, v, d4, b5, d5, d6, d7, g8, g9, ha, hb, d8, d9, ea, eb int32
	var ec, ed, b6, ee, ef, eg, ab, eh, b7, ei, ej, ek, el, hc, w, em int32
	var hd, en, he, eo, hf, hg, g, a8, a9, ep, b8, hh, eq, er, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ba, ht, b9, bb, es, t, hu int32
	var hv, hw, u, et, ca, hx, eu, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, bc, z, ev, ew, hJ, hK, hL, cb, cc, cd, ce, ex, ac, ey int32
	var ez, eA, eB, eC, eD, hM, S, eE, hN, hO, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, aq, e, eP, eQ, hP, hQ, eR, eS, bd, eT, hR, eU int32
	var cf, eV, eW, ar, hS, hT, hU, hV, cg, eX, eY, hW, hX, hY, be, eZ int32
	var ch, e0, e1, ci, e2, as, at, e3, e4, o, e5, e6, hZ, cj, C, au int32
	var e7, h0, h1, e8, e9, fa, fb, fc, h, i, fd, fe, ff, fg, h2, h3 int32
	var fh, fi, fj, av, h4, h5, fk, fl, ck, bf, A, fm, h6, cl, h7, cm int32
	var fn, fo, bg, fp, fq, fr, fs, ft, fu, cn, h8, fv, fw, h9, ia, ib int32
	var bh, fx, co, cp, cq, bi, bj, bk, bl, ad, ae, af, ag, ah, ai, fy int32
	var fz, bm, bn, T, bo, bp, fA, fB, fC, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, fD, aw, ax, ay, az, aA, aB, aC, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, aD, aE, aF, aG, aH, aI, aJ, bA, aK, aL, aM, fE int32
	var fF, fG, fH, D, E, F, G, H, I, J, K, L, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, U, V, W, cA, fU, aN, aO, aP int32
	var bB, fV, cB, aQ, aR, aS, aT, fW, fX, X, x, N, O, fY, fZ, f0 int32
	var f1, bC, f2, f3, bD, f4, f5, aU, bE, ic, id, ie, bF, f6, f7, bG int32
	var f8, f9, ga, aV, aW int32
	var ig int64
	_, _, _, _, _ = gh, hV, hY, ib, ie
	gb = m.G0
	b = gb - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cC = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gc
	ig = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ig
	if l3 == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto c
	}
	if aX == 0 {
		goto M
	}
	cD = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 15882
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 20997
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aY+99579, b+48)
	a = m.M
d:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
m:
	ga = m.G1
	Fn5423(m, ga+15853, 155, ga+1681)
	a = m.M
	aV = b
	aW = 0
e:
	m.G0 = aV + 144
	return aW
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF == 0 {
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f6 {
		goto d
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f7
	if f7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE + 15882
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE + 20997
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bE+99579, b+80)
	a = m.M
	goto c
aN:
	aU = Y + 2
	goto b
aO:
	aU = Y + 3
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cN + 1
aP:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cO = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[302])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[303])))
	gr = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bQ, gr)
	a = m.M
	if aj == 0 {
		goto aQ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		y = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
	y = aj
O:
	gv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gw = m.G23
	if gv == gw {
		goto aR
	}
	cW = b + 132
	ak = y
	aa = 0
	cX = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	cY = 0
	j = Fn5418(m, ak, cW, cX, cY)
	a = m.M
	if aa == cY {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	aZ = 0
	if j == aZ {
		fU = aZ
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	c5 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[302])))
	bT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[304])))
	gy = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bT, gy)
	a = m.M
	if al == 0 {
		goto aT
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		k = al
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6 + 1
	k = al
S:
	bU = 157
	c9 = 0
	f = m.Env.PyList_New(m, c9)
	a = m.M
	if f != 0 {
		goto aU
	}
	bV = 0
	de = bV
	df = c9
	dg = bV
	dh = bV
aV:
	aw = de
	ax = 0
	ay = df
	az = dg
	aA = bU
	aB = k
	aC = dh
g:
	cr = aw
	cs = ax
	ct = ay
	cu = az
	cv = aA
	cw = 0
	cx = aB
	cy = aC
T:
	cz = 0
	aD = cz
	aE = cr
	aF = cs
	aG = ct
	aH = cu
	aI = cv
	aJ = cw
	bA = cx
	aK = cy
	aL = cz
	aM = cz
aW:
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
U:
	if aK == 0 {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fG {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fH
	if fH != 0 {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = aD
	E = aE
	F = aF
	G = aG
	H = aH
	I = aI
	J = aJ
	K = aL
	L = aM
h:
	if E == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if J == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if D == 0 {
		goto r
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if K == 0 {
		goto s
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto s
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if L == 0 {
		U = G
		V = H
		W = I
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fS {
		U = G
		V = H
		W = I
		goto a
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fT
	if fT != 0 {
		U = G
		V = H
		W = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	U = G
	V = H
	W = I
a:
	aN = j
	aO = U
	aP = V
	bB = W
t:
	fV = m.G1
	Fn5423(m, fV+15853, bB, fV+1681)
	a = m.M
	cB = 0
	if aO == cB {
		X = aN
		x = b
		N = aP
		O = cB
		goto i
	}
	aQ = aN
	aR = aO
	aS = aP
	aT = cB
V:
	fW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fW {
		X = aQ
		x = b
		N = aS
		O = aT
		goto i
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fX
	if fX != 0 {
		X = aQ
		x = b
		N = aS
		O = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	X = aQ
	x = b
	N = aS
	O = aT
i:
	if N == 0 {
		goto u
	}
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto u
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fZ
	if fZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	f0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f0 {
		goto W
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f1
	if f1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if bC == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+116))
	if bD == 0 {
		aV = x
		aW = O
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f4 {
		aV = x
		aW = O
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f5
	if f5 != 0 {
		aV = x
		aW = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aV = x
	aW = O
	goto e
X:
	cI = (2 - l2) & 3
	if cI == 0 {
		bP = l2
		goto aX
	}
	bN = l2
	bO = b + 112 + l2<<2
	cJ = cI
aY:
	gk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if gk == 0 {
		aU = bN
		goto b
	}
	cK = bN + 1
	cL = cJ + -1
	if cL != 0 {
		bN = cK
		bO = bO + 4
		cJ = cL
		goto aY
	}
	bP = cK
aX:
	if uint32(l2+1) < 3 {
		goto f
	}
	Y = bP
	Z = b + 112 + bP<<2
aZ:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gl == 0 {
		aU = Y
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if gm != 0 {
		goto a0
	}
	aU = Y + 1
	goto b
aK:
	bM = 0
	gi = m.G1
	gj = Fn5541(m, l3, cD, b+128, bM, b+112, l2, aX, gi+15882, bM)
	a = m.M
	if gj < bM {
		goto c
	}
	goto X
M:
	if l2 != 2 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	goto f
N:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cF + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = 0
	gd = m.G1
	ge = Fn5541(m, l3, cD, b+128, bJ, b+112, l2, aX, gd+15882, bJ)
	a = m.M
	if ge < bJ {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto X
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cE {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cE + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	goto N
a0:
	gn = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if gn == 0 {
		goto aN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if gp == 0 {
		goto aO
	}
	cM = Y + 4
	if cM != 2 {
		Y = cM
		Z = Z + 16
		goto aZ
	}
	goto f
Q:
	aN = P
	aO = 0
	aP = fU
	bB = 156
	goto t
Y:
	fU = 0
	goto Q
aQ:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto a5
	}
	gs = m.G18
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cQ, gt)
	a = m.M
	if gu == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cR = Fn5426(m, bQ)
	a = m.M
	if cR == 0 {
		goto Y
	}
	y = cR
	goto O
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + 1
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cT + 1
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cW = b + 128
	ak = bR
	aa = bS
	cX = 2
	goto aS
w:
	aN = j
	aO = 0
	aP = cA
	bB = 157
	goto t
aT:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto a8
	}
	gz = m.G18
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, c7, gA)
	a = m.M
	if gB == 0 {
		cA = aZ
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	c8 = Fn5426(m, bT)
	a = m.M
	if c8 == 0 {
		cA = aZ
		goto w
	}
	k = c8
	goto S
a9:
	di = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gE = m.G31
	if di == gE {
		goto ba
	}
	gF = m.G32
	if di != gF {
		goto bb
	}
ba:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if dj <= 1073741823 {
		goto bc
	}
	a4 = 0
	n = l
	an = 0
x:
	dq = 0
	p = dq
	q = dq
	Q = a4
bd:
	if an != 0 {
		goto be
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gJ = m.G31
	dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gI != gJ {
		goto bf
	}
	if dr <= Q {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gK+Q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ds < 1073741824 {
		du = ds
		bZ = bX
		goto aa
	}
	b0 = bX
ab:
	e = b0
	eP = Q + 1
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hP = m.G32
	if eQ == hP {
		goto bh
	}
	hQ = m.G31
	if eQ != hQ {
		goto bi
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eR != 2 {
		ar = eR
		goto ac
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eT {
		eU = eS
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eU = hR
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if eV <= 1073741823 {
		e1 = bd
		ci = cf
		e2 = eV
		goto ad
	}
	as = bd
	at = cf
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		h = as
		i = at
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 == 0 {
		fa = as
		fb = e
		fc = at
		goto af
	}
	h = as
	i = at
k:
	if p == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ff {
		goto z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fg
	if fg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G14
	if h2 != h3 {
		goto bk
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fh {
		av = h
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fh + 1
	av = h
ag:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h5 = m.G14
	if h4 != h5 {
		goto bl
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		bf = i
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fk + 1
	bf = i
ah:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto bm
	}
	fm = 0
	ad = fm
	ae = av
	af = i
	ag = h
	ah = bf
	ai = fm
A:
	fy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fy {
		bm = ad
		bn = ae
		T = af
		bo = ah
		bp = ai
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fz
	if fz != 0 {
		bm = ad
		bn = ae
		T = af
		bo = ah
		bp = ai
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	bm = ad
	bn = ae
	T = af
	bo = ah
	bp = ai
B:
	fA = 0
	if T == fA {
		goto C
	}
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fB {
		goto C
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fC
	if fC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bq = bm
	br = f
	bs = bn
	bt = 0
	bu = fA
	bv = 157
	bw = n
	bx = k
	by = bo
	bz = bp
ai:
	fD = 0
	if bx == fD {
		D = bq
		E = br
		F = bs
		G = bt
		H = bu
		I = bv
		J = bw
		K = by
		L = bz
		goto h
	}
	aD = bq
	aE = br
	aF = bs
	aG = bt
	aH = bu
	aI = bv
	aJ = bw
	bA = bx
	aK = fD
	aL = by
	aM = bz
	goto aW
aU:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = da + 1
bn:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	l = m.Env.PyObject_VectorcallMethod(m, gD, b+128, int32(-2147483647), am)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if l != 0 {
		goto a9
	}
	dd = 0
	de = f
	df = am
	dg = dd
	dh = dd
	goto aV
ak:
	if 1073741823 < bW {
		a4 = a1
		n = a2
		an = a3
		goto x
	}
	dp = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		a4 = a1
		n = a2
		an = a3
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a4 = a1
	n = a2
	an = a3
	goto x
bb:
	a0 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a0 != 0 {
		goto bo
	}
	dm = 0
	aw = f
	ax = l
	ay = am
	az = dm
	aA = bU
	aB = k
	aC = dm
	goto g
bc:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	dl = 0
	bW = dk
	a1 = dl
	a2 = l
	a3 = dl
	goto ak
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gG)+112))
	if dn == 0 {
		do = 0
		cr = f
		cs = l
		ct = am
		cu = do
		cv = bU
		cw = a0
		cx = k
		cy = do
		goto T
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = gH
	a1 = -1
	a2 = a0
	a3 = dn
	goto ak
D:
	if p == 0 {
		bm = bi
		bn = bj
		T = q
		bo = bk
		bp = bl
		goto B
	}
	ad = bi
	ae = bj
	af = q
	ag = p
	ah = bk
	ai = bl
	goto A
E:
	bi = co
	bj = 0
	bk = cp
	bl = cq
	goto D
l:
	fx = 0
	bi = fx
	bj = e
	bk = bh
	bl = fx
	goto D
al:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto am
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fu
	if fu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	cn = 0
	h8 = Fn5550(m)
	a = m.M
	if h8 == cn {
		goto bp
	}
	co = C
	cp = cn
	cq = 0
	goto E
an:
	fr = 0
	ad = fp
	ae = fq
	af = i
	ag = h
	ah = fr
	ai = fr
	goto A
bq:
	fp = A
	fq = 0
	goto an
j:
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if p == 0 {
		goto F
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if q == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gP = m.G23
	if gO == gP {
		goto br
	}
	R = k
	B = 0
	a5 = -2147483647
	a6 = b + 132
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	dH = 0
	c = Fn5418(m, R, a6, a5, dH)
	a = m.M
	if B == dH {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto ap
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	a7 = 0
	if c == a7 {
		cA = a7
		goto w
	}
	gQ = m.G9
	if c == gQ {
		goto ar
	}
	gR = m.G10
	if c == gR {
		goto ar
	}
	gS = m.G5
	if c != gS {
		goto bs
	}
ar:
	gT = m.G9
	dP = base.B2i32(c == gT)
bt:
	if dP != 0 {
		goto bu
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + 1
bv:
	if c != 0 {
		aQ = j
		aR = c
		aS = dQ
		aT = d
		goto V
	}
	X = j
	x = b
	N = dQ
	O = d
	goto i
be:
	dv = m.T0[an].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if dv != 0 {
		e = dv
		eP = Q
		goto bg
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto j
	}
	gL = m.G27
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = Fn5458(m, dw, gM)
	a = m.M
	if gN != 0 {
		goto bw
	}
	b1 = 0
	co = b1
	cp = b1
	cq = b1
	goto E
aa:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = du + 1
	b0 = bZ
	goto ab
bf:
	if dr <= Q {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n+16+Q<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dt {
		b0 = bY
		goto ab
	}
	du = dt
	bZ = bY
	goto aa
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
br:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD + 1
bx:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE + 1
by:
	b2 = 2
	b3 = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		R = ao
		B = ap
		a5 = b2
		a6 = b3
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		R = ao
		B = ap
		a5 = b2
		a6 = b3
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	R = ao
	B = ap
	a5 = b2
	a6 = b3
	goto H
bs:
	dO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dO {
		dP = dO
		goto bt
	}
	aN = j
	aO = c
	aP = 0
	bB = 158
	goto t
bu:
	gU = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[306])))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dT == 0 {
		goto bz
	}
	gW = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, d, dS)
	a = m.M
	r = gW
bA:
	b4 = 160
	if r == 0 {
		U = c
		V = a7
		W = b4
		goto a
	}
	gY = m.G9
	if r == gY {
		goto as
	}
	gZ = m.G10
	if r == gZ {
		goto as
	}
	g0 = m.G5
	if r != g0 {
		goto bB
	}
as:
	g1 = m.G9
	dW = base.B2i32(r == g1)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto at
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	if dW == 0 {
		goto au
	}
	g2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[306])))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if d0 == 0 {
		goto bD
	}
	g4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	s = g4
bE:
	if s == 0 {
		U = c
		V = a7
		W = b4
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d1 + 1
bF:
	d2 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	d3 = 0
	v = m.Env.PyObject_VectorcallMethod(m, g7, b+128, int32(-2147483646), d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto J
	}
	b5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		d6 = b5
		goto bG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5
bG:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if v == 0 {
		U = c
		V = d3
		W = b4
		goto a
	}
	g8 = m.G9
	if v == g8 {
		goto av
	}
	g9 = m.G10
	if v == g9 {
		goto av
	}
	ha = m.G5
	if v != ha {
		goto bH
	}
av:
	hb = m.G9
	ea = base.B2i32(v == hb)
bI:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	if ea != 0 {
		goto au
	}
	ed = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[307])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= ee {
		w = b6
		goto ax
	}
	ej = ed + 884176
	ek = ee
	el = b6
bJ:
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	hc = *(*int32)(unsafe.Add(a, uint32(ej)))
	w = hc
ax:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bK:
	hd = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[306])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if eo == 0 {
		goto bL
	}
	hf = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	g = hf
bM:
	a8 = 161
	a9 = 0
	if g != 0 {
		goto bN
	}
	ep = 0
	aw = ep
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = ep
	goto g
bz:
	gX = m.Env.PyObject_GetAttr(m, d, dS)
	a = m.M
	r = gX
	goto bA
au:
	eh = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[309])))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		w = b7
		goto ax
	}
	ej = eh + 884128
	ek = ei
	el = b7
	goto bJ
ay:
	ab = 0
	bq = ab
	br = ab
	bs = ab
	bt = c
	bu = ab
	bv = 160
	bw = ab
	bx = ef
	by = eg
	bz = ab
	goto ai
bB:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dV < dU {
		ef = r
		eg = dU
		goto ay
	}
	dW = dV
	goto bC
bD:
	g5 = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	s = g5
	goto bE
bH:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if d9 < d8 {
		ef = v
		eg = d8
		goto ay
	}
	ea = d9
	goto bI
bL:
	hg = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	g = hg
	goto bM
bN:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hh = m.G14
	if b8 != hh {
		goto bO
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if eq <= 1073741823 {
		goto bP
	}
	t = g
K:
	hu = m.G5
	if w != hu {
		u = w
		goto bQ
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[310])))
	u = hw
bQ:
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < et {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = et + 1
bR:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = m.G14
	if ca != hx {
		goto bS
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		z = c
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eu + 1
	z = c
az:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	ev = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	ew = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	hJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cb = 25
	cc = 31
	cd = 2
	ce = 7
	ex = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ac = Fn5548(m, b+128, 3, hJ+hK+hL, ew<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ew)>>(uint(cd)%32))&ce|(ev<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ev)>>(uint(cd)%32))&ce)|(ex<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ex)>>(uint(cd)%32))&ce))
	a = m.M
	if ac != 0 {
		goto bT
	}
	cr = t
	cs = a9
	ct = c
	cu = w
	cv = a8
	cw = z
	cx = d
	cy = u
	goto T
aA:
	if 1073741823 < b9 {
		t = bb
		goto K
	}
	es = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		t = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = bb
	goto K
bO:
	hi = m.G12
	if b8 != hi {
		goto bU
	}
	hj = m.G12
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ba = hl
aB:
	if ba != 0 {
		goto bV
	}
	aw = 0
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = g
	goto g
bP:
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	b9 = er
	bb = g
	goto aA
bU:
	hm = m.G34
	if b8 == hm {
		hn = m.G34
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ba = hp
		goto aB
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[311])))
	hs = m.Env.PyObject_Format(m, g, hr)
	a = m.M
	ba = hs
	goto aB
bV:
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = ht
	bb = ba
	goto aA
bS:
	hy = m.G12
	if ca != hy {
		goto bW
	}
	hz = m.G12
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+44))
	hB = m.T0[hA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bc = hB
aC:
	if bc != 0 {
		z = bc
		goto az
	}
	aw = t
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = u
	goto g
bW:
	hC = m.G34
	if ca == hC {
		hD = m.G34
		hE = *(*int32)(unsafe.Add(a, uint32(hD)+44))
		hF = m.T0[hE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bc = hF
		goto aC
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[311])))
	hI = m.Env.PyObject_Format(m, c, hH)
	a = m.M
	bc = hI
	goto aC
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hM = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[312])))
	if S != 0 {
		goto bX
	}
	eN = ac
	eO = d
bY:
	aq = 0
	bq = eN
	br = aq
	bs = aq
	bt = c
	bu = w
	bv = 161
	bw = aq
	bx = eO
	by = aq
	bz = aq
	goto ai
bZ:
	aQ = j
	aR = c
	aS = w
	aT = eF
	goto V
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eE + 1
b0:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[313])))
	eF = m.Env.PyObject_VectorcallMethod(m, hO, b+120, int32(-2147483647), S)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	if eF != 0 {
		goto bZ
	}
	eM = 0
	eN = eM
	eO = eM
	goto bY
af:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	h = fa
	i = fc
	goto k
bi:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto b1
	}
	bh = 0
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(ci))) = e2 + 1
	as = e1
	at = ci
	goto ae
b2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eZ + 1
b3:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= e0 {
		as = be
		at = ch
		goto ae
	}
	e1 = be
	ci = ch
	e2 = e0
	goto ad
ac:
	if ar < 3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hS = m.G1
	hT = m.G26
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+99663, b)
	a = m.M
	bh = 0
	goto l
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eW == 2 {
		goto b2
	}
	ar = eW
	goto ac
b4:
	cg = 0
	if ar < cg {
		bh = cg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	eX = m.G1
	if ar == 1 {
		goto b5
	}
	eY = 20997
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX + eY
	hW = m.G26
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, eX+42843, b+16)
	a = m.M
	bh = cg
	goto l
b5:
	eY = 100125
	goto b6
b1:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hZ)+112))
	C = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C == 0 {
		fs = 0
		goto al
	}
	au = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if au == 0 {
		fs = 1
		goto al
	}
	e7 = 0
	h0 = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	h1 = Fn5547(m, h0, 2)
	a = m.M
	if !(e7 <= h1) {
		bi = C
		bj = e7
		bk = au
		bl = o
		goto D
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		h = C
		i = au
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	if e9 != 0 {
		h = C
		i = au
		goto k
	}
	fa = C
	fb = o
	fc = au
	goto af
bk:
	fi = m.Env.PyObject_Str(m, h)
	a = m.M
	if fi != 0 {
		av = fi
		goto ag
	}
	fj = 0
	fp = fj
	fq = fj
	goto an
bl:
	fl = m.Env.PyObject_Str(m, i)
	a = m.M
	if fl != 0 {
		bf = fl
		goto ah
	}
	ck = 0
	ad = ck
	ae = av
	af = i
	ag = h
	ah = ck
	ai = ck
	goto A
bm:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = av
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h6 <= cl {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cl + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+cl<<2))) = A
	bg = 0
L:
	if bg == 0 {
		p = h
		q = i
		Q = eP
		goto bd
	}
	goto bq
b7:
	cm = m.Env.PyList_Append(m, f, A)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		bg = cm
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		bg = cm
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bg = cm
	goto L
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs
	fv = m.G1
	if C != 0 {
		goto b8
	}
	fw = 20997
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv + fw
	h9 = m.G26
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fv+42843, b+32)
	a = m.M
	co = C
	cp = cn
	cq = 0
	goto E
b8:
	fw = 100125
	goto b9
}
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, fV, b, fW, bJ, bK, cx, bL, fX, fY, B, a6, fZ, f0, f1, a7 int32
	var cy, j, f2, cz, f3, cA, f4, a8, f5, f6, f7, cB, cC, f8, u, cD int32
	var f9, cE, ga, cF, gb, gc, e, az, cG, cH, cI, c, bM, gd, cJ, ge int32
	var cK, gf, gg, o, a9, cL, gh, gi, cM, cN, ba, cO, gj, cP, cQ, cR int32
	var cS, bN, k, cT, cU, p, gk, gl, cV, ak, gm, bO, cW, bP, cX, cY int32
	var bQ, gn, bR, bS, cZ, c0, gp, gq, gr, c1, c2, c3, c4, c5, d, c6 int32
	var c7, c8, c9, gs, da, gt, db, gu, gv, h, al, gw, dc, gx, gy, gz int32
	var gA, bT, dd, gB, gC, de, gD, df, dg, dh, di, C, dj, gE, gF, bU int32
	var bV, dk, dl, gG, bb, bc, bW, bd, bX, dm, i, dn, do, dp, dq, q int32
	var r, gH, gI, bY, dr, gJ, bZ, b0, ds, gK, dt, gL, b1, gM, b2, du int32
	var gN, b3, gO, gP, b4, dv, b5, dw, dx, b6, dy, dz, gQ, gR, gS, be int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, gT, dJ, gU, dK, gV, gW, D int32
	var dL, dM, bf, gX, gY, dN, dO, aA, gZ, g0, g1, n, dP, dQ, E, dR int32
	var g2, am, dS, dT, an, bg, dU, dV, g3, g4, y, dW, dX, b7, g5, dY int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bh, v, hh, hi, hj int32
	var s, dZ, d0, hk, hl, d1, hm, hn, b8, d2, d3, d4, d5, bi, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, b9, g, ho, hp, aB, aC int32
	var ei, aD, ej, ek, el, hq, hr, hs, ht, hu, em, en, eo, hv, w, ep int32
	var eq, er, hw, ca, F, aE, es, hx, et, eu, hy, hz, hA, bj, ev, ew int32
	var hB, hC, hD, hE, cb, ex, ey, hF, hG, hH, bk, ez, eA, eB, eC, eD int32
	var f, l, eE, eF, eG, eH, cc, hI, eI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, bl, cd, hU, hV, t, hW, eJ, G, hX, hY, hZ, eK int32
	var eL, eM, z, h0, h1, eN, h2, h3, eO, eP, eQ, eR, eS, H, eT, eU int32
	var eV, eW, h4, ce, h5, cf, eX, eY, bm, eZ, cg, ch, ci, I, aF, aG int32
	var aH, J, aI, e0, e1, bn, aJ, bo, bp, e2, e3, e4, e5, e6, e7, ao int32
	var e8, e9, h6, bq, h7, h8, h9, fa, K, ia, cj, ib, ck, fb, fc, br int32
	var ap, aq, fd, cl, fe, ff, ar, fg, fh, fi, fj, fk, fl, fm, fn, L int32
	var N, O, P, Q, R, S, as, at, au, av, aw, ax, ay, fo, fp, aK int32
	var aL, aM, aN, aO, aP, T, fq, fr, fs, ft, cm, U, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, fu, fv, cn, co, cp, cq, cr, cs, ct, cu, bs, bt int32
	var bu, bv, bw, bx, by, bz, fw, fx, bA, bB, bC, bD, bE, bF, bG, V int32
	var W, fy, fz, fA, fB, aY, aZ, a0, a1, a2, bH, a3, fC, cv, fD, fE int32
	var fF, fG, fH, X, Y, Z, aa, ab, ac, ad, fI, fJ, ae, af, ag, ah int32
	var ai, aj, fK, fL, fM, fN, fO, fP, fQ, fR, x, A, bI, fS, fT, fU int32
	var a4, a5 int32
	var ic int64
	_, _, _, _, _, _, _ = f1, f7, gz, hv, hA, hE, hV
	cw = 0
	fV = m.G0
	b = fV - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	fW = m.G1
	ic = *(*int64)(unsafe.Add(a, uint32(fW)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ic
	if l3 == cw {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto d
	}
	if bJ == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8 + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8 + 100125
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, a8+99579, b+80)
	a = m.M
d:
	fU = m.G1
	Fn5953(m, fU+83742, 31, fU+2765)
	a = m.M
	a4 = b
	a5 = 0
g:
	m.G0 = a4 + 192
	return a5
M:
	if u != 0 {
		goto ay
	}
	cD = m.G1
	Fn5953(m, cD+83742, 32, cD+2765)
	a = m.M
	x = b
	A = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+140))
	if bI == 0 {
		a4 = x
		a5 = A
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fS {
		a4 = x
		a5 = A
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fT
	if fT != 0 {
		a4 = x
		a5 = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a4 = x
	a5 = A
	goto g
az:
	f8 = m.Env.PyObject_GetAttr(m, j, cz)
	a = m.M
	u = f8
	goto M
aA:
	if B == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
o:
	f2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[315])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cA == 0 {
		goto az
	}
	f4 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, j, cz)
	a = m.M
	u = f4
	goto M
K:
	if l2 != 1 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cy {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	j = a7
	goto o
L:
	bL = 0
	fX = m.G1
	fY = Fn6000(m, l3, l1+l2<<2, b+144, bL, b+140, l2, bJ, fX+84038, bL)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fY < bL {
		goto aA
	}
	if l2 != 0 {
		j = B
		goto o
	}
	if B != 0 {
		j = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6 + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6 + 100125
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, a6+99579, b+112)
	a = m.M
	goto d
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	goto L
ay:
	f9 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[316])))
	ga = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cF == 0 {
		goto aD
	}
	gb = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, u, cE)
	a = m.M
	e = gb
aE:
	if e != 0 {
		goto aF
	}
	az = 0
	as = az
	at = u
	au = 32
	av = az
	aw = az
	ax = az
	ay = az
p:
	fo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fo {
		aK = as
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fp
	if fp != 0 {
		aK = as
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aK = as
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
q:
	T = 0
	if aK == T {
		cn = T
		co = T
		cp = T
		cq = aL
		cr = aM
		cs = aN
		ct = aO
		cu = aP
		goto aG
	}
	U = aK
	aQ = T
	aR = T
	aS = T
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
i:
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto N
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	cn = aR
	co = aQ
	cp = aS
	cq = aT
	cr = aU
	cs = aV
	ct = aW
	cu = aX
aG:
	if ct == 0 {
		bA = cn
		bB = co
		bC = b
		bD = cp
		bE = e
		bF = cq
		bG = cr
		V = cs
		W = cu
		goto r
	}
	bs = cn
	bt = co
	bu = cp
	bv = cq
	bw = cr
	bx = cs
	by = ct
	bz = cu
aH:
	fw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fw {
		bA = bs
		bB = bt
		bC = b
		bD = bu
		bE = e
		bF = bv
		bG = bw
		V = bx
		W = bz
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fx
	if fx != 0 {
		bA = bs
		bB = bt
		bC = b
		bD = bu
		bE = e
		bF = bv
		bG = bw
		V = bx
		W = bz
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	bA = bs
	bB = bt
	bC = b
	bD = bu
	bE = e
	bF = bv
	bG = bw
	V = bx
	W = bz
r:
	if W == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if V == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	aY = bA
	aZ = bB
	a0 = bC
	a1 = bD
	a2 = bE
	bH = bF
	a3 = bG
u:
	fC = m.G1
	Fn5953(m, fC+83742, bH, fC+2765)
	a = m.M
	cv = 0
	if a2 == cv {
		ae = aY
		af = aZ
		ag = a0
		ah = a1
		ai = cv
		aj = a3
		goto v
	}
	X = aY
	Y = aZ
	Z = a0
	aa = a1
	ab = cv
	ac = a2
	ad = a3
j:
	fI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fI {
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ad
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fJ
	if fJ != 0 {
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ad
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ae = X
	af = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ad
v:
	if aj == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fM {
		goto x
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fN
	if fN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ah == 0 {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	if af == 0 {
		x = ag
		A = ai
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fQ {
		x = ag
		A = ai
		goto h
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fR
	if fR != 0 {
		x = ag
		A = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
	A = ai
	goto h
aD:
	gc = m.Env.PyObject_GetAttr(m, u, cE)
	a = m.M
	e = gc
	goto aE
O:
	fH = m.G1
	Fn5953(m, fH+83742, fE, fH+2765)
	a = m.M
	X = fD
	Y = fF
	Z = b
	aa = fG
	ab = cI
	ac = e
	ad = c
	goto j
P:
	cm = 0
	U = c
	aQ = fq
	aR = cm
	aS = cm
	aT = 33
	aU = cm
	aV = fr
	aW = fs
	aX = ft
	goto i
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto Q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	cI = 0
	c = m.Env.PyList_New(m, cI)
	a = m.M
	if c == 0 {
		bM = 0
		fD = bM
		fE = 33
		fF = bM
		fG = bM
		goto O
	}
	gd = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[317])))
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cK == 0 {
		goto aI
	}
	gf = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, j, cJ)
	a = m.M
	o = gf
aJ:
	if o != 0 {
		goto aK
	}
	a9 = 0
	fq = a9
	fr = a9
	fs = a9
	ft = a9
	goto P
aI:
	gg = m.Env.PyObject_GetAttr(m, j, cJ)
	a = m.M
	o = gg
	goto aJ
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gh = m.G31
	if cL == gh {
		goto aL
	}
	gi = m.G32
	if cL != gi {
		goto aM
	}
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cM + 1
aN:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	bN = cN
	k = o
aO:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	p = 0
aP:
	if bN != 0 {
		goto aQ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gl = m.G31
	cV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != gl {
		goto aR
	}
	if cV <= ak {
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gm+ak<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cW < 1073741824 {
		cY = cW
		bQ = bO
		goto S
	}
	bR = ak
	bS = bO
T:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR + 1
	ao = bS
aS:
	if p == 0 {
		goto z
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	h6 = m.G1
	bq = m.Env.PyObject_Repr(m, ao)
	a = m.M
	if bq != 0 {
		goto aT
	}
	ap = 0
	aq = ao
A:
	fd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fd <= 1073741823 {
		goto aU
	}
	cl = 0
	L = c
	N = ap
	O = 33
	P = cl
	Q = cl
	R = k
	S = cl
e:
	if N == 0 {
		aK = L
		aL = O
		aM = P
		aN = Q
		aO = R
		aP = S
		goto q
	}
	as = L
	at = N
	au = O
	av = P
	aw = Q
	ax = R
	ay = S
	goto p
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	ba = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if ba != 0 {
		goto aV
	}
	cO = 0
	cQ = 33
	cR = cO
	cS = cO
aW:
	as = c
	at = o
	au = cQ
	av = 0
	aw = cR
	ax = cS
	ay = 0
	goto p
aV:
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cP != 0 {
		bN = cP
		k = ba
		goto aO
	}
	cQ = 33
	cR = 0
	cS = ba
	goto aW
U:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	L = fh
	N = fg
	O = fk
	P = fi
	Q = fn
	R = fl
	S = fm
	goto e
aX:
	ap = K
	aq = ao
	goto A
aY:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	gs = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[318])))
	gt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if db == c9 {
		goto aZ
	}
	gu = m.T0[db].(func(*base.Module, int32, int32) int32)(m, j, da)
	a = m.M
	h = gu
a0:
	if h != 0 {
		goto a1
	}
	al = 0
	U = d
	aQ = al
	aR = al
	aS = al
	aT = 34
	aU = c
	aV = al
	aW = al
	aX = al
	goto i
a2:
	c7 = 0
	if p != 0 {
		ap = c7
		aq = p
		goto A
	}
	c8 = 0
	fq = c7
	fr = c8
	fs = k
	ft = c8
	goto P
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if p == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	c5 = 0
	d = m.Env.PyList_New(m, c5)
	a = m.M
	if d != 0 {
		goto aY
	}
	c6 = 0
	aY = c5
	aZ = c6
	a0 = b
	a1 = c6
	a2 = e
	bH = 34
	a3 = c
	goto u
aQ:
	cZ = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cZ != 0 {
		ao = cZ
		goto aS
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto k
	}
	gp = m.G27
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn6007(m, c0, gq)
	a = m.M
	if gr == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cY + 1
	gn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bR = gn
	bS = bQ
	goto T
aR:
	if cV <= ak {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+16+ak<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cX {
		bR = ak
		bS = bP
		goto T
	}
	cY = cX
	bQ = bP
	goto S
aZ:
	gv = m.Env.PyObject_GetAttr(m, j, da)
	a = m.M
	h = gv
	goto a0
a1:
	gw = m.G5
	if h == gw {
		dc = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dc + 15672
		gx = m.G4
		gy = *(*int32)(unsafe.Add(a, uint32(gx)))
		gz = m.Env.PyErr_Format(m, gy, dc+99830, b)
		a = m.M
		gA = m.G5
		bT = 0
		as = d
		at = gA
		au = 34
		av = c
		aw = bT
		ax = bT
		ay = bT
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gB = m.G11
	gC = m.G1
	if dd == gB {
		goto a3
	}
	de = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[319])))
	gD = m.G33
	if dd != gD {
		goto a4
	}
a3:
	df = m.Env.PyDict_Size(m, h)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg <= 1073741823 {
		goto a5
	}
	bW = 1
	bd = h
	bX = df
W:
	if bd != 0 {
		dm = bW
		i = bd
		dn = bX
		goto X
	}
	e5 = 34
	e6 = 0
a6:
	e7 = 0
	L = d
	N = h
	O = e5
	P = c
	Q = e7
	R = e7
	S = e6
	goto e
X:
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	dq = 0
	q = dq
	r = dq
a7:
	if dm == 0 {
		goto a8
	}
	gH = m.Env.PyDict_Size(m, i)
	a = m.M
	if dn != gH {
		goto a9
	}
	gI = m.Env.PyDict_Next(m, i, b+184, b+144, b+188)
	a = m.M
	if gI == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dr {
		bZ = bY
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dr + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bZ = gJ
ba:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ds = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ds {
		f = bZ
		l = b0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ds + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	f = bZ
	l = gK
b:
	if q == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if r == 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto D
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eH
	if eH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G14
	if cc != hI {
		goto bb
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		t = f
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eI + 1
	t = f
Z:
	hW = m.G1
	eJ = 0
	G = m.Env.PyObject_Repr(m, l)
	a = m.M
	if G == eJ {
		goto aa
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[320])))
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hZ = m.G14
	if hY != hZ {
		goto bc
	}
	z = G
bd:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	eN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eP = 25
	eQ = 31
	eR = 2
	eS = 7
	H = Fn6008(m, b+172, 3, h2+h3+1, eO<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eO)>>(uint(eR)%32))&eS|(eN<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eN)>>(uint(eR)%32))&eS))
	a = m.M
	if H != 0 {
		goto be
	}
	aF = t
	aG = l
	aH = z
	J = f
	aI = 0
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto ab
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	bn = aF
	aJ = aG
	bo = aH
	bp = aI
bf:
	if aJ == 0 {
		goto ac
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e2 {
		goto ac
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e3
	e4 = 34
	if e3 == 0 {
		fg = bn
		fh = d
		fi = c
		fj = aJ
		fk = e4
		fl = i
		fm = bo
		fn = bp
		goto U
	}
	L = d
	N = bn
	O = e4
	P = c
	Q = bp
	R = i
	S = bo
	goto e
ad:
	dm = 0
	i = C
	dn = 0
	goto X
a4:
	if de == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	di = 0
	C = m.Env.PyObject_VectorcallMethod(m, de, b+144, int32(-2147483647), di)
	a = m.M
	if C != 0 {
		goto bh
	}
	e5 = 34
	e6 = di
	goto a6
a5:
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg + dh
	bW = dh
	bd = h
	bX = df
	goto W
m:
	bW = 0
	bd = bb
	bX = bc
	goto W
bg:
	gG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	bb = gG
	bc = 0
	goto m
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gE = m.G32
	if dj == gE {
		goto ad
	}
	gF = m.G31
	if dj == gF {
		goto ad
	}
	bU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	bV = 0
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		bb = bU
		bc = bV
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		bb = bU
		bc = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bb = bU
	bc = bV
	goto m
c:
	I = 0
	if q == I {
		bn = I
		aJ = r
		bo = I
		bp = I
		goto bf
	}
	aF = I
	aG = r
	aH = I
	J = q
	aI = I
	goto l
E:
	Fn5937(m, w)
	a = m.M
	Fn5937(m, ch)
	a = m.M
	Fn5937(m, ci)
	a = m.M
	Fn5937(m, cg)
	a = m.M
	goto c
ae:
	cg = 0
	ch = F
	ci = aE
	goto E
aa:
	aF = t
	aG = l
	aH = eJ
	J = f
	aI = 0
	goto l
bi:
	eZ = 0
	aF = eZ
	aG = l
	aH = eZ
	J = f
	aI = H
	goto l
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hU = m.G1
	hV = m.Env.PyErr_Format(m, em, hU+99663, b+64)
	a = m.M
	goto c
n:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&4 == 0 {
		goto bk
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB != 2 {
		goto bl
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ei {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei + 1
bm:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej + 1
bn:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		f = aC
		l = aD
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = el
	if el != 0 {
		f = aC
		l = aD
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = aC
	l = aD
	goto b
F:
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dP {
		goto af
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dQ
	if dQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto bo
	}
	aY = d
	aZ = dL
	a0 = b
	a1 = n
	a2 = e
	bH = 36
	a3 = c
	goto u
a9:
	gZ = m.G1
	g0 = m.G6
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.Env.PyErr_SetString(m, g1, gZ+37622)
	a = m.M
	goto c
a:
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		goto ag
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	if dE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if q == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	gT = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[322])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dK == 0 {
		goto bp
	}
	gV = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, j, dJ)
	a = m.M
	D = gV
bq:
	dL = 0
	if D != 0 {
		goto br
	}
	aY = d
	aZ = dL
	a0 = b
	a1 = 0
	a2 = e
	bH = 35
	a3 = c
	goto u
a8:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gL = m.G32
	if dt != gL {
		goto bs
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gM <= b1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b1 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(i+16+b1<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if du < 1073741824 {
		b5 = b2
		dw = du
		goto ah
	}
	g = b2
	goto n
bt:
	dx = m.Env.PyIter_Next(m, i)
	a = m.M
	if dx != 0 {
		g = dx
		goto n
	}
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	if dy == 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz == 0 {
		goto a
	}
	gQ = m.G27
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn6007(m, dz, gR)
	a = m.M
	if gS == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = dA
	if be == dA {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dB {
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dC
	if dC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dw + 1
	g = b5
	goto n
bs:
	gN = m.G31
	if dt != gN {
		goto bt
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gO <= b3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3 + 1
	gP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(gP+b3<<2)))
	dv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dv {
		g = b4
		goto n
	}
	b5 = b4
	dw = dv
	goto ah
bp:
	gW = m.Env.PyObject_GetAttr(m, j, dJ)
	a = m.M
	D = gW
	goto bq
br:
	dM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[323])))
	gX = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[316])))
	gY = m.Env.PyObject_GetOptionalAttr(m, D, gX, b+144)
	a = m.M
	if gY != 0 {
		goto bu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dN {
		n = bf
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN + 1
	n = bf
	goto F
bu:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dO != 0 {
		n = dO
		goto F
	}
	aA = 0
	U = D
	aQ = aA
	aR = d
	aS = aA
	aT = 35
	aU = c
	aV = aA
	aW = aA
	aX = aA
	goto i
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
bv:
	g2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(g2))) = n
	am = m.Env.PyNumber_Add(m, E, c)
	a = m.M
	if am == 0 {
		eh = E
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	an = m.Env.PyNumber_Add(m, am, d)
	a = m.M
	if an != 0 {
		goto bw
	}
	bg = 0
	d7 = am
	d8 = bg
	d9 = 36
	ea = bg
	eb = bg
	ec = bg
bx:
	U = d7
	aQ = d8
	aR = d
	aS = n
	aT = d9
	aU = c
	aV = ea
	aW = eb
	aX = ec
	goto i
ai:
	b9 = 0
	bs = d
	bt = b9
	bu = n
	bv = 36
	bw = c
	bx = b9
	by = eh
	bz = b9
	goto aH
by:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto ak
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if ef <= 1073741823 {
		goto bz
	}
	X = d
	Y = y
	Z = b
	aa = n
	ab = bi
	ac = e
	ad = c
	goto j
bw:
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[324])))
	y = m.Env.PyUnicode_Join(m, g4, an)
	a = m.M
	if y == 0 {
		eh = an
		goto ai
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto am
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g5 = m.G14
	if b7 != g5 {
		goto bA
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		v = e
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dY + 1
	v = e
an:
	hh = m.G5
	if y != hh {
		s = y
		goto bB
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[325])))
	s = hj
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ + 1
bC:
	d0 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	hm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b8 = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = 25
	d4 = 31
	d5 = 7
	bi = Fn6008(m, b+144, 4, hm+hn+b8, d2<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d2)>>(uint(b8)%32))&d5|(d1<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d1)>>(uint(b8)%32))&d5))
	a = m.M
	if bi != 0 {
		goto by
	}
	d6 = 0
	d7 = v
	d8 = y
	d9 = 37
	ea = d6
	eb = s
	ec = d6
	goto bx
bA:
	g6 = m.G12
	if b7 != g6 {
		goto bD
	}
	g7 = m.G12
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bh = g9
ao:
	if bh != 0 {
		v = bh
		goto an
	}
	fD = d
	fE = 37
	fF = y
	fG = n
	goto O
bD:
	ha = m.G34
	if b7 == ha {
		hb = m.G34
		hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
		hd = m.T0[hc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bh = hd
		goto ao
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[320])))
	hg = m.Env.PyObject_Format(m, e, hf)
	a = m.M
	bh = hg
	goto ao
bz:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		X = d
		Y = y
		Z = b
		aa = n
		ab = bi
		ac = e
		ad = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	X = d
	Y = y
	Z = b
	aa = n
	ab = bi
	ac = e
	ad = c
	goto j
bk:
	w = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if w != 0 {
		goto bE
	}
	ep = 0
	cg = g
	ch = ep
	ci = ep
	goto E
bl:
	if aB < 0 {
		goto c
	}
	hq = m.G5
	if g == hq {
		hr = m.G1
		hs = m.G15
		ht = *(*int32)(unsafe.Add(a, uint32(hs)))
		m.Env.PyErr_SetString(m, ht, hr+58224)
		a = m.M
		goto c
	}
	hu = m.G26
	em = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1 < uint32(aB) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	en = m.G1
	if aB == 1 {
		goto bF
	}
	eo = 20997
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en + eo
	hv = m.Env.PyErr_Format(m, em, en+42843, b+48)
	a = m.M
	goto c
bF:
	eo = 100125
	goto bG
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eq {
		goto ap
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	F = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if F != 0 {
		goto bH
	}
	es = 0
bI:
	hx = Fn6009(m)
	a = m.M
	if hx != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = es
	et = m.G1
	if F != 0 {
		goto bK
	}
	eu = 20997
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et + eu
	hy = m.G26
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, et+42843, b+16)
	a = m.M
bJ:
	cg = 0
	ch = F
	ci = 0
	goto E
bM:
	bj = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bj == 0 {
		goto bN
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hB = m.G1
	hC = m.G26
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, hB+99663, b+32)
	a = m.M
	goto ae
bH:
	aE = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aE != 0 {
		goto bM
	}
	es = 1
	goto bI
bK:
	eu = 100125
	goto bL
bN:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	if ex == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ey == 0 {
		goto f
	}
	hF = m.G27
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn6007(m, ey, hG)
	a = m.M
	if hH == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+88)) = ez
	if bk == ez {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eA {
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eB
	if eB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eC {
		f = F
		l = aE
		goto b
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eD
	if eD != 0 {
		f = F
		l = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = F
	l = aE
	goto b
bb:
	hJ = m.G12
	if cc != hJ {
		goto bO
	}
	hK = m.G12
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+44))
	hM = m.T0[hL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bl = hM
ar:
	if bl != 0 {
		t = bl
		goto Z
	}
	cd = 0
	aF = cd
	aG = l
	aH = cd
	J = f
	aI = cd
	goto l
bO:
	hN = m.G34
	if cc == hN {
		hO = m.G34
		hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
		hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bl = hQ
		goto ar
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[320])))
	hT = m.Env.PyObject_Format(m, f, hS)
	a = m.M
	bl = hT
	goto ar
bc:
	eK = m.Env.PyObject_Format(m, G, hX)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	if eK == 0 {
		goto aa
	}
	z = eK
	goto bd
be:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto au
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if eW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h4 <= ce {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h5+ce<<2))) = H
	bm = 0
I:
	if bm == 0 {
		q = f
		r = l
		goto a7
	}
	goto bi
bP:
	cf = m.Env.PyList_Append(m, d, H)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		bm = cf
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		bm = cf
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bm = cf
	goto I
ac:
	L = d
	N = bn
	O = 34
	P = c
	Q = bp
	R = i
	S = bo
	goto e
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[320])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	h9 = m.G14
	if h8 == h9 {
		K = bq
		goto av
	}
	fa = Fn6010(m, bq, h7)
	a = m.M
	if fa != 0 {
		K = fa
		goto av
	}
	ap = 0
	aq = ao
	goto A
av:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ia <= cj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cj + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ib+cj<<2))) = K
	br = 0
J:
	if br == 0 {
		p = ao
		goto aP
	}
	goto aX
bQ:
	ck = m.Env.PyList_Append(m, c, K)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		br = ck
		goto J
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		br = ck
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	br = ck
	goto J
aU:
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fe
	ff = 33
	ar = 0
	if fe != 0 {
		L = c
		N = ap
		O = ff
		P = ar
		Q = ar
		R = k
		S = ar
		goto e
	}
	fg = ap
	fh = c
	fi = ar
	fj = aq
	fk = ff
	fl = k
	fm = ar
	fn = ar
	goto U
}
func Fn7989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fu, b, ca, fv, aX, cb, bw, cc, bx, cd, by, fw, fx, bz, ce, bA int32
	var cf, aY, fy, fz, fA, bB, fB, fC, cg, bC, bD, ch, fD, ci, cj, bE int32
	var aw, ax, fE, fF, fG, fH, ck, j, k, cl, cm, fI, fJ, cn, fK, fL int32
	var fM, l, fN, aI, fO, fP, bF, fQ, fR, fS, s, fT, fU, fV, fW, fX int32
	var bG, co, cp, cq, cr, cs, fY, aJ, ct, cu, cv, cw, cx, fZ, bH, f0 int32
	var aK, cy, cz, f1, f2, f3, cA, bI, x, f4, f5, aZ, a0, cB, cC, cD int32
	var cE, ay, cF, aL, cG, cH, e, cI, cJ, bJ, cK, cL, cM, cN, f6, cO int32
	var f7, cP, f8, f9, n, cQ, ga, gb, c, cR, bK, cS, cT, cU, bL, gc int32
	var gd, ge, gf, cV, cW, cX, cY, bM, gg, gh, d, cZ, c0, c1, gi, c2 int32
	var gj, gk, gl, gm, c3, gn, gp, c4, gq, c5, c6, c7, c8, U, c9, da int32
	var gr, gs, bN, bO, db, dc, gt, a1, a2, aM, bP, bQ, t, dd, de, az int32
	var f, g, bR, gu, y, df, dg, dh, aN, di, dj, dk, gv, dl, gw, dm int32
	var gx, gy, q, bS, dn, do, dp, dq, gz, gA, gB, gC, o, dr, ds, dt int32
	var du, gD, gE, aA, dv, bT, dw, dx, dy, dz, gF, dA, dB, dC, dD, dE int32
	var dF, dG, bU, aO, dH, gG, gH, aP, dI, dJ, dK, dL, dM, a3, gI, h int32
	var dN, dO, dP, gJ, gK, bV, a4, dQ, dR, dS, dT, i, gL, dU, gM, dV int32
	var gN, gO, V, bW, dW, dX, gP, gQ, gR, dY, dZ, d0, gS, gT, gU, gV int32
	var d1, gW, d2, gX, gY, p, d3, gZ, g0, g1, g2, d4, d5, d6, d7, d8 int32
	var d9, g3, g4, ea, g5, g6, g7, z, g8, eb, g9, ec, ha, hb, W, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, hc, hd, A, he, en, hf, eo int32
	var hg, hh, a5, ep, eq, a6, er, es, hi, hj, B, hk, et, hl, eu, hm int32
	var hn, a7, ev, ew, a8, ex, ey, ez, eA, eB, a9, eC, eD, aB, aC, eE int32
	var ho, bX, hp, aQ, eF, eG, hq, hr, hs, eH, u, ht, eI, hu, eJ, hv int32
	var hw, aR, ba, eK, eL, eM, eN, bY, eO, eP, eQ, eR, eS, aS, aT, bb int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, C, D, r, E, F, G int32
	var H, I, J, K, L, eT, eU, aU, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var eV, eW, b7, aD, aE, aF, aG, bc, bd, be, bf, bg, b8, ah, ai, aj int32
	var ak, al, am, an, ao, eX, v, ap, aq, ar, as, at, aH, au, av, w int32
	var bh, eY, eZ, bi, e0, e1, e2, e3, e4, e5, e6, b9, bj, bk, bl, bm int32
	var bn, bo, bp, bq, e7, e8, N, O, P, Q, R, S, T, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, br, fl, fm, bs, fn, fo, aV int32
	var bt, hx, hy, hz, bu, fp, fq, bv, fr, fs, ft, aW int32
	var hA int64
	_, _, _ = fA, gl, hz
	fu = m.G0
	b = fu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ca = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	hA = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hA
	if l3 == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto g
	}
	if aX == 0 {
		goto H
	}
	cb = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 19685
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY + 20997
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aY+99579, b+16)
	a = m.M
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	ft = m.G1
	Fn7746(m, ft+19661, 265, ft+2212)
	a = m.M
	aW = 0
i:
	m.G0 = b + 112
	return aW
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bu == 0 {
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		goto h
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fq
	if fq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 19685
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 20997
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, bt+99579, b+48)
	a = m.M
	goto g
az:
	aV = aw + 2
	goto d
aA:
	aV = aw + 3
	goto d
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fI = m.G11
	fJ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[330])))
	if cm == fI {
		goto aB
	}
	fK = m.G33
	if cm != fK {
		goto aC
	}
aB:
	fL = Fn7987(m, k, cn)
	a = m.M
	l = fL
aD:
	if l != 0 {
		goto aE
	}
	eW = 267
aF:
	b7 = 0
	aD = b7
	aE = b7
	aF = b7
	aG = eW
e:
	bc = aD
	bd = aE
	be = 0
	bf = aF
	bg = aG
p:
	b8 = 0
	ah = bc
	ai = b8
	aj = bd
	ak = be
	al = bf
	am = bg
	an = b8
	ao = b8
c:
	eX = 0
	v = eX
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	aH = am
	au = an
	av = ao
	w = eX
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eY {
		goto q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eZ
	if eZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bi == 0 {
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e0 {
		goto r
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e1
	if e1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto s
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto t
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	e6 = m.G1
	Fn7746(m, e6+19661, aH, e6+2212)
	a = m.M
	b9 = 0
	if at == b9 {
		N = ap
		O = aq
		P = ar
		Q = b9
		R = as
		S = au
		T = av
		goto k
	}
	bj = ap
	bk = aq
	bl = ar
	bm = b9
	bn = as
	bo = at
	bp = au
	bq = av
aG:
	e7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e7 {
		N = bj
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bp
		T = bq
		goto k
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e8
	if e8 != 0 {
		N = bj
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bp
		T = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	N = bj
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bp
	T = bq
k:
	if N == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto w
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		aW = Q
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fn {
		aW = Q
		goto i
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fo
	if fo != 0 {
		aW = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aW = Q
	goto i
J:
	cg = (2 - l2) & 3
	if cg == 0 {
		bE = l2
		goto aH
	}
	bC = l2
	bD = b + 80 + l2<<2
	ch = cg
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fD == 0 {
		aV = bC
		goto d
	}
	ci = bC + 1
	cj = ch + -1
	if cj != 0 {
		bC = ci
		bD = bD + 4
		ch = cj
		goto aI
	}
	bE = ci
aH:
	if uint32(l2+1) < 3 {
		goto j
	}
	aw = bE
	ax = b + 80 + bE<<2
aJ:
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fE == 0 {
		aV = aw
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if fF != 0 {
		goto aK
	}
	aV = aw + 1
	goto d
aw:
	bB = 0
	fB = m.G1
	fC = Fn7943(m, l3, cb, b+88, bB, b+80, l2, aX, fB+19685, bB)
	a = m.M
	if fC < bB {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cf + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	goto j
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cd + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = 0
	fw = m.G1
	fx = Fn7943(m, l3, cb, b+88, by, b+80, l2, aX, fw+19685, by)
	a = m.M
	if fx < by {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	goto I
aK:
	fG = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if fG == 0 {
		goto az
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if fH == 0 {
		goto aA
	}
	ck = aw + 4
	if ck != 2 {
		aw = ck
		ax = ax + 16
		goto aJ
	}
	goto j
aC:
	fM = m.Env.PyObject_GetItem(m, k, cn)
	a = m.M
	l = fM
	goto aD
aE:
	fN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[331])))
	fO = m.G5
	if aI != fO {
		goto aP
	}
	fP = m.G5
	if l != fP {
		goto l
	}
	aJ = 1
m:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if aJ != 0 {
		goto aQ
	}
	cv = 0
	aB = cv
	aC = cv
aR:
	eE = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[332])))
	bX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[333])))
	hp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bX, hp)
	a = m.M
	if aQ == 0 {
		goto aS
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		u = aQ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF + 1
	u = aQ
L:
	ht = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[334])))
	hu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if eJ == 0 {
		goto aT
	}
	hv = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, u, eI)
	a = m.M
	aR = hv
aU:
	if aR != 0 {
		goto aV
	}
	ba = 0
	bZ = u
	b0 = aB
	b1 = aC
	b2 = ba
	b3 = ba
	b4 = 281
	b5 = ba
	b6 = ba
M:
	eV = 0
	v = bZ
	ap = b0
	aq = eV
	ar = b1
	as = b2
	at = b3
	aH = b4
	au = b5
	av = b6
	w = eV
	goto f
N:
	aD = aB
	aE = aC
	aF = 0
	aG = 281
	goto e
aW:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = aR
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	N = aB
	O = aU
	P = aC
	Q = aT
	R = aU
	S = aU
	T = aU
	goto k
a:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	v = C
	ap = D
	aq = K
	ar = E
	as = F
	at = G
	aH = H
	au = I
	av = J
	w = L
	goto f
b:
	C = X
	D = Y
	r = Z
	E = aa
	F = ab
	G = ac
	H = ad
	I = ae
	J = af
	K = ag
	L = 0
	goto a
aX:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	if aT != 0 {
		goto aW
	}
	bb = 0
	X = bY
	Y = aB
	Z = aR
	aa = aC
	ab = bb
	ac = eN
	ad = eM
	ae = bb
	af = bb
	ag = bb
	goto b
P:
	aS = 0
	X = aS
	Y = eO
	Z = eP
	aa = eQ
	ab = aS
	ac = eR
	ad = eS
	ae = aS
	af = aS
	ag = aS
	goto b
aY:
	fY = m.Env.PyUnicode_Equal(m, l, aI)
	a = m.M
	aJ = base.B2i32(fY != 0)
	goto m
l:
	s = m.Env.PyObject_RichCompare(m, l, aI, int32(2))
	a = m.M
	if s != 0 {
		goto aZ
	}
	cr = 0
a0:
	cs = 0
	eO = cs
	eP = l
	eQ = cs
	eR = cr
	eS = 267
	goto P
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fQ = m.G34
	if bF == fQ {
		goto l
	}
	fR = m.G12
	if bF != fR {
		goto a1
	}
	if l != aI {
		goto l
	}
	aJ = 1
	goto m
a1:
	fS = m.G14
	if bF != fS {
		goto l
	}
	if l != aI {
		goto aY
	}
	aJ = 1
	goto m
aZ:
	fT = m.G9
	if s == fT {
		goto Q
	}
	fU = m.G10
	if s == fU {
		goto Q
	}
	fV = m.G5
	if s != fV {
		goto a2
	}
Q:
	fW = m.G9
	bG = base.B2i32(s == fW)
a3:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cq = 0
	if cq <= bG {
		aJ = bG
		goto m
	}
	cr = cq
	goto a0
a2:
	fX = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bG = fX
	goto a3
aQ:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	cx = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[332])))
	bH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[335])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bH, f0)
	a = m.M
	if aK == cw {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	x = aK
a6:
	f4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f5 = m.G23
	if f4 == f5 {
		goto a7
	}
	ay = 0
	cF = -2147483647
	aL = x
	cG = b + 92
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	cH = 0
	e = Fn7744(m, aL, cG, cF, cH)
	a = m.M
	if ay == cH {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if e != 0 {
		goto a9
	}
	cM = bJ
ba:
	cN = 0
	aD = cN
	aE = cN
	aF = cM
	aG = 268
	goto e
a9:
	f6 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[336])))
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cP == 0 {
		goto bb
	}
	f8 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, j, cO)
	a = m.M
	n = f8
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == 0 {
		eD = bJ
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	c = m.Env.PyObject_VectorcallMethod(m, gb, b+88, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if cR < 1073741824 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if c == bL {
		eD = bL
		goto T
	}
	gc = m.G9
	if c == gc {
		goto U
	}
	gd = m.G10
	if c == gd {
		goto U
	}
	ge = m.G5
	if c != ge {
		goto bf
	}
U:
	gf = m.G9
	cX = base.B2i32(c == gf)
bg:
	if cX == 0 {
		aB = e
		aC = c
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
bh:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, gh, b+88, int32(-2147483647), bM)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto bi
	}
	aD = e
	aE = c
	aF = bM
	aG = 271
	goto e
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto W
	}
	f1 = m.G18
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, cz, f2)
	a = m.M
	if f3 != 0 {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cM = cA
	goto ba
W:
	bI = Fn7753(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	if bI != 0 {
		x = bI
		goto a6
	}
	eW = 268
	goto aF
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a7:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cB {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cB + 1
bk:
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ay = aZ
	cF = 2
	aL = a0
	cG = b + 88
	goto a8
bb:
	f9 = m.Env.PyObject_GetAttr(m, j, cO)
	a = m.M
	n = f9
	goto bc
T:
	aD = e
	aE = 0
	aF = eD
	aG = 269
	goto e
be:
	bK = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cT = bK
bn:
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto C
bm:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto C
	}
	cT = cS
	goto bn
bf:
	cV = 0
	cW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cV <= cW {
		cX = cW
		goto bg
	}
	aD = e
	aE = c
	aF = cV
	aG = 270
	goto e
bi:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	gi = m.G5
	if d == gi {
		c2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = c2 + 15672
		gj = m.G4
		gk = *(*int32)(unsafe.Add(a, uint32(gj)))
		gl = m.Env.PyErr_Format(m, gk, c2+99830, b)
		a = m.M
		gm = m.G5
		bc = e
		bd = c
		be = gm
		bf = c1
		bg = 272
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G11
	gp = m.G1
	if c3 == gn {
		goto bo
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[339])))
	gq = m.G33
	if c3 != gq {
		goto bp
	}
bo:
	c5 = m.Env.PyDict_Size(m, d)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 <= 1073741823 {
		goto bq
	}
	aM = d
	bP = c5
	bQ = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	if aM != 0 {
		t = aM
		dd = bP
		de = bQ
		goto Z
	}
	bc = e
	bd = c
	be = d
	bf = 0
	bg = 272
	goto p
Z:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	f = az
	g = az
br:
	bR = 0
	gu = Fn7990(m, t, dd, b+100, b+108, b+104, de)
	a = m.M
	switch gu + 1 {
	case 0:
		C = bR
		D = e
		r = t
		E = c
		F = d
		G = az
		H = 272
		I = f
		J = g
		K = bR
		L = bR
		goto a
	case 1:
		goto bs
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == dh {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dk
	gv = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[340])))
	gw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dm == dk {
		goto bt
	}
	gx = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, j, dl)
	a = m.M
	q = gx
bu:
	bS = 273
	if q == 0 {
		goto aa
	}
	dn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(dn)+56))
	if dp == 0 {
		goto ab
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq == 0 {
		goto ab
	}
	gz = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, q, y)
	a = m.M
	o = gz
ac:
	if o != 0 {
		goto bv
	}
	dr = 0
	C = dr
	D = e
	r = t
	E = c
	F = d
	G = az
	H = bS
	I = aN
	J = y
	K = dr
	L = q
	goto a
ad:
	t = U
	dd = 0
	de = c8
	goto Z
bp:
	if c4 == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	c8 = 0
	U = m.Env.PyObject_VectorcallMethod(m, c4, b+88, int32(-2147483647), c8)
	a = m.M
	if U != 0 {
		goto bx
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	bc = e
	bd = c
	be = d
	bf = c9
	bg = 272
	goto p
bq:
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + c7
	aM = d
	bP = c5
	bQ = c7
	goto Y
n:
	aM = a1
	bP = a2
	bQ = 0
	goto Y
bw:
	gt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	a1 = gt
	a2 = 0
	goto n
bx:
	da = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gr = m.G32
	if da == gr {
		goto ad
	}
	gs = m.G31
	if da == gs {
		goto ad
	}
	bN = m.Env.PyObject_GetIter(m, U)
	a = m.M
	bO = 0
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		a1 = bN
		a2 = bO
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		a1 = bN
		a2 = bO
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a1 = bN
	a2 = bO
	goto n
aa:
	eC = 0
	X = eC
	Y = e
	Z = t
	aa = c
	ab = d
	ac = az
	ad = bS
	ae = aN
	af = y
	ag = eC
	goto b
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dG + 1
by:
	bU = 274
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto bz
	}
	ah = e
	ai = 0
	aj = c
	ak = d
	al = dF
	am = bU
	an = f
	ao = g
	goto c
bt:
	gy = m.Env.PyObject_GetAttr(m, j, dl)
	a = m.M
	q = gy
	goto bu
ab:
	if do == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if gA != 0 {
		gB = Fn7754(m, q, y)
		a = m.M
		o = gB
		goto ac
	}
bA:
	gC = Fn7755(m, q, y)
	a = m.M
	o = gC
	goto ac
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	aA = m.Env.PyObject_VectorcallMethod(m, gE, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if dv < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
F:
	if aA == 0 {
		goto aa
	}
	dz = 0
	gF = m.Env.PyObject_SetItem(m, d, y, aA)
	a = m.M
	if dz <= gF {
		goto bD
	}
	dA = 0
	X = dA
	Y = e
	Z = t
	aa = c
	ab = d
	ac = dA
	ad = bS
	ae = aN
	af = y
	ag = dz
	goto b
bC:
	bT = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dx = bT
bF:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto F
bE:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw
	goto bF
bD:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = aN
	g = y
	goto br
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	dH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aP = m.Env.PyObject_VectorcallMethod(m, gH, b+88, int32(-2147483645), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	if aP == 0 {
		dM = 0
		ah = e
		ai = dM
		aj = c
		ak = d
		al = dM
		am = bU
		an = f
		ao = g
		goto c
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	gI = m.G11
	h = Fn7744(m, gI, b+92, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	dN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	if h == 0 {
		ah = e
		ai = a3
		aj = c
		ak = d
		al = 0
		am = bU
		an = f
		ao = g
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dP + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	bV = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, gK, b+88, int32(-2147483646), bV)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto ak
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	if a4 == 0 {
		bZ = bV
		b0 = e
		b1 = c
		b2 = d
		b3 = h
		b4 = 275
		b5 = f
		b6 = g
		goto M
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dS {
		goto al
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dT
	if dT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
al:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		bZ = bV
		b0 = e
		b1 = c
		b2 = d
		b3 = h
		b4 = 276
		b5 = f
		b6 = g
		goto M
	}
	gL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[345])))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dV == 0 {
		goto bH
	}
	gN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, j, dU)
	a = m.M
	V = gN
bI:
	bW = 276
	if V != 0 {
		goto bJ
	}
	dW = 0
	X = dW
	Y = e
	Z = i
	aa = c
	ab = d
	ac = h
	ad = bW
	ae = f
	af = g
	ag = dW
	goto b
bH:
	gO = m.Env.PyObject_GetAttr(m, j, dU)
	a = m.M
	V = gO
	goto bI
bJ:
	dX = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[345])))
	gR = m.Env.PyDict_SetItem(m, i, gQ, V)
	a = m.M
	if gR < dX {
		X = V
		Y = e
		Z = i
		aa = c
		ab = d
		ac = h
		ad = bW
		ae = f
		af = g
		ag = dX
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	d0 = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[342])))
	gU = m.Env.PyDict_SetItem(m, i, gT, h)
	a = m.M
	if !(d0 <= gU) {
		X = 0
		Y = e
		Z = i
		aa = c
		ab = d
		ac = h
		ad = bW
		ae = f
		af = g
		ag = d0
		goto b
	}
	gV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[346])))
	gW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if d2 == 0 {
		goto bK
	}
	gX = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, j, d1)
	a = m.M
	p = gX
bL:
	d3 = 277
	if p == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = d3
		an = f
		ao = g
		goto c
	}
	gZ = m.G9
	if p == gZ {
		goto an
	}
	g0 = m.G10
	if p == g0 {
		goto an
	}
	g1 = m.G5
	if p != g1 {
		goto bM
	}
an:
	g2 = m.G9
	d6 = base.B2i32(p == g2)
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	if d6 == 0 {
		goto ap
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g3 = m.G11
	g4 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[347])))
	if d9 == g3 {
		goto bO
	}
	g5 = m.G33
	if d9 != g5 {
		goto bP
	}
bO:
	g6 = Fn7987(m, k, ea)
	a = m.M
	z = g6
bQ:
	if z == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = d3
		an = f
		ao = g
		goto c
	}
	g8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[346])))
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ec == 0 {
		goto bR
	}
	ha = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, j, eb)
	a = m.M
	W = ha
bS:
	ed = 277
	if W != 0 {
		goto bT
	}
	ee = 0
	C = ee
	D = e
	r = z
	E = c
	F = d
	G = h
	H = ed
	I = f
	J = g
	K = i
	L = ee
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, j, d1)
	a = m.M
	p = gY
	goto bL
bM:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bN
	}
	C = d4
	D = e
	r = p
	E = c
	F = d
	G = h
	H = 277
	I = f
	J = g
	K = i
	L = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = i
	bj = e
	bk = i
	bl = c
	bm = a9
	bn = d
	bo = h
	bp = f
	bq = g
	goto aG
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = eA + 1
	a9 = eB
	goto G
bU:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = a5
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= ez {
		a9 = a6
		goto G
	}
	eA = ez
	eB = a6
	goto aq
ap:
	es = 280
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[333])))
	B = Fn7743(m, hj)
	a = m.M
	if B == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = es
		an = f
		ao = g
		goto c
	}
	hk = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[348])))
	hl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if eu == 0 {
		goto bV
	}
	hm = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, B, et)
	a = m.M
	a7 = hm
bW:
	if a7 != 0 {
		goto bX
	}
	v = B
	ap = e
	aq = i
	ar = c
	as = d
	at = h
	aH = es
	au = f
	av = g
	w = 0
	goto f
bP:
	g7 = m.Env.PyObject_GetItem(m, k, ea)
	a = m.M
	z = g7
	goto bQ
bR:
	hb = m.Env.PyObject_GetAttr(m, j, eb)
	a = m.M
	W = hb
	goto bS
bT:
	ef = 0
	eg = m.Env.PySequence_Contains(m, W, z)
	a = m.M
	if !(ef <= eg) {
		C = W
		D = e
		r = z
		E = c
		F = d
		G = h
		H = ed
		I = f
		J = g
		K = i
		L = ef
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto as
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	if eg != 0 {
		goto ap
	}
	el = 0
	em = 278
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[333])))
	A = Fn7743(m, hd)
	a = m.M
	if A == 0 {
		v = 0
		ap = e
		aq = i
		ar = c
		as = d
		at = h
		aH = em
		au = f
		av = g
		w = el
		goto f
	}
	he = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[349])))
	hf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if eo == 0 {
		goto bY
	}
	hg = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, A, en)
	a = m.M
	a5 = hg
bZ:
	if a5 == 0 {
		v = A
		ap = e
		aq = i
		ar = c
		as = d
		at = h
		aH = em
		au = f
		av = g
		w = el
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a6 != 0 {
		goto bU
	}
	er = 0
	C = er
	D = e
	r = a5
	E = c
	F = d
	G = h
	H = 278
	I = f
	J = g
	K = i
	L = er
	goto a
bY:
	hh = m.Env.PyObject_GetAttr(m, A, en)
	a = m.M
	a5 = hh
	goto bZ
bV:
	hn = m.Env.PyObject_GetAttr(m, B, et)
	a = m.M
	a7 = hn
	goto bW
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 == 0 {
		ex = 0
		C = ex
		D = e
		r = a7
		E = c
		F = d
		G = h
		H = 280
		I = f
		J = g
		K = i
		L = ex
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if ey < 1073741824 {
		eA = ey
		eB = a8
		goto aq
	}
	a9 = a8
	goto G
aS:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b0
	}
	hq = m.G18
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, eG, hr)
	a = m.M
	if hs == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eH = Fn7753(m, bX)
	a = m.M
	if eH == 0 {
		goto N
	}
	u = eH
	goto L
aT:
	hw = m.Env.PyObject_GetAttr(m, u, eI)
	a = m.M
	aR = hw
	goto aU
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	eM = 281
	eN = 0
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY != 0 {
		goto aX
	}
	eO = aB
	eP = aR
	eQ = aC
	eR = eN
	eS = eM
	goto P
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, cT, b, aA, K, ak, al, aB, am, aC, an, aD, ao, cU, cV, aE int32
	var L, aF, ap, aG, N, aH, aq, cW, O, cX, cY, cZ, P, aI, aJ, Q int32
	var aK, aL, R, aM, ar, as, at, aN, S, aO, au, T, aP, k, c, i int32
	var E, c0, aQ, aR, l, c1, aS, aT, w, c2, aU, aV, aW, c3, c4, c5 int32
	var U, aX, aY, V, aZ, a0, a1, a2, c6, c7, d, a3, c8, a4, a5, n int32
	var a6, a7, a8, W, c9, a9, o, da, X, Y, ba, bb, bc, bd, F, x int32
	var be, bf, bg, G, bh, bi, bj, bk, bl, bm, bn, Z, db, av, p, dc int32
	var bo, aw, bp, ax, bq, dd, e, q, f, br, de, bs, df, bt, dg, dh int32
	var y, di, dj, r, bu, bv, bw, bx, dk, by, dl, bz, dm, dn, s, bA int32
	var bB, bC, bD, bE, do, bF, dp, bG, dq, dr, t, ds, dt, du, H, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, dv, bT, dw, bU, dx int32
	var bV, bW, bX, dy, dz, bY, dA, dB, dC, dD, z, bZ, b0, b1, b2, dE int32
	var dF, ay, b3, b4, aa, ab, b5, b6, b7, b8, u, b9, A, j, B, C int32
	var dG, ca, dH, dI, dJ, cb, dK, dL, dM, dN, h, cc, cd, ce, cf, dO int32
	var dP, dQ, dR, dS, az, cg, ch, dT, ac, v, ci, ad, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, ae, cw, cx, cy, cz, cA, cB int32
	var cC, g, af, cD, cE, ag, cF, cG, cH, cI, cJ, cK, cL, cM, D, ah int32
	var cN, cO, ai, cP, cQ, aj, cR, cS, I int32
	var dU, dV int64
	_, _, _ = cZ, c2, c5
	J = 0
	cT = m.G0
	b = cT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aA = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == J {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto g
	}
	if ak == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 89989
	c2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	aU = w + 4790
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 1 {
		goto ak
	}
	aV = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	if l2 < 1 {
		goto am
	}
	aW = w + 20997
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, w+99579, b)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	a1 = m.G1
	Fn9343(m, a1+89893, 1562, a1+2269)
	a = m.M
	I = 0
e:
	m.G0 = b + 112
	return I
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto k
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto l
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cP {
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cQ
	if cQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		I = D
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		I = D
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		I = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	I = D
	goto e
b:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		D = cK
		goto j
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	D = cM
	goto j
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		goto m
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	cJ = m.G1
	Fn9343(m, cJ+89893, 1563, cJ+2269)
	a = m.M
	D = 0
	goto j
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	c8 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[352])))
	n = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if n == a3 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+136))
	if a7 != 0 {
		goto ap
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	a9 = a6
	o = n
ar:
	da = m.G23
	if a9 == da {
		goto as
	}
	F = o
	x = 0
	be = b + 68
	bf = -2147483648
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	G = Fn9355(m, F, be, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if x == bg {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	if G == bl {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	av = db
au:
	p = *(*int32)(unsafe.Add(a, uint32(av)))
	if p == 0 {
		goto av
	}
	dc = m.G5
	if p != dc {
		goto aw
	}
av:
	bo = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bo != 0 {
		av = bo
		goto au
	}
	aw = 0
	e = aw
	q = aw
	f = aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
ay:
	de = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[353])))
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bt == 0 {
		goto az
	}
	dg = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, i, bs)
	a = m.M
	y = dg
aA:
	if y == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if r != 0 {
		goto aC
	}
	u = 1564
c:
	b9 = m.G1
	Fn9343(m, b9+89893, u, b9+2269)
	a = m.M
	Fn9344(m, Z, b+104, b+100, b+108)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if C == 0 {
		v = j
		goto s
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dG)+64))
	if ca != 0 {
		goto aD
	}
	dH = m.Env.PyObject_Call(m, d, C, int32(0))
	a = m.M
	h = dH
M:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if h == 0 {
		v = j
		goto s
	}
	dO = m.G9
	if h == dO {
		goto P
	}
	dP = m.G10
	if h == dP {
		goto P
	}
	dQ = m.G5
	if h != dQ {
		goto aE
	}
P:
	dR = m.G9
	az = base.B2i32(h == dR)
aF:
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if az < 0 {
		v = j
		goto s
	}
	if az != 0 {
		goto aG
	}
	dT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, dT, A, j, B)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	v = ac
s:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	if ad == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if e == 0 {
		g = v
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		g = v
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto a
aH:
	c6 = m.G4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetObject(m, c7, aR)
	a = m.M
	g = E
	goto a
aI:
	a2 = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, l, k, aQ)
	a = m.M
	if a2 != 0 {
		d = a2
		goto p
	}
	g = 0
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	c0 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[355])))
	l = m.Env.X_PyType_Lookup(m, aQ, aR)
	a = m.M
	if l == E {
		goto aH
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c1)+136))
	if aS != 0 {
		goto aI
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		d = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
	d = l
	goto p
E:
	switch l2 + -1 {
	case 0:
		ar = 0
		as = J
		goto R
	case 1:
		aL = J
		goto S
	case 2:
		goto aJ
	default:
		goto ah
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
F:
	ao = 0
	cU = m.G1
	cV = Fn9435(m, l3, l1+l2<<2, b+64, ao, b+88, l2, ak, cU+89989, ao)
	a = m.M
	if cV < ao {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE != 0 {
		ap = aE
		goto aK
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aF + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	ap = L
aK:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		aq = aG
		goto aM
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aH + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	aq = N
aM:
	if l2 != 0 {
		k = ap
		c = aq
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cW != 0 {
		k = ap
		c = aq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 89989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 100125
	cX = m.G15
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, O+99579, b+32)
	a = m.M
	goto g
G:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aD + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	goto F
H:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	goto G
ag:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	goto H
R:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aN + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if ar != 0 {
		au = ar
		goto aS
	}
	S = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	au = S
aS:
	if as != 0 {
		k = au
		c = as
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aP + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	k = au
	c = T
	goto f
S:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	ar = R
	as = aL
	goto R
aJ:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	aL = Q
	goto S
ai:
	aU = w + 5543
	goto aj
ak:
	aV = 1
	goto al
am:
	aW = w + 100125
	goto an
T:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	goto b
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	u = b7
	goto c
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b5 {
		u = aa
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6
	if b6 != 0 {
		u = aa
		goto c
	}
	b7 = aa
	b8 = ab
	goto U
r:
	ay = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		g = ay
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		g = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ay
	goto a
ao:
	dE = m.G4
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetObject(m, dF, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto r
ap:
	W = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, n, k, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	if W == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a9 = c9
	o = W
	goto ar
as:
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	F = Y
	x = X
	be = b + 64
	bf = 1
	goto at
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
aZ:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
a0:
	dd = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	e = dd
	q = p
	f = ax
	goto ax
az:
	dh = m.Env.PyObject_GetAttr(m, i, bs)
	a = m.M
	y = dh
	goto aA
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto X
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if z != 0 {
		goto a1
	}
	g = 0
	goto a
a2:
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+10430)
	a = m.M
	if dz != 0 {
		goto Y
	}
	bY = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, d, bT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bY != 0 {
		z = bY
		goto v
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		goto Y
	}
	dB = m.G1
	dC = m.G19
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+41256)
	a = m.M
Y:
	z = 0
	goto v
aB:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV <= 1073741823 {
		goto a3
	}
	u = 1564
	goto c
aC:
	dk = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[356])))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bz == 0 {
		goto a4
	}
	dm = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, i, by)
	a = m.M
	s = dm
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s != 0 {
		goto a6
	}
	aa = 1564
	ab = r
	goto V
a4:
	dn = m.Env.PyObject_GetAttr(m, i, by)
	a = m.M
	s = dn
	goto a5
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto Z
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto aa
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if r != s {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
a7:
	do = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[353])))
	dp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bG == 0 {
		goto a8
	}
	dq = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, i, bF)
	a = m.M
	t = dq
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if t != 0 {
		goto ba
	}
	aa = 1565
	ab = c
	goto V
ab:
	if f == 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dv = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[357])))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dw)+64))
	if bU != 0 {
		goto a2
	}
	dx = m.Env.PyObject_Call(m, d, bT, int32(0))
	a = m.M
	z = dx
	goto v
a8:
	dr = m.Env.PyObject_GetAttr(m, i, bF)
	a = m.M
	t = dr
	goto a9
ba:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.Env.PyObject_VectorcallMethod(m, du, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto ac
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto ad
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if H == 0 {
		u = 1565
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bL {
		goto ae
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bM
	if bM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto ab
a3:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	bX = 1564
	if bW != 0 {
		u = bX
		goto c
	}
	b7 = bX
	b8 = c
	goto U
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto b
	}
	cC = z
	goto T
aG:
	if A == 0 {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto A
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = q
	if ae == 0 {
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		goto C
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if e == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto b
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		goto b
	}
	cC = e
	goto T
aD:
	dI = m.G1
	dJ = m.Env.Py_EnterRecursiveCall(m, dI+10430)
	a = m.M
	if dJ != 0 {
		goto af
	}
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, d, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb != 0 {
		h = cb
		goto M
	}
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK != 0 {
		goto af
	}
	dL = m.G1
	dM = m.G19
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	m.Env.PyErr_SetString(m, dN, dL+41256)
	a = m.M
af:
	h = 0
	goto M
aE:
	dS = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	az = dS
	goto aF
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gw, b, cO, gx, cP, bS, bT, cQ, bU, gy, gz, cR, be, cS, bV, gA int32
	var bf, gB, gC, gD, bg, cT, cU, bW, cV, bh, cW, o, k, cX, cY, gE int32
	var bX, gF, ac, cZ, bi, gG, gH, gI, bj, c0, c1, c2, c3, gJ, gK, gL int32
	var c4, p, gM, gN, bY, bZ, c5, c6, c7, c8, O, ad, c9, da, f, db int32
	var dc, dd, de, df, gO, gP, dg, dh, bk, di, gQ, dj, b0, dk, dl, ae int32
	var gR, gS, gT, gU, dm, dn, do, gV, gW, gX, bl, dp, b1, dq, b2, dr int32
	var ds, af, ag, dt, du, i, dv, dw, gY, b3, E, ah, dx, gZ, g0, b4 int32
	var dy, dz, dA, dB, dC, c, e, dD, dE, dF, g1, g2, dG, dH, g3, b5 int32
	var g4, ai, dI, dJ, g5, g6, g7, dK, q, g8, g9, b6, b7, dL, dM, dN int32
	var dO, P, aj, dP, dQ, d, dR, dS, dT, dU, dV, ak, dW, ha, hb, dX int32
	var dY, bm, dZ, hc, b8, bn, d0, hd, b9, bo, d1, he, ca, bp, d2, hf int32
	var d3, cb, d4, d5, al, hg, hh, hi, hj, d6, d7, d8, hk, hl, hm, bq int32
	var d9, br, ea, bs, eb, bt, ec, cc, ed, cd, ee, ef, eg, eh, ei, am int32
	var an, ao, ap, aq, ej, ek, g, el, em, hn, ho, Q, F, bu, hp, ce int32
	var t, en, hq, G, hr, R, hs, ar, ht, hu, eo, ep, eq, er, es, et int32
	var eu, ev, H, u, v, w, x, ew, hv, cf, hw, as, ex, ey, hx, hy int32
	var hz, ez, r, hA, hB, cg, ch, eA, eB, eC, eD, eE, at, eF, S, hC int32
	var eG, eH, eI, eJ, eK, hD, eL, hE, eM, hF, hG, eN, ci, y, au, I int32
	var J, K, L, hH, hI, hJ, hK, eO, eP, eQ, eR, hL, hM, cj, eS, hN int32
	var hO, bv, hP, eT, hQ, eU, hR, n, eV, eW, hS, ck, hT, av, eX, eY int32
	var hU, hV, hW, eZ, s, hX, hY, cl, cm, e0, e1, e2, e3, aw, e4, T int32
	var e5, ax, e6, e7, e8, e9, hZ, h0, ay, az, fa, fb, cn, co, fc, fd int32
	var bw, bx, z, N, l, fe, ff, fg, fh, fi, fj, h1, fk, h2, fl, h3 int32
	var h4, fm, fn, aA, aB, U, V, W, fo, fp, h5, h6, h7, h8, h9, aC int32
	var fq, cp, cq, cr, cs, ct, aD, cu, cv, cw, fr, fs, A, B, C, D int32
	var ft, aE, fu, j, fv, X, aF, aG, aH, aI, aJ, aK, aL, cx, cy, cz int32
	var cA, cB, cC, cD, cE, fw, fx, fy, fz, ia, fA, fB, ib, ic, id, by int32
	var bz, bA, bB, bC, Y, bD, Z, aa, fC, fD, fE, fF, fG, fH, h, fI int32
	var bE, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aW, aX, aY, aZ, a0 int32
	var a1, bF, a2, a3, f6, a4, ab, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var f7, f8, a5, a6, a7, f9, ga, a8, a9, ba, bb, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, bP, bc, gq, gr, bQ, gs, gt int32
	var bR, gu, gv, bd int32
	var ie int64
	_, _, _, _, _, _, _, _ = gD, gI, gU, gX, hj, hm, h9, id
	gw = m.G0
	b = gw - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cO = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	ie = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[360])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ie
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto k
	}
	if bS == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi + 45174
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi + 100125
	gG = m.G15
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, bi+99579, b+96)
	a = m.M
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bj == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < c0 {
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = c1
	if c1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	c2 = m.G1
	Fn9973(m, c2+45161, 769, c2+2323)
	a = m.M
	bd = 0
e:
	m.G0 = b + 192
	return bd
N:
	gq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gq {
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gr
	if gr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bQ == 0 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gs {
		goto m
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gt
	if gt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		bd = bc
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gu {
		bd = bc
		goto e
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gv
	if gv != 0 {
		bd = bc
		goto e
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bd = bc
	goto e
P:
	if ba == 0 {
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	if a9 == 0 {
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gd {
		goto o
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ge
	if ge != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	if a8 == 0 {
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gf {
		goto p
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gg
	if gg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	if bb == 0 {
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gh {
		goto q
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gi
	if gi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	if a6 == 0 {
		goto r
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto r
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gk
	if gk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if a5 == 0 {
		goto s
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gl {
		goto s
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gm
	if gm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	if a7 == 0 {
		goto t
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gn {
		goto t
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	if gp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	bP = ga
	bc = f9
	goto N
f:
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	a5 = bG
	a6 = bH
	a7 = bI
	f9 = bN
	ga = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = bO
	goto P
g:
	f6 = m.G1
	Fn9973(m, f6+45161, bF, f6+2323)
	a = m.M
	a4 = 0
	if aW == a4 {
		a5 = aX
		a6 = aY
		a7 = a4
		f9 = a4
		ga = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		goto P
	}
	ab = aW
	bG = aX
	bH = aY
	bI = a4
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a4
	bO = a3
	goto f
u:
	aW = cF
	aX = cN
	aY = cG
	aZ = cH
	a0 = cK
	a1 = cL
	bF = cI
	a2 = cJ
	a3 = cM
	goto g
R:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	cF = fW
	cG = fY
	cH = fZ
	cI = f0
	cJ = f1
	cK = f2
	cL = f3
	cM = f4
	cN = f5
	goto u
S:
	if aN == 0 {
		cF = aM
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		cN = aV
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		cF = aM
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		cN = aV
		goto u
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fV
	if fV != 0 {
		aW = aM
		aX = aV
		aY = aO
		aZ = aP
		a0 = aS
		a1 = aT
		bF = aQ
		a2 = aR
		a3 = aU
		goto g
	}
	fW = aM
	fX = aN
	fY = aO
	fZ = aP
	f0 = aQ
	f1 = aR
	f2 = aS
	f3 = aT
	f4 = aU
	f5 = aV
	goto R
T:
	fS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
U:
	aM = fI
	aN = fK
	aO = fJ
	aP = fL
	aQ = fO
	aR = fR
	aS = fM
	aT = fN
	aU = fP
	aV = fQ
	goto S
v:
	if Z == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if Y == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	h = 0
	if bA == h {
		aM = bz
		aN = bB
		aO = h
		aP = bC
		aQ = bD
		aR = h
		aS = h
		aT = h
		aU = h
		aV = h
		goto S
	}
	fI = bz
	bE = bA
	fJ = h
	fK = bB
	fL = bC
	fM = h
	fN = h
	fO = bD
	fP = h
	fQ = h
	fR = h
	goto T
V:
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto W
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	ia = Fn10135(m)
	a = m.M
	if ia != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	fA = m.G1
	if E != 0 {
		goto aH
	}
	fB = 20997
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA + fB
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, fA+42843, b+80)
	a = m.M
aG:
	by = 0
	bz = by
	bA = by
	bB = 0
	bC = k
	Y = by
	bD = 776
	Z = E
	aa = by
	goto v
z:
	fw = m.G1
	Fn9973(m, fw+45161, cA, fw+2323)
	a = m.M
	ab = c
	bG = cx
	bH = cy
	bI = cz
	bJ = e
	bK = cB
	bL = cC
	bM = cD
	bN = dF
	bO = cE
	goto f
b:
	cx = aF
	cy = aG
	cz = 0
	cA = aH
	cB = aI
	cC = aJ
	cD = aK
	cE = aL
	goto z
X:
	X = 0
	aF = X
	aG = X
	aH = fv
	aI = X
	aJ = X
	aK = X
	aL = X
	goto b
Y:
	fv = 778
	goto X
a:
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	if ft <= 1073741823 {
		goto aJ
	}
	aE = 0
	aW = A
	aX = aE
	aY = aE
	aZ = C
	a0 = aE
	a1 = aE
	bF = D
	a2 = 0
	a3 = aE
	goto g
A:
	fr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fr {
		goto Z
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fs
	if fs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	bz = cp
	bA = cq
	bB = cr
	bC = cs
	Y = ct
	bD = cu
	Z = cv
	aa = cw
	goto v
c:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	h5 = Fn10135(m)
	a = m.M
	if h5 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	h6 = m.G1
	h7 = m.G26
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+42843, b+32)
	a = m.M
aK:
	aC = 0
	fq = 778
	if V == aC {
		bz = c
		bA = aC
		bB = aC
		bC = e
		Y = U
		bD = fq
		Z = F
		aa = W
		goto v
	}
	cp = c
	cq = aC
	cr = aC
	cs = e
	ct = U
	aD = V
	cu = fq
	cv = F
	cw = W
	goto A
ab:
	aF = dV
	aG = H
	aH = 779
	aI = u
	aJ = v
	aK = w
	aL = x
	goto b
ac:
	hL = m.G5
	if au != hL {
		n = au
		goto h
	}
	if eR != 0 {
		n = au
		goto h
	}
	hM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[363])))
	eS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eS {
		bv = cj
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eS + 1
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[363])))
	bv = hO
aL:
	hP = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < eT {
		n = bv
		goto h
	}
	hQ = m.G5
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eU
	if eU != 0 {
		n = bv
		goto h
	}
	hR = m.G5
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	n = bv
h:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eV + 1
aM:
	eW = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[361])))
	ck = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[364])))
	hT = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hS, ck, hT)
	a = m.M
	if av == 0 {
		goto aN
	}
	eX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eX {
		s = av
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eX + 1
	s = av
ad:
	hX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hY = m.G23
	if hX == hY {
		goto aO
	}
	aw = s
	e4 = b + 164
	T = 0
	e5 = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	ax = Fn9963(m, aw, e4, e5)
	a = m.M
	if T == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	e8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	if ax == 0 {
		goto C
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h0 = m.G23
	if hZ == h0 {
		goto aQ
	}
	bw = b + 164
	bx = -2147483647
	z = 0
	N = c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	l = Fn9963(m, N, bw, bx)
	a = m.M
	if z == 0 {
		goto E
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto E
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	fg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	fi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if l != 0 {
		goto aR
	}
	aF = y
	aG = n
	aH = 784
	aI = I
	aJ = J
	aK = K
	aL = L
	goto b
F:
	eQ = m.G1
	Fn9973(m, eQ+45161, 776, eQ+2323)
	a = m.M
	bP = k
	bc = 0
	goto N
G:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G23
	if gM == gN {
		goto aS
	}
	O = 0
	ad = p
	c9 = b + 164
	da = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	f = Fn9963(m, ad, c9, da)
	a = m.M
	if O == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ah:
	if f == 0 {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gO = m.G32
	if df == gO {
		goto aU
	}
	gP = m.G31
	if df != gP {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dg != 2 {
		ae = dg
		goto ai
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < di {
		dj = dh
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dj = gQ
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if dk <= 1073741823 {
		b2 = b0
		dr = dk
		ds = bk
		goto aj
	}
	af = b0
	ag = bk
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		c = af
		e = ag
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du == 0 {
		dA = af
		dB = f
		dC = ag
		goto al
	}
	c = af
	e = ag
i:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	dF = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[365])))
	dG = m.Env.PySequence_Contains(m, e, g2)
	a = m.M
	if dF <= dG {
		goto aX
	}
	fv = 777
	goto X
aY:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto aZ
	}
	gJ = m.G18
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, c3, gK)
	a = m.M
	if gL == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c4 = Fn9980(m, bX)
	a = m.M
	if c4 == 0 {
		goto F
	}
	p = c4
	goto G
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cX + 1
a0:
	cY = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[361])))
	bX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[362])))
	gF = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bX, gF)
	a = m.M
	if ac == 0 {
		goto aY
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		p = ac
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cZ + 1
	p = ac
	goto G
L:
	if l2 != 1 {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cV + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bh = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cW {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cW + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	o = bh
	goto I
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bg == 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cT {
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cU
	if cU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto d
M:
	bU = 0
	gy = m.G1
	gz = Fn10103(m, l3, l1+l2<<2, b+160, bU, b+152, l2, bS, gy+45174, bU)
	a = m.M
	if gz < bU {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cR != 0 {
		bV = cR
		goto a3
	}
	be = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	bV = be
a3:
	if l2 != 0 {
		o = bV
		goto I
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gA != 0 {
		o = bV
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 45174
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 100125
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bf+99579, b+128)
	a = m.M
	goto k
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	goto M
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c5 + 1
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c6 + 1
a7:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto an
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	O = bZ
	ad = bY
	c9 = b + 160
	da = 2
	goto aT
al:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	e = dC
	goto i
a8:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	E = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if E != 0 {
		goto a9
	}
	fx = 0
	goto V
ap:
	A = 0
	B = f
	C = k
	D = 776
	goto a
aV:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto a8
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(b2))) = dr + 1
	af = b2
	ag = ds
	goto ak
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741824 <= dq {
		af = b1
		ag = bl
		goto ak
	}
	b2 = b1
	dr = dq
	ds = bl
	goto aj
ai:
	if ae < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gR = m.G1
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, gR+99663, b+48)
	a = m.M
	goto ap
aU:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dl == 2 {
		goto ba
	}
	ae = dl
	goto ai
bc:
	dm = 0
	if ae < dm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	dn = m.G1
	if ae == 1 {
		goto be
	}
	do = 20997
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	gV = m.G26
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dn+42843, b+64)
	a = m.M
bd:
	A = dm
	B = f
	C = k
	D = 776
	goto a
be:
	do = 100125
	goto bf
a9:
	ah = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		fx = 1
		goto V
	}
	dx = 0
	gZ = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	g0 = Fn10133(m, gZ, 2)
	a = m.M
	if !(dx <= g0) {
		b4 = 0
		cp = b4
		cq = b4
		cr = dx
		cs = k
		ct = i
		aD = ah
		cu = 776
		cv = E
		cw = b4
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dy <= 1073741823) {
		c = ah
		e = E
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		c = ah
		e = E
		goto i
	}
	dA = ah
	dB = i
	dC = E
	goto al
aX:
	if dG != 1 {
		goto bg
	}
	dH = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[361])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[366])))
	g4 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g3, b5, g4)
	a = m.M
	if ai == 0 {
		goto bh
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		q = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
	q = ai
aq:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G23
	if g8 == g9 {
		goto bi
	}
	P = 0
	aj = q
	dP = b + 164
	dQ = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	d = Fn9963(m, aj, dP, dQ)
	a = m.M
	if P == 0 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto ar
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	dV = 0
	if d != 0 {
		goto bk
	}
	ak = 0
	aF = dV
	aG = ak
	aH = 778
	aI = ak
	aJ = ak
	aK = ak
	aL = ak
	goto b
as:
	hH = m.G9
	if o == hH {
		goto at
	}
	hI = m.G10
	if o == hI {
		goto at
	}
	hJ = m.G5
	if o != hJ {
		goto bl
	}
at:
	hK = m.G9
	eR = base.B2i32(o == hK)
	goto ac
bg:
	hD = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < eL {
		goto bm
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = eL + 1
bm:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	hF = m.G5
	if 1073741823 < eM {
		eN = hF
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eM + 1
	hG = m.G5
	eN = hG
bn:
	ci = 0
	y = e
	au = eN
	I = ci
	J = ci
	K = ci
	L = 0
	goto as
bh:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bo
	}
	g5 = m.G18
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g6)
	a = m.M
	if g7 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dK = Fn9980(m, b5)
	a = m.M
	if dK == 0 {
		goto Y
	}
	q = dK
	goto aq
bi:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dL + 1
bp:
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dM + 1
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	P = b7
	aj = b6
	dP = b + 160
	dQ = 2
	goto bj
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = m.G32
	if dW == ha {
		goto br
	}
	hb = m.G31
	if dW != hb {
		goto bs
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dX != 5 {
		al = dX
		goto av
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		b8 = dY
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
	hc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = hc
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d0 {
		b9 = b8
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d0 + 1
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b9 = hd
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d1 {
		ca = b9
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = d1 + 1
	he = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = he
bv:
	bp = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d2 {
		d3 = ca
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d2 + 1
	hf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = hf
bw:
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if d4 <= 1073741823 {
		cd = cb
		ee = bo
		ef = bn
		eg = bm
		eh = bp
		ei = d4
		goto aw
	}
	am = cb
	an = bo
	ao = bn
	ap = bm
	aq = bp
ax:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		H = am
		u = an
		v = ao
		w = ap
		x = aq
		goto j
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek == 0 {
		eq = am
		er = d
		es = an
		et = ao
		eu = ap
		ev = aq
		goto ay
	}
	H = am
	u = an
	v = ao
	w = ap
	x = aq
j:
	ew = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[361])))
	cf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[367])))
	hw = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hv, cf, hw)
	a = m.M
	if as == 0 {
		goto bx
	}
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		r = as
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ex + 1
	r = as
az:
	hA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hB = m.G23
	if hA == hB {
		goto by
	}
	eE = b + 160 | 4
	at = r
	eF = -2147483643
	S = 0
bz:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	eG = Fn9963(m, at, eE, eF)
	a = m.M
	if S == 0 {
		goto K
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto K
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	eJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	if eG != 0 {
		y = eG
		au = H
		I = u
		J = v
		K = w
		L = x
		goto as
	}
	aF = 0
	aG = H
	aH = 779
	aI = u
	aJ = v
	aK = w
	aL = x
	goto b
ay:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	H = eq
	u = es
	v = et
	w = eu
	x = ev
	goto j
bs:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto bA
	}
	A = c
	B = d
	C = e
	D = 778
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei + 1
	am = cd
	an = ee
	ao = ef
	ap = eg
	aq = eh
	goto ax
bB:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = d9 + 1
bC:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ea {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ea + 1
bD:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb + 1
bE:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ec {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ec + 1
bF:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= ed {
		am = cc
		an = bs
		ao = br
		ap = bq
		aq = bt
		goto ax
	}
	cd = cc
	ee = bs
	ef = br
	eg = bq
	eh = bt
	ei = ed
	goto aw
av:
	if al < 6 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	hg = m.G1
	hh = m.G26
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, hg+99663, b)
	a = m.M
	A = c
	B = d
	C = e
	D = 778
	goto a
br:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d5 == 5 {
		goto bB
	}
	al = d5
	goto av
bG:
	d6 = 778
	if al < 0 {
		A = c
		B = d
		C = e
		D = d6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	d7 = m.G1
	if al == 1 {
		goto bH
	}
	d8 = 20997
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d7 + d8
	hk = m.G26
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, d7+42843, b+16)
	a = m.M
	A = c
	B = d
	C = e
	D = d6
	goto a
bH:
	d8 = 100125
	goto bI
bA:
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto aB
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ho)+112))
	F = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		bu = 0
		aA = bu
		aB = hn + 20997
		U = bu
		V = bu
		W = bu
		goto c
	}
	hp = m.G1
	ce = 0
	t = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t == 0 {
		en = 0
		aA = 1
		aB = hp + 100125
		U = en
		V = en
		W = ce
		goto c
	}
	hq = m.G1
	G = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if G == 0 {
		aA = 2
		aB = hq + 20997
		U = 0
		V = t
		W = ce
		goto c
	}
	hr = m.G1
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if R == 0 {
		aA = 3
		aB = hr + 20997
		U = G
		V = t
		W = ce
		goto c
	}
	hs = m.G1
	ar = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ar == 0 {
		aA = 4
		aB = hs + 20997
		U = G
		V = t
		W = R
		goto c
	}
	ht = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	hu = Fn10133(m, ht, 5)
	a = m.M
	if !(0 <= hu) {
		cp = c
		cq = ar
		cr = g
		cs = e
		ct = G
		aD = t
		cu = 778
		cv = F
		cw = R
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		H = ar
		u = G
		v = t
		w = F
		x = R
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		H = ar
		u = G
		v = t
		w = F
		x = R
		goto j
	}
	eq = ar
	er = g
	es = G
	et = t
	eu = F
	ev = R
	goto ay
bx:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bJ
	}
	hx = m.G18
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ey, hy)
	a = m.M
	if hz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ez = Fn9980(m, cf)
	a = m.M
	if ez == 0 {
		goto ab
	}
	r = ez
	goto az
by:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eA + 1
bK:
	eB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eB + 1
bL:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	eE = b + 160
	at = cg
	eF = 6
	S = ch
	goto bz
bl:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eO <= eP {
		eR = eP
		goto ac
	}
	cx = y
	cy = au
	cz = eO
	cA = 783
	cB = I
	cC = J
	cD = K
	cE = L
	goto z
C:
	fI = c
	bE = c
	fJ = n
	fK = 0
	fL = e
	fM = I
	fN = J
	fO = 784
	fP = L
	fQ = y
	fR = K
	goto T
aN:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto bM
	}
	hU = m.G18
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eY, hV)
	a = m.M
	if hW == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eZ = Fn9980(m, ck)
	a = m.M
	if eZ == 0 {
		goto C
	}
	s = eZ
	goto ad
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < e0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = e0 + 1
bN:
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < e1 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = e1 + 1
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto aD
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	aw = cl
	e4 = b + 160
	T = cm
	e5 = 3
	goto aP
aQ:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fa {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fa + 1
bP:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fb {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fb + 1
bQ:
	cn = 2
	co = b + 160
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		bw = co
		bx = cn
		z = az
		N = ay
		goto D
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		bw = co
		bx = cn
		z = az
		N = ay
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bw = co
	bx = cn
	z = az
	N = ay
	goto D
aR:
	h1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[368])))
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(h2)+76))
	if fl == 0 {
		goto bR
	}
	h3 = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, l, fk, o)
	a = m.M
	fm = h3
bS:
	if 0 <= fm {
		goto bT
	}
	cx = y
	cy = n
	cz = l
	cA = 785
	cB = I
	cC = J
	cD = K
	cE = L
	goto z
bR:
	h4 = m.Env.PyObject_SetAttr(m, l, fk, o)
	a = m.M
	fm = h4
	goto bS
bT:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(fn <= 1073741823) {
		ab = c
		bG = y
		bH = n
		bI = l
		bJ = e
		bK = I
		bL = J
		bM = K
		bN = l
		bO = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fn + 1
	ab = c
	bG = y
	bH = n
	bI = l
	bJ = e
	bK = I
	bL = J
	bM = K
	bN = l
	bO = L
	goto f
aJ:
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fu
	j = 0
	if fu != 0 {
		aW = A
		aX = j
		aY = j
		aZ = C
		a0 = j
		a1 = j
		bF = D
		a2 = j
		a3 = j
		goto g
	}
	fW = A
	fX = B
	fY = j
	fZ = C
	f0 = D
	f1 = j
	f2 = j
	f3 = j
	f4 = j
	f5 = j
	goto R
aH:
	fB = 100125
	goto aI
}
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gB, b, da, gC, b4, b5, db, b6, dc, b7, gD, gE, dd, gF, bb, de int32
	var b8, gG, bc, gH, gI, gJ, bd, df, dg, be, dh, b9, ca, di, gK, bf int32
	var dj, c, d, dk, cb, gL, gM, gN, gO, dl, gP, gQ, dm, gR, gS, ay int32
	var Y, gT, dn, do, dp, gU, gV, gW, bg, dq, dr, ds, bh, dt, du, Z int32
	var dv, gX, gY, gZ, g0, dw, dx, dy, g1, cc, dz, g2, g3, dA, g4, g5 int32
	var dB, dC, g6, g7, h, g8, dD, g9, dE, cd, ha, hb, ce, dF, hc, hd int32
	var he, hf, dG, dH, bi, dI, dJ, dK, dL, az, n, dM, hg, hh, dN, dO int32
	var dP, cf, bj, dQ, hi, dR, cg, i, bk, j, t, hj, hk, dS, hl, ch int32
	var dT, ci, dU, cj, dV, ck, dW, dX, hm, hn, ho, dY, dZ, d0, d1, d2 int32
	var hp, bl, d3, d4, d5, d6, o, bm, d7, d8, hq, hr, d9, hs, cl, ea int32
	var ht, hu, eb, e, ec, ed, hv, cm, hw, aA, ee, ef, hx, hy, hz, eg int32
	var G, aB, cn, eh, ei, hA, hB, p, ej, ek, el, em, co, hC, hD, hE int32
	var hF, en, eo, bn, ep, eq, er, es, cp, hG, hH, et, eu, ev, ew, hI int32
	var cq, hJ, aC, ex, ey, hK, hL, hM, ez, u, hN, hO, cr, cs, eA, eB int32
	var eC, eD, eE, aD, aa, eF, f, eG, eH, eI, eJ, aE, bo, eK, eL, bp int32
	var ct, hP, hQ, hR, eM, eN, hS, hT, H, hU, hV, eO, bq, eP, eQ, eR int32
	var hW, cu, hX, aF, eS, eT, hY, hZ, h0, eU, v, h1, eV, h2, eW, h3 int32
	var h4, q, cv, eX, eY, aG, aH, aI, aJ, aK, cw, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, h5, h6, cx, cy, e7, e8, e9, fa, ab, aL, fb, fc, k int32
	var fd, fe, ff, fg, fh, fi, cz, g, aM, fj, h7, fk, h8, h9, cA, ia int32
	var ib, fl, ic, fm, id, ie, ig, ih, x, fn, fo, fp, fq, r, fr, ii int32
	var fs, ft, fu, fv, y, z, fw, ij, ik, il, fx, fy, im, in, fz, fA int32
	var fB, br, bs, ac, fC, cB, io, ip, aN, iq, aO, fD, fE, fF, fG, fH int32
	var bt, cC, ir, is, it, fI, fJ, iu, iv, I, fK, fL, iw, ix, J, fM int32
	var fN, iy, cD, iz, cE, fO, fP, bu, fQ, fR, cF, fS, iA, iB, iC, iD int32
	var iE, fT, fU, ad, K, ae, af, ag, fV, fW, ah, ai, aj, ak, al, am int32
	var an, ao, ap, fX, fY, aP, aQ, aR, aS, aT, aU, aV, aW, aq, ar, as int32
	var at, au, av, aw, ax, cG, fZ, f0, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, cH, cI, cJ, cK, cL, cM, f1, cN, f2, f3, f4, f5, f6, f7, aX int32
	var aY, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, f8, f9, aZ, a0, a1, a2, a3, a4, a5, a6, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, ga, gb, L, N, O, P, Q, R, S, gc int32
	var gd, bV, ge, gf, gg, gh, gi, gj, gk, gl, cY, cZ, c0, c1, c2, c3 int32
	var a7, a8, gm, A, B, C, D, E, F, gn, c4, c5, c6, c7, c8, c9 int32
	var bW, bX, bY, bZ, b0, b1, gp, gq, T, U, V, W, X, gr, gs, gt int32
	var gu, s, l, w, gv, gw, b2, gx, gy, b3, gz, gA, a9, ba int32
	var iF int64
	_, _, _, _ = gJ, gT, gW, iE
	gB = m.G0
	b = gB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	da = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gC
	iF = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iF
	if l3 == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 < 0 {
		goto s
	}
	if b4 == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 18371
	gT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dn = Y + 4790
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto aR
	}
	do = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto aT
	}
	dp = Y + 20997
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, Y+99579, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bg == 0 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dq {
		goto t
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr
	if dr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
t:
	ds = m.G1
	Fn9973(m, ds+18358, 1096, ds+2323)
	a = m.M
	a9 = 0
	ba = b
i:
	m.G0 = ba + 96
	return a9
b:
	gv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gv {
		goto P
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gw
	if gw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if b2 == 0 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gx {
		goto u
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gy
	if gy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if b3 == 0 {
		a9 = s
		ba = l
		goto i
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gz {
		a9 = s
		ba = l
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gA
	if gA != 0 {
		a9 = s
		ba = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	a9 = s
	ba = l
	goto i
j:
	if X == 0 {
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto v
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if T == 0 {
		s = U
		l = V
		w = W
		goto b
	}
	gt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gt {
		s = U
		l = V
		w = W
		goto b
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gu
	if gu != 0 {
		s = U
		l = V
		w = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = U
	l = V
	w = W
	goto b
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gp {
		T = bW
		U = bX
		V = bY
		W = b0
		X = b1
		goto j
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gq
	if gq != 0 {
		T = bW
		U = bX
		V = bY
		W = b0
		X = b1
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	T = bW
	U = bX
	V = bY
	W = b0
	X = b1
	goto j
R:
	if c7 == 0 {
		T = c4
		U = c5
		V = c6
		W = c8
		X = c9
		goto j
	}
	bW = c4
	bX = c5
	bY = c6
	bZ = c7
	b0 = c8
	b1 = c9
	goto Q
a:
	gn = m.G1
	Fn9973(m, gn+18358, E, gn+2323)
	a = m.M
	c4 = A
	c5 = 0
	c6 = B
	c7 = C
	c8 = D
	c9 = F
	goto R
c:
	gm = 0
	A = a7
	B = b
	C = gm
	D = c
	E = a8
	F = gm
	goto a
w:
	A = cY
	B = c0
	C = cZ
	D = c1
	E = c2
	F = c3
	goto a
S:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	cY = 0
	cZ = gg
	c0 = gh
	c1 = gi
	c2 = gj
	c3 = gl
	goto w
x:
	gX = m.G9
	if d == gX {
		goto T
	}
	gY = m.G10
	if d == gY {
		goto T
	}
	gZ = m.G5
	if d != gZ {
		goto aV
	}
T:
	g0 = m.G9
	dy = base.B2i32(d == g0)
aW:
	if dy != 0 {
		goto aX
	}
	g1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[363])))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		s = cc
		l = b
		w = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[363])))
	s = g3
	l = b
	w = c
	goto b
aY:
	bh = 0
	Fn10006(m, ay, bh, bh, bh)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		a7 = bh
		a8 = dm
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	Z = 0
	dv = 1102
	if du == Z {
		gg = Z
		gh = b
		gi = c
		gj = dv
		gk = ay
		gl = Z
		goto S
	}
	A = Z
	B = b
	C = Z
	D = c
	E = dv
	F = Z
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(cb)+84))
	gM = m.G36
	if cb == gM {
		goto x
	}
	if gL&134217728 != 0 {
		goto x
	}
	gN = m.G36
	gO = m.Env.PyType_IsSubtype(m, cb, gN)
	a = m.M
	if gO != 0 {
		goto x
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	dm = 1102
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ay = Fn9963(m, gS, b+84, -2147483647)
	a = m.M
	if ay != 0 {
		goto aY
	}
	a7 = dl
	a8 = dm
	goto c
M:
	switch l2 + -1 {
	case 0:
		b9 = 0
		goto U
	case 1:
		goto a0
	default:
		goto aO
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg
	if dg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto h
N:
	b7 = 0
	gD = m.G1
	gE = Fn10103(m, l3, l1+l2<<2, b+80, b7, b+72, l2, b4, gD+18371, b7)
	a = m.M
	if gE < b7 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dd != 0 {
		b8 = dd
		goto a1
	}
	gF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[372])))
	de = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < de {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = de + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	b8 = bb
a1:
	if l2 != 0 {
		c = b8
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gG != 0 {
		c = b8
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 18371
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 100125
	gH = m.G15
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, bc+99579, b+48)
	a = m.M
	goto s
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	goto N
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < db {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = db + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	goto O
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	if b9 != 0 {
		c = b9
		goto k
	}
	gK = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[372])))
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	c = bf
	goto k
a0:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dh {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dh + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	b9 = be
	goto U
aP:
	dn = Y + 5543
	goto aQ
aR:
	do = 1
	goto aS
aT:
	dp = Y + 100125
	goto aU
aV:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aW
	}
	a7 = dw
	a8 = 1103
	goto c
aX:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+87)))
	if g4&16 == 0 {
		goto a8
	}
	g5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[373])))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if dC == 0 {
		goto a9
	}
	g6 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	h = g6
ba:
	if h != 0 {
		goto bb
	}
	a7 = 0
	a8 = 1107
	goto c
l:
	if S == 0 {
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto y
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	bV = 0
	if Q == bV {
		cY = bV
		cZ = L
		c0 = N
		c1 = O
		c2 = P
		c3 = R
		goto w
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ge {
		cY = bV
		cZ = L
		c0 = N
		c1 = O
		c2 = P
		c3 = R
		goto w
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gf
	if gf != 0 {
		A = bV
		B = N
		C = L
		D = O
		E = P
		F = R
		goto a
	}
	gg = L
	gh = N
	gi = O
	gj = P
	gk = Q
	gl = R
	goto S
V:
	ga = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ga {
		L = bN
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		goto l
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gb
	if gb != 0 {
		L = bN
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	L = bN
	N = bO
	O = bP
	P = bQ
	Q = bR
	R = bS
	S = bT
	goto l
m:
	if a6 == 0 {
		L = aZ
		N = a0
		O = a1
		P = a2
		Q = a3
		R = a4
		S = a5
		goto l
	}
	bN = aZ
	bO = a0
	bP = a1
	bQ = a2
	bR = a3
	bS = a4
	bT = a5
	bU = a6
	goto V
W:
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		aZ = bE
		a0 = bF
		a1 = bH
		a2 = bI
		a3 = bJ
		a4 = bK
		a5 = bL
		a6 = bM
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		aZ = bE
		a0 = bF
		a1 = bH
		a2 = bI
		a3 = bJ
		a4 = bK
		a5 = bL
		a6 = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aZ = bE
	a0 = bF
	a1 = bH
	a2 = bI
	a3 = bJ
	a4 = bK
	a5 = bL
	a6 = bM
	goto m
X:
	if cR == 0 {
		aZ = cP
		a0 = cQ
		a1 = cS
		a2 = cT
		a3 = cU
		a4 = cV
		a5 = cW
		a6 = cX
		goto m
	}
	bE = cP
	bF = cQ
	bG = cR
	bH = cS
	bI = cT
	bJ = cU
	bK = cV
	bL = cW
	bM = cX
	goto W
d:
	Fn9935(m, aX)
	a = m.M
	cO = 0
	cP = cO
	cQ = b
	cR = n
	cS = c
	cT = 1110
	cU = cO
	cV = cO
	cW = az
	cX = aY
	goto X
Y:
	aX = o
	aY = i
	goto d
Z:
	f7 = 0
	bE = f2
	bF = b
	bG = f3
	bH = e
	bI = f4
	bJ = f7
	bK = f5
	bL = f7
	bM = f6
	goto W
aa:
	cN = 0
	f2 = cN
	f3 = d
	f4 = 1111
	f5 = cN
	f6 = cN
	goto Z
z:
	f1 = 0
	A = cL
	B = b
	C = f1
	D = e
	E = cM
	F = f1
	goto a
A:
	cL = cK
	cM = 1113
	goto z
B:
	A = cI
	B = b
	C = f
	D = e
	E = cJ
	F = 0
	goto a
C:
	bW = 0
	bX = eO
	bY = b
	bZ = f
	b0 = e
	b1 = 0
	goto Q
D:
	cI = cH
	cJ = 1118
	goto B
ab:
	f2 = f
	f3 = g
	f4 = 1120
	f5 = k
	f6 = 0
	goto Z
n:
	cP = bw
	cQ = bv
	cR = bx
	cS = by
	cT = bz
	cU = bA
	cV = bB
	cW = bC
	cX = bD
	goto X
o:
	cG = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		bv = b
		bw = ar
		bx = as
		by = at
		bz = au
		bA = av
		bB = aw
		bC = ax
		bD = cG
		goto n
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		bv = b
		bw = ar
		bx = as
		by = at
		bz = au
		bA = av
		bB = aw
		bC = ax
		bD = cG
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bv = b
	bw = ar
	bx = as
	by = at
	bz = au
	bA = av
	bB = aw
	bC = ax
	bD = cG
	goto n
p:
	if aP != 0 {
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		av = aU
		aw = aV
		ax = aW
		goto o
	}
	bv = b
	bw = aQ
	bx = aR
	by = aS
	bz = aT
	bA = aU
	bB = aV
	bC = aW
	bD = 0
	goto n
q:
	fX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fX {
		aP = ai
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		goto p
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY
	if fY != 0 {
		aP = ai
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aP = ai
	aQ = aj
	aR = ak
	aS = al
	aT = am
	aU = an
	aV = ao
	aW = ap
	goto p
bc:
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h6 = m.G23
	if h5 == h6 {
		goto bd
	}
	ab = 0
	aL = q
	fb = -2147483647
	fc = b + 84
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	k = Fn9963(m, aL, fc, fb)
	a = m.M
	if ab == 0 {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	fh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fh {
		goto ad
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fi
	if fi != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	cz = 0
	if k == cz {
		cH = cz
		goto D
	}
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto bf
	}
	A = cz
	B = b
	C = f
	D = e
	E = 1119
	F = k
	goto a
ae:
	e6 = 0
	ah = eZ
	ai = e0
	aj = e1
	ak = e2
	al = e3
	am = e4
	an = e6
	ao = e5
	ap = e6
	goto q
e:
	cw = 0
	eZ = aH
	e0 = cw
	e1 = aI
	e2 = cw
	e3 = aJ
	e4 = aK
	e5 = cw
	goto ae
f:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
bg:
	ed = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[361])))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[374])))
	hw = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hv, cm, hw)
	a = m.M
	if aA == 0 {
		goto bh
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ee {
		G = aA
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee + 1
	G = aA
af:
	aB = Fn10134(m, G, e)
	a = m.M
	if aB != 0 {
		goto bi
	}
	cn = 0
	eZ = G
	e0 = cn
	e1 = cn
	e2 = d
	e3 = e
	e4 = 1111
	e5 = cn
	goto ae
ag:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = eb
	goto f
a8:
	az = 0
	n = m.Env.PyList_New(m, az)
	a = m.M
	if n == az {
		aX = az
		aY = az
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hg = m.G31
	if dM == hg {
		goto bj
	}
	hh = m.G32
	if dM != hh {
		goto bk
	}
bj:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		cg = dN
		i = c
		bk = dN
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
	dP = 0
	cg = dP
	i = c
	bk = dP
ah:
	j = 0
	t = cg
F:
	if bk != 0 {
		goto bl
	}
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hk = m.G31
	dS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hj != hk {
		goto bm
	}
	if dS <= t {
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(hl+t<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dT < 1073741824 {
		cj = ch
		dV = dT
		goto ai
	}
	ck = ch
aj:
	o = ck
	bm = t + 1
bn:
	if j == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[375])))
	d9 = Fn10161(m, o, hr)
	a = m.M
	if d9 < 0 {
		goto Y
	}
	if d9 == 0 {
		j = o
		t = bm
		goto F
	}
	hs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hs <= cl {
		goto bo
	}
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ea + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cl + 1
	ht = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(ht+cl<<2))) = o
	j = o
	t = bm
	goto F
a9:
	g7 = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	h = g7
	goto ba
bb:
	g8 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[376])))
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	if dE == 0 {
		goto bq
	}
	cd = 1107
	ha = m.G1
	hb = m.Env.Py_EnterRecursiveCall(m, ha+10430)
	a = m.M
	if hb == 0 {
		goto br
	}
	aH = h
	aI = 0
	aJ = c
	aK = cd
	goto e
ak:
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		e = bi
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL == 0 {
		eb = bi
		goto ag
	}
	e = bi
	goto f
bq:
	dG = 0
	dH = m.Env.PyObject_Call(m, h, dD, dG)
	a = m.M
	if dH != 0 {
		bi = dH
		goto ak
	}
	aH = h
	aI = dG
	aJ = c
	aK = 1107
	goto e
br:
	ce = 0
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, h, dD, ce)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		bi = dF
		goto ak
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		aH = h
		aI = ce
		aJ = c
		aK = cd
		goto e
	}
	hd = m.G1
	he = m.G19
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+41256)
	a = m.M
	aH = h
	aI = ce
	aJ = c
	aK = cd
	goto e
bk:
	cf = 0
	bj = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bj == cf {
		aX = cf
		aY = cf
		goto d
	}
	dQ = 0
	hi = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hi)+112))
	if dR == dQ {
		aX = dQ
		aY = bj
		goto d
	}
	cg = -1
	i = bj
	bk = dR
	goto ah
r:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	if j == 0 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	hp = m.G13
	bl = Fn9963(m, hp, b+84, -2147483647)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto an
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if bl != 0 {
		goto bs
	}
	a7 = d2
	a8 = 1110
	goto c
bl:
	dW = m.T0[bk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dW != 0 {
		o = dW
		bm = t
		goto bn
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto r
	}
	hm = m.G27
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn9995(m, dX, hn)
	a = m.M
	if ho != 0 {
		goto bt
	}
	aX = j
	aY = i
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dV + 1
	ck = cj
	goto aj
bm:
	if dS <= t {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i+16+t<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dU {
		ck = ci
		goto aj
	}
	cj = ci
	dV = dU
	goto ai
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		e = bl
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		e = bl
		goto f
	}
	eb = bl
	goto ag
bo:
	hu = m.Env.PyList_Append(m, n, o)
	a = m.M
	if hu == 0 {
		j = o
		t = bm
		goto F
	}
	goto Y
bh:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto bu
	}
	hx = m.G18
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ef, hy)
	a = m.M
	if hz == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	eg = Fn9980(m, cm)
	a = m.M
	if eg == 0 {
		goto aa
	}
	G = eg
	goto af
bi:
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	p = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483646), int32(0))
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto ap
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	el = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < el {
		goto aq
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = em
	if em != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	co = 0
	if p == 0 {
		cL = co
		cM = 1111
		goto z
	}
	hC = m.G9
	if p == hC {
		goto ar
	}
	hD = m.G10
	if p == hD {
		goto ar
	}
	hE = m.G5
	if p != hE {
		goto bv
	}
ar:
	hF = m.G9
	ep = base.B2i32(p == hF)
bw:
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	if ep != 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = es + 1
by:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	et = m.Env.PyObject_VectorcallMethod(m, hH, b+80, int32(-2147483647), cp)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto at
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if et == 0 {
		goto bz
	}
	s = et
	l = b
	w = e
	goto b
bv:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if en <= eo {
		ep = eo
		goto bw
	}
	bn = 0
	aP = p
	aQ = en
	aR = bn
	aS = e
	aT = 1111
	aU = bn
	aV = bn
	aW = bn
	goto p
bx:
	ew = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[361])))
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[379])))
	hJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hI, cq, hJ)
	a = m.M
	if aC == 0 {
		goto bA
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		u = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex + 1
	u = aC
au:
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G23
	if hN == hO {
		goto bB
	}
	eE = b + 84
	aD = u
	aa = 0
	eF = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	f = Fn9963(m, aD, eE, eF)
	a = m.M
	if aa == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto I
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	aE = 0
	if f == aE {
		cK = aE
		goto A
	}
	bo = m.Env.PyObject_Size(m, d)
	a = m.M
	if bo != -1 {
		goto bD
	}
	cI = aE
	cJ = 1114
	goto B
bz:
	cL = cp
	cM = 1112
	goto z
bA:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bE
	}
	hK = m.G18
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, ey, hL)
	a = m.M
	if hM == 0 {
		cK = co
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	ez = Fn9980(m, cq)
	a = m.M
	if ez == 0 {
		cK = co
		goto A
	}
	u = ez
	goto au
bB:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	eE = b + 80
	aD = cr
	aa = cs
	eF = 2
	goto bC
bD:
	if 199999 < bo {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eK = b + 84
	eL = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[380])))
	ct = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[381])))
	if ct != hP {
		goto bI
	}
	eM = 24
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(bp+eM)))
	if eN == 0 {
		goto ax
	}
	hS = m.T0[eN].(func(*base.Module, int32, int32, int32, int32) int32)(m, bp, eK, -2147483646, 0)
	a = m.M
	H = hS
bK:
	if H != 0 {
		goto bL
	}
	cI = 0
	cJ = 1115
	goto B
bH:
	eR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[361])))
	cu = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[382])))
	hX = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hW, cu, hX)
	a = m.M
	if aF == 0 {
		goto bM
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		v = aF
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eS + 1
	v = aF
ay:
	h1 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[383])))
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eW == 0 {
		goto bN
	}
	h3 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, v, eV)
	a = m.M
	q = h3
bO:
	if q != 0 {
		goto bP
	}
	cv = 0
	bN = f
	bO = b
	bP = e
	bQ = 1118
	bR = cv
	bS = cv
	bT = cv
	bU = v
	goto V
ax:
	hT = m.Env.PyObject_VectorcallDict(m, bp, eK, int32(-2147483646), int32(0))
	a = m.M
	H = hT
	goto bK
bI:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if hQ&8 == 0 {
		goto ax
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	eM = hR
	goto bJ
bL:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[363])))
	eO = m.Env.PyUnicode_Join(m, hV, H)
	a = m.M
	if eO == 0 {
		bq = 0
		aq = H
		ar = f
		as = bq
		at = e
		au = 1115
		av = bq
		aw = bq
		ax = bq
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eP {
		goto C
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eQ
	if eQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto C
bM:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto bQ
	}
	hY = m.G18
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, eT, hZ)
	a = m.M
	if h0 == 0 {
		cH = aE
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eU = Fn9980(m, cu)
	a = m.M
	if eU == 0 {
		cH = aE
		goto D
	}
	v = eU
	goto ay
bN:
	h4 = m.Env.PyObject_GetAttr(m, v, eV)
	a = m.M
	q = h4
	goto bO
bP:
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	aG = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	if aG != 0 {
		goto bc
	}
	aH = q
	aI = f
	aJ = e
	aK = 1118
	goto e
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = e7 + 1
bR:
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e8 + 1
bS:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	ab = cy
	aL = cx
	fb = 2
	fc = b + 80
	goto be
bf:
	aM = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	if aM == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	fj = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h7
	fk = b + 80 | 4
	h8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[381])))
	h9 = m.G49
	cA = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if h8 != cA {
		goto bT
	}
	fl = 24
bU:
	ic = m.G49
	fm = *(*int32)(unsafe.Add(a, uint32(ic+fl)))
	if fm == 0 {
		goto aB
	}
	id = m.G49
	ie = m.T0[fm].(func(*base.Module, int32, int32, int32, int32) int32)(m, id, fk, -2147483645, 0)
	a = m.M
	x = ie
bV:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	if x == 0 {
		goto ab
	}
	fp = 1120
	fq = 0
	r = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if r != 0 {
		goto bW
	}
	fr = 0
	ah = x
	ai = fr
	aj = f
	ak = g
	al = e
	am = fp
	an = fq
	ao = k
	ap = fr
	goto q
aB:
	ig = m.G49
	ih = m.Env.PyObject_VectorcallDict(m, ig, fk, int32(-2147483645), int32(0))
	a = m.M
	x = ih
	goto bV
bT:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+85)))
	if ia&8 == 0 {
		goto aB
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cA)+28))
	fl = ib
	goto bU
bW:
	ii = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	if fs == 0 {
		ah = x
		ai = r
		aj = f
		ak = g
		al = e
		am = fp
		an = fq
		ao = k
		ap = 0
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	fv = b + 84
	y = 0
bX:
	z = m.T0[fs].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if z != 0 {
		goto bY
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto bZ
	}
	ij = m.G27
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = Fn9995(m, fw, ik)
	a = m.M
	if il == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto aE
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	Fn9935(m, y)
	a = m.M
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[363])))
	fz = m.Env.PyUnicode_Join(m, in, g)
	a = m.M
	if fz == 0 {
		goto b1
	}
	c4 = g
	c5 = fz
	c6 = b
	c7 = f
	c8 = e
	c9 = k
	goto R
g:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	if ad == 0 {
		aq = r
		ar = f
		as = g
		at = e
		au = ae
		av = af
		aw = k
		ax = ag
		goto o
	}
	ah = ad
	ai = r
	aj = f
	ak = g
	al = e
	am = ae
	an = af
	ao = k
	ap = ag
	goto q
aG:
	fU = 0
	ad = fU
	K = z
	ae = br
	af = fU
	ag = bs
	goto g
J:
	fT = 0
	ad = fT
	K = z
	ae = br
	af = fT
	ag = ac
	goto g
aH:
	iA = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iA
	iB = m.G1
	iC = m.G15
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+58385, b+32)
	a = m.M
	goto J
b0:
	fR = 1120
	cF = 0
	if y != 0 {
		ad = cF
		K = y
		ae = fR
		af = cF
		ag = cF
		goto g
	}
	fS = 0
	aq = r
	ar = f
	as = g
	at = e
	au = fR
	av = fS
	aw = k
	ax = fS
	goto o
b1:
	A = g
	B = b
	C = f
	D = e
	E = 1121
	F = k
	goto a
bY:
	if y == 0 {
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fA {
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fB
	if fB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	br = 1119
	bs = 0
	ac = Fn10134(m, z, k)
	a = m.M
	if ac == bs {
		goto aG
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if cB == 0 {
		goto aH
	}
	io = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if io == 0 {
		goto aH
	}
	ip = m.G5
	aN = m.Env.PySlice_New(m, z, ac, ip)
	a = m.M
	if aN == 0 {
		goto J
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aO = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	if aO == 0 {
		goto J
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fH = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[380])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[381])))
	if cC != ir {
		goto b2
	}
	fI = 24
b3:
	fJ = *(*int32)(unsafe.Add(a, uint32(bt+fI)))
	if fJ == 0 {
		goto aK
	}
	iu = m.T0[fJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, fv, -2147483646, 0)
	a = m.M
	I = iu
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fK {
		goto aL
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fL
	if fL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aL:
	if I == 0 {
		goto aG
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[363])))
	J = m.Env.PyUnicode_Join(m, ix, I)
	a = m.M
	if J != 0 {
		goto b5
	}
	ad = I
	K = z
	ae = br
	af = 0
	ag = bs
	goto g
aK:
	iv = m.Env.PyObject_VectorcallDict(m, bt, fv, int32(-2147483646), int32(0))
	a = m.M
	I = iv
	goto b4
b2:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+85)))
	if is&8 == 0 {
		goto aK
	}
	it = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	fI = it
	goto b3
b5:
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	iy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iy <= cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cD + 1
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+cD<<2))) = J
	bu = 0
L:
	fQ = 0
	if bu == fQ {
		y = z
		goto bX
	}
	ad = fQ
	K = z
	ae = br
	af = J
	ag = bs
	goto g
b6:
	cE = m.Env.PyList_Append(m, g, J)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		bu = cE
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		bu = cE
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bu = cE
	goto L
}
func Fn11418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, eG, b, d, bi, bj, e, bk, bl, eH, aK, aL, bm, bn, bo, eI int32
	var eJ, t, bp, bq, br, bs, bt, bu, bv, bw, al, bx, P, by, bz, bA int32
	var bB, eK, aM, eL, ab, bC, am, eM, eN, eO, bD, bE, bF, eP, eQ, eR int32
	var aN, aO, E, eS, eT, bG, aP, Q, eU, eV, bH, bI, eW, bJ, F, eX int32
	var bK, eY, eZ, aQ, e0, e1, e2, e3, bL, aR, bM, f, bN, bO, bP, bQ int32
	var bR, bS, bT, e4, e5, bU, bV, aS, bW, e6, aT, an, bX, e7, bY, ao int32
	var bZ, b0, ac, e8, e9, fa, fb, b1, aU, b2, b3, b4, fc, fd, fe, ap int32
	var b5, ad, b6, ae, b7, aV, aW, aX, b8, b9, aq, k, ca, cb, cc, cd int32
	var ff, fg, ar, G, af, fh, ag, fi, ce, fj, fk, cf, cg, g, c, j int32
	var ch, ci, cj, ck, cl, fl, cm, fm, cn, fn, fo, aY, ah, aZ, as, fp int32
	var a0, co, fq, fr, cp, cq, fs, R, ft, fu, cr, a1, ai, p, cs, ct int32
	var cu, cv, fv, fw, fx, fy, fz, fA, fB, a2, a3, fC, a4, S, T, fD int32
	var cw, fE, fF, a5, fG, fH, fI, fJ, cx, a6, w, cy, cz, cA, cB, cC int32
	var cD, a7, fK, cE, cF, H, fL, cG, cH, fM, fN, cI, cJ, h, fO, cK int32
	var cL, I, cM, cN, cO, at, fP, cP, J, fQ, au, a8, cQ, cR, cS, cT int32
	var U, aj, cU, cV, cW, i, cX, cY, cZ, c0, c1, c2, c3, ak, fR, a9 int32
	var K, fS, c4, ba, c5, bb, c6, fT, av, l, n, c7, c8, fU, fV, aw int32
	var c9, da, db, dc, ax, dd, de, df, dg, dh, di, dj, fW, dk, fX, dl int32
	var fY, dm, V, W, X, Y, fZ, dn, f0, f1, f2, do, f3, f4, f5, f6 int32
	var o, dp, dq, dr, ds, f7, f8, f9, ga, gb, bc, dt, du, gc, bd, dv int32
	var ay, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, az, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, gd, ge, dW, gf int32
	var gg, gh, gi, Z, dX, dY, dZ, d0, d1, gj, gk, be, d2, d3, aa, x int32
	var y, z, bf, bg, d4, d5, bh, gl, gm, gn, gp, gq, d6, q, r, s int32
	var d7, d8, d9, ea, L, aA, N, aB, aC, aD, aE, aF, eb, ec, aG, ed int32
	var ee, ef, eg, aH, eh, ei, ej, ek, el, A, B, u, C, v, em, en int32
	var eo, ep, eq, er, es, et, aI, eu, ev, ew, ex, ey, ez, eA, aJ, gr int32
	var gs, gt, eB, eC, eD, eE, eF, O int32
	var gu int64
	_, _, _, _, _ = eO, fb, fe, gq, gt
	D = 0
	eG = m.G0
	b = eG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		O = D
		goto d
	}
	bi = 1
	if bi < l2 {
		goto az
	}
	bj = bi
aA:
	e = m.Env.PyTuple_FromArray(m, l1+4, bj+-1)
	a = m.M
	if e != 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		O = D
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl == 0 {
		eA = D
		goto K
	}
	O = D
d:
	m.G0 = b + 128
	return O
b:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	eF = m.G1
	Fn11290(m, eF+4564, 380, eF+2615)
	a = m.M
	O = D
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 4583
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 100125
	gr = m.G15
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aJ+99579, b+80)
	a = m.M
	goto b
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = eA
	goto d
aB:
	eH = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	if l3 == 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto b
	}
	if aK == 0 {
		goto O
	}
	if l2 == 0 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
aC:
	bn = 1
	if l2 < bn {
		goto aE
	}
	bo = bn
aF:
	eI = m.G1
	eJ = Fn11373(m, l3, l1+l2<<2, b+104, d, b+100, bo, aK, eI+4583, 1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eJ < 0 {
		goto aG
	}
	if 0 < l2 {
		P = t
		goto g
	}
	bp = (1 - l2) & 7
	if bp == 0 {
		bu = l2
		goto aH
	}
	bq = l2
	br = bp
aI:
	if t == 0 {
		goto N
	}
	bs = bq + 1
	bt = br + -1
	if bt != 0 {
		bq = bs
		br = bt
		goto aI
	}
	bu = bs
aH:
	if uint32(l2+6) < 7 {
		P = t
		goto g
	}
	bv = bu + -1
aJ:
	if t == 0 {
		goto N
	}
	bw = bv + 8
	if bw != 0 {
		bv = bw
		goto aJ
	}
	P = t
g:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aL:
	bB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[386])))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[387])))
	eL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aM, eL)
	a = m.M
	if ab == 0 {
		goto aM
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	E = ab
aO:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = m.G32
	if eS != eT {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	Q = e
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eV = m.G11
	if eU != eV {
		goto aS
	}
	bH = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bH == 0 {
		goto h
	}
	F = bH
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if bK == 0 {
		goto aU
	}
	eY = m.G1
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+10430)
	a = m.M
	if eZ != 0 {
		goto i
	}
	aQ = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, E, Q, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	f = aQ
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G32
	if bT == e4 {
		goto aX
	}
	e5 = m.G31
	if bT != e5 {
		goto aY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU != 3 {
		ac = bU
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bW {
		aT = bV
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = e6
aZ:
	an = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		bY = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = e7
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bZ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	aV = an
	aW = ao
	aX = aS
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = aV
	c = aW
	j = aX
j:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[388])))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cn == cl {
		goto a2
	}
	fn = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, P, cm)
	a = m.M
	aY = fn
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	ah = 0
	aZ = 382
	if aY == ah {
		aa = ah
		goto e
	}
	as = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if as == 0 {
		aa = ah
		goto e
	}
	fp = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[389])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		cp = a0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[389])))
	cp = fr
a4:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		R = as
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = fs
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = j
	ft = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fu = m.G32
	if ft != fu {
		goto a6
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	ai = g
a8:
	p = m.Env.PyNumber_Add(m, R, ai)
	a = m.M
	if p == 0 {
		aa = ah
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fv = m.G5
	if c != fv {
		goto a9
	}
	fw = m.G1
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.Env.PyErr_SetString(m, fy, fw+53884)
	a = m.M
	fz = m.G5
	x = p
	y = 0
	z = fz
c:
	L = x
	aA = g
	N = y
	aB = 0
	aC = z
	aD = aZ
	aE = j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aF == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto o
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto p
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	el = m.G1
	Fn11290(m, el+4564, aD, el+2615)
	a = m.M
	A = aA
	B = 0
	u = aB
	C = aC
	v = aE
f:
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	eo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if v == 0 {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eq {
		goto q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = er
	if er != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < es {
		goto r
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = et
	if et != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		O = B
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		O = B
		goto d
	}
	eA = B
	goto K
az:
	bj = l2
	goto aA
ac:
	L = d7
	aA = e
	N = d8
	aB = d9
	aC = d
	aD = ea
	aE = 0
	goto k
a:
	d7 = q
	d8 = r
	d9 = 0
	ea = s
	goto ac
h:
	d6 = 0
	q = d6
	r = d6
	s = 381
	goto a
aM:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto ad
	}
	eP = m.G18
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bF, eQ)
	a = m.M
	if eR != 0 {
		goto ba
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	q = aN
	r = aN
	s = 381
	goto a
aG:
	if t == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 4583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 100125
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, am+99579, b)
	a = m.M
	goto b
O:
	if l2 < 1 {
		goto bb
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	P = al
	goto g
aE:
	bo = l2
	goto aF
ad:
	aO = Fn11297(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	if aO == 0 {
		goto h
	}
	E = aO
	goto aO
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aP:
	aP = m.Env.PySequence_Tuple(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	if aP == 0 {
		goto h
	}
	Q = aP
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	eW = m.G11
	bJ = Fn11284(m, eW, b+108, -2147483647)
	a = m.M
	if bJ != 0 {
		F = bJ
		goto aT
	}
	q = 0
	r = bI
	s = 381
	goto a
ae:
	q = F
	r = bM
	s = 381
	goto a
aU:
	aR = m.Env.PyObject_Call(m, E, Q, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	if aR != 0 {
		f = aR
		goto aW
	}
	bM = 0
	goto ae
i:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	bM = bL
	goto ae
aV:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 != 0 {
		goto i
	}
	e1 = m.G1
	e2 = m.G19
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+41256)
	a = m.M
	goto i
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto af
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	bh = 0
	gl = Fn11383(m)
	a = m.M
	if gl == bh {
		goto bd
	}
	q = G
	r = bh
	s = aq
	goto a
aY:
	aq = 381
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto be
	}
	ca = 0
	q = ca
	r = ca
	s = aq
	goto a
bf:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5 + 1
bg:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
bh:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		aV = ad
		aW = ae
		aX = ap
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7 + 1
	aV = ad
	aW = ae
	aX = ap
	goto T
S:
	if ac < 4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	e8 = m.G1
	e9 = m.G26
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, e8+99663, b+32)
	a = m.M
	b1 = 0
	q = b1
	r = b1
	s = 381
	goto a
aX:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b0 == 3 {
		goto bf
	}
	ac = b0
	goto S
bi:
	aU = 0
	b2 = 381
	if !(aU <= ac) {
		q = 0
		r = aU
		s = b2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	b3 = m.G1
	if ac == 1 {
		goto bj
	}
	b4 = 20997
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	fc = m.G26
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, b3+42843, b+48)
	a = m.M
	q = 0
	r = aU
	s = b2
	goto a
bj:
	b4 = 100125
	goto bk
be:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	G = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G == 0 {
		bf = cd
		bg = ff + 20997
		goto t
	}
	af = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	fh = m.G1
	if af == 0 {
		bf = 1
		bg = fh + 100125
		goto t
	}
	ag = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	fi = m.G1
	if ag == 0 {
		bf = 2
		bg = fi + 20997
		goto t
	}
	ce = 0
	fj = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fk = Fn11382(m, fj, 3)
	a = m.M
	if !(ce <= fk) {
		d7 = G
		d8 = k
		d9 = ce
		ea = aq
		goto ac
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		g = af
		c = ag
		j = G
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		g = af
		c = ag
		j = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = af
	c = ag
	j = G
	goto j
a2:
	fo = m.Env.PyObject_GetAttr(m, P, cm)
	a = m.M
	aY = fo
	goto a3
e:
	x = 0
	y = aa
	z = c
	goto c
a6:
	a1 = m.Env.PySequence_Tuple(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 == 0 {
		aa = ah
		goto e
	}
	ai = a1
	goto a8
a9:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = m.G11
	if fA != fB {
		goto bl
	}
	a2 = m.Env.PyDict_Copy(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	if a2 != 0 {
		S = a2
		goto ah
	}
bm:
	x = p
	y = 0
	z = c
	goto c
ah:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if cw == 0 {
		goto bn
	}
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+10430)
	a = m.M
	if fF != 0 {
		goto u
	}
	a5 = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, T, p, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	w = a5
bp:
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	fK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[390])))
	H = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if H == a7 {
		goto bq
	}
	fL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+136))
	if cG != 0 {
		goto br
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		h = H
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cH + 1
	h = H
al:
	fO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[391])))
	I = m.Env.X_PyType_Lookup(m, cK, cL)
	a = m.M
	if I == 0 {
		goto bs
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+136))
	if cN != 0 {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cO + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	cP = cM
	J = I
bv:
	fQ = m.G23
	if cP == fQ {
		goto bw
	}
	U = 0
	aj = J
	cU = b + 108
	cV = -2147483648
bx:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	i = Fn11284(m, aj, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	if U == cW {
		goto v
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto v
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	if i == c1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	a9 = fR
by:
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	if K == 0 {
		goto bz
	}
	fS = m.G5
	if K != fS {
		goto bA
	}
bz:
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if c4 != 0 {
		a9 = c4
		goto by
	}
	ba = 0
	av = ba
	l = ba
	n = ba
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c7 + 1
bC:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aw = m.Env.PyObject_VectorcallMethod(m, fV, b+104, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = db
	if aw == db {
		goto bD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = av
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	if ax == dd {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < di {
		goto z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[393])))
	fX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if dl != 0 {
		goto bE
	}
	fY = m.Env.PyObject_Call(m, h, dk, int32(0))
	a = m.M
	Z = fY
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if Z != 0 {
		goto bF
	}
	dZ = 0
	L = dZ
	aA = g
	N = dZ
	aB = i
	aC = c
	aD = aZ
	aE = j
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	fC = m.G11
	a4 = Fn11284(m, fC, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	if a4 == a3 {
		x = p
		y = a3
		z = c
		goto c
	}
	S = a4
	goto ah
bn:
	a6 = m.Env.PyObject_Call(m, T, p, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 == 0 {
		goto bm
	}
	w = a6
	goto bp
u:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	x = p
	y = cx
	z = c
	goto c
bo:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto u
	}
	fH = m.G1
	fI = m.G19
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+41256)
	a = m.M
	goto u
br:
	cI = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, H, w, cE)
	a = m.M
	if cI != 0 {
		h = cI
		goto al
	}
	cJ = 0
	x = cJ
	y = cJ
	z = c
	goto c
bq:
	fM = m.G4
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetObject(m, fN, cF)
	a = m.M
	x = 0
	y = a7
	z = c
	goto c
w:
	be = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		aa = be
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		aa = be
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = 0
	y = be
	z = c
	goto c
bs:
	gj = m.G4
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetObject(m, gk, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto w
bt:
	at = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, I, w, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if at == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cP = fP
	J = at
	goto bv
bw:
	au = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cQ + 1
bG:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto ar
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	U = a8
	aj = au
	cU = b + 104
	cV = 1
	goto bx
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c5 + 1
bI:
	bb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c6 + 1
bJ:
	fT = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	av = K
	l = bb
	n = fT
	goto bB
bE:
	gd = m.G1
	ge = m.Env.Py_EnterRecursiveCall(m, gd+10430)
	a = m.M
	if ge != 0 {
		goto as
	}
	dW = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, h, dk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		Z = dW
		goto ap
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		goto as
	}
	gg = m.G1
	gh = m.G19
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+41256)
	a = m.M
as:
	Z = 0
	goto ap
bD:
	dm = m.G1
	Fn11290(m, dm+4564, 383, dm+2615)
	a = m.M
	Fn11385(m, ak, b+116, b+124, b+120)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	Y = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if Y == 0 {
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if dn != 0 {
		goto bK
	}
	f0 = m.Env.PyObject_Call(m, h, Y, int32(0))
	a = m.M
	o = f0
at:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	if o == 0 {
		goto A
	}
	f7 = m.G9
	if o == f7 {
		goto aw
	}
	f8 = m.G10
	if o == f8 {
		goto aw
	}
	f9 = m.G5
	if o != f9 {
		goto bL
	}
aw:
	ga = m.G9
	bc = base.B2i32(o == ga)
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto ax
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	if bc < 0 {
		goto A
	}
	if bc != 0 {
		goto bN
	}
	gc = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11313(m, gc, V, W, X)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
A:
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = av
	if ay == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	dA = 0
	if n == dA {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	L = 0
	aA = g
	N = dA
	aB = i
	aC = c
	aD = aZ
	aE = j
	goto k
bN:
	if V == 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto E
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dE
	if dE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	if W == dF {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	if X == dI {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = av
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if az == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if l == 0 {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		A = g
		B = dT
		u = i
		C = c
		v = j
		goto f
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU + 1
	A = g
	B = dV
	u = i
	C = c
	v = j
	goto f
bK:
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+10430)
	a = m.M
	if f2 != 0 {
		goto ay
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, h, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		o = do
		goto at
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		goto ay
	}
	f4 = m.G1
	f5 = m.G19
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+41256)
	a = m.M
ay:
	o = 0
	goto at
bL:
	gb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bc = gb
	goto bM
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d0 {
		A = g
		B = aw
		u = i
		C = c
		v = j
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d1
	if d1 != 0 {
		A = g
		B = aw
		u = i
		C = c
		v = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = g
	B = aw
	u = i
	C = c
	v = j
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	gm = m.G1
	gn = m.G26
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+42843, b+64)
	a = m.M
	q = G
	r = bh
	s = aq
	goto a
}
