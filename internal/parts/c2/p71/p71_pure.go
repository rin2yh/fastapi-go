//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p70"
	"unsafe"
)

func Fn1540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, eQ, b, aK, aa, aL, bs, aM, bt, aN, bu, aO, bv, aP, bw, eR int32
	var eS, aQ, bx, aR, aS, aT, by, bz, bA, aU, aV, eT, bB, bC, eU, eV int32
	var aW, bD, aX, bE, eW, bF, eX, eY, bG, eZ, bH, e0, bI, ab, bJ, e1 int32
	var bK, e2, bL, ac, e3, e4, bM, e5, e6, bN, aY, aZ, bO, e7, bP, bQ int32
	var a0, E, F, e8, e9, fa, fb, bR, a1, a2, bS, bT, ad, bU, bV, bW int32
	var ae, bX, a3, bY, a4, a5, bZ, a6, b0, fc, b1, fd, b2, a7, fe, b3 int32
	var ff, b4, a8, fg, b5, fh, fi, G, H, b6, h, a9, fj, b7, fk, b8 int32
	var fl, O, fm, b9, ca, fn, fo, fp, fq, y, fr, cb, cc, z, fs, cd int32
	var ce, ft, fu, cf, c, cg, fv, ch, ci, A, ba, cj, ck, bb, fw, u int32
	var bc, fx, af, bd, cl, cm, cn, co, P, cp, cq, cr, be, fy, ag, cs int32
	var ct, cu, cv, ah, cw, cx, bf, cy, cz, Q, fz, bg, B, fA, cA, bh int32
	var cB, bi, cC, fB, ai, e, f, fC, cD, fD, cE, fE, fF, I, cF, cG int32
	var fG, fH, cH, fI, cI, fJ, fK, i, cJ, cK, fL, fM, cL, cM, bj, cN int32
	var cO, cP, cQ, cR, fN, bk, fO, R, cS, cT, fP, fQ, fR, bl, v, fS int32
	var fT, aj, bm, cU, cV, cW, cX, S, cY, C, cZ, fU, w, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, g, fV, c9, fW, da, fX, fY, d, fZ, f0 int32
	var db, ak, dc, f1, f2, f3, f4, dd, al, de, df, dg, dh, di, dj, am int32
	var f5, f6, bn, dk, dl, T, an, ao, ap, bo, dm, dn, bp, aq, U, do int32
	var ar, dp, dq, dr, ds, dt, du, f7, dv, f8, dw, f9, ga, gb, dx, gc int32
	var gd, ge, gf, J, dy, dz, dA, dB, bq, dC, k, l, n, dD, as, dE int32
	var dF, o, x, V, dG, at, dH, dI, dJ, dK, dL, dM, K, p, L, N int32
	var gg, dN, gh, gi, gj, dO, gk, gl, gm, gn, j, dP, dQ, dR, dS, gp int32
	var gq, gr, gs, gt, br, dT, dU, gu, au, D, dV, av, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aw, eb, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, q, r, ax, el, em, en, eo, W, ay, ep int32
	var eq, er, s, t, es, et, az, eu, ev, aA, ew, ex, aB, ey, ez, aC int32
	var eA, eB, aD, eC, eD, X, aE, gv, gw, gx, aF, eE, eF, aG, eG, eH int32
	var aH, eI, eJ, aI, eK, eL, aJ, eM, eN, eO, Y int32
	var eP, gy, gz, gA int64
	_, _, _ = fm, fp, gx
	Z = 0
	eQ = m.G0
	b = eQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	aK = m.G1
	gy = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gA
	if l3 == Z {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 41069
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27538
	fm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	b9 = O + 6718
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 2 {
		goto aF
	}
	ca = 5
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, O+124398, b)
	a = m.M
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eH
	if eH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == 0 {
		goto n
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eI {
		goto n
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eJ
	if eJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
n:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto p
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eM {
		goto p
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eN
	if eN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
p:
	eO = m.G1
	Fn1486(m, eO+40859, 160, eO+4243)
	a = m.M
	Y = 0
i:
	m.G0 = b + 128
	return Y
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF == 0 {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eE {
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eF
	if eF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 41069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 27538
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, aE+124398, b+32)
	a = m.M
	goto g
aH:
	X = F + 2
	goto b
aI:
	X = F + 3
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	if y != 0 {
		goto aJ
	}
	W = 0
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ay == 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ep {
		goto q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eq
	if eq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	er = m.G1
	Fn1486(m, er+40859, 168, er+4243)
	a = m.M
	s = 0
	t = W
c:
	if t == 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < es {
		goto r
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = et
	if et != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if az == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto t
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ew {
		goto t
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ex
	if ex != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto u
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto v
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		Y = s
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		Y = s
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		Y = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Y = s
	goto i
aK:
	fq = m.Env.PyObject_GetAttr(m, h, b7)
	a = m.M
	y = fq
	goto V
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	fj = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[3])))
	fk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b8 == a9 {
		goto aK
	}
	fl = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, h, b7)
	a = m.M
	y = fl
	goto V
P:
	a1 = 1
	switch l2 + -2 {
	case 0:
		a3 = Z
		bY = a1
		a4 = 0
		goto W
	case 1:
		bV = Z
		bW = a1
		goto X
	case 2:
		bT = a1
		goto Y
	case 3:
		goto aL
	default:
		goto aC
	}
Q:
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&4 == 0 {
		goto aM
	}
	aQ = l2 << 2
	bx = l1 + aQ
	aR = b + 64 + aQ
	aS = 0
aN:
	aT = aS << 2
	by = *(*int32)(unsafe.Add(a, uint32(l3+16+aT)))
	bz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bz == 0 {
		goto aO
	}
	bA = bz
	aU = aR + 4
	aV = b + 96 + aQ
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if eT == by {
		goto aQ
	}
	bB = 4
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if bC != 0 {
		bA = bC
		aU = aU + bB
		aV = aV + bB
		goto aP
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eU = m.G1
	eV = Fn1533(m, by, b+64, aR, b+124, eU+41069)
	a = m.M
	switch eV + 1 {
	case 0:
		goto g
	default:
	case 2:
		goto aR
	}
Z:
	bF = aS + 1
	if bF != aa {
		aS = bF
		goto aN
	}
aS:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bG != 0 {
		ab = bG
		goto aT
	}
	eZ = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < bH {
		goto aU
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = bH + 1
aU:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	ab = bI
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		ac = bJ
		goto aV
	}
	e1 = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < bK {
		goto aW
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = bK + 1
aW:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	ac = bL
aV:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e3 != 0 {
		goto aX
	}
	e4 = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bM {
		goto aY
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bM + 1
aY:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e6
aX:
	if 1 < l2 {
		G = ac
		H = ab
		goto d
	}
	bN = (2 - l2) & 3
	if bN == 0 {
		a0 = l2
		goto aZ
	}
	aY = b + 96 + l2<<2
	aZ = l2
	bO = bN
a0:
	e7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if e7 == 0 {
		X = aZ
		goto b
	}
	bP = aZ + 1
	bQ = bO + -1
	if bQ != 0 {
		aY = aY + 4
		aZ = bP
		bO = bQ
		goto a0
	}
	a0 = bP
aZ:
	if uint32(l2+1) < 3 {
		G = ac
		H = ab
		goto d
	}
	E = b + 96 + a0<<2
	F = a0
a1:
	e8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if e8 == 0 {
		X = F
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if e9 != 0 {
		goto a2
	}
	X = F + 1
	goto b
R:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	goto Q
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bv {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bv + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO
	goto R
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bu {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bu + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	goto S
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bt {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bt + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	goto T
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bs + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	goto U
aM:
	eX = m.G1
	eY = Fn1534(m, l3, b+64, b+96, l2, aa, eX+41069, 1)
	a = m.M
	if eY < 0 {
		goto g
	}
	goto aS
aR:
	aX = *(*int32)(unsafe.Add(a, uint32(bx+aT)))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
a8:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+eW<<2))) = aX
	goto Z
aQ:
	aW = *(*int32)(unsafe.Add(a, uint32(bx+aT)))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	goto Z
a2:
	fa = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if fa == 0 {
		goto aH
	}
	fb = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if fb == 0 {
		goto aI
	}
	bR = F + 4
	if bR != 2 {
		E = E + 16
		F = bR
		goto a1
	}
	G = ac
	H = ab
	goto d
W:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bZ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b0 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	if a4 != 0 {
		a7 = a4
		goto bc
	}
	fc = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < b1 {
		goto bd
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = b1 + 1
bd:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	a7 = b2
bc:
	if a3 != 0 {
		a8 = a3
		goto be
	}
	fe = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < b3 {
		goto bf
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = b3 + 1
bf:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	a8 = b4
be:
	if bY == 0 {
		G = a8
		H = a7
		goto d
	}
	fg = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < b5 {
		goto bg
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = b5 + 1
bg:
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fi
	G = a8
	H = a7
	goto d
X:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bX + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	a3 = bV
	bY = bW
	a4 = ae
	goto W
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bV = ad
	bW = bT
	goto X
aL:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bS + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	bT = 0
	goto Y
aD:
	b9 = O + 7192
	goto aE
aF:
	ca = 2
	goto aG
aJ:
	fr = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[4])))
	z = m.Env.X_PyType_Lookup(m, cb, cc)
	a = m.M
	if z == 0 {
		goto bk
	}
	fs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fs)+136))
	if cd != 0 {
		goto bl
	}
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ce {
		c = z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ce + 1
	c = z
aa:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cg
	fv = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[5])))
	A = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if A == cg {
		goto bm
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if cj != 0 {
		goto bn
	}
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		u = A
		bc = ba
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ck + 1
	u = A
	bc = ba
ab:
	fx = m.G12
	if bc == fx {
		goto bo
	}
	P = u
	cp = 0
	cq = b + 68
	cr = -2147483648
bp:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	fy = Fn1478(m, P, cq, cr, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fy
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag == be {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto x
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto ad
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ae:
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	bg = fz
bq:
	B = *(*int32)(unsafe.Add(a, uint32(bg)))
	if B == 0 {
		goto br
	}
	fA = m.G5
	if B != fA {
		goto bs
	}
br:
	cA = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if cA != 0 {
		bg = cA
		goto bq
	}
	bh = 0
	ai = bh
	e = bh
	f = bh
bt:
	fC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[6])))
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cE == 0 {
		goto bu
	}
	fE = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	I = fE
bv:
	if I != 0 {
		goto bw
	}
	bq = 169
af:
	dC = 0
	k = dC
	l = dC
	n = bq
a:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dD
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == dD {
		o = k
		x = l
		V = n
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		o = k
		x = l
		V = n
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		o = k
		x = l
		V = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	o = k
	x = l
	V = n
k:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dG
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == dG {
		goto y
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto y
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dJ
	if x == dJ {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	dM = m.G1
	Fn1486(m, dM+40859, V, dM+4243)
	a = m.M
	Fn1541(m, Q, b+124, b+120, b+116)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if N == 0 {
		D = p
		goto A
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gg)+64))
	if dN != 0 {
		goto bx
	}
	gh = m.Env.PyObject_Call(m, c, N, int32(0))
	a = m.M
	j = gh
ag:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dR {
		goto ai
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dS
	if dS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	if j == 0 {
		D = p
		goto A
	}
	gp = m.G18
	if j == gp {
		goto aj
	}
	gq = m.G17
	if j == gq {
		goto aj
	}
	gr = m.G5
	if j != gr {
		goto by
	}
aj:
	gs = m.G18
	br = base.B2i32(j == gs)
bz:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if br < 0 {
		D = p
		goto A
	}
	if br != 0 {
		goto bA
	}
	gu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1542(m, gu, K, p, L)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	D = au
A:
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	av = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = ai
	if av == 0 {
		goto B
	}
	dW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dW {
		goto B
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dX
	if dX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if e == 0 {
		q = D
		r = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d0 {
		q = D
		r = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d1
	if d1 != 0 {
		q = D
		r = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = D
	r = o
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax == 0 {
		goto D
	}
	el = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < el {
		goto D
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = em
	if em != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if q == 0 {
		W = r
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		W = r
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		W = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	W = r
	goto j
al:
	do = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ai
	if ar == 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if f == 0 {
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto F
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	f7 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[7])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if dw != 0 {
		goto bB
	}
	f9 = m.Env.PyObject_Call(m, c, dv, int32(0))
	a = m.M
	J = f9
am:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto an
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if J != 0 {
		goto bC
	}
	q = 0
	r = U
	goto e
ao:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	o = bp
	x = bp
	V = 172
	goto k
ap:
	bo = 0
	dm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dm {
		k = ao
		l = bo
		n = ap
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dn
	if dn != 0 {
		k = ao
		l = bo
		n = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	k = ao
	l = bo
	n = ap
	goto a
aq:
	an = d
	ao = g
	ap = 173
	goto ap
f:
	q = T
	r = 0
	goto e
bl:
	cf = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, z, y, cb)
	a = m.M
	if cf != 0 {
		c = cf
		goto aa
	}
	T = 0
	goto f
bk:
	ft = m.G4
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	m.Env.PyErr_SetObject(m, fu, cc)
	a = m.M
	T = 0
	goto f
x:
	bn = 0
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		T = bn
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		T = bn
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	T = bn
	goto f
bm:
	f5 = m.G4
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetObject(m, f6, ci)
	a = m.M
	goto x
bn:
	bb = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, A, y, ch)
	a = m.M
	if bb == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	u = bb
	bc = fw
	goto ab
bo:
	af = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cl + 1
bD:
	cm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cm {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cm + 1
bE:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto ar
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	P = bd
	cp = af
	cq = b + 64
	cr = 1
	goto bp
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cB + 1
bF:
	bi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cC {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cC + 1
bG:
	fB = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	ai = B
	e = fB
	f = bi
	goto bt
bu:
	fF = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	I = fF
	goto bv
bw:
	cF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cF {
		goto as
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cG
	if cG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fG = m.G5
	if I == fG {
		goto bH
	}
	fH = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[6])))
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cI == 0 {
		goto bI
	}
	fJ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, h, cH)
	a = m.M
	i = fJ
bJ:
	cJ = 170
	if i == 0 {
		bq = cJ
		goto af
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cK + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cL = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483644), int32(0))
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	if cM < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
H:
	if cL == 0 {
		bq = cJ
		goto af
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cQ
	aq = cL
	U = cQ
	goto al
bH:
	cR = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[9])))
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[10])))
	fO = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fN, bk, fO)
	a = m.M
	if R == 0 {
		goto bM
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	v = R
bO:
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G12
	if fS == fT {
		goto bP
	}
	S = v
	cY = -2147483647
	C = 0
	cZ = b + 64 | 4
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	fU = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto bR
	}
	k = 0
	l = C
	n = 172
	goto a
bI:
	fK = m.Env.PyObject_GetAttr(m, h, cH)
	a = m.M
	i = fK
	goto bJ
bL:
	bj = cM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bj
	if bj == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cO = bj
bT:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto H
bS:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto H
	}
	cO = cN
	goto bT
bM:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto at
	}
	fP = m.G22
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, cT, fQ)
	a = m.M
	if fR != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ao
at:
	bl = Fn1488(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	if bl == 0 {
		goto ao
	}
	v = bl
	goto bO
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bP:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cU + 1
bV:
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cV + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto au
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	S = aj
	cY = 2
	C = bm
	cZ = b + 64
	goto bQ
bR:
	c0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c0 + 1
bX:
	c1 = m.Env.PyObject_Vectorcall(m, S, cZ, cY, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	if C == 0 {
		goto I
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	c4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c4 {
		goto av
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c5
	if c5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto aw
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c8
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if c1 == c8 {
		goto bY
	}
	fV = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[12])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if da == 0 {
		goto bZ
	}
	fX = m.T0[da].(func(*base.Module, int32, int32) int32)(m, h, c9)
	a = m.M
	d = fX
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		goto b1
	}
	k = g
	l = 0
	n = 173
	goto a
bY:
	dj = 172
	am = 0
	if g == am {
		k = am
		l = am
		n = dj
		goto a
	}
	an = g
	ao = am
	ap = dj
	goto ap
bZ:
	fY = m.Env.PyObject_GetAttr(m, h, c9)
	a = m.M
	d = fY
	goto b0
b1:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f0 = m.G14
	if fZ != f0 {
		goto b2
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db <= ak {
		goto ax
	}
	if ak <= db>>1 {
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dc + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+ak<<2))) = g
l:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = di + 1
b4:
	aq = g
	U = g
	goto al
b2:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dd = 0
	al = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483646), dd)
	a = m.M
	if al == dd {
		goto aq
	}
	de = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto l
ax:
	f2 = m.Env.PyList_Append(m, d, g)
	a = m.M
	if 0 <= f2 {
		goto l
	}
	goto aq
bB:
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+12755)
	a = m.M
	if gb != 0 {
		goto az
	}
	dx = m.T0[dw].(func(*base.Module, int32, int32, int32) int32)(m, c, dv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dx != 0 {
		J = dx
		goto am
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto az
	}
	gd = m.G1
	ge = m.G20
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+51292)
	a = m.M
az:
	J = 0
	goto am
bC:
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		s = aq
		t = U
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		s = aq
		t = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	s = aq
	t = U
	goto c
bA:
	if K == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		goto J
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d4
	if p == d4 {
		goto K
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto K
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d7
	if L == d7 {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ai
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	if aw == eb {
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ec {
		goto M
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ed
	if ed != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		goto N
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if e == 0 {
		goto O
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eg {
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eh
	if eh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	ei = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ej {
		s = ei
		t = o
		goto c
	}
	ek = m.G5
	*(*int32)(unsafe.Add(a, uint32(ek))) = ej + 1
	s = ek
	t = o
	goto c
bx:
	gi = m.G1
	gj = m.Env.Py_EnterRecursiveCall(m, gi+12755)
	a = m.M
	if gj != 0 {
		goto aA
	}
	dO = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, c, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dO != 0 {
		j = dO
		goto ag
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto aA
	}
	gl = m.G1
	gm = m.G20
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetString(m, gn, gl+51292)
	a = m.M
aA:
	j = 0
	goto ag
by:
	gt = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	br = gt
	goto bz
}
func Fn3661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, fA, b, b0, bx, by, b1, bz, b2, bA, fB, fC, b3, fD, b4, fE int32
	var b5, bb, fF, bB, fG, bC, b6, bD, b7, fH, b8, fI, b9, bc, fJ, fK int32
	var fL, W, E, ca, f, fM, fN, fO, cb, fP, fQ, cc, cd, ce, cf, cg int32
	var d, g, ch, fR, bE, fS, au, ci, cj, fT, fU, fV, ck, y, cl, bF int32
	var X, cm, fW, fX, cn, fY, co, fZ, f0, an, f1, f2, bG, bH, cp, cq int32
	var cr, cs, av, ct, ao, cu, cv, n, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, f3, f4, cF, cG, cH, cI, cJ, bd, f5, cK, f6, be, bI, bf, bg int32
	var cL, e, bh, aw, f7, f8, f9, cM, h, N, ga, gb, cN, gc, bJ, cO int32
	var bK, cP, bL, cQ, bM, cR, cS, gd, ge, gf, cT, cU, gg, gh, cV, cW int32
	var Y, gi, cX, bi, gj, gk, gl, cY, G, cZ, c0, gm, gn, c1, c2, O int32
	var gp, bN, bj, gq, gr, gs, c3, P, c4, c5, c6, gt, gu, c7, gv, gw int32
	var c8, c9, da, db, dc, ax, bO, bP, dd, de, df, dg, dh, gx, gy, ay int32
	var di, dj, dk, bQ, dl, dm, dn, c, bR, do, dp, i, dq, dr, gz, ds int32
	var gA, dt, gB, gC, Z, du, dv, dw, dx, dy, dz, gD, gE, dA, dB, gF int32
	var dC, gG, dD, gH, gI, j, gJ, az, gK, gL, bS, gM, gN, gO, dE, H int32
	var gP, gQ, gR, gS, gT, bT, dF, dG, gU, aA, dH, dI, gV, gW, dJ, dK int32
	var dL, bk, gX, bl, dM, gY, gZ, dN, dO, g0, dP, g1, dQ, g2, g3, k int32
	var g4, dR, g5, dS, g6, g7, aa, ap, dT, dU, dV, dW, bU, g8, aB, dX int32
	var aC, dY, dZ, g9, aq, d0, d1, d2, d3, ha, d4, d5, d6, d7, d8, hb int32
	var d9, ea, eb, hc, hd, he, hf, hg, Q, hh, aD, bm, hi, hj, hk, ec int32
	var R, ed, ee, ef, hl, hm, hn, eg, aE, eh, ei, bV, ho, hp, aF, ej int32
	var ek, aG, el, em, en, eo, ab, hq, S, bn, hr, hs, ht, ep, F, eq int32
	var er, hu, hv, es, et, eu, T, hw, bo, hx, hy, hz, ev, U, ew, ex int32
	var hA, hB, ey, hC, hD, ez, eA, eB, eC, eD, aH, ar, as, eE, eF, eG int32
	var eH, eI, bW, hE, hF, aI, eJ, eK, at, eL, eM, eN, eO, ac, ad, ae int32
	var af, eP, eQ, eR, eS, eT, eU, aJ, aK, aL, eV, eW, eX, I, J, K int32
	var L, eY, z, A, B, C, eZ, l, o, p, q, r, s, e0, e1, aM int32
	var aN, aO, aP, aQ, e2, e3, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, e4, e5, ag, ah, ai, aj, ak, al, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, t, u, v, w, x, fe, a5, a6, a7, bp, a8, ff int32
	var fg, fh, fi, bX, bY, fj, V, D, am, fk, fl, bq, fm, fn, br, fo int32
	var fp, bs, fq, fr, fs, bt, hG, hH, hI, bu, ft, fu, bv, fv, fw, bw int32
	var fx, fy, fz, a9, ba int32
	var hJ, hK int64
	_, _, _ = fL, hg, hI
	bZ = 0
	fA = m.G0
	b = fA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	b0 = m.G1
	hJ = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hK
	if l3 == bZ {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto o
	}
	if bx == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 45895
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 27538
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, bc+124398, b+16)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv == 0 {
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fv {
		goto p
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fw
	if fw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw == 0 {
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fx {
		goto q
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fy
	if fy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	fz = m.G1
	Fn3445(m, fz+45838, 479, fz+4445)
	a = m.M
	a9 = 0
	ba = b
f:
	m.G0 = ba + 112
	return a9
o:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bu == 0 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ft {
		goto e
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fu
	if fu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 45895
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 27538
	hG = m.G15
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, bt+124398, b+48)
	a = m.M
	goto o
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ca + 1
aL:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[16])))
	fO = m.Env.PyObject_HasAttrWithError(m, E, fN)
	a = m.M
	switch fO + 1 {
	case 0:
		bX = 487
		bY = E
		goto I
	case 1:
		goto aM
	default:
		d = E
	}
aN:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aO
	}
	bX = 489
	bY = d
I:
	fj = m.G1
	Fn3445(m, fj+45838, bX, fj+4445)
	a = m.M
	V = 0
	D = b
	am = bY
h:
	fk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fk {
		goto J
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fl
	if fl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if bq == 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fm {
		goto r
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fn
	if fn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	br = *(*int32)(unsafe.Add(a, uint32(D)+76))
	if br == 0 {
		goto s
	}
	fo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fo {
		goto s
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fp
	if fp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+80))
	if bs == 0 {
		a9 = V
		ba = D
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fq {
		a9 = V
		ba = D
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fr
	if fr != 0 {
		a9 = V
		ba = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	a9 = V
	ba = D
	goto f
E:
	if l2 != 2 {
		goto aK
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = b6 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < b7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = b7 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	fH = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < b8 {
		goto aR
	}
	fI = m.G17
	*(*int32)(unsafe.Add(a, uint32(fI))) = b8 + 1
aR:
	b9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	W = b9
	goto g
F:
	bA = 0
	fB = m.G1
	fC = Fn3571(m, l3, l1+l2<<2, b+96, bA, b+72, l2, bx, fB+45895, bA)
	a = m.M
	if fC < bA {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 != 0 {
		bb = b3
		goto aS
	}
	fD = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b4 {
		goto aT
	}
	fE = m.G17
	*(*int32)(unsafe.Add(a, uint32(fE))) = b4 + 1
aT:
	b5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	bb = b5
aS:
	if 1 < uint32(l2) {
		W = bb
		goto g
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+72+l2<<2)))
	if fF == 0 {
		fs = l2
		goto H
	}
	bB = l2 + 1
	if bB == 2 {
		W = bb
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+72+bB<<2)))
	if fG == 0 {
		fs = bB
		goto H
	}
	W = bb
	goto g
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	goto F
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = b1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	goto G
aM:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	cc = m.Env.PyObject_VectorcallMethod(m, fQ, b+96, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if cc == 0 {
		bX = 488
		bY = E
		goto I
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto L
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	d = cc
	goto aN
aO:
	ch = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[17])))
	bE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	fS = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bE, fS)
	a = m.M
	if au == 0 {
		goto aX
	}
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		y = au
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ci + 1
	y = au
M:
	cl = 490
	bF = 0
	X = m.Env.PyList_New(m, int32(1))
	a = m.M
	if X == bF {
		eV = y
		eW = bF
		eX = cl
		goto N
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
aY:
	fW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(fW))) = d
	fX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[19])))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if co == 0 {
		goto aZ
	}
	fZ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d, cn)
	a = m.M
	an = fZ
a0:
	if an == 0 {
		z = y
		A = bF
		B = cl
		C = X
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f2 = m.G12
	if f1 == f2 {
		goto a1
	}
	av = y
	ct = b + 100
	ao = 0
	cu = -2147483646
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	cv = 0
	n = Fn3456(m, av, ct, cu, cv)
	a = m.M
	if ao == cv {
		goto t
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	cy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cy {
		goto O
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cz
	if cz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
O:
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	cC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cC {
		goto Q
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	if n == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f3 = m.G14
	if cE == f3 {
		goto a3
	}
	f4 = m.G13
	if cE != f4 {
		goto a4
	}
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if cF <= 1073741823 {
		goto a5
	}
	e = n
	bh = 0
	aw = 0
v:
	f7 = m.G5
	f8 = m.G17
	f9 = m.G18
	cM = base.B2i32(W == f9)
	h = 0
	N = bh
R:
	if aw != 0 {
		goto a6
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = m.G14
	cN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga != gb {
		goto a7
	}
	if cN <= N {
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gc+N<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cO < 1073741824 {
		bL = bJ
		cQ = cO
		goto S
	}
	bM = bJ
T:
	c = bM
	bR = N + 1
a8:
	if h == 0 {
		goto w
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto w
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	i = 0
	dq = 491
	dr = Fn3663(m, c, f)
	a = m.M
	if dr < i {
		z = e
		A = c
		B = dq
		C = i
		goto a
	}
	if dr != 0 {
		goto U
	}
	gz = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[19])))
	gA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dt == 0 {
		goto a9
	}
	gB = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, f, ds)
	a = m.M
	Z = gB
ba:
	if Z == 0 {
		z = e
		A = c
		B = dq
		C = i
		goto a
	}
	du = m.Env.PySequence_Contains(m, Z, c)
	a = m.M
	if 0 <= du {
		goto bb
	}
	ac = e
	ad = Z
	ae = c
	af = 491
j:
	eP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eP {
		aJ = ac
		aK = ae
		aL = af
		goto x
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eQ
	if eQ != 0 {
		aJ = ac
		aK = ae
		aL = af
		goto x
	}
	eR = ac
	eS = ad
	eT = ae
	eU = af
bc:
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aJ = eR
	aK = eT
	aL = eU
x:
	if aJ != 0 {
		eV = aJ
		eW = aK
		eX = aL
		goto N
	}
	t = aK
	u = b
	v = g
	w = d
	x = aL
b:
	fe = m.G1
	Fn3445(m, fe+45838, x, fe+4445)
	a = m.M
	a5 = 0
	a6 = t
	a7 = u
	bp = v
	a8 = w
bd:
	ff = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	if a6 == 0 {
		V = a5
		D = a7
		am = a8
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fh {
		V = a5
		D = a7
		am = a8
		goto h
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fi
	if fi != 0 {
		V = a5
		D = a7
		am = a8
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	V = a5
	D = a7
	am = a8
	goto h
u:
	t = 0
	u = b
	v = g
	w = d
	x = 490
	goto b
aX:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto be
	}
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cj, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ck = Fn3464(m, bE)
	a = m.M
	if ck == 0 {
		goto u
	}
	y = ck
	goto M
W:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	t = e8
	u = e9
	v = fa
	w = fb
	x = fc
	goto b
k:
	if al != 0 {
		goto bf
	}
	t = ag
	u = ah
	v = ai
	w = aj
	x = ak
	goto b
y:
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e4 {
		ag = aY
		ah = aZ
		ai = a1
		aj = a2
		ak = a3
		al = a4
		goto k
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e5
	if e5 != 0 {
		ag = aY
		ah = aZ
		ai = a1
		aj = a2
		ak = a3
		al = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ag = aY
	ah = aZ
	ai = a1
	aj = a2
	ak = a3
	al = a4
	goto k
l:
	if aT == 0 {
		ag = aR
		ah = aS
		ai = aU
		aj = aV
		ak = aW
		al = aX
		goto k
	}
	aY = aR
	aZ = aS
	a0 = aT
	a1 = aU
	a2 = aV
	a3 = aW
	a4 = aX
	goto y
z:
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		aR = aM
		aS = b
		aT = aN
		aU = g
		aV = d
		aW = aO
		aX = aQ
		goto l
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3
	if e3 != 0 {
		aR = aM
		aS = b
		aT = aN
		aU = g
		aV = d
		aW = aO
		aX = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aR = aM
	aS = b
	aT = aN
	aU = g
	aV = d
	aW = aO
	aX = aQ
	goto l
c:
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e0 {
		goto X
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e1
	if e1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if r == 0 {
		aR = o
		aS = b
		aT = p
		aU = g
		aV = d
		aW = q
		aX = s
		goto l
	}
	aM = o
	aN = p
	aO = q
	aP = r
	aQ = s
	goto z
a:
	eZ = 0
	l = z
	o = A
	p = eZ
	q = B
	r = C
	s = eZ
	goto c
d:
	eY = 0
	l = I
	o = J
	p = eY
	q = K
	r = eY
	s = L
	goto c
N:
	I = eV
	J = eW
	K = eX
	L = 0
	goto d
aZ:
	f0 = m.Env.PyObject_GetAttr(m, d, cn)
	a = m.M
	an = f0
	goto a0
a1:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cp + 1
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cq {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cq + 1
bh:
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	av = bG
	ct = b + 96
	ao = bH
	cu = 3
	goto a2
Z:
	if 1073741823 < bI {
		e = be
		bh = bf
		aw = bg
		goto v
	}
	cL = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		e = be
		bh = bf
		aw = bg
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = be
	bh = bf
	aw = bg
	goto v
a4:
	cI = 490
	cJ = 0
	bd = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if bd != 0 {
		goto bi
	}
	ac = 0
	ad = n
	ae = cJ
	af = cI
	goto j
a5:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	cH = 0
	be = n
	bI = cG
	bf = cH
	bg = cH
	goto Z
bi:
	f5 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(f5)+112))
	if cK == 0 {
		ac = bd
		ad = n
		ae = cJ
		af = cI
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(n)))
	be = bd
	bI = f6
	bf = -1
	bg = cK
	goto Z
A:
	hq = m.G1
	S = 494
	bn = m.Env.PyObject_Repr(m, ab)
	a = m.M
	if bn == 0 {
		goto aa
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[20])))
	hs = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ht = m.G27
	if hs == ht {
		F = bn
		goto bj
	}
	ep = Fn3595(m, bn, hr)
	a = m.M
	if ep == 0 {
		goto aa
	}
	F = ep
bj:
	eq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eq {
		goto ab
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = er
	if er != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	hu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = m.G27
	if hu != hv {
		goto bk
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		T = d
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = es + 1
	T = d
ac:
	hw = m.G1
	bo = m.Env.PyObject_Repr(m, T)
	a = m.M
	if bo != 0 {
		goto bl
	}
	ar = T
	as = 0
B:
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	if eE <= 1073741823 {
		goto bm
	}
	l = e
	o = c
	p = 0
	q = S
	r = ar
	s = as
	goto c
C:
	hh = m.G1
	aD = 496
	bm = m.Env.PyObject_Repr(m, Q)
	a = m.M
	if bm != 0 {
		goto bn
	}
	l = e
	o = c
	p = Q
	q = aD
	r = i
	s = 0
	goto c
U:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ad
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	g0 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[21])))
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dQ == 0 {
		goto bo
	}
	g2 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, f, dP)
	a = m.M
	k = g2
bp:
	if k != 0 {
		goto bq
	}
	t = c
	u = b
	v = g
	w = d
	x = 501
	goto b
br:
	aJ = e
	aK = c
	aL = 498
	goto x
i:
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	gg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = m.G27
	if gg != gh {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		Y = f
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
	Y = f
af:
	gi = m.G1
	cX = 0
	bi = m.Env.PyObject_Repr(m, Y)
	a = m.M
	if bi == cX {
		goto ag
	}
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[20])))
	gk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gl = m.G27
	if gk == gl {
		G = bi
		goto bt
	}
	cY = Fn3595(m, bi, gj)
	a = m.M
	if cY == 0 {
		goto ag
	}
	G = cY
bt:
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto ah
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ah:
	gm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G27
	if gm != gn {
		goto bu
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c1 {
		O = d
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c1 + 1
	O = d
ai:
	gp = m.G1
	bN = 500
	bj = m.Env.PyObject_Repr(m, O)
	a = m.M
	if bj == 0 {
		bO = O
		bP = bN
		goto D
	}
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[20])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gs = m.G27
	if gr == gs {
		P = bj
		goto bv
	}
	c3 = Fn3595(m, bj, gq)
	a = m.M
	if c3 == 0 {
		bO = O
		bP = bN
		goto D
	}
	P = c3
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	c6 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	gv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c9 = 25
	da = 31
	db = 2
	dc = 7
	ax = Fn3662(m, b+96, 4, gv+gw+28, c8<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c8)>>(uint(db)%32))&dc|(c7<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c7)>>(uint(db)%32))&dc))
	a = m.M
	if ax != 0 {
		goto bw
	}
	aM = h
	aN = 0
	aO = bN
	aP = G
	aQ = P
	goto z
a6:
	cR = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cR != 0 {
		c = cR
		bR = N
		goto a8
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto i
	}
	gd = m.G25
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = Fn3483(m, cS, ge)
	a = m.M
	if gf != 0 {
		goto bx
	}
	I = e
	J = h
	K = 490
	L = 0
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cQ + 1
	bM = bL
	goto T
a7:
	if cN <= N {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e+16+N<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cP {
		bM = bK
		goto T
	}
	bL = bK
	cQ = cP
	goto S
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bs:
	cW = m.Env.PyObject_Str(m, f)
	a = m.M
	if cW != 0 {
		Y = cW
		goto af
	}
	t = h
	u = b
	v = g
	w = d
	x = 500
	goto b
ag:
	aY = h
	aZ = b
	a0 = Y
	a1 = g
	a2 = d
	a3 = 500
	a4 = cX
	goto y
bw:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto ak
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	df = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < df {
		goto al
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dg
	if dg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	gx = m.G9
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	ay = Fn3456(m, gy, b+92, -2147483647, dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < di {
		goto am
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dj
	if dj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
am:
	dk = 500
	if ay == 0 {
		t = h
		u = b
		v = g
		w = d
		x = dk
		goto b
	}
	bQ = 0
	Fn3493(m, ay, bQ, bQ, bQ)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dl {
		t = h
		u = b
		v = g
		w = d
		x = dk
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dm
	dn = 500
	if dm == 0 {
		e8 = h
		e9 = b
		fa = g
		fb = d
		fc = dn
		fd = ay
		goto W
	}
	t = h
	u = b
	v = g
	w = d
	x = dn
	goto b
D:
	aM = h
	aN = bO
	aO = bP
	aP = G
	aQ = 0
	goto z
bu:
	c2 = m.Env.PyObject_Str(m, d)
	a = m.M
	if c2 != 0 {
		O = c2
		goto ai
	}
	bO = 0
	bP = 500
	goto D
a9:
	gC = m.Env.PyObject_GetAttr(m, f, ds)
	a = m.M
	Z = gC
	goto ba
bb:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto an
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	if du == 1 {
		goto U
	}
	if cM|(base.B2i32(W == f8)|base.B2i32(W == f7)) != 0 {
		dz = cM
		goto ao
	}
	dx = 0
	dy = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if dx <= dy {
		dz = dy
		goto ao
	}
	I = e
	J = c
	K = 493
	L = dx
	goto d
ao:
	if dz != 0 {
		goto by
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gE = m.G27
	if gD != gE {
		goto bz
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dA {
		ab = f
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dA + 1
	ab = f
	goto A
by:
	gF = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[24])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dD == 0 {
		goto bA
	}
	gH = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	j = gH
bB:
	if j != 0 {
		goto bC
	}
	z = e
	A = c
	B = 495
	C = i
	goto a
bz:
	dB = m.Env.PyObject_Str(m, f)
	a = m.M
	if dB != 0 {
		ab = dB
		goto A
	}
	z = e
	A = c
	B = 494
	C = i
	goto a
bA:
	gI = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	j = gI
	goto bB
bC:
	gJ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[25])))
	gK = m.G5
	if az != gK {
		goto bD
	}
	gL = m.G5
	if j != gL {
		goto m
	}
	aA = 1
n:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto ap
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	if aA == 0 {
		goto bE
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gW = m.G27
	if gV != gW {
		goto bF
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		Q = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ + 1
	Q = d
	goto C
bG:
	gU = m.Env.PyUnicode_Equal(m, j, az)
	a = m.M
	aA = base.B2i32(gU != 0)
	goto n
m:
	dE = 495
	H = m.Env.PyObject_RichCompare(m, j, az, int32(2))
	a = m.M
	if H == 0 {
		ac = e
		ad = j
		ae = c
		af = dE
		goto j
	}
	gP = m.G18
	if H == gP {
		goto aq
	}
	gQ = m.G17
	if H == gQ {
		goto aq
	}
	gR = m.G5
	if H != gR {
		goto bH
	}
aq:
	gS = m.G18
	bT = base.B2i32(H == gS)
bI:
	dF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	if bT < 0 {
		ac = e
		ad = j
		ae = c
		af = dE
		goto j
	}
	aA = bT
	goto n
bD:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gM = m.G10
	if bS == gM {
		goto m
	}
	gN = m.G26
	if bS != gN {
		goto bJ
	}
	if j != az {
		goto m
	}
	aA = 1
	goto n
bJ:
	gO = m.G27
	if bS != gO {
		goto m
	}
	if j != az {
		goto bG
	}
	aA = 1
	goto n
bH:
	gT = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bT = gT
	goto bI
bE:
	dL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	gX = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[25])))
	if dL <= bk {
		goto as
	}
	if bk <= dL>>1 {
		goto as
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dM {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dM + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk + 1
	gY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+bk<<2))) = bl
	h = c
	N = bR
	goto R
bF:
	dK = m.Env.PyObject_Str(m, d)
	a = m.M
	if dK != 0 {
		Q = dK
		goto C
	}
	z = e
	A = c
	B = 496
	C = i
	goto a
as:
	gZ = m.Env.PyList_Append(m, g, bl)
	a = m.M
	if gZ != -1 {
		h = c
		N = bR
		goto R
	}
	goto br
bo:
	g3 = m.Env.PyObject_GetAttr(m, f, dP)
	a = m.M
	k = g3
	goto bp
bq:
	g4 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[21])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dS == 0 {
		goto bL
	}
	g6 = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	aa = g6
bM:
	ap = 501
	if aa == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	dT = m.Env.PyObject_Size(m, aa)
	a = m.M
	if dT != -1 {
		goto bN
	}
	l = k
	o = c
	p = aa
	q = ap
	r = i
	s = 0
	goto c
bL:
	g7 = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	aa = g7
	goto bM
bN:
	dU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dU {
		goto at
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dV
	if dV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	dW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dW)+56))
	if bU == 0 {
		goto au
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if g8 == 0 {
		goto au
	}
	aB = m.Env.PyLong_FromSsize_t(m, dT)
	a = m.M
	if aB == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	dX = m.G5
	aC = m.Env.PySlice_New(m, aB, dX, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
av:
	if aC == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aq = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, k, aC)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto aw
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	if aq == 0 {
		z = k
		A = c
		B = ap
		C = i
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto ax
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	ha = m.Env.PyList_Extend(m, g, aq)
	a = m.M
	if ha != -1 {
		goto bO
	}
	aY = c
	aZ = b
	a0 = aq
	a1 = g
	a2 = d
	a3 = 501
	a4 = 0
	goto y
au:
	hc = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hc
	hd = m.G1
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+65605, b)
	a = m.M
	z = k
	A = c
	B = ap
	C = i
	goto a
bO:
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d4 {
		goto ay
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d5
	if d5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d6 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d8
	hb = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	d9 = m.Env.PyObject_VectorcallMethod(m, hb, b+96, int32(-2147483644), int32(0))
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	if d9 != 0 {
		a5 = d9
		a6 = c
		a7 = b
		bp = g
		a8 = d
		goto bd
	}
	t = c
	u = b
	v = g
	w = d
	x = 502
	goto b
bn:
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[20])))
	hj = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hk = m.G27
	if hj == hk {
		R = bm
		goto aA
	}
	ec = Fn3595(m, bm, hi)
	a = m.M
	if ec != 0 {
		R = ec
		goto aA
	}
	l = e
	o = c
	p = Q
	q = aD
	r = i
	s = 0
	goto c
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	ef = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	hn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aE = Fn3662(m, b+96, 3, hn+33, eg<<25>>31+int32(uint32(eg)>>2)&7)
	a = m.M
	if aE == 0 {
		l = e
		o = c
		p = 0
		q = aD
		r = i
		s = R
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eh {
		goto aC
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ei
	if ei != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	ho = m.G9
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aF = Fn3456(m, hp, b+92, -2147483647, bV)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto aD
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	if aF == 0 {
		I = e
		J = c
		K = aD
		L = bV
		goto d
	}
	aG = 0
	Fn3493(m, aF, aG, aG, aG)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		I = e
		J = c
		K = aD
		L = aG
		goto d
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	en = 496
	eo = 0
	if em != 0 {
		l = e
		o = c
		p = eo
		q = en
		r = eo
		s = aG
		goto c
	}
	eR = e
	eS = aF
	eT = c
	eU = en
	goto bc
aa:
	eO = 0
	l = e
	o = c
	p = eO
	q = S
	r = ab
	s = eO
	goto c
bm:
	eN = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eN
	if eN == 0 {
		goto bQ
	}
	l = e
	o = c
	p = 0
	q = S
	r = ar
	s = as
	goto c
bR:
	eF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aF:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	hE = m.G9
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	aI = Fn3456(m, hF, b+92, -2147483647, bW)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aG:
	if aI == 0 {
		I = e
		J = c
		K = S
		L = bW
		goto d
	}
	at = 0
	Fn3493(m, aI, at, at, at)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eL {
		I = e
		J = c
		K = S
		L = at
		goto d
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eM
	if eM != 0 {
		I = e
		J = c
		K = S
		L = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	I = e
	J = c
	K = S
	L = at
	goto d
bk:
	et = m.Env.PyObject_Str(m, d)
	a = m.M
	if et != 0 {
		T = et
		goto ac
	}
	eu = 0
	ar = eu
	as = eu
	goto B
bl:
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[20])))
	hy = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hz = m.G27
	if hy == hz {
		U = bo
		goto aH
	}
	ev = Fn3595(m, bo, hx)
	a = m.M
	if ev != 0 {
		U = ev
		goto aH
	}
	ar = T
	as = 0
	goto B
aH:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aI
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	ey = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	hC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(U)+16))
	eA = 25
	eB = 31
	eC = 2
	eD = 7
	aH = Fn3662(m, b+96, 3, hC+hD+26, ez<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ez)>>(uint(eC)%32))&eD|(ey<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ey)>>(uint(eC)%32))&eD))
	a = m.M
	if aH != 0 {
		goto bR
	}
	ar = 0
	as = U
	goto B
bQ:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	l = e
	o = c
	p = 0
	q = S
	r = ar
	s = as
	goto c
bf:
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if !(e6 <= 1073741823) {
		t = ag
		u = ah
		v = ai
		w = aj
		x = ak
		goto b
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		t = ag
		u = ah
		v = ai
		w = aj
		x = ak
		goto b
	}
	e8 = ag
	e9 = ah
	fa = ai
	fb = aj
	fc = ak
	fd = al
	goto W
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cL, gU, b, cM, ce, cf, cN, cg, cO, ch, gV, gW, cP, gX, cQ, gY int32
	var cR, bp, gZ, ci, g0, cj, cS, ck, cT, g1, cU, g2, cV, bq, g3, g4 int32
	var g5, D, z, cW, k, cX, ad, g6, g7, g8, cY, g9, ha, cZ, c0, c1 int32
	var c2, c3, c4, f, hb, hc, c5, hd, c6, he, hf, ae, hg, c7, hh, cl int32
	var hi, a0, c8, c9, hj, hk, hl, hm, hn, da, aI, db, dc, dd, de, ho int32
	var hp, aJ, df, hq, dg, hr, dh, hs, e, ht, di, hu, dj, hv, hw, A int32
	var hx, cm, dk, dl, dm, dn, hy, hz, hA, hB, d, aK, do, dp, hC, dq int32
	var hD, dr, hE, hF, B, hG, cn, ds, dt, du, dv, hH, hI, hJ, hK, c int32
	var dw, dx, dy, hL, hM, hN, hO, dz, dA, dB, br, hP, hQ, dC, hR, hS int32
	var a1, bs, dD, dE, dF, a2, dG, aL, dH, dI, dJ, dK, co, dL, dM, hT int32
	var dN, hU, dO, hV, hW, x, hX, hY, hZ, h0, dP, dQ, bt, dR, dS, dT int32
	var dU, dV, dW, dX, cp, bu, dY, h1, cq, h2, a3, dZ, d0, h3, h4, h5 int32
	var d1, y, h6, d2, h7, d3, h8, h9, E, d4, d5, cr, ia, d6, ib, d7 int32
	var ic, id, aM, bv, d8, d9, ie, ig, cs, ct, ea, eb, ec, ed, ee, aN int32
	var ef, a4, eg, h, eh, ei, ej, ek, el, em, en, eo, bw, cu, ih, ii int32
	var ij, ep, eq, ik, il, v, er, im, in, es, et, eu, bx, io, ev, ew int32
	var ex, ip, cv, by, bz, bA, ey, bB, g, a5, cw, j, af, l, n, iq int32
	var ir, ez, is, cx, eA, cy, eB, cz, eC, cA, eD, eE, it, iu, iv, eF int32
	var eG, eH, eI, eJ, i, eK, eL, iw, ix, eM, eN, bC, eO, iy, eP, cB int32
	var eQ, eR, a6, iz, iA, iB, iC, eS, eT, eU, iD, iE, iF, bD, eV, cC int32
	var eW, eX, cD, eY, a7, a8, eZ, e0, w, e1, e2, iG, cE, Q, a9, iH int32
	var iI, e3, e4, e5, e6, e7, F, G, e8, e9, fa, fb, fc, iJ, iK, o int32
	var fd, fe, ff, fg, fh, fi, iL, iM, ba, bb, fj, fk, cF, cG, fl, fm int32
	var bE, R, bF, ag, fn, bc, fo, fp, fq, fr, fs, ft, fu, iN, iO, fv int32
	var iP, fw, iQ, fx, iR, iS, cH, fy, fz, fA, fB, cI, iT, fC, fD, iU int32
	var iV, iW, H, I, J, K, L, N, O, P, fE, fF, bG, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, cJ, fO, fP, fQ, fR, fS, fT, aO, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, S, T, U, V, W, X, Y, Z, aa, ab, ac, f8, f9, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, bT, bU, bV, bW, gn, p, q, r, s, t int32
	var u, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, gp, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var gq, gr, aC, aD, C, aY, aE, aF, aZ, aG, aH, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, b7, gG, gH, b8, gI, gJ, b9 int32
	var gK, gL, gM, ca, iX, iY, iZ, cb, gN, gO, cc, gP, gQ, cd, gR, gS int32
	var gT, bn, bo int32
	var i0, i1 int64
	_, _, _, _, _ = g5, iC, iF, iW, iZ
	cL = 0
	gU = m.G0
	b = gU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cM = m.G1
	i0 = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(cM)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i1
	if l3 == cL {
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ce < 0 {
		goto m
	}
	if ce == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 54157
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 27538
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bq+124398, b+48)
	a = m.M
f:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cc == 0 {
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gP {
		goto n
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gQ
	if gQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
n:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cd == 0 {
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gR {
		goto o
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gS
	if gS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
o:
	gT = m.G1
	Fn3445(m, gT+54125, 564, gT+4445)
	a = m.M
	bn = b
	bo = 0
g:
	m.G0 = bn + 144
	return bo
m:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cb == 0 {
		goto f
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gN {
		goto f
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gO
	if gO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca + 54157
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca + 27538
	iX = m.G15
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = m.Env.PyErr_Format(m, iY, ca+124398, b+80)
	a = m.M
	goto m
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cW + 1
aI:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cX {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cX + 1
aJ:
	ad = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[16])))
	g8 = m.Env.PyObject_HasAttrWithError(m, z, g7)
	a = m.M
	switch g8 + 1 {
	case 0:
		aP = ad
		aQ = ad
		aR = z
		aS = ad
		aT = ad
		aU = D
		aV = 571
		aW = ad
		aX = ad
		goto e
	case 1:
		goto aK
	default:
		f = z
	}
aL:
	hb = m.G5
	if D != hb {
		e = D
		goto i
	}
	hc = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[33])))
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if c6 == 0 {
		goto aM
	}
	he = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, k, c5)
	a = m.M
	ae = he
aN:
	hg = m.G5
	if ae != 0 {
		goto aO
	}
	bT = f
	bU = hg
	bV = 574
	bW = 0
p:
	gn = 0
	p = gn
	q = gn
	r = bT
	s = bU
	t = bV
	u = bW
a:
	cK = 0
	aP = p
	aQ = q
	aR = r
	aS = cK
	aT = cK
	aU = s
	aV = t
	aW = u
	aX = cK
e:
	gp = m.G1
	Fn3445(m, gp+54125, aV, gp+4445)
	a = m.M
	bd = aP
	be = aQ
	bf = b
	bg = aR
	bh = aS
	bi = aT
	bj = aU
	bk = ad
	bl = aW
	bm = aX
q:
	if bl == 0 {
		aC = bd
		aD = be
		C = bf
		aY = bg
		aE = bh
		aF = bi
		aZ = bj
		aG = bk
		aH = bm
		goto r
	}
	bX = bd
	bY = be
	bZ = bf
	b0 = bg
	b1 = bh
	b2 = bi
	b3 = bj
	b4 = bk
	b5 = bl
	b6 = bm
aP:
	gq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gq {
		aC = bX
		aD = bY
		C = bZ
		aY = b0
		aE = b1
		aF = b2
		aZ = b3
		aG = b4
		aH = b6
		goto r
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gr
	if gr != 0 {
		aC = bX
		aD = bY
		C = bZ
		aY = b0
		aE = b1
		aF = b2
		aZ = b3
		aG = b4
		aH = b6
		goto r
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	aC = bX
	aD = bY
	C = bZ
	aY = b0
	aE = b1
	aF = b2
	aZ = b3
	aG = b4
	aH = b6
r:
	if aC == 0 {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gs {
		goto s
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gt
	if gt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
s:
	if aD == 0 {
		goto t
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gu {
		goto t
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gv
	if gv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
t:
	if aE == 0 {
		goto u
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gw {
		goto u
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gx
	if gx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	if aF == 0 {
		goto v
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gy {
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gz
	if gz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if aH == 0 {
		goto w
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto w
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
w:
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gC {
		goto L
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gD
	if gD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
L:
	gE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gE {
		goto M
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gF
	if gF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if b7 == 0 {
		goto x
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gG {
		goto x
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gH
	if gH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
x:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+132))
	if b8 == 0 {
		goto y
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gI {
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gJ
	if gJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
y:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)+136))
	if b9 == 0 {
		bn = C
		bo = aG
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gK {
		bn = C
		bo = aG
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gL
	if gL != 0 {
		bn = C
		bo = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bn = C
	bo = aG
	goto g
H:
	if l2 != 2 {
		goto aH
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < cS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = cS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = cT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	g1 = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < cU {
		goto aS
	}
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g2))) = cU + 1
aS:
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	D = cV
	goto h
I:
	ch = 0
	gV = m.G1
	gW = Fn3571(m, l3, l1+l2<<2, b+112, ch, b+128, l2, ce, gV+54157, ch)
	a = m.M
	if gW < ch {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cP != 0 {
		bp = cP
		goto aT
	}
	gX = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < cQ {
		goto aU
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = cQ + 1
aU:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cR
	bp = cR
aT:
	if 1 < uint32(l2) {
		D = bp
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if gZ == 0 {
		gM = l2
		goto K
	}
	ci = l2 + 1
	if ci == 2 {
		D = bp
		goto h
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b+128+ci<<2)))
	if g0 == 0 {
		gM = ci
		goto K
	}
	D = bp
	goto h
J:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < cO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = cO + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	goto I
aG:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = cN + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	goto J
aK:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	cZ = 0
	c0 = m.Env.PyObject_VectorcallMethod(m, ha, b+112, int32(-2147483646), cZ)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto N
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	if c0 == 0 {
		bT = z
		bU = D
		bV = 572
		bW = cZ
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto O
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	f = c0
	goto aL
P:
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
	aP = ge
	aQ = gf
	aR = f
	aS = gg
	aT = gh
	aU = gi
	aV = gj
	aW = gk
	aX = gl
	goto e
j:
	if aB == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
z:
	if aA == 0 {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gc {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gd
	if gd != 0 {
		aP = as
		aQ = at
		aR = f
		aS = au
		aT = av
		aU = aw
		aV = ax
		aW = ay
		aX = az
		goto e
	}
	ge = as
	gf = at
	gg = au
	gh = av
	gi = aw
	gj = ax
	gk = ay
	gl = az
	gm = aA
	goto P
b:
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f8 {
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ac
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f9
	if f9 != 0 {
		as = S
		at = T
		au = U
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	as = S
	at = T
	au = U
	av = V
	aw = W
	ax = X
	ay = Y
	az = Z
	aA = aa
	aB = ac
	goto j
c:
	if aq == 0 {
		as = ah
		at = ai
		au = aj
		av = ak
		aw = al
		ax = am
		ay = an
		az = ao
		aA = ap
		aB = ar
		goto j
	}
	S = ah
	T = ai
	U = aj
	V = ak
	W = al
	X = am
	Y = an
	Z = ao
	aa = ap
	ab = aq
	ac = ar
	goto b
Q:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	ah = fW
	ai = fY
	aj = fZ
	ak = f0
	al = f1
	am = f2
	an = f3
	ao = f4
	ap = f5
	aq = f6
	ar = f7
	goto c
R:
	fU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fU {
		ah = bH
		ai = bJ
		aj = bK
		ak = bL
		al = bM
		am = bN
		an = bO
		ao = bP
		ap = bQ
		aq = bR
		ar = bS
		goto c
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fV
	if fV != 0 {
		ah = bH
		ai = bJ
		aj = bK
		ak = bL
		al = bM
		am = bN
		an = bO
		ao = bP
		ap = bQ
		aq = bR
		ar = bS
		goto c
	}
	fW = bH
	fX = bI
	fY = bJ
	fZ = bK
	f0 = bL
	f1 = bM
	f2 = bN
	f3 = bO
	f4 = bP
	f5 = bQ
	f6 = bR
	f7 = bS
	goto Q
S:
	aO = 0
	bH = fO
	bI = fP
	bJ = fQ
	bK = aO
	bL = aO
	bM = fR
	bN = fS
	bO = fT
	bP = aO
	bQ = aO
	bR = aO
	bS = aO
	goto R
T:
	cJ = 0
	fO = cJ
	fP = ae
	fQ = cJ
	fR = fN
	fS = 574
	fT = cJ
	goto S
i:
	ht = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[34])))
	hu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if dj == 0 {
		goto aY
	}
	hv = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, k, di)
	a = m.M
	A = hv
aZ:
	if A != 0 {
		goto a0
	}
	bT = f
	bU = e
	bV = 575
	bW = 0
	goto p
aM:
	hf = m.Env.PyObject_GetAttr(m, k, c5)
	a = m.M
	ae = hf
	goto aN
aO:
	c7 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[17])))
	cl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[35])))
	hi = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, hh, cl, hi)
	a = m.M
	if a0 == 0 {
		goto a1
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < c8 {
		aI = a0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = c8 + 1
	aI = a0
U:
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto V
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc
	if dc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	dd = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
W:
	ho = m.G17
	hp = m.G18
	if ae == aI {
		goto a2
	}
	aJ = ho
a3:
	df = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < df {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = df + 1
a4:
	hq = m.G5
	dg = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < dg {
		e = aJ
		goto i
	}
	hr = m.G5
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = dh
	if dh != 0 {
		e = aJ
		goto i
	}
	hs = m.G5
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	e = aJ
	goto i
a1:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto a5
	}
	hj = m.G22
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.G5
	hm = m.Env.PyErr_GivenExceptionMatches(m, c9, hk)
	a = m.M
	if hm == 0 {
		fN = hl
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	hn = m.G5
	da = Fn3464(m, cl)
	a = m.M
	if da == 0 {
		fN = hn
		goto T
	}
	aI = da
	goto U
a2:
	aJ = hp
	goto a3
aY:
	hw = m.Env.PyObject_GetAttr(m, k, di)
	a = m.M
	A = hw
	goto aZ
a0:
	hx = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[36])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	if dm == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if dn == 0 {
		goto X
	}
	hy = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, A, cm)
	a = m.M
	d = hy
Y:
	if d != 0 {
		goto a6
	}
	aK = 0
	H = aK
	I = A
	J = aK
	K = aK
	L = aK
	N = 575
	O = aK
	P = aK
d:
	fE = *(*int32)(unsafe.Add(a, uint32(I)))
	if fE <= 1073741823 {
		goto a7
	}
	ah = H
	ai = J
	aj = K
	ak = L
	al = e
	am = N
	an = d
	ao = O
	ap = 0
	aq = P
	ar = 0
	goto c
X:
	if dl == 0 {
		goto a8
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	if hz != 0 {
		hA = Fn3584(m, A, cm)
		a = m.M
		d = hA
		goto Y
	}
a8:
	hB = Fn3585(m, A, cm)
	a = m.M
	d = hB
	goto Y
Z:
	p = c
	q = aL
	r = f
	s = e
	t = 583
	u = d
	goto a
aa:
	fM = 0
	S = c
	T = fG
	U = fH
	V = fI
	W = e
	X = fJ
	Y = d
	Z = fK
	aa = fM
	ab = fL
	ac = fM
	goto b
a6:
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto ab
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	hC = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[34])))
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if dr == 0 {
		goto a9
	}
	hE = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, f, dq)
	a = m.M
	B = hE
ba:
	if B != 0 {
		goto bb
	}
	bT = f
	bU = e
	bV = 576
	bW = d
	goto p
a9:
	hF = m.Env.PyObject_GetAttr(m, f, dq)
	a = m.M
	B = hF
	goto ba
bb:
	hG = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[36])))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+52))
	du = *(*int32)(unsafe.Add(a, uint32(ds)+56))
	if du == 0 {
		goto ac
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if dv == 0 {
		goto ac
	}
	hH = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, B, cn)
	a = m.M
	c = hH
ad:
	if c != 0 {
		goto bc
	}
	dw = 0
	fO = dw
	fP = B
	fQ = dw
	fR = e
	fS = 576
	fT = d
	goto S
ac:
	if dt == 0 {
		goto bd
	}
	hI = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	if hI != 0 {
		hJ = Fn3584(m, B, cn)
		a = m.M
		c = hJ
		goto ad
	}
bd:
	hK = Fn3585(m, B, cn)
	a = m.M
	c = hK
	goto ad
bc:
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	hL = m.G18
	if c == hL {
		goto af
	}
	hM = m.G17
	if c == hM {
		goto af
	}
	hN = m.G5
	if c != hN {
		goto be
	}
af:
	hO = m.G18
	dB = base.B2i32(c == hO)
bf:
	if dB != 0 {
		goto bg
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hQ
	dC = 578
	hR = m.G9
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	a1 = Fn3456(m, hS, b+116, -2147483647, br)
	a = m.M
	if a1 == br {
		p = c
		q = br
		r = f
		s = e
		t = dC
		u = d
		goto a
	}
	bs = 0
	Fn3493(m, a1, bs, bs, bs)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		p = c
		q = bs
		r = f
		s = e
		t = dC
		u = d
		goto a
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	dF = 578
	a2 = 0
	if dE != 0 {
		p = c
		q = a2
		r = f
		s = e
		t = dF
		u = d
		goto a
	}
	ge = c
	gf = a2
	gg = a2
	gh = a2
	gi = e
	gj = dF
	gk = d
	gl = a2
	gm = a1
	goto P
be:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bf
	}
	p = c
	q = dz
	r = f
	s = e
	t = 577
	u = d
	goto a
bg:
	dG = 579
	aL = 0
	dH = m.Env.PyObject_Size(m, d)
	a = m.M
	if dH == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = dG
		u = d
		goto a
	}
	dI = m.Env.PyObject_Size(m, c)
	a = m.M
	if dI == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = dG
		u = d
		goto a
	}
	if dI <= dH {
		goto bh
	}
	dJ = m.G17
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if dK < 1073741824 {
		dW = dK
		goto ag
	}
	cp = dJ
ah:
	bu = 0
	bX = c
	bY = bu
	bZ = b
	b0 = f
	b1 = bu
	b2 = bu
	b3 = e
	b4 = cp
	b5 = d
	b6 = bu
	goto aP
ai:
	dY = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17])))
	cq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[38])))
	h2 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, h1, cq, h2)
	a = m.M
	if a3 == 0 {
		goto bi
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dZ {
		y = a3
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dZ + 1
	y = a3
aj:
	h6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[33])))
	h7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if d3 == 0 {
		goto bj
	}
	h8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, k, d2)
	a = m.M
	E = h8
bk:
	d4 = 583
	d5 = 0
	if E != 0 {
		goto bl
	}
	cr = 0
	fG = d5
	fH = cr
	fI = cr
	fJ = d4
	fK = cr
	fL = y
	goto aa
ag:
	dX = m.G17
	*(*int32)(unsafe.Add(a, uint32(dX))) = dW + 1
	cp = dX
	goto ah
bh:
	co = 581
	dL = m.Env.PyObject_Size(m, d)
	a = m.M
	if dL == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	dM = m.Env.PyObject_Size(m, c)
	a = m.M
	if dM == -1 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	if dL <= dM {
		goto ai
	}
	hT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[39])))
	hU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dO == 0 {
		goto bm
	}
	hV = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, f, dN)
	a = m.M
	x = hV
bn:
	if x == 0 {
		p = c
		q = aL
		r = f
		s = e
		t = co
		u = d
		goto a
	}
	hX = m.G18
	if x == hX {
		goto ak
	}
	hY = m.G17
	if x == hY {
		goto ak
	}
	hZ = m.G5
	if x != hZ {
		goto bo
	}
ak:
	h0 = m.G18
	dR = base.B2i32(x == h0)
bp:
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		goto al
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	if dR == 0 {
		goto ai
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741824 <= dV {
		cp = dU
		goto ah
	}
	dW = dV
	goto ag
bm:
	hW = m.Env.PyObject_GetAttr(m, f, dN)
	a = m.M
	x = hW
	goto bn
bo:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bp
	}
	bt = 0
	H = c
	I = x
	J = bt
	K = bt
	L = bt
	N = 581
	O = bt
	P = dP
	goto d
bi:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bq
	}
	h3 = m.G22
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, d0, h4)
	a = m.M
	if h5 == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	d1 = Fn3464(m, cq)
	a = m.M
	if d1 == 0 {
		goto Z
	}
	y = d1
	goto aj
bj:
	h9 = m.Env.PyObject_GetAttr(m, k, d2)
	a = m.M
	E = h9
	goto bk
bl:
	ia = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[40])))
	ib = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if d7 == 0 {
		goto br
	}
	ic = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, E, d6)
	a = m.M
	aM = ic
bs:
	if aM != 0 {
		goto bt
	}
	bv = 0
	S = c
	T = d5
	U = bv
	V = bv
	W = e
	X = d4
	Y = d
	Z = bv
	aa = bv
	ab = y
	ac = E
	goto b
br:
	id = m.Env.PyObject_GetAttr(m, E, d6)
	a = m.M
	aM = id
	goto bs
bt:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto am
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	ie = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ig = m.G12
	if ie == ig {
		goto bu
	}
	ee = b + 116
	aN = 0
	ef = -2147483646
	a4 = y
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	eg = 0
	h = Fn3456(m, a4, ee, ef, eg)
	a = m.M
	if aN == eg {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
an:
	el = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < el {
		goto ao
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = em
	if em != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	if h != 0 {
		goto bw
	}
	p = c
	q = 0
	r = f
	s = e
	t = 583
	u = d
	goto a
bu:
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ea {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ea + 1
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eb + 1
by:
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ec {
		goto ap
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ed
	if ed != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	ee = b + 112
	aN = ct
	ef = 3
	a4 = cs
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	en = b + 116
	eo = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[41])))
	cu = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[42])))
	if cu != ih {
		goto bz
	}
	ep = 24
bA:
	eq = *(*int32)(unsafe.Add(a, uint32(bw+ep)))
	if eq == 0 {
		goto aq
	}
	ik = m.T0[eq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bw, en, -2147483646, 0)
	a = m.M
	v = ik
bB:
	if v != 0 {
		goto bC
	}
	p = c
	q = h
	r = f
	s = e
	t = 584
	u = d
	goto a
aq:
	il = m.Env.PyObject_VectorcallDict(m, bw, en, int32(-2147483646), int32(0))
	a = m.M
	v = il
	goto bB
bz:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+85)))
	if ii&8 == 0 {
		goto aq
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cu)+28))
	ep = ij
	goto bA
bC:
	er = *(*int32)(unsafe.Add(a, uint32(v)+4))
	im = m.G14
	if er == im {
		goto bD
	}
	in = m.G13
	if er != in {
		goto bE
	}
bD:
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if es <= 1073741823 {
		goto bF
	}
	bB = 0
	g = v
	a5 = 0
B:
	cw = 0
	j = cw
	af = bB
	l = cw
	n = cw
bG:
	if a5 != 0 {
		goto bH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ir = m.G14
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iq != ir {
		goto bI
	}
	if ez <= af {
		goto k
	}
	is = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(is+af<<2)))
	eA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if eA < 1073741824 {
		cz = cx
		eC = eA
		goto ar
	}
	cA = cx
as:
	i = cA
	eK = af + 1
bJ:
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iw = m.G13
	if eL == iw {
		goto bK
	}
	ix = m.G14
	if eL != ix {
		goto bL
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eM != 2 {
		a6 = eM
		goto at
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eO {
		eP = eN
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO + 1
	iy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eP = iy
bM:
	cB = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if eQ <= 1073741823 {
		eX = eQ
		cD = cB
		eY = bC
		goto au
	}
	a7 = cB
	a8 = bC
av:
	eZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eZ {
		F = a7
		G = a8
		goto l
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e0
	if e0 == 0 {
		e5 = i
		e6 = a7
		e7 = a8
		goto aw
	}
	F = a7
	G = a8
l:
	if n == 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e8 {
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e9
	if e9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto D
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	fc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fc {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fc + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	o = m.Env.PyObject_VectorcallMethod(m, iK, b+112, int32(-2147483646), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fd {
		goto ax
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	if fe != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ax:
	if o != 0 {
		goto bO
	}
	ff = 0
	S = c
	T = h
	U = G
	V = F
	W = e
	X = 585
	Y = d
	Z = j
	aa = ff
	ab = g
	ac = ff
	goto b
ay:
	if 1073741823 < cv {
		bB = by
		g = bz
		a5 = bA
		goto B
	}
	ey = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ey
	if ey != 0 {
		bB = by
		g = bz
		a5 = bA
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bB = by
	g = bz
	a5 = bA
	goto B
bE:
	bx = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if bx != 0 {
		goto bP
	}
	ew = 0
bQ:
	ex = 0
	H = c
	I = v
	J = h
	K = ex
	L = ex
	N = 584
	O = 0
	P = ew
	goto d
bF:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = et
	eu = 0
	cv = et
	by = eu
	bz = v
	bA = eu
	goto ay
bR:
	ip = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = ip
	by = -1
	bz = bx
	bA = ev
	goto ay
bP:
	io = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(io)+112))
	if ev != 0 {
		goto bR
	}
	ew = bx
	goto bQ
az:
	fz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fz {
		goto aA
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fA
	if fA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	fB = 584
	cI = 0
	iT = Fn3640(m)
	a = m.M
	if iT == cI {
		goto bS
	}
	S = c
	T = h
	U = n
	V = l
	W = e
	X = fB
	Y = d
	Z = j
	aa = Q
	ab = g
	ac = cI
	goto b
bT:
	iO = m.G17
	fv = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < fv {
		goto bU
	}
	iP = m.G17
	*(*int32)(unsafe.Add(a, uint32(iP))) = fv + 1
bU:
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	iQ = m.G17
	if 1073741823 < fw {
		cH = iQ
		goto aB
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	iR = m.G17
	if fx != 0 {
		cH = iR
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	iS = m.G17
	cH = iS
aB:
	bd = c
	be = h
	bf = b
	bg = f
	bh = G
	bi = F
	bj = e
	bk = cH
	bl = d
	bm = o
	goto q
k:
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	eH = m.G18
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		bd = c
		be = h
		bf = b
		bg = f
		bh = n
		bi = l
		bj = e
		bk = eH
		bl = d
		bm = j
		goto q
	}
	eJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	bd = c
	be = h
	bf = b
	bg = f
	bh = n
	bi = l
	bj = e
	bk = eJ
	bl = d
	bm = j
	goto q
bH:
	eD = m.T0[a5].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if eD != 0 {
		i = eD
		eK = af
		goto bJ
	}
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto k
	}
	it = m.G25
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = Fn3483(m, eE, iu)
	a = m.M
	if iv != 0 {
		goto bV
	}
	fG = h
	fH = n
	fI = l
	fJ = 584
	fK = j
	fL = g
	goto aa
ar:
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
	cA = cz
	goto as
bI:
	if ez <= af {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g+16+af<<2)))
	eB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eB {
		cA = cy
		goto as
	}
	cz = cy
	eC = eB
	goto ar
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aw:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	F = e6
	G = e7
	goto l
bL:
	w = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if w != 0 {
		goto bW
	}
	H = c
	I = i
	J = h
	K = n
	L = l
	N = 584
	O = j
	P = g
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(cD))) = eX + 1
	a7 = cD
	a8 = eY
	goto av
bX:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eV {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eV + 1
bY:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741824 <= eW {
		a7 = cC
		a8 = bD
		goto av
	}
	eX = eW
	cD = cC
	eY = bD
	goto au
at:
	if a6 < 3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iz = m.G1
	iA = m.G9
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_Format(m, iB, iz+124482, b)
	a = m.M
	H = c
	I = i
	J = h
	K = n
	L = l
	N = 584
	O = j
	P = g
	goto d
bK:
	eR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eR == 2 {
		goto bX
	}
	a6 = eR
	goto at
bZ:
	eS = 584
	if a6 < 0 {
		H = c
		I = i
		J = h
		K = n
		L = l
		N = eS
		O = j
		P = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	eT = m.G1
	if a6 == 1 {
		goto b0
	}
	eU = 27538
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eT + eU
	iD = m.G9
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_Format(m, iE, eT+52812, b+16)
	a = m.M
	H = c
	I = i
	J = h
	K = n
	L = l
	N = eS
	O = j
	P = g
	goto d
b0:
	eU = 124857
	goto b1
bW:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto aD
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	iG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	Q = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Q == 0 {
		fy = 0
		goto az
	}
	a9 = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if a9 == 0 {
		fy = 1
		goto az
	}
	iH = m.T0[cE].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	iI = Fn3639(m, iH, 2)
	a = m.M
	if !(0 <= iI) {
		bH = c
		bI = a9
		bJ = h
		bK = n
		bL = l
		bM = e
		bN = 584
		bO = d
		bP = j
		bQ = Q
		bR = g
		bS = w
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e3 {
		F = a9
		G = Q
		goto l
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e4
	if e4 != 0 {
		F = a9
		G = Q
		goto l
	}
	e5 = w
	e6 = a9
	e7 = Q
	goto aw
bO:
	if j == 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto E
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fi + 1
b2:
	iL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iM = m.G12
	if iL == iM {
		goto b3
	}
	bE = -2147483647
	R = 0
	bF = b + 116
	ag = o
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	fn = 0
	bc = Fn3456(m, ag, bF, bE, fn)
	a = m.M
	if R == fn {
		goto G
	}
	fo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fo {
		goto G
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fp
	if fp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fq {
		goto aE
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	if fr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	if bc != 0 {
		goto b4
	}
	fs = 0
	ah = c
	ai = h
	aj = G
	ak = F
	al = e
	am = 586
	an = d
	ao = o
	ap = fs
	aq = g
	ar = fs
	goto c
b3:
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fj {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj + 1
b5:
	fk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fk + 1
b6:
	cF = 2
	cG = b + 112
	fl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fl {
		bE = cF
		R = bb
		bF = cG
		ag = ba
		goto F
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fm
	if fm != 0 {
		bE = cF
		R = bb
		bF = cG
		ag = ba
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bE = cF
	R = bb
	bF = cG
	ag = ba
	goto F
b4:
	ft = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ft {
		goto aF
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fu
	if fu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aF:
	iN = m.G5
	if bc != iN {
		j = o
		af = eK
		l = F
		n = G
		goto bG
	}
	goto bT
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy
	fC = m.G1
	if Q != 0 {
		goto b7
	}
	fD = 27538
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC + fD
	iU = m.G9
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_Format(m, iV, fC+52812, b+32)
	a = m.M
	S = c
	T = h
	U = n
	V = l
	W = e
	X = fB
	Y = d
	Z = j
	aa = Q
	ab = g
	ac = cI
	goto b
b7:
	fD = 124857
	goto b8
a7:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fF
	bG = 0
	if fF != 0 {
		ah = H
		ai = J
		aj = K
		ak = L
		al = e
		am = N
		an = d
		ao = O
		ap = bG
		aq = P
		ar = bG
		goto c
	}
	fW = H
	fX = I
	fY = J
	fZ = K
	f0 = L
	f1 = e
	f2 = N
	f3 = d
	f4 = O
	f5 = bG
	f6 = P
	f7 = bG
	goto Q
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, fa, b, aU, aV, aW, bx, aX, by, aY, bz, aZ, bA, a0, fb, fc int32
	var bB, fd, ab, bC, a1, bD, fe, bE, ff, bF, a2, bG, fg, bH, fh, bI int32
	var a3, bJ, fi, bK, fj, bL, a4, fk, ac, fl, fm, fn, ad, bM, bN, a5 int32
	var ae, bO, bP, af, bQ, bR, bS, ag, bT, a6, a7, a8, a9, bU, fo, ah int32
	var bV, bW, fp, bX, fq, bY, bZ, fr, b0, fs, b1, b2, ft, b3, fu, b4 int32
	var p, ai, u, Q, c, b5, v, fv, ba, w, fw, b6, bb, F, fx, b7 int32
	var b8, b9, fy, fz, fA, aj, ca, cb, ak, cc, cd, al, ce, cf, am, cg int32
	var ch, ci, cj, bc, ck, fB, x, d, e, cl, cm, fC, bd, fD, R, cn int32
	var co, fE, fF, fG, cp, o, fH, cq, fI, cr, fJ, fK, i, cs, ct, fL int32
	var fM, G, H, cu, cv, be, bf, cw, cx, q, y, an, ao, cy, S, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, T, ap, cM, cN int32
	var j, cO, aq, cP, cQ, cR, cS, cT, ar, cU, cV, r, as, fN, U, z int32
	var s, fO, cW, fP, fQ, fR, fS, fT, bg, cX, bh, cY, fU, cZ, bi, c0 int32
	var fV, fW, bj, fX, bk, c1, fY, A, t, fZ, c2, f0, f1, f2, f3, f4 int32
	var bl, c3, bm, c4, f5, c5, bn, c6, f6, f7, bo, at, c7, f8, f9, ga int32
	var gb, c8, c9, da, db, bp, gc, gd, k, dc, dd, de, ge, gf, gg, gh int32
	var df, dg, dh, di, dj, gi, gj, gk, gl, au, av, dk, dl, aw, dm, dn int32
	var ax, do, dp, dq, gm, gn, gp, gq, dr, ds, dt, du, gr, dv, gs, dw int32
	var gt, gu, B, dx, dy, dz, dA, dB, dC, I, ay, az, gv, gw, aA, dD int32
	var dE, dF, dG, dH, dI, aB, gx, gy, aC, gz, aD, gA, gB, f, dJ, bq int32
	var dK, dL, gC, C, dM, gD, gE, aE, dN, dO, dP, dQ, dR, dS, br, dT int32
	var dU, gF, gG, g, dV, bs, dW, dX, gH, D, dY, gI, gJ, aF, dZ, d0 int32
	var d1, d2, d3, d4, bt, d5, d6, d7, d8, gK, gL, E, d9, gM, gN, aG int32
	var ea, eb, ec, ed, ee, ef, aH, eg, eh, aI, ei, ej, aJ, ek, el, em int32
	var en, eo, ep, eq, er, aK, es, et, eu, ev, ew, ex, ey, ez, eA, bu int32
	var bv, eB, l, n, eC, V, W, X, Y, J, K, L, N, bw, eD, aL int32
	var eE, eF, eG, eH, eI, eJ, aM, eK, eL, aN, eM, eN, eO, eP, aO, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, O, h, aP, eZ, e0, aQ, e1, e2 int32
	var aR, e3, e4, aS, e5, e6, aT, e7, e8, Z, aa int32
	var e9, gO, gP, gQ int64
	_, _, _, _ = fn, fx, fA, gw
	P = 0
	fa = m.G0
	b = fa - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e9
	aU = m.G1
	gO = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gQ
	if l3 == P {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto l
	}
	if aV == 0 {
		goto Y
	}
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 39446
	fx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	b7 = F + 6718
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	if l2 < 1 {
		goto aN
	}
	b8 = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	if l2 < 1 {
		goto aP
	}
	b9 = F + 27538
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, F+124398, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	ci = m.G1
	Fn3445(m, ci+39433, 1205, ci+4445)
	a = m.M
	Z = 0
	aa = b
h:
	m.G0 = aa + 128
	return Z
ad:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[17])))
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[47])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bd, fD)
	a = m.M
	if R == cl {
		goto aR
	}
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cn {
		o = R
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cn + 1
	o = R
ae:
	fH = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[48])))
	fI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if cr == 0 {
		goto aS
	}
	fJ = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, o, cq)
	a = m.M
	i = fJ
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	if i == 0 {
		j = o
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	fL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fM = m.G12
	if fL == fM {
		goto aU
	}
	q = 0
	y = i
	an = b + 68
	ao = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cy = 0
	S = Fn3456(m, y, an, ao, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	if q == cy {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto ag
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	if S == cD {
		goto aV
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto ah
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if d == 0 {
		goto s
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto s
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if e == 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL == 0 {
		goto ai
	}
d:
	ey = m.G5
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ez {
		O = ey
		h = b
		goto aj
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = ez + 1
	O = eA
	h = b
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if aP == 0 {
		goto u
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eZ {
		goto u
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e0
	if e0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if aQ == 0 {
		goto v
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		goto v
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if aR == 0 {
		goto w
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e3 {
		goto w
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e4
	if e4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if aS == 0 {
		goto x
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		goto x
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	if e6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if aT == 0 {
		Z = O
		aa = h
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		Z = O
		aa = h
		goto h
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		Z = O
		aa = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	Z = O
	aa = h
	goto h
aW:
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cj {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cj + 1
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ck {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ck + 1
aY:
	fB = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	d = bc
	e = fB
	goto ad
y:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ba = fv
aZ:
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	if w == 0 {
		goto a0
	}
	fw = m.G5
	if w != fw {
		goto aW
	}
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if b6 != 0 {
		ba = b6
		goto aZ
	}
	bb = 0
	x = bb
	d = bb
	e = bb
	goto ad
Y:
	a5 = 0
	switch l2 + -1 {
	case 0:
		a6 = P
		a7 = a5
		a8 = a5
		goto ak
	case 1:
		bR = a5
		bS = P
		goto al
	case 2:
		bP = P
		goto am
	case 3:
		goto a1
	default:
		goto aK
	}
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ad == 0 {
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN
	if bN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto g
Z:
	a0 = 0
	fb = m.G1
	fc = Fn3571(m, l3, l1+l2<<2, b+64, a0, b+96, l2, aV, fb+39446, a0)
	a = m.M
	if fc < a0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bB != 0 {
		a1 = bB
		goto a2
	}
	fd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	a1 = ab
a2:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD != 0 {
		a2 = bD
		goto a4
	}
	fe = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bE {
		goto a5
	}
	ff = m.G17
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE + 1
a5:
	bF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	a2 = bF
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG != 0 {
		a3 = bG
		goto a6
	}
	fg = m.G17
	bH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bH {
		goto a7
	}
	fh = m.G17
	*(*int32)(unsafe.Add(a, uint32(fh))) = bH + 1
a7:
	bI = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	a3 = bI
a6:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bJ != 0 {
		a4 = bJ
		goto a8
	}
	fi = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bK {
		goto a9
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bK + 1
a9:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	a4 = bL
a8:
	if l2 != 0 {
		p = a3
		ai = a1
		u = a2
		Q = a4
		goto y
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fk != 0 {
		p = a3
		ai = a1
		u = a2
		Q = a4
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 39446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 124857
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, ac+124398, b+32)
	a = m.M
	goto l
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bA {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bA + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	goto Z
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bz {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bz + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	goto aa
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < by {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = by + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	goto ab
aJ:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bx {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	goto ac
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bU + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	if a7 != 0 {
		bW = a7
		goto bf
	}
	fo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[49])))
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	bW = ah
bf:
	if a8 != 0 {
		bZ = a8
		goto bh
	}
	fp = m.G17
	bX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < bX {
		goto bi
	}
	fq = m.G17
	*(*int32)(unsafe.Add(a, uint32(fq))) = bX + 1
bi:
	bY = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	bZ = bY
bh:
	if a6 != 0 {
		b2 = a6
		goto bj
	}
	fr = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < b0 {
		goto bk
	}
	fs = m.G17
	*(*int32)(unsafe.Add(a, uint32(fs))) = b0 + 1
bk:
	b1 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = b1
bj:
	ft = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < b3 {
		goto bl
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = b3 + 1
bl:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	p = b2
	ai = bW
	u = bZ
	Q = b4
	goto y
al:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	a6 = bS
	a7 = ag
	a8 = bR
	goto ak
am:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	bR = af
	bS = bP
	goto al
a1:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bP = ae
	goto am
aL:
	b7 = F + 7192
	goto aM
aN:
	b8 = 1
	goto aO
aP:
	b9 = F + 124857
	goto aQ
z:
	eD = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = x
	if aL == 0 {
		goto A
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eE {
		goto A
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eF
	if eF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto B
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		goto C
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto D
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eK {
		goto D
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eL
	if eL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		goto E
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eM {
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eN
	if eN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	if J == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eQ {
		goto G
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eR
	if eR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
G:
	if N == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eS {
		goto H
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eT
	if eT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	eU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		goto J
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eW {
		goto J
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eX
	if eX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	eY = m.G1
	Fn3445(m, eY+39433, bw, eY+4445)
	a = m.M
	O = 0
	h = b
	goto aj
e:
	J = 0
	K = V
	L = W
	N = X
	bw = Y
	goto z
a:
	eC = 0
	V = eC
	W = eC
	X = l
	Y = n
	goto e
K:
	eB = 0
	V = eB
	W = bu
	X = eB
	Y = bv
	goto e
ai:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
c:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == cO {
		goto L
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cR
	if j == cR {
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto N
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto N
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	as = *(*int32)(unsafe.Add(a, uint32(v)+88))
	fN = m.G54
	U = 1210
	if as == r {
		l = r
		n = U
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(as)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fN)))
	if z == s {
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if cW&67108864 == 0 {
		goto bp
	}
	fP = Fn3462(m, z, s)
	a = m.M
	bj = fP
an:
	if bj != 0 {
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(v)+88))
	bk = fX
bq:
	if bk == 0 {
		l = r
		n = U
		goto a
	}
	c1 = bk
br:
	fY = m.G42
	A = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fY)))
	if A == t {
		goto O
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if c2&67108864 == 0 {
		goto bs
	}
	f0 = Fn3462(m, A, t)
	a = m.M
	bo = f0
ao:
	at = 0
	if bo == at {
		J = at
		K = at
		L = at
		N = r
		bw = U
		goto z
	}
O:
	c7 = m.G1
	Fn3445(m, c7+39433, 1210, c7+4445)
	a = m.M
	Fn3446(m, v, b+120, b+116, b+124)
	a = m.M
	f8 = m.G18
	if p == f8 {
		goto ap
	}
	f9 = m.G17
	if p == f9 {
		goto ap
	}
	ga = m.G5
	if p != ga {
		goto bt
	}
ap:
	gb = m.G18
	da = base.B2i32(p == gb)
bu:
	if da == 0 {
		goto bv
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bw:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, gd, b+64, int32(-2147483647), bp)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto aq
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	de = 1223
	if k == 0 {
		l = bp
		n = de
		goto a
	}
	ge = m.G18
	if k == ge {
		goto ar
	}
	gf = m.G17
	if k == gf {
		goto ar
	}
	gg = m.G5
	if k != gg {
		goto bx
	}
ar:
	gh = m.G18
	dh = base.B2i32(k == gh)
by:
	di = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < di {
		goto as
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dj
	if dj != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	if dh != 0 {
		goto bz
	}
bv:
	gi = m.Env.PyThreadState_Get(m)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3484(m, gi, gj, gk, gl)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	l = au
	n = 1224
	goto a
aR:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto at
	}
	fE = m.G22
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, co, fF)
	a = m.M
	if fG != 0 {
		goto bA
	}
	j = 0
	goto c
at:
	cp = Fn3464(m, bd)
	a = m.M
	if cp != 0 {
		o = cp
		goto ae
	}
	j = 0
	goto c
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
aS:
	fK = m.Env.PyObject_GetAttr(m, o, cq)
	a = m.M
	i = fK
	goto aT
aU:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cu + 1
bB:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cv + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	be = 3
	bf = b + 64
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		q = G
		y = H
		an = bf
		ao = be
		goto q
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		q = G
		y = H
		an = bf
		ao = be
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	q = G
	y = H
	an = bf
	ao = be
	goto q
aV:
	T = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == T {
		j = T
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cM {
		j = T
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cN
	if cN != 0 {
		j = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	j = T
	goto c
b:
	er = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = x
	if aK == 0 {
		goto P
	}
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto P
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	if d == 0 {
		goto Q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto Q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if e == 0 {
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto d
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto d
	}
	goto ai
au:
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	goto b
av:
	ep = 0
	J = em
	K = ep
	L = ep
	N = en
	bw = eo
	goto z
i:
	dq = m.G1
	Fn3445(m, dq+39433, 1210, dq+4445)
	a = m.M
	Fn3446(m, v, b+124, b+116, b+120)
	a = m.M
	gm = m.G18
	if u == gm {
		goto aw
	}
	gn = m.G17
	if u == gn {
		goto aw
	}
	gp = m.G5
	if u != gp {
		goto bD
	}
aw:
	gq = m.G18
	du = base.B2i32(u == gq)
bE:
	if du == 0 {
		goto bF
	}
	gr = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[51])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dw == 0 {
		goto bG
	}
	gt = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	B = gt
bH:
	dx = 1212
	if B == 0 {
		l = r
		n = dx
		goto a
	}
	dy = 0
	dz = Fn3663(m, B, c)
	a = m.M
	if dz < dy {
		em = B
		en = dy
		eo = dx
		goto av
	}
	dA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dA {
		goto ax
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	if dB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	if dz == 0 {
		goto bI
	}
bF:
	dC = m.Env.PyThreadState_Get(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az == 0 {
		goto ay
	}
	gv = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if gv == I {
		goto ay
	}
	gw = m.Env.PyException_SetTraceback(m, az, I)
	a = m.M
ay:
	aA = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = az
	if aA == 0 {
		goto R
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	if ay == 0 {
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dF {
		goto S
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG
	if dG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	if I == 0 {
		goto T
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dH {
		goto T
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dI
	if dI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	l = aB
	n = 1213
	goto a
bp:
	fQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+84))
	if -1 < fR {
		goto j
	}
	if -1 < cW {
		goto j
	}
	fS = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if fS&1073741824 == 0 {
		goto j
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fT&64 == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bg == 0 {
		goto bJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if cX < 1 {
		c1 = as
		goto br
	}
	bh = bg + 16
	cY = cX
bK:
	fU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fU == s {
		goto i
	}
	cZ = cY + -1
	if cZ == 0 {
		bk = as
		goto bq
	}
	bh = bh + 4
	cY = cZ
	goto bK
j:
	fW = m.Env.PyErr_GivenExceptionMatches(m, z, s)
	a = m.M
	bj = fW
	goto an
bJ:
	bi = z
bL:
	if bi == 0 {
		goto bM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if c0 == s {
		goto i
	}
	bi = c0
	goto bL
bM:
	fV = m.G24
	bj = base.B2i32(s == fV)
	goto an
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+84))
	if -1 < f2 {
		goto k
	}
	if -1 < c2 {
		goto k
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if f3&1073741824 == 0 {
		goto k
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if f4&64 == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if bl == 0 {
		goto bN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if c3 < 1 {
		l = r
		n = U
		goto a
	}
	bm = bl + 16
	c4 = c3
bO:
	f5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if f5 == t {
		goto O
	}
	c5 = c4 + -1
	if c5 == 0 {
		l = r
		n = U
		goto a
	}
	bm = bm + 4
	c4 = c5
	goto bO
k:
	f7 = m.Env.PyErr_GivenExceptionMatches(m, A, t)
	a = m.M
	bo = f7
	goto ao
bN:
	bn = A
bP:
	if bn == 0 {
		goto bQ
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if c6 != t {
		bn = c6
		goto bP
	}
	goto O
bQ:
	f6 = m.G24
	bo = base.B2i32(t == f6)
	goto ao
bt:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto bu
	}
	l = c8
	n = 1223
	goto a
bz:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto V
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dm {
		goto V
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dn
	if dn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
V:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax == 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto b
	}
	eq = ax
	goto au
bx:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dg < df {
		em = k
		en = df
		eo = de
		goto av
	}
	dh = dg
	goto by
bD:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if dr <= ds {
		du = ds
		goto bE
	}
	dt = 0
	V = dr
	W = dt
	X = dt
	Y = 1212
	goto e
bI:
	gx = m.G5
	gy = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[51])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if Q == gx {
		goto bR
	}
	if aD == 0 {
		goto bS
	}
	gA = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = gA
bT:
	dJ = 1215
	bq = 0
	if f == bq {
		bu = bq
		bv = dJ
		goto K
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dK + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	dL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	gC = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[52])))
	if C == 0 {
		br = f
		goto bV
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dM + 1
bW:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[48])))
	aE = m.Env.PyObject_VectorcallMethod(m, gE, b+64, int32(-2147483647), C)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	if aE != 0 {
		goto bX
	}
	br = 0
bV:
	V = br
	W = bq
	X = br
	Y = dJ
	goto e
bG:
	gu = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	B = gu
	goto bH
f:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	gK = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gL = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[53])))
	if E != 0 {
		goto bZ
	}
	bu = c
	bv = 1219
	goto K
aC:
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
	goto f
bR:
	if aD == 0 {
		goto b0
	}
	gF = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	g = gF
b1:
	dV = 1218
	bs = 0
	if g == bs {
		l = bs
		n = dV
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dW + 1
b2:
	dX = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	gH = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[53])))
	if D == 0 {
		bt = g
		goto b3
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dY + 1
b4:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[48])))
	aF = m.Env.PyObject_VectorcallMethod(m, gJ, b+64, int32(-2147483647), D)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dZ {
		goto aD
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d0
	if d0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto aE
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d2
	if d2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aF:
	if aF != 0 {
		goto b5
	}
	bt = 0
b3:
	V = bt
	W = bt
	X = bs
	Y = dV
	goto e
bS:
	gB = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = gB
	goto bT
bX:
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU == 0 {
		d7 = aE
		goto aC
	}
	goto f
b0:
	gG = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	g = gG
	goto b1
b5:
	d5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d5 {
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d6
	if d6 != 0 {
		goto f
	}
	d7 = aF
	goto aC
bZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d9 + 1
b6:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[48])))
	aG = m.Env.PyObject_VectorcallMethod(m, gN, b+64, int32(-2147483646), E)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	if aG == 0 {
		bu = 0
		bv = 1219
		goto K
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aH == 0 {
		goto W
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eg {
		goto W
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eh
	if eh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aI == 0 {
		goto X
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto X
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ == 0 {
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ek {
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = el
	if el == 0 {
		eq = aJ
		goto au
	}
	goto b
	goto b
}
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fD, b, a2, fE, aw, bU, a3, bV, a4, bW, a5, bX, a6, bY, fF, fG int32
	var a7, bZ, a8, b0, a9, b1, ba, b2, ax, fH, fI, fJ, fK, fL, b3, b4 int32
	var bb, b5, bc, fM, b6, b7, bd, L, N, fN, fO, fP, fQ, b8, b9, ca int32
	var v, w, V, A, fR, be, fS, W, cb, cc, fT, fU, fV, cd, B, fW int32
	var fX, bf, bg, ce, cf, cg, ch, X, ci, cj, O, ck, c, cl, cm, cn int32
	var co, bh, cp, fY, fZ, cq, cr, ay, Y, f0, cs, ct, cu, t, bi, bj int32
	var cv, e, f, y, f1, f2, cw, f3, bk, cx, bl, cy, cz, bm, bn, cA int32
	var cB, f4, f5, f6, cC, cD, cE, cF, f7, f8, cG, g, cH, cI, bo, cJ int32
	var cK, f9, ga, Z, d, cL, cM, cN, gb, gc, gd, ge, cO, cP, cQ, gf int32
	var gg, gh, gi, cR, cS, cT, bp, gj, gk, H, gl, gm, bq, br, cU, cV int32
	var cW, cX, cY, P, I, cZ, bs, gn, gp, J, c0, aa, c1, c2, c3, c4 int32
	var c5, bt, c6, c7, az, c8, gq, gr, gs, gt, c9, da, db, dc, dd, de int32
	var df, dg, gu, bu, gv, ab, dh, di, gw, gx, gy, dj, C, gz, gA, bv int32
	var bw, dk, dl, dm, dn, Q, ac, do, dp, D, dq, dr, ds, dt, ad, s int32
	var du, gB, gC, dv, aA, dw, dx, dy, dz, dA, bx, gD, gE, x, dB, dC int32
	var gF, gG, gH, dD, dE, dF, gI, by, E, dG, ae, u, gJ, bz, af, bA int32
	var dH, gK, z, dI, dJ, dK, dL, gL, bB, gM, ag, dM, dN, gN, gO, gP int32
	var dO, K, dP, dQ, dR, dS, dT, gQ, gR, R, dU, dV, dW, dX, gS, dY int32
	var dZ, d0, gT, bC, d1, d2, d3, gU, gV, bD, bE, d4, d5, d6, d7, d8 int32
	var S, ah, d9, ea, eb, ec, ed, ee, ef, bF, eg, F, ai, eh, ei, gW int32
	var gX, gY, gZ, ej, g0, g1, ek, h, el, em, g2, g3, g4, g5, en, eo int32
	var ep, eq, er, es, g6, g7, aj, et, eu, ev, aB, g8, g9, aC, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, bG, bH, bI, bJ, bK, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, aD, aE, aF, aG, aH, ak, T, aI, aJ, aK, eR, eS, eT, eU, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, U, i, j, k, l, n, o, p, q, r, e6, al, am, an int32
	var G, ao, ap, aq, ar, as, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var fh, fi, fj, fk, aT, fl, fm, aU, fn, fo, aV, fp, fq, aW, fr, fs int32
	var at, aX, ha, hb, hc, aY, ft, fu, aZ, fv, fw, a0, fx, fy, a1, fz int32
	var fA, fB, au, av int32
	var fC, hd, he int64
	_, _ = fJ, hc
	fD = m.G0
	b = fD - 112
	m.G0 = b
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fC
	a2 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fE
	hd = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = he
	if l3 == 0 {
		goto I
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto d
	}
	if aw == 0 {
		goto I
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aH
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 51483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 27538
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, ax+124398, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == 0 {
		goto l
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fv {
		goto l
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fw
	if fw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == 0 {
		goto m
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto m
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fz {
		goto n
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fA
	if fA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
n:
	fB = m.G1
	Fn4502(m, fB+51442, 147, fB+3222)
	a = m.M
	au = b
	av = 0
f:
	m.G0 = au + 112
	return av
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aY == 0 {
		goto e
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ft {
		goto e
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fu
	if fu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 51483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27538
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, aX+124398, b+32)
	a = m.M
	goto d
aK:
	at = N + 2
	goto b
aL:
	at = N + 3
	goto b
g:
	ca = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[57])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if W == 0 {
		goto aM
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		B = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cb + 1
	B = W
M:
	fW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fX = m.G12
	if fW == fX {
		goto aN
	}
	X = B
	ci = -2147483648
	cj = b + 68
	O = 0
aO:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn4501(m, X, cj, ci)
	a = m.M
	if O == ck {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	bh = 0
	if c == bh {
		e5 = bh
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fY = m.G14
	if cp == fY {
		goto aP
	}
	fZ = m.G13
	if cp != fZ {
		goto aQ
	}
aP:
	cq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cq {
		cr = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cq + 1
	cr = 0
aR:
	cu = 0
	t = V
	bi = cr
aS:
	bj = b + 68
	cv = 0
	e = cv
	f = cv
	y = cu
h:
	if bi != 0 {
		goto aT
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G14
	cw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if f1 != f2 {
		goto aU
	}
	if cw <= y {
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f3+y<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cx < 1073741824 {
		cz = cx
		bm = bk
		goto P
	}
	bn = bk
Q:
	F = bn
	ai = y + 1
aV:
	if f == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[59])))
	gY = m.Env.PyObject_GetOptionalAttr(m, F, gX, b+64)
	a = m.M
	if gY != 0 {
		goto aW
	}
	gZ = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ej {
		goto aX
	}
	g0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g0))) = ej + 1
aX:
	g1 = m.G5
	h = g1
aY:
	if e == 0 {
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	g2 = m.G18
	if h == g2 {
		goto R
	}
	g3 = m.G17
	if h == g3 {
		goto R
	}
	g4 = m.G5
	if h != g4 {
		goto aZ
	}
R:
	g5 = m.G18
	ep = base.B2i32(h == g5)
a0:
	if ep == 0 {
		e = h
		f = F
		y = ai
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eq + 1
a1:
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = er + 1
a2:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = es
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aj = m.Env.PyObject_VectorcallMethod(m, g7, b+64, int32(-2147483647), es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ev = 173
	if aj != 0 {
		goto a3
	}
	aB = 0
	bL = aB
	bM = h
	bN = F
	bO = aB
	bP = t
	bQ = c
	bR = ev
	bS = aB
	bT = aB
T:
	aD = bL
	aE = bM
	aF = bN
	aG = 0
	aH = bO
	ak = bP
	T = bQ
	aI = bR
	aJ = bS
	aK = bT
U:
	eR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eR {
		goto V
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eS
	if eS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	if T == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if aG == 0 {
		i = aD
		j = aE
		k = aF
		l = b
		n = aH
		o = c
		p = aI
		q = aJ
		r = aK
		goto a
	}
	aL = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
	aR = aJ
	aS = aK
a4:
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		i = aL
		j = aM
		k = aN
		l = b
		n = aP
		o = c
		p = aQ
		q = aR
		r = aS
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		i = aL
		j = aM
		k = aN
		l = b
		n = aP
		o = c
		p = aQ
		q = aR
		r = aS
		goto a
	}
	eX = aL
	eY = aM
	eZ = aN
	e0 = aO
	e1 = aP
	e2 = aQ
	e3 = aR
	e4 = aS
a5:
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	i = eX
	j = eY
	k = eZ
	l = b
	n = e1
	o = c
	p = e2
	q = e3
	r = e4
a:
	e6 = m.G1
	Fn4502(m, e6+51442, p, e6+3222)
	a = m.M
	al = i
	am = j
	an = k
	G = l
	ao = 0
	ap = n
	aq = o
	ar = q
	as = r
a6:
	if aq == 0 {
		goto s
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e7 {
		goto s
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e8
	if e8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if an == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto t
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	fb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fb {
		goto u
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fc
	if fc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	if as == 0 {
		goto v
	}
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fd {
		goto v
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fe
	if fe != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	if ap == 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ff {
		goto w
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fg
	if fg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	if ar == 0 {
		goto x
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fh {
		goto x
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fi
	if fi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
x:
	if al == 0 {
		goto y
	}
	fj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fj {
		goto y
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	aT = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if aT == 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fl {
		goto z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm
	if fm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if aU == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if aV == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(G)+108))
	if aW == 0 {
		au = G
		av = ao
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fr {
		au = G
		av = ao
		goto f
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs
	if fs != 0 {
		au = G
		av = ao
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	au = G
	av = ao
	goto f
W:
	b3 = 0
	b4 = (b3 - l2) & 3
	if b4 == b3 {
		bd = l2
		goto a7
	}
	bb = b + 96 + l2<<2
	b5 = b4
	bc = l2
a8:
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fM == 0 {
		at = bc
		goto b
	}
	b6 = bc + 1
	b7 = b5 + -1
	if b7 != 0 {
		bb = bb + 4
		b5 = b7
		bc = b6
		goto a8
	}
	bd = b6
a7:
	if uint32(l2+-1) < 3 {
		goto g
	}
	L = b + 96 + bd<<2
	N = bd
a9:
	fN = *(*int32)(unsafe.Add(a, uint32(L)))
	if fN == 0 {
		at = N
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if fO != 0 {
		goto ba
	}
	at = N + 1
	goto b
aH:
	fK = m.G1
	fL = Fn4585(m, l3, bU, b+64, b+96, l2, aw, fK+51483)
	a = m.M
	if fL < 0 {
		goto d
	}
	goto W
I:
	if l2 != 4 {
		goto aJ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bZ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bZ + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b0 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b2 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	goto g
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a6
	fF = m.G1
	fG = Fn4585(m, l3, bU, b+64, b+96, l2, aw, fF+51483)
	a = m.M
	if fG < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto W
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bX {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bX + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	goto J
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bW + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	goto K
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	goto L
ba:
	fP = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if fP == 0 {
		goto aK
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if fQ == 0 {
		goto aL
	}
	b8 = 4
	b9 = N + b8
	if b9 != b8 {
		L = L + 16
		N = b9
		goto a9
	}
	goto g
O:
	U = 0
	i = e5
	j = U
	k = U
	l = b
	n = U
	o = U
	p = 169
	q = U
	r = U
	goto a
X:
	e5 = 0
	goto O
aM:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bj
	}
	fT = m.G22
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cc, fU)
	a = m.M
	if fV == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	cd = Fn4505(m, be)
	a = m.M
	if cd == 0 {
		goto X
	}
	B = cd
	goto M
aN:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bk:
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cf + 1
bl:
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	X = bf
	ci = 1
	cj = b + 64
	O = bg
	goto aO
Z:
	eQ = 0
	bL = eQ
	bM = eJ
	bN = eK
	bO = eL
	bP = eM
	bQ = eQ
	bR = eN
	bS = eO
	bT = eP
	goto T
C:
	eI = 0
	eJ = bG
	eK = bH
	eL = eI
	eM = bI
	eN = bJ
	eO = eI
	eP = bK
	goto Z
aa:
	bG = eE
	bH = eF
	bI = eG
	bJ = eH
	bK = 0
	goto C
aQ:
	ay = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if ay == 0 {
		Y = 0
		i = bh
		j = Y
		k = Y
		l = b
		n = Y
		o = c
		p = 170
		q = Y
		r = Y
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(f0)+112))
	if cs != 0 {
		cu = -1
		t = ay
		bi = cs
		goto aS
	}
	ct = 0
	eE = ct
	eF = ct
	eG = ay
	eH = 170
	goto aa
bm:
	bG = h
	bH = F
	bI = t
	bJ = eC
	bK = eD
	goto C
i:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto ab
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cE + 1
bn:
	cF = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	cG = 0
	g = m.Env.PyObject_VectorcallMethod(m, f8, b+64, int32(-2147483646), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	if g != 0 {
		goto bo
	}
	bo = 0
	i = cG
	j = e
	k = f
	l = b
	n = bo
	o = c
	p = 175
	q = bo
	r = bo
	goto a
aT:
	cA = m.T0[bi].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if cA != 0 {
		F = cA
		ai = y
		goto aV
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto i
	}
	f4 = m.G25
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn4524(m, cB, f5)
	a = m.M
	if f6 != 0 {
		goto bp
	}
	eE = e
	eF = f
	eG = t
	eH = 170
	goto aa
P:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cz + 1
	bn = bm
	goto Q
aU:
	if cw <= y {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t+16+y<<2)))
	cy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cy {
		bn = bl
		goto Q
	}
	cz = cy
	bm = bl
	goto P
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bo:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cJ + 1
bq:
	cK = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	Z = 0
	d = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), Z)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if d == 0 {
		cN = 0
		i = Z
		j = e
		k = f
		l = b
		n = cN
		o = c
		p = 176
		q = cN
		r = g
		goto a
	}
	gb = m.G18
	if g == gb {
		goto ae
	}
	gc = m.G17
	if g == gc {
		goto ae
	}
	gd = m.G5
	if g != gd {
		goto br
	}
ae:
	ge = m.G18
	cQ = base.B2i32(g == ge)
bs:
	if cQ == 0 {
		goto af
	}
	gf = m.G18
	if d == gf {
		goto ag
	}
	gg = m.G17
	if d == gg {
		goto ag
	}
	gh = m.G5
	if d != gh {
		goto bt
	}
ag:
	gi = m.G18
	cT = base.B2i32(d == gi)
bu:
	if cT == 0 {
		goto af
	}
	bp = 179
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[63])))
	H = Fn4496(m, gk)
	a = m.M
	if H != 0 {
		goto bv
	}
	i = Z
	j = e
	k = f
	l = b
	n = d
	o = c
	p = bp
	q = 0
	r = g
	goto a
ah:
	i = 0
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 178
	q = eg
	r = g
	goto a
br:
	cO = 0
	cP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cP < cO {
		eg = cO
		goto ah
	}
	cQ = cP
	goto bs
ai:
	if de == 0 {
		goto bw
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = df + 1
	s = d
c:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dv = 0
	aA = m.Env.PyObject_VectorcallMethod(m, gC, b+64, int32(-2147483646), dv)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto aj
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dx
	if dx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aA != 0 {
		goto by
	}
	i = dv
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 183
	q = s
	r = g
	goto a
bz:
	db = 0
	if I == db {
		goto D
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto D
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	aL = db
	aM = e
	aN = f
	aO = P
	aP = d
	aQ = 179
	aR = 0
	aS = g
	goto a4
af:
	gq = m.G18
	if d == gq {
		goto ak
	}
	gr = m.G17
	if d == gr {
		goto ak
	}
	gs = m.G5
	if d != gs {
		goto bA
	}
ak:
	gt = m.G18
	de = base.B2i32(d == gt)
	goto ai
bt:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cS < cR {
		eg = cR
		goto ah
	}
	cT = cS
	goto bu
bv:
	gl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gm = m.G12
	if gl == gm {
		goto bB
	}
	cY = -2147483647
	P = H
	I = 0
	cZ = bj
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bs = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	J = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[67])))
	if J == 0 {
		goto bz
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c0 + 1
bD:
	aa = m.Env.PyObject_Vectorcall(m, P, cZ, cY, J)
	a = m.M
	Fn4485(m, I)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto al
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
al:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto am
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	c5 = 0
	if aa != 0 {
		goto bE
	}
	i = c5
	j = e
	k = f
	l = b
	n = d
	o = c
	p = bp
	q = 0
	r = g
	goto a
bB:
	bq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	br = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cU + 1
bF:
	cV = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cV + 1
bG:
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto an
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cX
	if cX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	cY = 2
	P = bq
	I = br
	cZ = b + 64
	goto bC
bE:
	bt = 0
	Fn4535(m, aa, bt, bt, bt)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(c6 <= 1073741823) {
		i = c5
		j = e
		k = f
		l = b
		n = d
		o = c
		p = bp
		q = 0
		r = g
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	az = 0
	c8 = 179
	if c7 == az {
		eX = az
		eY = e
		eZ = f
		e0 = aa
		e1 = d
		e2 = c8
		e3 = az
		e4 = g
		goto a5
	}
	i = az
	j = e
	k = f
	l = b
	n = d
	o = c
	p = c8
	q = 0
	r = g
	goto a
bA:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if c9 <= da {
		de = da
		goto ai
	}
	i = 0
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 181
	q = c9
	r = g
	goto a
E:
	i = bF
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 181
	q = 0
	r = g
	goto a
bw:
	dg = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[57])))
	bu = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[68])))
	gv = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bu, gv)
	a = m.M
	if ab == 0 {
		goto bH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dh {
		C = ab
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dh + 1
	C = ab
ao:
	gz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gA = m.G12
	if gz == gA {
		goto bI
	}
	Q = 0
	ac = C
	do = -2147483647
	dp = bj
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	D = Fn4501(m, ac, dp, do)
	a = m.M
	if Q == 0 {
		goto F
	}
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	ds = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ap:
	if D != 0 {
		goto bK
	}
	bF = 0
	goto E
bH:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bL
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, di, gx)
	a = m.M
	if gy == 0 {
		bF = Z
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dj = Fn4505(m, bu)
	a = m.M
	if dj == 0 {
		bF = Z
		goto E
	}
	C = dj
	goto ao
bI:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dk {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dk + 1
bM:
	dl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dl {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dl + 1
bN:
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	Q = bw
	ac = bv
	do = 2
	dp = b + 64
	goto bJ
bK:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
	if ad == 1073741823 {
		s = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		s = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = D
	goto c
by:
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto ar
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dA + 1
bO:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	x = m.Env.PyObject_VectorcallMethod(m, gE, b+64, int32(-2147483647), bx)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto as
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	if x == 0 {
		i = bx
		j = e
		k = f
		l = b
		n = d
		o = c
		p = 185
		q = s
		r = g
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gG = m.G14
	if gF != gG {
		goto at
	}
	gH = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if gH == 0 {
		goto at
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)))
	if dD <= 1073741823 {
		goto bP
	}
	u = x
j:
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= gJ {
		goto bQ
	}
	bC = 0
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	d3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d3 + 1
bS:
	gU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gV = m.G12
	if gU == gV {
		goto bT
	}
	d8 = -2147483647
	S = 0
	ah = A
	d9 = bj
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ea = Fn4501(m, ah, d9, d8)
	a = m.M
	if S == 0 {
		goto G
	}
	eb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eb {
		goto G
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ec
	if ec != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	ed = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ed {
		goto av
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ee
	if ee != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
av:
	if ea != 0 {
		al = bC
		am = e
		an = f
		G = b
		ao = ea
		ap = d
		aq = c
		ar = s
		as = g
		goto a6
	}
	i = bC
	j = e
	k = f
	l = b
	n = d
	o = c
	p = 189
	q = s
	r = g
	goto a
aw:
	if 1073741823 < by {
		goto ax
	}
	dG = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		u = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	if ae == 1073741823 {
		u = E
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	if ae != 0 {
		u = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = E
	goto j
at:
	dF = m.Env.PySequence_List(m, x)
	a = m.M
	if dF != 0 {
		goto bV
	}
	eJ = e
	eK = f
	eL = d
	eM = x
	eN = 185
	eO = s
	eP = g
	goto Z
bP:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = dE
	by = dE
	E = x
	goto aw
bV:
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	by = gI
	E = dF
	goto aw
ay:
	bL = z
	bM = e
	bN = f
	bO = d
	bP = u
	bQ = 0
	bR = ef
	bS = s
	bT = g
	goto T
az:
	ef = 186
	goto ay
bQ:
	bz = 0
	af = bz
	bA = bz
	dH = bz
bW:
	gK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	z = *(*int32)(unsafe.Add(a, uint32(gK+bA)))
	dI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dI {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dI + 1
bX:
	if af == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	dL = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[57])))
	bB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[70])))
	gM = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bB, gM)
	a = m.M
	if ag == 0 {
		goto bY
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		K = ag
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM + 1
	K = ag
aA:
	dP = 0
	dQ = m.Env.PySequence_Contains(m, K, z)
	a = m.M
	if dP <= dQ {
		goto bZ
	}
	aD = z
	aE = e
	aF = f
	aG = K
	aH = d
	ak = u
	T = dP
	aI = 186
	aJ = s
	aK = g
	goto U
b0:
	bC = z
	goto bR
bY:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto b1
	}
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dN, gO)
	a = m.M
	if gP == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dO = Fn4505(m, bB)
	a = m.M
	if dO == 0 {
		goto az
	}
	K = dO
	goto aA
bZ:
	dR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	if dQ != 1 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dT + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	R = m.Env.PyObject_VectorcallMethod(m, gR, b+64, int32(-2147483646), int32(0))
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aC:
	dW = 187
	if R == 0 {
		ef = dW
		goto ay
	}
	dX = 0
	gS = m.Env.PyObject_SetItem(m, c, z, R)
	a = m.M
	if dX <= gS {
		goto b3
	}
	aD = z
	aE = e
	aF = f
	aG = R
	aH = d
	ak = u
	T = dX
	aI = dW
	aJ = s
	aK = g
	goto U
k:
	d0 = dH + 1
	gT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if d0 < gT {
		af = z
		bA = bA + 4
		dH = d0
		goto bW
	}
	goto b0
b3:
	dY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
bT:
	bD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
b4:
	d5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < d5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = d5 + 1
b5:
	d6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d6 {
		goto aD
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d7
	if d7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aD:
	d8 = 2
	S = bE
	ah = bD
	d9 = b + 64
	goto bU
aW:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ek != 0 {
		h = ek
		goto aY
	}
	bG = e
	bH = F
	bI = t
	bJ = 171
	bK = 0
	goto C
aE:
	goto bm
aZ:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if en <= eo {
		ep = eo
		goto a0
	}
	eC = 172
	eD = en
	goto aE
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, g9, b+64, int32(-2147483646), int32(0))
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto aF
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ey {
		goto aG
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ez
	if ez != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	if aC == 0 {
		eC = ev
		eD = 0
		goto aE
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		e = h
		f = F
		y = ai
		goto h
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		e = h
		f = F
		y = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	e = h
	f = F
	y = ai
	goto h
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, bT, fr, az, bU, a0, bV, a1, bW, fs, ft, a2, bX, a3, bY int32
	var aA, fu, fv, fw, fx, fy, bZ, a4, a5, b0, fz, b1, b2, a6, J, K int32
	var fA, fB, fC, fD, b3, b4, d, c, fE, a7, fF, W, b5, b6, fG, fH int32
	var fI, b7, t, fJ, fK, a8, a9, b8, b9, ca, cb, X, cc, L, cd, h int32
	var ce, cf, cg, ch, ci, cj, fL, fM, fN, fO, ck, cl, cm, cn, co, fP int32
	var cp, fQ, ba, fR, Y, cq, cr, fS, fT, fU, cs, j, fV, ct, fW, cu int32
	var fX, fY, u, cv, cw, fZ, cx, f0, cy, f1, f2, v, cz, cA, cB, f3 int32
	var cC, f4, cD, f5, f6, k, cE, cF, cG, cH, f7, f8, f9, ga, l, bb int32
	var bc, cI, cJ, gb, gc, bd, be, cK, cL, cM, cN, Z, N, cO, cP, aa int32
	var cQ, cR, cS, cT, bf, gd, ge, bg, bh, cU, cV, cW, cX, O, cY, cZ int32
	var ab, c0, c1, c2, c3, c4, c5, c6, c7, c8, gf, bi, gg, ac, c9, da int32
	var gh, gi, gj, db, w, gk, gl, bj, bk, dc, dd, de, df, P, ad, dg int32
	var dh, e, di, dj, dk, dl, dm, bl, gm, dn, gn, gp, bm, gq, gr, do int32
	var bn, dp, dq, dr, gs, ds, gt, dt, gu, gv, gw, bo, gx, gy, du, aB int32
	var dv, dw, gz, gA, dx, gB, dy, gC, f, dz, gD, bp, gE, ae, dA, dB int32
	var gF, gG, gH, dC, x, gI, dD, dE, bq, dF, Q, gJ, gK, br, bs, dG int32
	var dH, dI, dJ, af, R, dK, dL, z, dM, dN, dO, dP, dQ, dR, gL, dS int32
	var gM, bt, gN, ag, dT, dU, gO, gP, gQ, dV, n, gR, dW, gS, dX, gT int32
	var gU, S, dY, gV, gW, bu, bv, dZ, d0, d1, d2, T, d3, d4, ah, g int32
	var d5, d6, d7, d8, d9, ea, gX, gY, gZ, g0, eb, bw, ec, ed, ee, A int32
	var ef, eg, g1, g2, aC, eh, ei, ej, ek, B, el, g3, bx, g4, ai, em int32
	var en, g5, g6, g7, eo, i, g8, ep, g9, eq, ha, hb, y, er, hc, es int32
	var hd, et, he, hf, U, eu, ev, ew, hg, hh, by, bz, ex, ey, ez, eA int32
	var aj, V, eB, eC, ak, eD, eE, eF, eG, eH, eI, eJ, eK, eL, aD, aE int32
	var eM, eN, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aF, bK, bL, bM int32
	var eO, eP, aG, aH, aI, aJ, aK, aL, aM, aN, eQ, eR, al, am, an, ao int32
	var ap, aq, ar, aO, aP, aQ, aR, aS, aT, aU, eS, eT, D, E, F, G int32
	var H, I, eU, eV, eW, eX, eY, eZ, e0, e1, bN, bO, bP, bQ, bR, bS int32
	var e2, e3, e4, e5, e6, e7, o, p, q, r, s, e8, as, at, au, av int32
	var aw, e9, fa, fb, fc, fd, fe, ff, fg, C, aV, fh, fi, aW, fj, fk int32
	var ax, aX, hi, hj, hk, aY, fl, fm, aZ, fn, fo, fp, ay int32
	var hl int64
	_, _ = fw, hk
	fq = m.G0
	b = fq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bT = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	hl = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hl
	if l3 == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto d
	}
	if az == 0 {
		goto B
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto C
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 82502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 27538
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aA+124398, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		goto k
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fn {
		goto k
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fo
	if fo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
k:
	fp = m.G1
	Fn5680(m, fp+82451, 834, fp+3791)
	a = m.M
	ay = 0
f:
	m.G0 = b + 80
	return ay
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aY == 0 {
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fl {
		goto e
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fm
	if fm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 82502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27538
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, aX+124398, b+32)
	a = m.M
	goto d
aI:
	ax = J + 2
	goto b
aJ:
	ax = J + 3
	goto b
g:
	b4 = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	fF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a7, fF)
	a = m.M
	if W == 0 {
		goto aK
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		t = W
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b5 + 1
	t = W
D:
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fK = m.G12
	if fJ == fK {
		goto aL
	}
	X = t
	cc = b + 68
	L = 0
	cd = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	h = Fn5667(m, X, cc, cd)
	a = m.M
	if L == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto E
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	ci = 858
	cj = 0
	if h == cj {
		bS = ci
		goto m
	}
	fL = m.G18
	if h == fL {
		goto F
	}
	fM = m.G17
	if h == fM {
		goto F
	}
	fN = m.G5
	if h != fN {
		goto aN
	}
F:
	fO = m.G18
	cm = base.B2i32(h == fO)
aO:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	fP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[74])))
	if cm == 0 {
		goto aP
	}
	fQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[76])))
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ba, fR)
	a = m.M
	if Y == 0 {
		goto aQ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		j = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq + 1
	j = Y
H:
	fV = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[77])))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cu == 0 {
		goto aR
	}
	fX = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	u = fX
aS:
	cv = 0
	if u != 0 {
		goto aT
	}
	cw = 0
	bb = cw
	bc = cw
I:
	bA = 0
	bB = bb
	bC = cv
	bD = bc
J:
	bE = 0
	bF = bA
	bG = bE
	bH = bB
	bI = bE
	bJ = 860
	aF = j
	bK = bC
	bL = bD
	bM = bE
aU:
	eO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eO {
		goto K
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eP
	if eP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if bF == 0 {
		al = bG
		am = bH
		an = bI
		ao = bJ
		ap = bK
		aq = bL
		ar = bM
		goto n
	}
	aG = bF
	aH = bG
	aI = bH
	aJ = bI
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
aV:
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eQ {
		al = aH
		am = aI
		an = aJ
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eR
	if eR != 0 {
		al = aH
		am = aI
		an = aJ
		ao = aK
		ap = aL
		aq = aM
		ar = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	al = aH
	am = aI
	an = aJ
	ao = aK
	ap = aL
	aq = aM
	ar = aN
n:
	if aq == 0 {
		D = al
		E = am
		F = an
		G = ao
		H = ap
		I = ar
		goto o
	}
	aO = al
	aP = am
	aQ = an
	aR = ao
	aS = ap
	aT = aq
	aU = ar
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		D = aO
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aU
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		D = aO
		E = aP
		F = aQ
		G = aR
		H = aS
		I = aU
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	D = aO
	E = aP
	F = aQ
	G = aR
	H = aS
	I = aU
o:
	if E == 0 {
		bN = D
		bO = F
		bP = G
		bQ = H
		bR = I
		goto L
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eU {
		bN = D
		bO = F
		bP = G
		bQ = H
		bR = I
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eV
	if eV != 0 {
		o = I
		p = F
		q = D
		r = H
		s = G
		goto a
	}
	eW = D
	eX = E
	eY = F
	eZ = G
	e0 = H
	e1 = I
aX:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	bN = eW
	bO = eY
	bP = eZ
	bQ = e0
	bR = e1
L:
	o = bR
	p = bO
	q = bN
	r = bQ
	s = bP
a:
	e8 = m.G1
	Fn5680(m, e8+82451, s, e8+3791)
	a = m.M
	as = o
	at = 0
	au = p
	av = q
	aw = r
aY:
	if au == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if as == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	if av == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	if aw == 0 {
		C = at
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ff {
		C = at
		goto h
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fg
	if fg != 0 {
		C = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	C = at
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aV == 0 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
s:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == 0 {
		ay = C
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		ay = C
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		ay = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ay = C
	goto f
M:
	bZ = (2 - l2) & 3
	if bZ == 0 {
		a6 = l2
		goto aZ
	}
	a4 = l2
	a5 = b + 56 + l2<<2
	b0 = bZ
a0:
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fz == 0 {
		ax = a4
		goto b
	}
	b1 = a4 + 1
	b2 = b0 + -1
	if b2 != 0 {
		a4 = b1
		a5 = a5 + 4
		b0 = b2
		goto a0
	}
	a6 = b1
aZ:
	if uint32(l2+1) < 3 {
		goto g
	}
	J = a6
	K = b + 56 + a6<<2
a1:
	fA = *(*int32)(unsafe.Add(a, uint32(K)))
	if fA == 0 {
		ax = J
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fB != 0 {
		goto a2
	}
	ax = J + 1
	goto b
aF:
	fx = m.G1
	fy = Fn5882(m, l3, bU, b+64, b+56, l2, az, fx+82502)
	a = m.M
	if fy < 0 {
		goto d
	}
	goto M
B:
	if l2 != 2 {
		goto aH
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bX {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bX + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bY {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bY + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	fs = m.G1
	ft = Fn5882(m, l3, bU, b+64, b+56, l2, az, fs+82502)
	a = m.M
	if ft < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto M
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bV {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bV + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	goto C
a2:
	fC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fC == 0 {
		goto aI
	}
	fD = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fD == 0 {
		goto aJ
	}
	b3 = J + 4
	if b3 != 2 {
		J = b3
		K = K + 16
		goto a1
	}
	goto g
N:
	e7 = 0
	o = e4
	p = e5
	q = e7
	r = e7
	s = e6
	goto a
O:
	e3 = 0
	e4 = e3
	e5 = e3
	e6 = e2
	goto N
P:
	e2 = 858
	goto O
aK:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto a7
	}
	fG = m.G22
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, b6, fH)
	a = m.M
	if fI == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	b7 = Fn5683(m, a7)
	a = m.M
	if b7 == 0 {
		goto P
	}
	t = b7
	goto D
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b8 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b8 + 1
a8:
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b9 + 1
a9:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	X = a8
	cc = b + 64
	L = a9
	cd = 2
	goto aM
m:
	e4 = cj
	e5 = 0
	e6 = bS
	goto N
R:
	bS = 859
	goto m
S:
	bS = 863
	goto m
T:
	o = f
	p = e
	q = eM
	r = 0
	s = eN
	goto a
U:
	eM = dm
	eN = 874
	goto T
i:
	o = f
	p = e
	q = z
	r = aD
	s = aE
	goto a
t:
	aD = 0
	aE = 876
	goto i
c:
	el = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	bx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[76])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ai == 0 {
		goto ba
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		i = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = em + 1
	i = ai
V:
	g8 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[77])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if eq == 0 {
		goto bb
	}
	ha = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	y = ha
bc:
	if y != 0 {
		goto bd
	}
	er = 0
	aG = i
	aH = z
	aI = er
	aJ = e
	aK = 880
	aL = B
	aM = er
	aN = f
	goto aV
W:
	if ef == 0 {
		B = g
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eg + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, g2, b+64, int32(-2147483645), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	if aC != 0 {
		goto bf
	}
	aD = g
	aE = 878
	goto i
bg:
	bw = 0
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		o = bw
		p = ck
		q = bw
		r = bw
		s = ci
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	ee = 858
	A = 0
	if ed != 0 {
		o = A
		p = A
		q = A
		r = A
		s = ee
		goto a
	}
	eW = A
	eX = h
	eY = A
	eZ = ee
	e0 = A
	e1 = A
	goto aX
aN:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cl < ck {
		goto bg
	}
	cm = cl
	goto aO
aP:
	gf = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[79])))
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, cp, bi, gg)
	a = m.M
	if ac == 0 {
		goto bh
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c9 {
		w = ac
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c9 + 1
	w = ac
Y:
	gk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gl = m.G12
	if gk == gl {
		goto bi
	}
	P = 0
	ad = w
	dg = b + 68
	dh = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	e = Fn5667(m, ad, dg, dh)
	a = m.M
	if P == 0 {
		goto u
	}
	di = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < di {
		goto u
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dj
	if dj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Z:
	dm = 0
	if e != 0 {
		goto bk
	}
	bl = 0
	o = bl
	p = bl
	q = dm
	r = bl
	s = 863
	goto a
aQ:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bl
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cr, fT)
	a = m.M
	if fU == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cs = Fn5683(m, ba)
	a = m.M
	if cs == 0 {
		goto R
	}
	j = cs
	goto H
aR:
	fY = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	u = fY
	goto aS
bm:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	gb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gc = m.G12
	if gb == gc {
		goto bn
	}
	Z = l
	N = 0
	cO = b + 68
	cP = -2147483646
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	aa = Fn5667(m, Z, cO, cP)
	a = m.M
	if N == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	if aa != 0 {
		goto bp
	}
	bf = 0
	bA = bf
	bB = bf
	bC = bf
	bD = v
	goto J
aT:
	fZ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[80])))
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cy == 0 {
		goto bq
	}
	f1 = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, u, cx)
	a = m.M
	v = f1
br:
	if v != 0 {
		goto bs
	}
	cz = 0
	bA = u
	bB = cz
	bC = cv
	bD = cz
	goto J
bq:
	f2 = m.Env.PyObject_GetAttr(m, u, cx)
	a = m.M
	v = f2
	goto br
bs:
	cA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cA {
		goto ac
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cB
	if cB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	f3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[81])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cD == 0 {
		goto bt
	}
	f5 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	k = f5
bu:
	if k != 0 {
		goto bv
	}
	bb = 0
	bc = v
	goto I
bt:
	f6 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	k = f6
	goto bu
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+52))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+56))
	if cG == 0 {
		goto ad
	}
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if cH == 0 {
		goto ad
	}
	f7 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	l = f7
ae:
	if l != 0 {
		goto bm
	}
	bb = k
	bc = v
	goto I
ad:
	if cF == 0 {
		goto bw
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	if f8 != 0 {
		f9 = Fn5684(m, k, d)
		a = m.M
		l = f9
		goto ae
	}
bw:
	ga = Fn5685(m, k, d)
	a = m.M
	l = ga
	goto ae
bn:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	be = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cK {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cK + 1
bx:
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cL + 1
by:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	Z = bd
	N = be
	cO = b + 64
	cP = 3
	goto bo
bp:
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ge = m.G12
	if gd == ge {
		goto bz
	}
	O = 0
	cY = -2147483645
	cZ = b + 64 | 4
	ab = j
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c0 = Fn5667(m, ab, cZ, cY)
	a = m.M
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c5 {
		goto ah
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c6
	if c6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c7 {
		goto ai
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c8
	if c8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	if c0 != 0 {
		C = c0
		goto h
	}
	e2 = 859
	goto O
bz:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cU + 1
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cV {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cV + 1
bC:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cW {
		goto aj
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cX
	if cX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	O = bh
	cY = 4
	cZ = b + 64
	ab = bg
	goto bA
bh:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bD
	}
	gh = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, da, gi)
	a = m.M
	if gj == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	db = Fn5683(m, bi)
	a = m.M
	if db == 0 {
		goto S
	}
	w = db
	goto Y
bi:
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dc {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dc + 1
bE:
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dd + 1
bF:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	P = bk
	ad = bj
	dg = b + 64
	dh = 2
	goto bj
bk:
	gm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < dn {
		goto bG
	}
	gn = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn))) = dn + 1
bG:
	gp = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != gp {
		bo = bm
		goto al
	}
	if 1073741823 < bm {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	do = 0
	bn = m.Env.PyObject_VectorcallMethod(m, gr, b+64, int32(-2147483645), do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dr = m.G5
	if bn != 0 {
		goto bI
	}
	o = dr
	p = dr
	q = 0
	r = do
	s = 868
	goto a
j:
	dz = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[74])))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[83])))
	gE = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bp, gE)
	a = m.M
	if ae == 0 {
		goto bJ
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dA {
		x = ae
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dA + 1
	x = ae
an:
	gI = m.G5
	if e == gI {
		goto bK
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if dD < 1073741824 {
		bq = e
		dF = dD
		goto ao
	}
	Q = e
ap:
	gJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gK = m.G12
	if gJ == gK {
		goto bL
	}
	af = x
	R = 0
	dK = b + 68
	dL = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	z = Fn5667(m, af, dK, dL)
	a = m.M
	if R == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	dQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	if z != 0 {
		goto bN
	}
	eM = 0
	eN = 874
	goto T
al:
	if 1073741823 < bo {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	du = 0
	aB = m.Env.PyObject_VectorcallMethod(m, gy, b+64, int32(-2147483645), du)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	gz = m.G5
	if aB != 0 {
		goto bP
	}
	o = gz
	p = e
	q = 0
	r = du
	s = 871
	goto a
bI:
	gs = m.G5
	ds = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < ds {
		goto at
	}
	gt = m.G5
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = dt
	if dt != 0 {
		goto at
	}
	gu = m.G5
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
at:
	gv = m.G5
	if bn != gv {
		f = bn
		goto j
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = gw
	goto al
bP:
	gA = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < dx {
		f = aB
		goto j
	}
	gB = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = dy
	if dy != 0 {
		f = aB
		goto j
	}
	gC = m.G5
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	f = aB
	goto j
bJ:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bQ
	}
	gF = m.G22
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, dB, gG)
	a = m.M
	if gH == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dC = Fn5683(m, bp)
	a = m.M
	if dC == 0 {
		goto U
	}
	x = dC
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dF + 1
	Q = bq
	goto ap
bK:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		Q = d
		goto ap
	}
	bq = d
	dF = dE
	goto ao
bL:
	br = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dG {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dG + 1
bR:
	dH = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	af = br
	R = bs
	dK = b + 64
	dL = 2
	goto bM
bN:
	gL = m.G5
	if z == gL {
		B = 0
		goto c
	}
	dS = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[74])))
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[85])))
	gN = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bt, gN)
	a = m.M
	if ag == 0 {
		goto bT
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		n = ag
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT + 1
	n = ag
av:
	gR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[86])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dX == 0 {
		goto bU
	}
	gT = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	S = gT
bV:
	if S != 0 {
		goto bW
	}
	dY = 0
	aO = z
	aP = dY
	aQ = e
	aR = 876
	aS = dY
	aT = n
	aU = f
	goto aW
bT:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bX
	}
	gO = m.G22
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dU, gP)
	a = m.M
	if gQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn5683(m, bt)
	a = m.M
	if dV == 0 {
		goto t
	}
	n = dV
	goto av
bU:
	gU = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	S = gU
	goto bV
bW:
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gW = m.G12
	if gV == gW {
		goto bY
	}
	T = 0
	d3 = b + 68
	d4 = -2147483646
	ah = n
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	g = Fn5667(m, ah, d3, d4)
	a = m.M
	if T == 0 {
		goto y
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto y
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d7 {
		goto aw
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	if d8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	if g == 0 {
		goto t
	}
	gX = m.G18
	if g == gX {
		goto ay
	}
	gY = m.G17
	if g == gY {
		goto ay
	}
	gZ = m.G5
	if g != gZ {
		goto b0
	}
ay:
	g0 = m.G18
	ef = base.B2i32(g == g0)
	goto W
bY:
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dZ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dZ + 1
b1:
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < d0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = d0 + 1
b2:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	T = bv
	d3 = b + 64
	d4 = 3
	ah = bu
	goto bZ
b0:
	eb = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= eb {
		ef = eb
		goto W
	}
	aD = g
	aE = 877
	goto i
bf:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		B = g
		goto c
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		B = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	B = g
	goto c
z:
	aD = B
	aE = 880
	goto i
ba:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto b3
	}
	g5 = m.G22
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, en, g6)
	a = m.M
	if g7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	eo = Fn5683(m, bx)
	a = m.M
	if eo == 0 {
		goto z
	}
	i = eo
	goto V
bb:
	hb = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	y = hb
	goto bc
bd:
	hc = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[80])))
	hd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if et == 0 {
		goto b4
	}
	he = m.T0[et].(func(*base.Module, int32, int32) int32)(m, y, es)
	a = m.M
	U = he
b5:
	if U != 0 {
		goto b6
	}
	eu = 0
	bF = i
	bG = z
	bH = eu
	bI = e
	bJ = 880
	aF = y
	bK = B
	bL = eu
	bM = f
	goto aU
b4:
	hf = m.Env.PyObject_GetAttr(m, y, es)
	a = m.M
	U = hf
	goto b5
b6:
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aA
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	hg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hh = m.G12
	if hg == hh {
		goto b7
	}
	aj = i
	V = 0
	eB = b + 64 | 4
	eC = -2147483645
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	ak = Fn5667(m, aj, eB, eC)
	a = m.M
	if V == 0 {
		goto A
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	eF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	if ak == 0 {
		goto z
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eL + 1
b9:
	as = ak
	at = ak
	au = e
	av = z
	aw = B
	goto aY
b7:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ex {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ex + 1
ca:
	ey = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ey {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ey + 1
cb:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto aE
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eA
	if eA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aE:
	aj = by
	V = bz
	eB = b + 64
	eC = 4
	goto b8
}
func Fn7293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bV, eA, a7, a8, bW, a9, bX, eB, eC, bY, eD, bZ, eE, b0 int32
	var ba, eF, au, eG, eH, eI, av, b1, b2, aw, b3, bb, bc, b4, eJ, b5 int32
	var eK, b6, C, e, b7, x, eL, bd, D, eM, b8, be, Y, eN, b9, ca int32
	var cb, eO, eP, eQ, ax, cc, cd, ce, cf, bf, cg, eR, p, q, r, eS int32
	var ch, eT, ci, eU, eV, s, ay, eW, eX, eY, cj, ck, cl, cm, cn, co int32
	var cp, eZ, e0, cq, e1, e2, bg, cr, e3, cs, e4, e5, f, E, ct, cu int32
	var bh, e6, cv, cw, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, az int32
	var cx, fi, bi, aA, cy, g, fj, cz, fk, cA, fl, fm, h, bj, fn, cB int32
	var cC, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, aB, fz, bk, aC int32
	var cD, t, fA, fB, bl, k, bm, fC, cE, cF, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, aD, fO, bn, aE, cG, y, cH, fP, fQ, cI, fR int32
	var fS, fT, aF, cJ, bo, bp, bq, cK, cL, cM, cN, cO, cP, cQ, cR, br int32
	var cS, cT, bs, cU, cV, bt, cW, cX, fU, c, cY, bu, fV, fW, fX, fY int32
	var z, cZ, c0, F, c1, c2, v, c3, fZ, f0, c4, f1, f2, f3, i, Z int32
	var f4, f5, f6, f7, c5, c6, c7, f8, c8, c9, da, l, db, dc, f9, bv int32
	var ga, ai, dd, de, gb, gc, gd, df, bw, A, bx, by, ge, gf, aa, gg int32
	var dg, gh, dh, gi, gj, ab, bz, gk, gl, aG, aH, di, dj, dk, dl, dm int32
	var aj, dn, ac, aI, do, dp, dq, dr, ds, dt, du, dv, bA, gm, gn, bB int32
	var dw, gp, gq, aJ, gr, dx, gs, dy, gt, d, bC, gu, dz, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, gE, gF, aK, gG, dA, gH, dB, gI, gJ, j int32
	var ak, bD, bE, gK, dC, dD, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, aL, gW, bF, aM, dE, u, gX, gY, aN, n, bG, gZ, dF, dG, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, aO, hb, aP, bH, dH, w int32
	var dI, hc, bI, hd, al, dJ, dK, he, hf, hg, bJ, bK, am, an, o, dL int32
	var dM, bL, hh, bM, dN, dO, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ao, ht, G, bN, dP, ad, dQ, hu, hv, dR, hw, hx, hy, hz, ap int32
	var dS, aQ, aR, aS, dT, dU, bO, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var aT, d4, bP, bQ, bR, aq, ar, as, aU, H, I, J, K, L, N, O int32
	var d5, d6, d7, P, Q, R, S, T, bS, ae, aV, aW, aX, af, bT, ag int32
	var ah, aY, d8, d9, aZ, ea, eb, a0, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, bU, a1, a2, a3, a4, en, eo, U, V, W, X, ep, eq int32
	var er, es, et, eu, B, a5, ev, ew, a6, ex, ey, at int32
	var hA int64
	_, _, _ = eI, eN, eQ
	ez = m.G0
	b = ez - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bV = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eA
	hA = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hA
	if l3 == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto i
	}
	if a7 == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 57534
	eN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aB
	}
	b9 = Y + 6718
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 1 {
		goto aD
	}
	ca = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	if l2 < 1 {
		goto aF
	}
	cb = Y + 27538
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, Y+124398, b)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	ce = m.G1
	Fn7238(m, ce+57504, 36, ce+2193)
	a = m.M
	at = 0
e:
	m.G0 = b + 112
	return at
K:
	eS = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[89])))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if ci == 0 {
		goto aH
	}
	eU = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	s = eU
aI:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	if s != 0 {
		goto aJ
	}
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = Fn7294(m, x, eX)
	a = m.M
	if eY != 0 {
		goto aK
	}
	ct = 39
aL:
	cu = 0
	d5 = ct
	d6 = cu
	d7 = cu
aM:
	Fn7297(m, x, p, q, r)
	a = m.M
	P = 0
	Q = ay
	R = d5
	S = d6
	T = d7
a:
	bS = 0
	ae = P
	aV = bS
	aW = bS
	aX = bS
	af = Q
	bT = R
	ag = S
	ah = T
L:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aY == 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d8 {
		goto k
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d9
	if d9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aZ == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
m:
	if ae == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	if ah == 0 {
		goto o
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eg {
		goto o
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eh
	if eh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if af == 0 {
		goto p
	}
	ei = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ei {
		goto p
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ej
	if ej != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if ag == 0 {
		goto q
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ek {
		goto q
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = el
	if el != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	em = m.G1
	Fn7238(m, em+57504, bT, em+2193)
	a = m.M
	bU = 0
	if s == bU {
		U = aV
		V = aW
		W = bU
		X = aX
		goto r
	}
	a1 = aV
	a2 = aW
	a3 = bU
	a4 = aX
aN:
	en = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < en {
		U = a1
		V = a2
		W = a3
		X = a4
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eo
	if eo != 0 {
		U = a1
		V = a2
		W = a3
		X = a4
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	U = a1
	V = a2
	W = a3
	X = a4
r:
	if X == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < er {
		goto t
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = es
	if es != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if V == 0 {
		B = W
		goto f
	}
	et = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < et {
		B = W
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eu
	if eu != 0 {
		B = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	B = W
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		goto u
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ew
	if ew != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 == 0 {
		at = B
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ex {
		at = B
		goto e
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ey
	if ey != 0 {
		at = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	at = B
	goto e
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cf + 1
aP:
	bf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg + 1
aQ:
	eR = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	p = bf
	q = D
	r = eR
	goto K
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(x)+92))
	bd = eL
aR:
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	if D == 0 {
		goto aS
	}
	eM = m.G5
	if D != eM {
		goto aO
	}
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if b8 != 0 {
		bd = b8
		goto aR
	}
	be = 0
	p = be
	q = be
	r = be
	goto K
H:
	switch l2 + -1 {
	case 0:
		bb = 0
		goto M
	case 1:
		goto aT
	default:
		goto aA
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto d
I:
	eB = m.G1
	eC = Fn7284(m, l3, l1+l2<<2, b+64, b+56, l2, a7, eB+57534)
	a = m.M
	if eC < 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bY != 0 {
		ba = bY
		goto aU
	}
	eD = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < bZ {
		goto aV
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = bZ + 1
aV:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	ba = b0
aU:
	if l2 != 0 {
		C = ba
		goto g
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eF != 0 {
		C = ba
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 57534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 124857
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, au+124398, b+32)
	a = m.M
	goto i
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	goto I
az:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	goto J
M:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	if bb != 0 {
		C = bb
		goto g
	}
	eJ = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < b5 {
		goto aZ
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = b5 + 1
aZ:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	C = b6
	goto g
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b3 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b3 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	bb = aw
	goto M
aB:
	b9 = Y + 7192
	goto aC
aD:
	ca = 1
	goto aE
aF:
	cb = Y + 124857
	goto aG
aH:
	eV = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	s = eV
	goto aI
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cY = 44
	if c != 0 {
		goto a1
	}
	bu = 0
	P = bu
	Q = bu
	R = cY
	S = bu
	T = 0
	goto a
a2:
	fU = m.Env.PyObject_GetItem(m, s, cq)
	a = m.M
	c = fU
	goto N
a3:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = m.G27
	if bh != e6 {
		goto a4
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv <= 1073741823 {
		goto a5
	}
	g = f
v:
	fj = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[90])))
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cA == 0 {
		goto a6
	}
	fl = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, e, cz)
	a = m.M
	h = fl
a7:
	if h != 0 {
		goto a8
	}
	d5 = E
	d6 = 0
	d7 = g
	goto aM
aK:
	bg = m.G1
	Fn7238(m, bg+57504, 39, bg+2193)
	a = m.M
	Fn7296(m, x, b+108, b+104, b+100)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[91])))
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cs == 0 {
		goto a9
	}
	e4 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, e, cr)
	a = m.M
	f = e4
ba:
	E = 42
	if f != 0 {
		goto a3
	}
	ct = E
	goto aL
aJ:
	if p == 0 {
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto w
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		goto x
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eZ = m.G16
	e0 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[92])))
	if cp == eZ {
		goto bb
	}
	e1 = m.G35
	if cp != e1 {
		goto a2
	}
bb:
	e2 = Fn7295(m, s, cq)
	a = m.M
	c = e2
	goto N
a9:
	e5 = m.Env.PyObject_GetAttr(m, e, cr)
	a = m.M
	f = e5
	goto ba
O:
	if 1073741823 < bi {
		g = aA
		goto v
	}
	cy = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		g = aA
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = aA
	goto v
a4:
	e7 = m.G26
	if bh != e7 {
		goto bc
	}
	e8 = m.G26
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+44))
	fa = m.T0[e9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	az = fa
P:
	if az != 0 {
		goto bd
	}
	cx = 0
	Fn7297(m, x, p, q, r)
	a = m.M
	P = f
	Q = ay
	R = E
	S = cx
	T = cx
	goto a
a5:
	cw = cv + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	bi = cw
	aA = f
	goto O
bc:
	fb = m.G10
	if bh == fb {
		fc = m.G10
		fd = *(*int32)(unsafe.Add(a, uint32(fc)+44))
		fe = m.T0[fd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		az = fe
		goto P
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[93])))
	fh = m.Env.PyObject_Format(m, f, fg)
	a = m.M
	az = fh
	goto P
bd:
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	bi = fi
	aA = az
	goto O
a6:
	fm = m.Env.PyObject_GetAttr(m, e, cz)
	a = m.M
	h = fm
	goto a7
a8:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = m.G27
	if bj != fn {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if cB <= 1073741823 {
		goto bf
	}
	t = h
z:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl
	k = Fn7235(m, fB, b+68, -2147483647)
	a = m.M
	if k != 0 {
		goto bg
	}
	Fn7297(m, x, p, q, r)
	a = m.M
	P = bl
	Q = t
	R = E
	S = 0
	T = g
	goto a
Q:
	if 1073741823 < bk {
		t = aC
		goto z
	}
	cD = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		t = aC
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = aC
	goto z
be:
	fo = m.G26
	if bj != fo {
		goto bh
	}
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
	fr = m.T0[fq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aB = fr
R:
	if aB != 0 {
		goto bi
	}
	Fn7297(m, x, p, q, r)
	a = m.M
	P = h
	Q = ay
	R = E
	S = 0
	T = g
	goto a
bf:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cC
	bk = cC
	aC = h
	goto Q
bh:
	fs = m.G10
	if bj == fs {
		ft = m.G10
		fu = *(*int32)(unsafe.Add(a, uint32(ft)+44))
		fv = m.T0[fu].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aB = fv
		goto R
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[93])))
	fy = m.Env.PyObject_Format(m, h, fx)
	a = m.M
	aB = fy
	goto R
bi:
	fz = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = fz
	aC = aB
	goto Q
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fC = m.G27
	if bm != fC {
		goto bj
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if cE <= 1073741823 {
		goto bk
	}
	y = k
A:
	cH = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	fR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aF = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bo = 25
	bp = 31
	bq = 7
	cK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cL = Fn7286(m, b+64, 5, fR+fS+fT+aF, cJ<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cJ)>>(uint(aF)%32))&bq|(cI<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cI)>>(uint(aF)%32))&bq)|(cK<<(uint(bo)%32)>>(uint(bp)%32)+int32(uint32(cK)>>(uint(aF)%32))&bq))
	a = m.M
	if cL != 0 {
		goto bl
	}
	Fn7297(m, x, p, q, r)
	a = m.M
	P = bl
	Q = t
	R = E
	S = y
	T = g
	goto a
S:
	if 1073741823 < bn {
		y = aE
		goto A
	}
	cG = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		y = aE
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	y = aE
	goto A
bj:
	fD = m.G26
	if bm != fD {
		goto bm
	}
	fE = m.G26
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+44))
	fG = m.T0[fF].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aD = fG
T:
	if aD != 0 {
		goto bn
	}
	Fn7297(m, x, p, q, r)
	a = m.M
	P = k
	Q = t
	R = E
	S = 0
	T = g
	goto a
bk:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	bn = cF
	aE = k
	goto S
bm:
	fH = m.G10
	if bm == fH {
		fI = m.G10
		fJ = *(*int32)(unsafe.Add(a, uint32(fI)+44))
		fK = m.T0[fJ].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aD = fK
		goto T
	}
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[93])))
	fN = m.Env.PyObject_Format(m, k, fM)
	a = m.M
	aD = fN
	goto T
bn:
	fO = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = fO
	aE = aD
	goto S
bl:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cU {
		goto Y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = cV
	if cV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cW = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cW {
		goto Z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = cX
	if cX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Z:
	Fn7297(m, x, p, q, r)
	a = m.M
	B = cL
	goto f
a1:
	fV = m.G18
	if c == fV {
		goto aa
	}
	fW = m.G17
	if c == fW {
		goto aa
	}
	fX = m.G5
	if c != fX {
		goto bo
	}
aa:
	fY = m.G18
	c0 = base.B2i32(c == fY)
bp:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if c0 != 0 {
		goto bq
	}
	if 1073741823 < F {
		goto ab
	}
	c1 = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c2 <= 1073741823 {
		goto br
	}
	v = e
ac:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fZ = m.G16
	f0 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[97])))
	if c3 == fZ {
		goto bs
	}
	f1 = m.G35
	if c3 != f1 {
		goto bt
	}
bs:
	f2 = Fn7295(m, s, c4)
	a = m.M
	i = f2
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	if i != 0 {
		goto bv
	}
	Z = 0
	H = Z
	I = Z
	J = Z
	K = Z
	L = 45
	N = Z
	O = Z
b:
	ae = H
	aV = I
	aW = J
	aX = v
	af = K
	bT = L
	ag = N
	ah = O
	goto L
bo:
	z = 0
	cZ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cZ < z {
		ae = z
		aV = z
		aW = z
		aX = z
		af = z
		bT = cY
		ag = z
		ah = z
		goto L
	}
	c0 = cZ
	goto bp
bq:
	if F < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	v = c
	goto ac
br:
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	v = e
	goto ac
bw:
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	if F == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto B
bt:
	f3 = m.Env.PyObject_GetItem(m, s, c4)
	a = m.M
	i = f3
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	f4 = m.G18
	if i == f4 {
		goto ad
	}
	f5 = m.G17
	if i == f5 {
		goto ad
	}
	f6 = m.G5
	if i != f6 {
		goto bx
	}
ad:
	f7 = m.G18
	c7 = base.B2i32(i == f7)
by:
	f8 = m.G5
	if C == f8 {
		l = i
		goto ae
	}
	if c7 != 0 {
		l = i
		goto ae
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c8 + 1
bz:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto af
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	l = C
ae:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = db
	dc = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[98])))
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[99])))
	ga = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bv, ga)
	a = m.M
	if ai == db {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dd {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dd + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	A = ai
bC:
	bx = 50
	by = 0
	ge = m.G5
	gf = m.G27
	aa = m.Env.PyNumber_Or(m, gf, ge)
	a = m.M
	if aa == by {
		aq = l
		ar = bx
		as = by
		goto c
	}
	gg = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[91])))
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if dh == 0 {
		goto bD
	}
	gi = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, v, dg)
	a = m.M
	ab = gi
bE:
	if ab != 0 {
		goto bF
	}
	bz = 0
	H = aa
	I = l
	J = bz
	K = bz
	L = bx
	N = bz
	O = by
	goto b
c:
	aU = 0
	H = aU
	I = aq
	J = aU
	K = aU
	L = ar
	N = aU
	O = as
	goto b
bx:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto by
	}
	aq = i
	ar = 46
	as = c5
	goto c
bA:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ag
	}
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, de, gc)
	a = m.M
	if gd != 0 {
		goto bG
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = df
	aq = l
	ar = 50
	as = df
	goto c
ag:
	bw = Fn7240(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	if bw != 0 {
		A = bw
		goto bC
	}
	aq = l
	ar = 50
	as = 0
	goto c
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bD:
	gj = m.Env.PyObject_GetAttr(m, v, dg)
	a = m.M
	ab = gj
	goto bE
bF:
	gk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gl = m.G12
	if gk == gl {
		goto bH
	}
	dm = -2147483646
	aj = A
	dn = b + 68
	ac = 0
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aI = Fn7235(m, aj, dn, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	if ac == 0 {
		goto C
	}
	do = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < do {
		goto C
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dp
	if dp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	ds = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < du {
		goto aj
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dv
	if dv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if aI == bA {
		aq = l
		ar = bx
		as = bA
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gm = m.G5
	if aI != gm {
		d = aI
		goto D
	}
	gn = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[100])))
	dw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dw {
		aJ = bB
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw + 1
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[100])))
	aJ = gq
bJ:
	gr = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < dx {
		d = aJ
		goto D
	}
	gs = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = dy
	if dy != 0 {
		d = aJ
		goto D
	}
	gt = m.G5
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	d = aJ
D:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gu = m.G27
	if bC != gu {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
bM:
	gG = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[90])))
	gH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dB == 0 {
		goto bN
	}
	gI = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, v, dA)
	a = m.M
	j = gI
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	ak = 54
	bD = 0
	if j == bD {
		bP = ak
		bQ = bD
		goto E
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gK = m.G27
	if bE != gK {
		goto bP
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if dC <= 1073741823 {
		goto bQ
	}
	u = j
F:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	n = Fn7235(m, gY, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == aN {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gZ = m.G27
	if bG != gZ {
		goto bR
	}
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if dF <= 1073741823 {
		goto bS
	}
	w = n
G:
	dI = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[98])))
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[101])))
	hd = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bI, hd)
	a = m.M
	if al == 0 {
		goto bT
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	am = al
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	o = Fn7235(m, am, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	if o == an {
		aT = an
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		goto al
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dM
	if dM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	bL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hh = m.G27
	if bL != hh {
		goto bW
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		dO = bM
		goto bX
	}
	dN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dN
	dO = dN
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	G = o
	bN = dO
bY:
	if 1073741823 < bN {
		goto am
	}
	dP = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	dQ = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hv
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	hw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ap = 2
	dS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aQ = 25
	aR = 31
	aS = 7
	dT = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bO = Fn7286(m, b+64, 6, hw+hx+hy+hz+ap, dS<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dS)>>(uint(ap)%32))&aS|(dR<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dR)>>(uint(ap)%32))&aS)|(dT<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dT)>>(uint(ap)%32))&aS)|(dU<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(dU)>>(uint(ap)%32))&aS))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	if bO == 0 {
		aT = an
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dX {
		goto ao
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d3
	a1 = l
	a2 = d
	a3 = bO
	a4 = v
	goto aN
bH:
	aG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < di {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = di + 1
bZ:
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dj {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dj + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dk {
		goto ar
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dl
	if dl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	dm = 3
	aj = aH
	dn = b + 64
	ac = aG
	goto bI
E:
	bR = 0
	H = bR
	I = l
	J = d
	K = bR
	L = bP
	N = bR
	O = bQ
	goto b
bK:
	gv = m.G26
	if bC != gv {
		goto b1
	}
	gw = m.G26
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aK = gy
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	if aK != 0 {
		goto bM
	}
	bP = 54
	bQ = 0
	goto E
b1:
	gz = m.G10
	if bC == gz {
		gA = m.G10
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aK = gC
		goto as
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[93])))
	gF = m.Env.PyObject_Format(m, d, gE)
	a = m.M
	aK = gF
	goto as
bN:
	gJ = m.Env.PyObject_GetAttr(m, v, dA)
	a = m.M
	j = gJ
	goto bO
at:
	if 1073741823 < bF {
		u = aM
		goto F
	}
	dE = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dE
	if dE != 0 {
		u = aM
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = aM
	goto F
bP:
	gL = m.G26
	if bE != gL {
		goto b2
	}
	gM = m.G26
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+44))
	gO = m.T0[gN].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aL = gO
au:
	if aL == 0 {
		bP = ak
		bQ = bD
		goto E
	}
	gW = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = gW
	aM = aL
	goto at
bQ:
	dD = dC + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	bF = dD
	aM = j
	goto at
b2:
	gP = m.G10
	if bE == gP {
		gQ = m.G10
		gR = *(*int32)(unsafe.Add(a, uint32(gQ)+44))
		gS = m.T0[gR].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		aL = gS
		goto au
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[93])))
	gV = m.Env.PyObject_Format(m, j, gU)
	a = m.M
	aL = gV
	goto au
ak:
	d4 = 0
	H = d4
	I = l
	J = d
	K = d4
	L = ak
	N = u
	O = aN
	goto b
av:
	if 1073741823 < bH {
		w = aP
		goto G
	}
	dH = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		w = aP
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	w = aP
	goto G
bR:
	g0 = m.G26
	if bG != g0 {
		goto b3
	}
	g1 = m.G26
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+44))
	g3 = m.T0[g2].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aO = g3
aw:
	if aO == 0 {
		goto ak
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = aO
	bH = hb
	goto av
bS:
	dG = dF + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	aP = n
	bH = dG
	goto av
b3:
	g4 = m.G10
	if bG == g4 {
		g5 = m.G10
		g6 = *(*int32)(unsafe.Add(a, uint32(g5)+44))
		g7 = m.T0[g6].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aO = g7
		goto aw
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[93])))
	ha = m.Env.PyObject_Format(m, n, g9)
	a = m.M
	aO = ha
	goto aw
h:
	H = w
	I = l
	J = d
	K = 0
	L = ak
	N = u
	O = aT
	goto b
bT:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto ax
	}
	he = m.G22
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dK, hf)
	a = m.M
	if hg != 0 {
		goto b4
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	H = w
	I = l
	J = d
	K = bJ
	L = ak
	N = u
	O = bJ
	goto b
ax:
	bK = Fn7240(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	if bK == 0 {
		aT = aN
		goto h
	}
	am = bK
	goto bV
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
bW:
	hi = m.G26
	if bL != hi {
		goto b5
	}
	hj = m.G26
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ao = hl
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao == 0 {
		aT = an
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(o)))
	G = ao
	bN = ht
	goto bY
b5:
	hm = m.G10
	if bL == hm {
		hn = m.G10
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		ao = hp
		goto ay
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[93])))
	hs = m.Env.PyObject_Format(m, o, hr)
	a = m.M
	ao = hs
	goto ay
}
func Fn8655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, fB, b, b2, aT, b3, bm, b4, bn, b5, bo, b6, fC, fD, bp, b7 int32
	var bq, b8, br, b9, aU, fE, fF, fG, fH, fI, ca, cb, bs, bt, fJ, bu int32
	var bv, S, T, fK, fL, fM, fN, cc, e, cd, fO, f, fP, fQ, ao, ap int32
	var ce, cf, bw, bx, cg, ch, r, A, aV, aW, U, ci, cj, ck, cl, fR int32
	var cm, fS, cn, fT, fU, B, co, cp, fV, by, fW, aq, cq, cr, fX, fY int32
	var fZ, cs, V, ct, cu, cv, cw, cx, cy, cz, cA, f0, cB, f1, cC, f2 int32
	var f3, W, cD, f4, f5, cE, cF, cG, cH, cI, cJ, cK, d, cL, f6, bz int32
	var f7, ar, cM, cN, f8, f9, ga, cO, h, gb, cP, gc, cQ, gd, ge, C int32
	var bA, gf, gg, bB, bC, cR, cS, cT, cU, D, X, cV, cW, bD, gh, gi int32
	var E, cX, c, cY, cZ, c0, c1, c2, c3, c4, c5, bE, c6, c7, c8, bF int32
	var gj, gk, gl, gm, c9, da, db, dc, gn, aX, gp, j, dd, de, gq, gr int32
	var gs, df, g, dg, gt, bG, gu, as, dh, di, gv, gw, gx, dj, k, gy int32
	var dk, gz, dl, gA, gB, F, dm, dn, do, gC, dp, gD, dq, gE, gF, Y int32
	var bH, gG, gH, bI, bJ, dr, ds, dt, du, at, Z, dv, dw, G, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, gI, bK, gJ, au, dG, dH, gK, gL, gM int32
	var dI, dJ, dK, gN, gO, gP, dL, i, dM, gQ, bL, gR, av, dN, dO, gS int32
	var gT, gU, dP, l, gV, dQ, gW, dR, gX, gY, H, dS, dT, dU, gZ, dV int32
	var g0, dW, g1, g2, aa, dX, g3, g4, bM, bN, dY, dZ, d0, d1, aw, ab int32
	var d2, d3, I, d4, d5, d6, d7, d8, d9, ea, eb, ec, g5, bO, g6, ax int32
	var ed, ee, g7, g8, g9, ef, n, ha, eg, hb, eh, hc, hd, o, ei, ej int32
	var he, hf, bP, bQ, ek, el, em, en, J, eo, ep, ac, hg, K, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, p, hh, eE, hi int32
	var eF, hj, hk, q, eG, eH, eI, hl, hm, bR, bS, eJ, eK, eL, eM, ad int32
	var L, eN, eO, hn, N, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, bT, bU, bV, bW, bX, bY, bZ, aY, aZ, a0, a1, a2, a3, a4, e1 int32
	var e2, ae, af, ag, ah, ai, aj, ay, az, aA, ak, al, am, an, e3, e4 int32
	var e5, e6, e7, e8, b0, s, t, u, v, w, x, y, e9, fa, aB, aC int32
	var aD, aE, aF, aG, a5, a6, a7, a8, a9, ba, fb, fc, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, fd, fe, bb, bc, bd, be, ff, O, P, Q int32
	var R, fg, fh, fi, fj, fk, fl, fm, fn, z, bf, fo, fp, bg, fq, fr int32
	var bh, fs, ft, aR, bi, ho, hp, hq, bj, fu, fv, bk, fw, fx, bl, fy int32
	var fz, fA, aS int32
	var hr, hs int64
	_, _ = fG, hq
	b1 = 0
	fB = m.G0
	b = fB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b2 = m.G1
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hs
	if l3 == b1 {
		goto G
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto d
	}
	if aT == 0 {
		goto G
	}
	b3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 27538
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+124398, b)
	a = m.M
e:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bk == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bl == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	fA = m.G1
	Fn8545(m, fA+108186, 127, fA+1635)
	a = m.M
	aS = 0
f:
	m.G0 = b + 96
	return aS
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj == 0 {
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fu {
		goto e
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fv
	if fv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 27538
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+124398, b+32)
	a = m.M
	goto d
aF:
	aR = T + 2
	goto b
aG:
	aR = T + 3
	goto b
aH:
	aR = l2 + bt
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aI:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = m.G12
	if fP == fQ {
		goto aJ
	}
	r = 0
	A = e
	aV = b + 84
	aW = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	U = Fn8538(m, A, aV, aW)
	a = m.M
	if r == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if U == 0 {
		goto aK
	}
	fR = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[104])))
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cn == 0 {
		goto aL
	}
	fT = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, f, cm)
	a = m.M
	B = fT
aM:
	if B != 0 {
		goto aN
	}
	co = 0
	ay = 131
	az = co
	aA = co
h:
	ak = ay
	al = az
	am = 0
	an = aA
c:
	e3 = m.G1
	Fn8545(m, e3+108186, ak, e3+1635)
	a = m.M
	O = al
	P = am
	Q = 0
	R = an
r:
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fg {
		goto K
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	if R == 0 {
		goto s
	}
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto s
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto t
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if P == 0 {
		z = Q
		goto i
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		z = Q
		goto i
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		z = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = Q
i:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bf == 0 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fo {
		goto u
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fp
	if fp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
u:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto v
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fq {
		goto v
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fr
	if fr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bh == 0 {
		aS = z
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fs {
		aS = z
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ft
	if ft != 0 {
		aS = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aS = z
	goto f
L:
	ca = 3
	cb = l2 & ca
	if cb == ca {
		bv = l2
		goto aO
	}
	bs = b + 64 + l2<<2
	bt = 0
aP:
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fJ == 0 {
		goto aH
	}
	bu = bt + 1
	if cb^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aP
	}
	bv = l2 + bu
aO:
	if uint32(l2) < 3 {
		goto g
	}
	S = b + 64 + bv<<2
	T = bv
aQ:
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if fK == 0 {
		aR = T
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if fL != 0 {
		goto aR
	}
	aR = T + 1
	goto b
aC:
	fH = m.G1
	fI = Fn8649(m, l3, b3, b+80, b+64, l2, aT, fH+109564)
	a = m.M
	if fI < 0 {
		goto d
	}
	goto L
G:
	if l2 != 3 {
		goto aE
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b7 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b7 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b9 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	goto g
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	fC = m.G1
	fD = Fn8649(m, l3, b3, b+80, b+64, l2, aT, fC+109564)
	a = m.M
	if fD < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto L
I:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	goto H
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	goto I
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if fM == 0 {
		goto aF
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if fN == 0 {
		goto aG
	}
	cc = T + 4
	if cc != 3 {
		S = S + 16
		T = cc
		goto aQ
	}
	goto g
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cf {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cf + 1
aZ:
	bw = 2
	bx = b + 80
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		r = ap
		A = ao
		aV = bx
		aW = bw
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ap
	A = ao
	aV = bx
	aW = bw
	goto p
j:
	ff = m.G1
	Fn8545(m, ff+108186, be, ff+1635)
	a = m.M
	O = bb
	P = bc
	Q = 0
	R = bd
	goto r
w:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fd {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fe
	if fe != 0 {
		bb = aN
		bc = aO
		bd = aP
		be = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	bb = aN
	bc = aO
	bd = aP
	be = aQ
	goto j
k:
	if aH == 0 {
		bb = aI
		bc = aJ
		bd = aK
		be = aL
		goto j
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	goto w
M:
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fb {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fc
	if fc != 0 {
		aH = a5
		aI = a7
		aJ = a8
		aK = a9
		aL = ba
		goto k
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aH = a5
	aI = a7
	aJ = a8
	aK = a9
	aL = ba
	goto k
l:
	if aC == 0 {
		aH = aB
		aI = aD
		aJ = aE
		aK = aF
		aL = aG
		goto k
	}
	a5 = aB
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
	goto M
a:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		aB = t
		aC = u
		aD = v
		aE = w
		aF = x
		aG = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aB = t
	aC = u
	aD = v
	aE = w
	aF = x
	aG = y
	goto l
N:
	b0 = 0
	s = e5
	t = e6
	u = e7
	v = b0
	w = b0
	x = b0
	y = e8
	goto a
O:
	e4 = 0
	e5 = B
	e6 = e4
	e7 = e4
	e8 = 131
	goto N
x:
	cL = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[105])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[106])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f6, bz, f7)
	a = m.M
	if ar == 0 {
		goto a0
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		h = ar
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
	h = ar
P:
	gb = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[107])))
	gc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cQ == 0 {
		goto a1
	}
	gd = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, f, cP)
	a = m.M
	C = gd
a2:
	if C != 0 {
		goto a3
	}
	bA = 0
	a5 = bA
	a6 = h
	a7 = bA
	a8 = bA
	a9 = d
	ba = 135
	goto M
aK:
	cK = m.G1
	Fn8545(m, cK+108186, 128, cK+1635)
	a = m.M
	z = 0
	goto i
aL:
	fU = m.Env.PyObject_GetAttr(m, f, cm)
	a = m.M
	B = fU
	goto aM
aN:
	cp = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[105])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[108])))
	fW = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fV, by, fW)
	a = m.M
	if aq == 0 {
		goto a4
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cq {
		V = aq
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq + 1
	V = aq
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	cv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cv {
		goto S
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cw
	if cw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if B != V {
		goto a5
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		d = cx
		goto x
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	d = cz
	goto x
a4:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a6
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cs = Fn8548(m, by)
	a = m.M
	if cs == 0 {
		goto O
	}
	V = cs
	goto Q
a5:
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cA + 1
a7:
	f0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[104])))
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cC == 0 {
		goto a8
	}
	f2 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, f, cB)
	a = m.M
	W = f2
a9:
	if W != 0 {
		goto ba
	}
	cD = 0
	e5 = e
	e6 = cD
	e7 = cD
	e8 = 132
	goto N
a8:
	f3 = m.Env.PyObject_GetAttr(m, f, cB)
	a = m.M
	W = f3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	cE = m.Env.PyObject_VectorcallMethod(m, f5, b+80, int32(-2147483646), int32(0))
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto T
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	cH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cH {
		goto U
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	if cE != 0 {
		d = cE
		goto x
	}
	cJ = 0
	ay = 132
	az = cJ
	aA = cJ
	goto h
V:
	ay = 135
	az = 0
	aA = d
	goto h
a0:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto bb
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cN, f9)
	a = m.M
	if ga == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cO = Fn8548(m, bz)
	a = m.M
	if cO == 0 {
		goto V
	}
	h = cO
	goto P
a1:
	ge = m.Env.PyObject_GetAttr(m, f, cP)
	a = m.M
	C = ge
	goto a2
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G12
	if gf == gg {
		goto bc
	}
	D = 0
	X = h
	cV = b + 80 | 4
	cW = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bD = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[112])))
	if E == 0 {
		c6 = C
		c7 = D
		c8 = X
		goto be
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bf:
	c = m.Env.PyObject_Vectorcall(m, X, cV, cW, E)
	a = m.M
	if D == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cY {
		goto y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cZ
	if cZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c2 {
		goto X
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c3
	if c3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Y:
	if c != 0 {
		goto bg
	}
	bE = 0
	c6 = bE
	c7 = bE
	c8 = bE
be:
	bF = 0
	bT = c6
	bU = c7
	bV = bF
	bW = c8
	bX = bF
	bY = bF
	bZ = 135
bh:
	if bU == 0 {
		ae = bT
		af = bV
		ag = bW
		ah = bX
		ai = bY
		aj = bZ
		goto m
	}
	aY = bT
	aZ = bU
	a0 = bV
	a1 = bW
	a2 = bX
	a3 = bY
	a4 = bZ
bi:
	e1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e1 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e2
	if e2 != 0 {
		ae = aY
		af = a0
		ag = a1
		ah = a2
		ai = a3
		aj = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ae = aY
	af = a0
	ag = a1
	ah = a2
	ai = a3
	aj = a4
m:
	if ae == 0 {
		aB = af
		aC = ag
		aD = ah
		aE = ai
		aF = d
		aG = aj
		goto l
	}
	s = ae
	t = af
	u = ag
	v = ah
	w = ai
	x = d
	y = aj
	goto a
bc:
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cR + 1
bj:
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
bk:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	D = bC
	X = bB
	cV = b + 80
	cW = 2
	goto bd
z:
	ay = 137
	az = c
	aA = d
	goto h
aa:
	aM = g
	aN = c
	aO = 0
	aP = d
	aQ = 137
	goto w
bg:
	gj = m.G18
	if c == gj {
		goto ab
	}
	gk = m.G17
	if c == gk {
		goto ab
	}
	gl = m.G5
	if c != gl {
		goto bl
	}
ab:
	gm = m.G18
	db = base.B2i32(c == gm)
bm:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[105])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[113])))
	gp = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gn, aX, gp)
	a = m.M
	if db == 0 {
		goto bn
	}
	if j == 0 {
		goto bo
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		g = j
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dd + 1
	g = j
ac:
	dg = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[105])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[114])))
	gu = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bG, gu)
	a = m.M
	if as == 0 {
		goto bp
	}
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dh {
		k = as
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dh + 1
	k = as
ad:
	gy = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[115])))
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dl == 0 {
		goto bq
	}
	gA = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, k, dk)
	a = m.M
	F = gA
br:
	if F != 0 {
		goto bs
	}
	dm = 0
	s = k
	t = g
	u = dm
	v = c
	w = dm
	x = d
	y = 137
	goto a
bl:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bm
	}
	ak = 136
	al = c
	am = c9
	an = d
	goto c
A:
	hh = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[116])))
	hi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if eF == 0 {
		goto bt
	}
	hj = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, p, eE)
	a = m.M
	q = hj
bu:
	if q != 0 {
		goto bv
	}
	eG = 0
	s = p
	t = eG
	u = eG
	v = c
	w = G
	x = d
	y = 138
	goto a
bn:
	if j == 0 {
		goto bw
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dJ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ + 1
bx:
	i = j
by:
	dM = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[105])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[114])))
	gR = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bL, gR)
	a = m.M
	if av == 0 {
		goto bz
	}
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dN {
		l = av
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dN + 1
	l = av
ae:
	gV = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[117])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dR == 0 {
		goto bA
	}
	gX = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l, dQ)
	a = m.M
	H = gX
bB:
	dS = 144
	if H == 0 {
		eB = l
		eC = dS
		goto af
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	gZ = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[107])))
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dW == 0 {
		goto bC
	}
	g1 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, f, dV)
	a = m.M
	aa = g1
bD:
	if aa != 0 {
		goto bE
	}
	dX = 0
	s = i
	t = dX
	u = H
	v = c
	w = dX
	x = d
	y = dS
	goto a
bo:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bF
	}
	gq = m.G22
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	df = Fn8548(m, aX)
	a = m.M
	if df == 0 {
		goto z
	}
	g = df
	goto ac
bp:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bG
	}
	gv = m.G22
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, di, gw)
	a = m.M
	if gx == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dj = Fn8548(m, bG)
	a = m.M
	if dj == 0 {
		goto aa
	}
	k = dj
	goto ad
bq:
	gB = m.Env.PyObject_GetAttr(m, k, dk)
	a = m.M
	F = gB
	goto br
bs:
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto ah
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	gC = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[107])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dq == 0 {
		goto bH
	}
	gE = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, f, dp)
	a = m.M
	Y = gE
bI:
	if Y != 0 {
		goto bJ
	}
	bH = 0
	aY = bH
	aZ = F
	a0 = g
	a1 = bH
	a2 = c
	a3 = bH
	a4 = 137
	goto bi
bH:
	gF = m.Env.PyObject_GetAttr(m, f, dp)
	a = m.M
	Y = gF
	goto bI
bJ:
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G12
	if gG == gH {
		goto bK
	}
	at = g
	Z = 0
	dv = b + 84
	dw = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	G = Fn8538(m, at, dv, dw)
	a = m.M
	if Z == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dx {
		goto B
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy
	if dy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	dz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aj:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	if G == 0 {
		goto z
	}
	dF = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[105])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[114])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bK, gJ)
	a = m.M
	if au == 0 {
		goto bM
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		p = au
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dG + 1
	p = au
	goto A
bK:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dr + 1
bN:
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ds {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ds + 1
bO:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	at = bI
	Z = bJ
	dv = b + 80
	dw = 3
	goto bL
bM:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto am
	}
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, dH, gL)
	a = m.M
	if gM != 0 {
		goto bP
	}
	ak = 138
	al = c
	am = G
	an = d
	goto c
am:
	dI = Fn8548(m, bK)
	a = m.M
	if dI != 0 {
		p = dI
		goto A
	}
	ak = 138
	al = c
	am = G
	an = d
	goto c
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
C:
	ay = 144
	az = c
	aA = d
	goto h
bw:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bQ
	}
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dK, gO)
	a = m.M
	if gP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dL = Fn8548(m, aX)
	a = m.M
	if dL == 0 {
		goto C
	}
	i = dL
	goto by
af:
	eD = 0
	s = i
	t = eB
	u = eD
	v = c
	w = eD
	x = d
	y = eC
	goto a
an:
	eB = 0
	eC = 144
	goto af
bz:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bR
	}
	gS = m.G22
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dO, gT)
	a = m.M
	if gU == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dP = Fn8548(m, bL)
	a = m.M
	if dP == 0 {
		goto an
	}
	l = dP
	goto ae
bA:
	gY = m.Env.PyObject_GetAttr(m, l, dQ)
	a = m.M
	H = gY
	goto bB
bC:
	g2 = m.Env.PyObject_GetAttr(m, f, dV)
	a = m.M
	aa = g2
	goto bD
bE:
	g3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g4 = m.G12
	if g3 == g4 {
		goto bS
	}
	aw = i
	ab = 0
	d2 = b + 84
	d3 = -2147483646
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	I = Fn8538(m, aw, d2, d3)
	a = m.M
	if ab == 0 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto ao
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d8 {
		goto ap
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d9
	if d9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ea {
		goto aq
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eb
	if eb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	if I == 0 {
		goto C
	}
	ec = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[105])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[114])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if ax == 0 {
		goto bU
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ed {
		n = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ed + 1
	n = ax
ar:
	ha = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[118])))
	hb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hb)+72))
	if eh == 0 {
		goto bV
	}
	hc = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, n, eg)
	a = m.M
	o = hc
bW:
	if o != 0 {
		goto bX
	}
	aM = n
	aN = c
	aO = I
	aP = d
	aQ = 145
	goto w
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dY + 1
bY:
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dZ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dZ + 1
bZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto as
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
as:
	aw = bM
	ab = bN
	d2 = b + 80
	d3 = 3
	goto bT
bU:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto at
	}
	g7 = m.G22
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, ee, g8)
	a = m.M
	if g9 != 0 {
		goto b0
	}
	ak = 145
	al = c
	am = I
	an = d
	goto c
at:
	ef = Fn8548(m, bO)
	a = m.M
	if ef != 0 {
		n = ef
		goto ar
	}
	ak = 145
	al = c
	am = I
	an = d
	goto c
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bV:
	hd = m.Env.PyObject_GetAttr(m, n, eg)
	a = m.M
	o = hd
	goto bW
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ei {
		goto au
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	if ej != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	he = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hf = m.G12
	if he == hf {
		goto b1
	}
	J = 0
	eo = b + 80 | 4
	ep = -2147483647
	ac = o
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	hg = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[119])))
	if K == 0 {
		ez = J
		eA = ac
		goto b3
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eq + 1
b4:
	er = m.Env.PyObject_Vectorcall(m, ac, eo, ep, K)
	a = m.M
	if J == 0 {
		goto E
	}
	es = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < es {
		goto E
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = et
	if et != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto av
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	ew = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ew {
		goto aw
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ex
	if ex != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aw:
	if er != 0 {
		O = c
		P = I
		Q = er
		R = d
		goto r
	}
	ey = 0
	ez = ey
	eA = ey
b3:
	ae = ez
	af = 0
	ag = eA
	ah = c
	ai = I
	aj = 145
	goto m
b1:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ek + 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = el + 1
b6:
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		goto ax
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	J = bQ
	eo = b + 80
	ep = 2
	ac = bP
	goto b2
bt:
	hk = m.Env.PyObject_GetAttr(m, p, eE)
	a = m.M
	q = hk
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G12
	if hl == hm {
		goto b7
	}
	ad = q
	L = 0
	eN = b + 80 | 4
	eO = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hn = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[119])))
	if N == 0 {
		eY = ad
		eZ = L
		goto b9
	}
	eP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eP {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eP + 1
ca:
	eQ = m.Env.PyObject_Vectorcall(m, ad, eN, eO, N)
	a = m.M
	if L == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto az
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto aA
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if eQ != 0 {
		O = c
		P = G
		Q = eQ
		R = d
		goto r
	}
	eX = 0
	eY = eX
	eZ = eX
b9:
	e0 = 0
	bT = e0
	bU = eY
	bV = eZ
	bW = e0
	bX = c
	bY = G
	bZ = 138
	goto bh
b7:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eJ {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eJ + 1
cb:
	eK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eK {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK + 1
cc:
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto aB
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	ad = bR
	L = bS
	eN = b + 80
	eO = 2
	goto b8
}
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, aj, b4, J, ak, T, al, U, am, b5, b6, V, an, W, ao int32
	var K, b7, b8, b9, ca, cb, ap, X, Y, aq, cc, ar, as, Z, q, r int32
	var cd, ce, cf, cg, at, c, au, s, av, ch, ci, t, aw, ax, ay, az int32
	var cj, ck, aA, p, aB, aC, aD, aE, cl, cm, aF, aa, aG, aH, cn, co int32
	var aI, cp, aJ, cq, cr, h, cs, aK, ct, aL, cu, aM, cv, cw, i, aN int32
	var aO, cx, aP, cy, aQ, cz, cA, j, cB, aR, aS, cC, aT, cD, aU, cE int32
	var cF, aV, cG, cH, cI, cJ, aW, aX, L, aY, aZ, cK, a0, cL, a1, cM int32
	var e, cN, a2, cO, a3, cP, cQ, d, cR, w, cS, cT, ab, cU, cV, cW int32
	var a4, k, cX, cY, cZ, c0, c1, ac, a5, a6, c2, x, a7, a8, c3, a9 int32
	var c4, ad, c5, y, ba, bb, c6, c7, c8, bc, l, c9, da, ae, af, bd int32
	var be, bf, bg, z, bh, u, bi, bj, bk, bl, bm, bn, db, ag, dc, A int32
	var bo, bp, dd, de, df, bq, n, dg, dh, ah, ai, br, bs, bt, bu, B int32
	var bv, v, bw, bx, by, bz, bA, bB, bC, bD, C, D, E, bE, bF, N int32
	var bG, di, bH, bI, bJ, bK, bL, bM, f, g, bN, F, G, bO, bP, bQ int32
	var bR, bS, bT, o, O, bU, bV, P, bW, bX, H, Q, dj, dk, dl, R int32
	var bY, bZ, S, b0, b1, b2, I int32
	var dm int64
	_, _ = b9, dl
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto t
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto u
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 46972
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, K+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	b2 = m.G1
	Fn8736(m, b2+46932, 782, b2+3760)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 46972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, Q+124398, b+32)
	a = m.M
	goto c
S:
	H = q + 2
	goto b
T:
	H = q + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
U:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, ci, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if t == 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, ck, b+64, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if p != 0 {
		goto X
	}
	f = aA
	g = 807
a:
	bN = m.G1
	Fn8736(m, bN+46932, g, bN+3760)
	a = m.M
	F = f
	G = 0
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto x
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if p == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if F == 0 {
		o = G
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		o = G
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		o = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = G
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		I = o
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		I = o
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		I = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = o
	goto e
y:
	ap = (2 - l2) & 3
	if ap == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 56 + l2<<2
	aq = ap
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cc == 0 {
		H = X
		goto b
	}
	ar = X + 1
	as = aq + -1
	if as != 0 {
		X = ar
		Y = Y + 4
		aq = as
		goto aa
	}
	Z = ar
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = Z
	r = b + 56 + Z<<2
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if cd == 0 {
		H = q
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ce != 0 {
		goto ac
	}
	H = q + 1
	goto b
P:
	ca = m.G1
	cb = Fn8873(m, l3, ak, b+64, b+56, l2, J, ca+46972)
	a = m.M
	if cb < 0 {
		goto c
	}
	goto y
t:
	if l2 != 2 {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b5 = m.G1
	b6 = Fn8873(m, l3, ak, b+64, b+56, l2, J, b5+46972)
	a = m.M
	if b6 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto u
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cf == 0 {
		goto S
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cg == 0 {
		goto T
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto ab
	}
	goto f
z:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	f = bK
	g = bM
	goto a
A:
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	di = m.G5
	if 1073741823 < bG {
		f = di
		g = aK
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	bI = m.G5
	bJ = 810
	if bH != 0 {
		f = bI
		g = bJ
		goto a
	}
	bK = bI
	bL = N
	bM = bJ
	goto z
o:
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bE {
		f = C
		g = E
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bF
	if bF != 0 {
		f = C
		g = E
		goto a
	}
	bK = C
	bL = D
	bM = E
	goto z
h:
	N = j
	goto A
p:
	f = e
	g = 812
	goto a
q:
	f = e
	g = 814
	goto a
V:
	bD = m.G1
	Fn8736(m, bD+46932, 806, bD+3760)
	a = m.M
	o = 0
	goto g
X:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ah:
	aE = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	aa = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483646), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if aa == 0 {
		f = aF
		g = 808
		goto a
	}
	cn = m.G5
	if aa != cn {
		e = aa
		goto i
	}
	co = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[126])))
	cp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aJ == 0 {
		goto ai
	}
	cq = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, s, aI)
	a = m.M
	h = cq
aj:
	cs = m.G5
	aK = 810
	if h == 0 {
		f = cs
		g = aK
		goto a
	}
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[127])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto ak
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	i = cv
al:
	if i != 0 {
		goto am
	}
	N = h
	goto A
i:
	cN = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[128])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a3 == 0 {
		goto an
	}
	cP = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, a2)
	a = m.M
	d = cP
ao:
	if d != 0 {
		goto ap
	}
	f = e
	g = 811
	goto a
ai:
	cr = m.Env.PyObject_GetAttr(m, s, aI)
	a = m.M
	h = cr
	goto aj
ak:
	cw = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	i = cw
	goto al
am:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cx = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[123])))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aQ == 0 {
		goto aq
	}
	cz = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	j = cz
ar:
	cB = m.G5
	if j != 0 {
		goto as
	}
	C = cB
	D = i
	E = 810
	goto o
aq:
	cA = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	j = cA
	goto ar
as:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cC = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[129])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	if aU == 0 {
		goto at
	}
	cE = m.G1
	cF = m.Env.Py_EnterRecursiveCall(m, cE+12755)
	a = m.M
	if cF != 0 {
		goto h
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, j, aT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		L = aV
		goto E
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG != 0 {
		goto h
	}
	cH = m.G1
	cI = m.G20
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+51292)
	a = m.M
	goto h
E:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	cK = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < a0 {
		e = L
		goto i
	}
	cL = m.G5
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = a1
	if a1 != 0 {
		e = L
		goto i
	}
	cM = m.G5
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	e = L
	goto i
at:
	aW = 0
	aX = m.Env.PyObject_Call(m, j, aT, aW)
	a = m.M
	if aX == aW {
		goto h
	}
	L = aX
	goto E
an:
	cQ = m.Env.PyObject_GetAttr(m, s, a2)
	a = m.M
	d = cQ
	goto ao
ap:
	cR = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[130])))
	cS = m.G5
	if w != cS {
		goto au
	}
	cT = m.G5
	if d != cT {
		goto j
	}
	x = 1
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[131])))
	if x == 0 {
		goto av
	}
	c4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[132])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, a9, ad, c5)
	a = m.M
	if y == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		l = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ba + 1
	l = y
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	da = m.G12
	if c9 == da {
		goto ax
	}
	z = l
	bh = b + 64 | 4
	u = 0
	bi = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bj = Fn8729(m, z, bh, bi)
	a = m.M
	if u == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto I
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bj == 0 {
		goto p
	}
	bC = bj
az:
	F = e
	G = bC
	goto Y
aA:
	c2 = m.Env.PyUnicode_Equal(m, d, w)
	a = m.M
	x = base.B2i32(c2 != 0)
	goto k
j:
	a4 = 811
	k = m.Env.PyObject_RichCompare(m, d, w, int32(2))
	a = m.M
	if k != 0 {
		goto aB
	}
	C = e
	D = d
	E = a4
	goto o
au:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = m.G10
	if ab == cU {
		goto j
	}
	cV = m.G26
	if ab != cV {
		goto aC
	}
	if d != w {
		goto j
	}
	x = 1
	goto k
aC:
	cW = m.G27
	if ab != cW {
		goto j
	}
	if d != w {
		goto aA
	}
	x = 1
	goto k
aB:
	cX = m.G18
	if k == cX {
		goto J
	}
	cY = m.G17
	if k == cY {
		goto J
	}
	cZ = m.G5
	if k != cZ {
		goto aD
	}
J:
	c0 = m.G18
	ac = base.B2i32(k == c0)
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if 0 <= ac {
		x = ac
		goto k
	}
	C = e
	D = d
	E = a4
	goto o
aD:
	c1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ac = c1
	goto aE
av:
	db = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[133])))
	dc = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, a9, ag, dc)
	a = m.M
	if A == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		n = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	n = A
L:
	dg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dh = m.G12
	if dg == dh {
		goto aG
	}
	B = n
	bv = b + 64 | 4
	v = 0
	bw = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	bx = Fn8729(m, B, bv, bw)
	a = m.M
	if v == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if bx == 0 {
		goto q
	}
	bC = bx
	goto az
aw:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aI
	}
	c6 = m.G22
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bc = Fn8739(m, ad)
	a = m.M
	if bc == 0 {
		goto p
	}
	l = bc
	goto H
ax:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aJ:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
aK:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto N
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	z = ae
	bh = b + 64
	u = af
	bi = 4
	goto ay
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aL
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bp, de)
	a = m.M
	if df == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bq = Fn8739(m, ag)
	a = m.M
	if bq == 0 {
		goto q
	}
	n = bq
	goto L
aG:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bs + 1
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto O
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	B = ah
	bv = b + 64
	v = ai
	bw = 4
	goto aH
}
func Fn9761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, e9, b, bE, aC, bF, aV, bG, aW, bH, aX, bI, fa, fb, aY, bJ int32
	var aZ, bK, a0, bL, aD, fc, fd, fe, ff, fg, bM, bN, a1, a2, fh, a3 int32
	var a4, D, E, fi, fj, fk, fl, bO, p, fm, c, d, bP, bQ, fn, a5 int32
	var fo, U, bR, bS, fp, fq, fr, bT, i, bU, fs, a6, ft, V, bV, bW int32
	var fu, fv, fw, bX, q, fx, bY, fy, bZ, fz, fA, w, aE, b0, b1, b2 int32
	var fB, b3, fC, b4, fD, fE, F, fF, fG, a7, a8, b5, b6, b7, b8, W int32
	var b9, G, ca, H, cb, cc, cd, ce, cf, cg, ch, ci, cj, fH, fI, fJ int32
	var ck, cl, cm, fK, a9, fL, X, cn, co, fM, fN, fO, cp, e, cq, fP int32
	var ba, fQ, Y, cr, cs, fR, fS, fT, ct, r, fU, cu, fV, cv, fW, fX int32
	var x, cw, cx, cy, fY, cz, fZ, cA, f0, f1, I, cB, f2, f3, bb, bc int32
	var cC, cD, cE, cF, Z, J, cG, cH, K, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, f4, f5, f6, cR, cS, cT, f7, bd, f8, aa, cU, cV, f9, ga int32
	var gb, cW, f, cX, gc, be, gd, ab, cY, cZ, ge, gf, gg, c0, s, gh int32
	var c1, gi, c2, gj, gk, y, c3, c4, c5, gl, c6, gm, c7, gn, gp, L int32
	var c8, gq, gr, bf, bg, c9, da, db, dc, ac, dd, N, de, O, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, gs, gt, gu, do, dp, dq, gv, bh, gw int32
	var ad, dr, ds, gx, gy, gz, dt, g, du, gA, bi, gB, ae, dv, dw, gC int32
	var gD, gE, dx, t, gF, dy, gG, dz, gH, gI, z, dA, dB, dC, gJ, dD int32
	var gK, dE, gL, gM, P, dF, gN, gO, bj, bk, dG, dH, dI, dJ, Q, dK int32
	var af, dL, R, dM, dN, dO, dP, dQ, dR, dS, dT, dU, gP, gQ, gR, dV int32
	var dW, dX, gS, bl, gT, ag, dY, dZ, gU, gV, gW, d0, u, gX, d1, gY int32
	var d2, gZ, g0, h, d3, d4, g1, d5, g2, d6, g3, g4, A, d7, S, d8 int32
	var d9, ea, eb, ec, ed, ee, g5, g6, bm, bn, ef, eg, eh, ei, T, ej int32
	var ek, ah, ai, el, em, en, eo, g7, g8, bo, bp, ep, eq, er, es, aj int32
	var et, bq, eu, ev, ew, ex, ey, ez, eA, eB, eC, br, aF, aG, bs, eD int32
	var eE, eF, ak, al, bt, bu, bv, eG, j, k, l, n, o, bw, bx, by int32
	var am, bz, bA, eH, eI, eJ, eK, bB, aH, aI, aJ, aK, aL, aM, eL, eM int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, eN, eO, B, C, ax, aN int32
	var eP, eQ, eR, eS, eT, bC, ay, az, eU, eV, v, aO, eW, eX, aP, eY int32
	var eZ, aQ, e0, e1, aA, aR, g9, ha, hb, aS, e2, e3, aT, e4, e5, aU int32
	var e6, e7, e8, aB int32
	var hc, hd int64
	_, _ = fe, hb
	bD = 0
	e9 = m.G0
	b = e9 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bE = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	if l3 == bD {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto d
	}
	if aC == 0 {
		goto C
	}
	bF = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 27538
	fc = m.G15
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aD+124398, b)
	a = m.M
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT == 0 {
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e4 {
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e5
	if e5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aU == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
k:
	e8 = m.G1
	Fn9626(m, e8+109188, 1304, e8+2429)
	a = m.M
	aB = 0
f:
	m.G0 = b + 96
	return aB
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e2 {
		goto e
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e3
	if e3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 27538
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, aR+124398, b+32)
	a = m.M
	goto d
aH:
	aA = E + 2
	goto b
aI:
	aA = E + 3
	goto b
aJ:
	aA = l2 + a2
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aK
	}
	bP = m.G1
	Fn9626(m, bP+109188, 1306, bP+2429)
	a = m.M
	v = 0
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO == 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto l
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto m
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aQ == 0 {
		aB = v
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e0 {
		aB = v
		goto f
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e1
	if e1 != 0 {
		aB = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	aB = v
	goto f
F:
	bM = 3
	bN = l2 & bM
	if bN == bM {
		a4 = l2
		goto aL
	}
	a1 = b + 80 + l2<<2
	a2 = 0
aM:
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fh == 0 {
		goto aJ
	}
	a3 = a2 + 1
	if bN^a3 != 3 {
		a1 = a1 + 4
		a2 = a3
		goto aM
	}
	a4 = l2 + a3
aL:
	if uint32(l2) < 3 {
		goto g
	}
	D = b + 80 + a4<<2
	E = a4
aN:
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if fi == 0 {
		aA = E
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if fj != 0 {
		goto aO
	}
	aA = E + 1
	goto b
aE:
	ff = m.G1
	fg = Fn9730(m, l3, bF, b+64, b+80, l2, aC, ff+109564)
	a = m.M
	if fg < 0 {
		goto d
	}
	goto F
C:
	if l2 != 3 {
		goto aG
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bK + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bL + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	goto g
D:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bI + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	fa = m.G1
	fb = Fn9730(m, l3, bF, b+64, b+80, l2, aC, fa+109564)
	a = m.M
	if fb < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto F
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto D
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bG {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	goto E
aO:
	fk = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if fk == 0 {
		goto aH
	}
	fl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if fl == 0 {
		goto aI
	}
	bO = E + 4
	if bO != 3 {
		D = D + 16
		E = bO
		goto aN
	}
	goto g
aK:
	bQ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[136])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[137])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if U == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		i = U
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bR + 1
	i = U
G:
	bU = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[136])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[138])))
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fs, a6, ft)
	a = m.M
	if V == 0 {
		goto aW
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		q = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bV + 1
	q = V
H:
	fx = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[139])))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bZ == 0 {
		goto aX
	}
	fz = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, q, bY)
	a = m.M
	w = fz
aY:
	aE = 1306
	if w != 0 {
		goto aZ
	}
	b0 = 0
	j = q
	k = i
	l = b0
	n = b0
	o = aE
a:
	bw = j
	bx = k
	by = l
	am = 0
	bz = n
	bA = o
a0:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if am == 0 {
		goto n
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eJ {
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eK
	if eK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	bB = 0
	if bz == bB {
		an = bw
		ao = bx
		ap = by
		aq = bB
		ar = bA
		goto o
	}
	aH = bw
	aI = bx
	aJ = by
	aK = bB
	aL = bz
	aM = bA
a1:
	eL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eL {
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aM
		goto o
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eM
	if eM != 0 {
		an = aH
		ao = aI
		ap = aJ
		aq = aK
		ar = aM
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	an = aH
	ao = aI
	ap = aJ
	aq = aK
	ar = aM
o:
	if ao == 0 {
		B = an
		C = ap
		ax = aq
		aN = ar
		goto p
	}
	as = an
	at = ao
	au = ap
	av = aq
	aw = ar
J:
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		B = as
		C = au
		ax = av
		aN = aw
		goto p
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		B = as
		C = au
		ax = av
		aN = aw
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	B = as
	C = au
	ax = av
	aN = aw
p:
	if B == 0 {
		goto q
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto q
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	eT = m.G1
	Fn9626(m, eT+109188, aN, eT+2429)
	a = m.M
	bC = 0
	if ax == bC {
		v = bC
		goto h
	}
	ay = bC
	az = ax
K:
	eU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eU {
		v = ay
		goto h
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eV
	if eV != 0 {
		v = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	v = ay
	goto h
s:
	eG = 0
	j = bt
	k = eG
	l = bu
	n = eG
	o = bv
	goto a
c:
	bt = 0
	bu = ak
	bv = al
	goto s
L:
	ak = 0
	al = 1306
	goto c
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto a2
	}
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, bS, fq)
	a = m.M
	if fr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bT = Fn9629(m, a5)
	a = m.M
	if bT == 0 {
		goto L
	}
	i = bT
	goto G
M:
	eF = 0
	j = eF
	k = i
	l = eD
	n = eF
	o = eE
	goto a
N:
	eD = 0
	eE = 1306
	goto M
aW:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	fu = m.G22
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, bW, fv)
	a = m.M
	if fw == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn9629(m, a6)
	a = m.M
	if bX == 0 {
		goto N
	}
	q = bX
	goto H
aX:
	fA = m.Env.PyObject_GetAttr(m, q, bY)
	a = m.M
	w = fA
	goto aY
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	fB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[140])))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b4 == 0 {
		goto a4
	}
	fD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	F = fD
a5:
	if F == 0 {
		eD = w
		eE = aE
		goto M
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fG = m.G12
	if fF == fG {
		goto a6
	}
	W = i
	b9 = b + 68
	G = 0
	ca = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = Fn9612(m, W, b9, ca)
	a = m.M
	if G == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	if H != 0 {
		goto a8
	}
	ak = 0
	al = aE
	goto c
a4:
	fE = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	F = fE
	goto a5
a6:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	W = a7
	b9 = b + 64
	G = a8
	ca = 3
	goto a7
a8:
	cj = 0
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[141])))
	fJ = m.Env.PyDict_SetItem(m, d, fI, H)
	a = m.M
	if fJ < cj {
		aF = cj
		aG = H
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	cm = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[136])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[137])))
	fL = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fK, a9, fL)
	a = m.M
	if X == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		e = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cn + 1
	e = X
U:
	cq = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[136])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[138])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fP, ba, fQ)
	a = m.M
	if Y == 0 {
		goto bc
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		r = Y
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
	r = Y
V:
	fU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[139])))
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cv == 0 {
		goto bd
	}
	fW = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, r, cu)
	a = m.M
	x = fW
be:
	if x != 0 {
		goto bf
	}
	cw = 0
	j = e
	k = cw
	l = r
	n = cw
	o = 1307
	goto a
i:
	bs = 0
	bw = bs
	bx = bs
	by = aF
	am = aG
	bz = bs
	bA = aE
	goto a0
u:
	ak = 0
	al = 1307
	goto c
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bg
	}
	fM = m.G22
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, co, fN)
	a = m.M
	if fO == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cp = Fn9629(m, a9)
	a = m.M
	if cp == 0 {
		goto u
	}
	e = cp
	goto U
W:
	bt = e
	bu = 0
	bv = 1307
	goto s
bc:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bh
	}
	fR = m.G22
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cs, fS)
	a = m.M
	if fT == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ct = Fn9629(m, ba)
	a = m.M
	if ct == 0 {
		goto W
	}
	r = ct
	goto V
bd:
	fX = m.Env.PyObject_GetAttr(m, r, cu)
	a = m.M
	x = fX
	goto be
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	fY = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[142])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cA == 0 {
		goto bi
	}
	f0 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	I = f0
bj:
	if I != 0 {
		goto bk
	}
	cB = 0
	j = e
	k = cB
	l = cB
	n = x
	o = 1307
	goto a
bi:
	f1 = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	I = f1
	goto bj
bk:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f3 = m.G12
	if f2 == f3 {
		goto bl
	}
	Z = e
	J = 0
	cG = b + 68
	cH = -2147483646
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = Fn9612(m, Z, cG, cH)
	a = m.M
	if J == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto Z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if K == 0 {
		goto u
	}
	cQ = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[143])))
	f6 = m.Env.PyDict_SetItem(m, d, f5, K)
	a = m.M
	if f6 < cQ {
		aF = cQ
		aG = K
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	cT = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[136])))
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[137])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bd, f8)
	a = m.M
	if aa == 0 {
		goto bn
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cU {
		f = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU + 1
	f = aa
ac:
	cX = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[136])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[138])))
	gd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gc, be, gd)
	a = m.M
	if ab == 0 {
		goto bo
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		s = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY + 1
	s = ab
ad:
	gh = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[139])))
	gi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if c2 == 0 {
		goto bp
	}
	gj = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, s, c1)
	a = m.M
	y = gj
bq:
	if y != 0 {
		goto br
	}
	c3 = 0
	j = c3
	k = c3
	l = f
	n = s
	o = 1308
	goto a
bl:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cC + 1
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cD + 1
bt:
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	Z = bb
	J = bc
	cG = b + 64
	cH = 3
	goto bm
w:
	ak = 0
	al = 1308
	goto c
bn:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bu
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cV, ga)
	a = m.M
	if gb == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cW = Fn9629(m, bd)
	a = m.M
	if cW == 0 {
		goto w
	}
	f = cW
	goto ac
af:
	bt = 0
	bu = f
	bv = 1308
	goto s
bo:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bv
	}
	ge = m.G22
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cZ, gf)
	a = m.M
	if gg == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c0 = Fn9629(m, be)
	a = m.M
	if c0 == 0 {
		goto af
	}
	s = c0
	goto ad
bp:
	gk = m.Env.PyObject_GetAttr(m, s, c1)
	a = m.M
	y = gk
	goto bq
br:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	gl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[144])))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if c7 == 0 {
		goto bw
	}
	gn = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	L = gn
bx:
	if L != 0 {
		goto by
	}
	c8 = 0
	j = c8
	k = y
	l = f
	n = c8
	o = 1308
	goto a
bw:
	gp = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	L = gp
	goto bx
by:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = m.G12
	if gq == gr {
		goto bz
	}
	ac = f
	dd = b + 68
	N = 0
	de = -2147483646
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = Fn9612(m, ac, dd, de)
	a = m.M
	if N == 0 {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < df {
		goto x
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dg
	if dg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	dh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dh {
		goto ah
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = di
	if di != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto ai
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dk
	if dk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		goto aj
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	if O == 0 {
		goto w
	}
	dn = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[145])))
	gu = m.Env.PyDict_SetItem(m, d, gt, O)
	a = m.M
	if gu < dn {
		aF = dn
		aG = O
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	dq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[136])))
	bh = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[137])))
	gw = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bh, gw)
	a = m.M
	if ad == 0 {
		goto bB
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dr {
		g = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dr + 1
	g = ad
al:
	du = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[136])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[138])))
	gB = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bi, gB)
	a = m.M
	if ae == 0 {
		goto bC
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dv {
		t = ae
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dv + 1
	t = ae
am:
	gF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[139])))
	gG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dz == 0 {
		goto bD
	}
	gH = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, t, dy)
	a = m.M
	z = gH
bE:
	if z != 0 {
		goto bF
	}
	dA = 0
	j = dA
	k = t
	l = dA
	n = g
	o = 1309
	goto a
bz:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c9 + 1
bG:
	da = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = da + 1
bH:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	ac = bf
	dd = b + 64
	N = bg
	de = 3
	goto bA
y:
	ak = 0
	al = 1309
	goto c
bB:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bI
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, ds, gy)
	a = m.M
	if gz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dt = Fn9629(m, bh)
	a = m.M
	if dt == 0 {
		goto y
	}
	g = dt
	goto al
ao:
	br = 0
	j = br
	k = br
	l = br
	n = g
	o = 1309
	goto a
bC:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	gC = m.G22
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dw, gD)
	a = m.M
	if gE == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn9629(m, bi)
	a = m.M
	if dx == 0 {
		goto ao
	}
	t = dx
	goto am
bD:
	gI = m.Env.PyObject_GetAttr(m, t, dy)
	a = m.M
	z = gI
	goto bE
bF:
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto ap
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	gJ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[146])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dE == 0 {
		goto bK
	}
	gL = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	P = gL
bL:
	if P != 0 {
		goto bM
	}
	dF = 0
	j = z
	k = dF
	l = dF
	n = g
	o = 1309
	goto a
bK:
	gM = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	P = gM
	goto bL
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gO = m.G12
	if gN == gO {
		goto bN
	}
	Q = 0
	dK = b + 68
	af = g
	dL = -2147483646
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = Fn9612(m, af, dK, dL)
	a = m.M
	if Q == 0 {
		goto z
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto z
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	dQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dQ {
		goto ar
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dR
	if dR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	if R == 0 {
		goto y
	}
	dU = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[147])))
	gR = m.Env.PyDict_SetItem(m, d, gQ, R)
	a = m.M
	if gR < dU {
		aF = dU
		aG = R
		goto i
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dV {
		goto at
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dW
	if dW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	dX = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[136])))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[138])))
	gT = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bl, gT)
	a = m.M
	if ag == 0 {
		goto bP
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dY {
		u = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dY + 1
	u = ag
au:
	gX = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[148])))
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if d2 == 0 {
		goto bQ
	}
	gZ = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, u, d1)
	a = m.M
	h = gZ
bR:
	if h != 0 {
		goto bS
	}
	d8 = 0
	d9 = u
	ea = 1312
bT:
	eb = 0
	aH = eb
	aI = d8
	aJ = eb
	aK = d
	aL = d9
	aM = ea
	goto a1
bN:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dG {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dG + 1
bU:
	dH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dH + 1
bV:
	dI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	Q = bk
	dK = b + 64
	af = bj
	dL = 3
	goto bO
A:
	eC = m.G1
	Fn9626(m, eC+109188, 1312, eC+2429)
	a = m.M
	ay = 0
	az = d
	goto K
bP:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bW
	}
	gU = m.G22
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dZ, gV)
	a = m.M
	if gW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	d0 = Fn9629(m, bl)
	a = m.M
	if d0 == 0 {
		goto A
	}
	u = d0
	goto au
bQ:
	g0 = m.Env.PyObject_GetAttr(m, u, d1)
	a = m.M
	h = g0
	goto bR
bX:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ee + 1
bY:
	g5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g6 = m.G12
	if g5 == g6 {
		goto bZ
	}
	T = 0
	ej = b + 68
	ek = -2147483647
	ah = p
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	ai = Fn9612(m, ah, ej, ek)
	a = m.M
	if T == 0 {
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto ax
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	if ai != 0 {
		goto b1
	}
	as = S
	at = h
	au = 0
	av = d
	aw = 1314
	goto J
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	g1 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[149])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if d6 == 0 {
		goto b2
	}
	g3 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	A = g3
b3:
	if A != 0 {
		goto b4
	}
	d7 = 0
	as = d7
	at = h
	au = d7
	av = d
	aw = 1313
	goto J
b2:
	g4 = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	A = g4
	goto b3
b4:
	S = Fn9758(m, d, A)
	a = m.M
	if S != 0 {
		goto bX
	}
	d8 = h
	d9 = A
	ea = 1313
	goto bT
bZ:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ef {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ef + 1
b5:
	eg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eg {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eg + 1
b6:
	eh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	T = bn
	ej = b + 64
	ek = 2
	ah = bm
	goto b0
b1:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = m.G12
	if g7 == g8 {
		goto b7
	}
	aj = h
	et = b + 68
	bq = 0
	eu = -2147483646
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	ev = Fn9612(m, aj, et, eu)
	a = m.M
	Fn9598(m, bq)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		goto aA
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ey = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto aC
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aC:
	if ev != 0 {
		ay = ev
		az = d
		goto K
	}
	goto A
b7:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ep {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ep + 1
b9:
	eq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eq {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = eq + 1
ca:
	er = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	aj = bo
	et = b + 64
	bq = bp
	eu = 3
	goto b8
}
