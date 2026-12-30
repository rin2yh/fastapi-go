//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p71"
	"unsafe"
)

func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27635
	fm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	b9 = O + 6745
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
	fp = m.Env.PyErr_Format(m, fo, O+124861, b)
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
	Fn1491(m, eO+40956, 160, eO+4270)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 27635
	gv = m.G15
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, aE+124861, b+32)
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
	Fn1491(m, er+40956, 168, er+4270)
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
	eV = Fn1538(m, by, b+64, aR, b+124, eU+41166)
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
	eY = Fn1539(m, l3, b+64, b+96, l2, aa, eX+41166, 1)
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
	b9 = O + 7219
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
	fy = Fn1483(m, P, cq, cr, be)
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
	Fn1491(m, dM+40956, V, dM+4270)
	a = m.M
	Fn1546(m, Q, b+124, b+120, b+116)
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
	Fn1547(m, gu, K, p, L)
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
	bl = Fn1493(m, bk)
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
	gb = m.Env.Py_EnterRecursiveCall(m, ga+12782)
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
	m.Env.PyErr_SetString(m, gf, gd+51519)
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
	gj = m.Env.Py_EnterRecursiveCall(m, gi+12782)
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
	m.Env.PyErr_SetString(m, gn, gl+51519)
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
func Fn2563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f9, b, cc, ga, bu, bv, cd, bw, ce, gb, gc, cf, gd, cg, ge, ch int32
	var bx, gf, aQ, gg, gh, gi, aR, ci, cj, aS, ck, by, bz, cl, gj, cm int32
	var gk, cn, p, s, R, E, S, gl, co, cp, cq, gm, gn, gp, aT, cr int32
	var cs, ct, gq, cu, gr, cv, gs, gt, cw, cx, cy, cz, gu, cA, cB, cC int32
	var cD, aU, cE, i, cF, gv, bA, gw, aa, cG, cH, gx, gy, gz, cI, j int32
	var gA, bB, cJ, gB, ab, bC, cK, bD, cL, cM, cN, cO, ac, cP, bE, bF int32
	var bG, gC, gD, bH, cQ, gE, gF, gG, gH, bI, cR, gI, gJ, ad, cS, aV int32
	var ae, cT, cU, cV, cW, cX, gK, bJ, gL, af, cY, cZ, gM, gN, gO, c0 int32
	var t, gP, c1, gQ, c2, gR, gS, q, aW, c3, c4, c5, gT, bK, gU, ag int32
	var c6, c7, gV, gW, gX, c8, T, gY, gZ, bL, bM, c9, da, db, dc, U int32
	var ah, dd, de, g0, g1, aX, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, g2, g3, dr, ds, aY, g4, dt, h, du, bN, dv, dw, f, g int32
	var k, g5, g6, dx, g7, bO, dy, bP, dz, bQ, dA, bR, dB, dC, g8, g9 int32
	var ha, dD, dE, dF, dG, dH, dI, dJ, c, z, dK, hb, hc, dL, dM, aZ int32
	var dN, hd, dO, bS, dP, dQ, ai, he, hf, hg, hh, bT, dR, dS, dT, hi int32
	var hj, hk, a0, dU, bU, dV, bV, dW, dX, aj, ak, dY, dZ, d0, n, d1 int32
	var d2, hl, bW, F, al, hm, hn, d3, d4, d5, d6, d7, e, d, d8, d9 int32
	var ea, eb, ec, ho, bX, hp, am, ed, ee, hq, hr, hs, ef, u, ht, hu int32
	var bY, bZ, eg, eh, ei, ej, an, ek, V, el, r, em, en, eo, ep, a1 int32
	var eq, hv, hw, hx, hy, er, es, et, eu, ev, hz, ew, hA, ex, hB, hC int32
	var G, ey, ez, eA, eB, eC, eD, hD, b0, hE, ao, eE, eF, hF, hG, hH int32
	var eG, v, hI, eH, hJ, eI, hK, hL, w, eJ, eK, eL, hM, hN, b1, b2 int32
	var eM, eN, eO, eP, ap, eQ, W, eR, hO, hP, a2, eS, eT, eU, eV, eW int32
	var eX, hQ, eY, hR, eZ, hS, hT, H, e0, e1, hU, e2, e3, e4, hV, b3 int32
	var hW, aq, e5, e6, hX, hY, hZ, e7, x, h0, e8, h1, e9, h2, h3, y int32
	var fa, fb, fc, h4, h5, b4, b5, fd, fe, ff, fg, ar, fh, X, fi, h6 int32
	var h7, a3, fj, fk, fl, fm, fn, fo, b6, fp, fq, b7, b8, fr, fs, ft int32
	var fu, fv, b9, A, B, C, D, fw, fx, fy, h8, fz, fA, h9, ia, ib int32
	var as, at, au, av, ca, Y, Z, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, a4, aw, a5, a6, a7, a8, a9, fL, fM, cb, I, J, K, L, N int32
	var O, P, fN, fO, ax, ay, az, aA, aB, aC, ba, bb, bc, bd, be, bf int32
	var fP, fQ, aD, aE, aF, aG, aH, aI, aJ, bg, bh, bi, bj, bk, bl, bm int32
	var fR, fS, bn, bo, bp, bq, br, Q, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var aK, aL, aM, aN, f1, f2, f3, f4, l, o, bs, f5, f6, bt, f7, f8 int32
	var aO, aP int32
	var ic int64
	_, _, _, _, _, _ = gi, gl, gp, hh, hk, ib
	f9 = m.G0
	b = f9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cc = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ga
	ic = *(*int64)(unsafe.Add(a, uint32(cc)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ic
	if l3 == 0 {
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bu < 0 {
		goto p
	}
	if bu == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 94045
	gl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aL
	}
	co = S + 6745
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	if l2 < 1 {
		goto aN
	}
	cp = 2
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	if l2 < 1 {
		goto aP
	}
	cq = S + 27635
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, S+124861, b)
	a = m.M
g:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	ct = m.G1
	Fn2451(m, ct+93085, 245, ct+3214)
	a = m.M
	aO = b
	aP = 0
h:
	m.G0 = aO + 128
	return aP
a:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if bs == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
r:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if bt == 0 {
		aO = l
		aP = o
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f7 {
		aO = l
		aP = o
		goto h
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8
	if f8 != 0 {
		aO = l
		aP = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aO = l
	aP = o
	goto h
H:
	if aN == 0 {
		goto s
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f1 {
		goto s
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f2
	if f2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if aK == 0 {
		l = aL
		o = aM
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f3 {
		l = aL
		o = aM
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f4
	if f4 != 0 {
		l = aL
		o = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	l = aL
	o = aM
	goto a
I:
	f0 = m.G1
	Fn2451(m, f0+93085, fY, f0+3214)
	a = m.M
	aK = fV
	aL = fW
	aM = fX
	aN = fZ
	goto H
i:
	if Q == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	fV = bn
	fW = bo
	fX = bq
	fY = br
	fZ = bp
	goto I
J:
	fR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fR {
		bn = bg
		bo = bi
		bp = bj
		bq = bk
		br = bl
		Q = bm
		goto i
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fS
	if fS != 0 {
		bn = bg
		bo = bi
		bp = bj
		bq = bk
		br = bl
		Q = bm
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bn = bg
	bo = bi
	bp = bj
	bq = bk
	br = bl
	Q = bm
	goto i
j:
	if aE == 0 {
		bn = aD
		bo = aF
		bp = aG
		bq = aH
		br = aI
		Q = aJ
		goto i
	}
	bg = aD
	bh = aE
	bi = aF
	bj = aG
	bk = aH
	bl = aI
	bm = aJ
	goto J
K:
	fP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fP {
		aD = ba
		aE = bb
		aF = b
		aG = bc
		aH = R
		aI = bd
		aJ = bf
		goto j
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fQ
	if fQ != 0 {
		aD = ba
		aE = bb
		aF = b
		aG = bc
		aH = R
		aI = bd
		aJ = bf
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aD = ba
	aE = bb
	aF = b
	aG = bc
	aH = R
	aI = bd
	aJ = bf
	goto j
k:
	if aB == 0 {
		aD = ax
		aE = ay
		aF = b
		aG = az
		aH = R
		aI = aA
		aJ = aC
		goto j
	}
	ba = ax
	bb = ay
	bc = az
	bd = aA
	be = aB
	bf = aC
	goto K
e:
	fN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fN {
		ax = I
		ay = J
		az = K
		aA = L
		aB = O
		aC = P
		goto k
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fO
	if fO != 0 {
		ax = I
		ay = J
		az = K
		aA = L
		aB = O
		aC = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ax = I
	ay = J
	az = K
	aA = L
	aB = O
	aC = P
	goto k
u:
	fL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fL {
		goto L
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fM
	if fM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
L:
	cb = 0
	if a7 == cb {
		ax = a4
		ay = cb
		az = a5
		aA = a6
		aB = a8
		aC = a9
		goto k
	}
	I = a4
	J = cb
	K = a5
	L = a6
	N = a7
	O = a8
	P = a9
	goto e
M:
	fK = 0
	a4 = fF
	aw = fG
	a5 = fH
	a6 = fI
	a7 = fJ
	a8 = fK
	a9 = fK
	goto u
N:
	fE = 0
	fF = fE
	fG = fB
	fH = fC
	fI = fD
	fJ = fE
	goto M
O:
	fB = i
	fC = 0
	fD = 252
	goto N
d:
	fV = 0
	fW = b
	fX = R
	fY = Y
	fZ = Z
	goto I
aR:
	gq = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[16])))
	gr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gr)+76))
	if cv == 0 {
		goto aS
	}
	gs = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, s, cu, E)
	a = m.M
	cw = gs
aT:
	cx = 0
	if cx <= cw {
		goto aU
	}
	fB = E
	fC = cx
	fD = 249
	goto N
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = 0
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto aR
	}
	Y = 249
	Z = 0
	goto d
E:
	switch l2 + -1 {
	case 0:
		by = 0
		goto P
	case 1:
		goto aV
	default:
		goto aK
	}
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aR == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ci {
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj
	if cj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto g
F:
	gb = m.G1
	gc = Fn2537(m, l3, l1+l2<<2, b+112, b+104, l2, bu, gb+94045)
	a = m.M
	if gc < 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cf != 0 {
		bx = cf
		goto aW
	}
	gd = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < cg {
		goto aX
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = cg + 1
aX:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	bx = ch
aW:
	if l2 != 0 {
		p = bx
		goto l
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gf != 0 {
		p = bx
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ + 125320
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aQ+124861, b+80)
	a = m.M
	goto p
G:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ce + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	goto F
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cd + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	goto G
P:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cl + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	if by != 0 {
		p = by
		goto l
	}
	gj = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < cm {
		goto a1
	}
	gk = m.G5
	*(*int32)(unsafe.Add(a, uint32(gk))) = cm + 1
a1:
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	p = cn
	goto l
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ck {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	by = aS
	goto P
aL:
	co = S + 7219
	goto aM
aN:
	cp = 1
	goto aO
aP:
	cq = S + 125320
	goto aQ
aS:
	gt = m.Env.PyObject_SetAttr(m, s, cu, E)
	a = m.M
	cw = gt
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto Q
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	gu = m.G5
	if p != gu {
		goto a3
	}
	cA = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		l = b
		o = cA
		goto a
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	l = b
	o = cC
	goto a
a3:
	cD = 252
	aU = 0
	cE = m.Env.PyObject_Size(m, p)
	a = m.M
	if cE == -1 {
		Y = cD
		Z = aU
		goto d
	}
	i = m.Env.PyLong_FromSsize_t(m, cE)
	a = m.M
	if i == 0 {
		Y = cD
		Z = aU
		goto d
	}
	cF = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[17])))
	bA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[18])))
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bA, gw)
	a = m.M
	if aa == 0 {
		goto a4
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		j = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
	j = aa
R:
	gA = m.G5
	if i == gA {
		goto S
	}
	bB = 0
	if i == j {
		ae = bB
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gB = m.G26
	if cJ != gB {
		goto a5
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ab != bC {
		goto a6
	}
	ac = int32(uint32(ab) >> 3)
a7:
	if ac == 0 {
		ae = bB
		goto m
	}
	if ac == 1 {
		goto a8
	}
	cP = ac<<2 + 8
	bE = i + cP
	bF = ac
	bG = j + cP
a9:
	gC = *(*int32)(unsafe.Add(a, uint32(bE)))
	gD = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = gC - gD
	if uint32(bF) < 2 {
		ad = bH
		goto T
	}
	cQ = -4
	if bH == 0 {
		bE = bE + cQ
		bF = bF + -1
		bG = bG + cQ
		goto a9
	}
	ad = bH
T:
	if ad == 0 {
		ae = bB
		goto m
	}
	if ab&2 != 0 {
		goto ba
	}
	cS = ad
bb:
	aV = cS
v:
	ae = base.B2i32(0 < aV)
m:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if ae == 0 {
		goto bc
	}
	cX = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[17])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	gL = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bJ, gL)
	a = m.M
	if af == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cY {
		t = af
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cY + 1
	t = af
W:
	gP = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[20])))
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c2 == 0 {
		goto be
	}
	gR = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, t, c1)
	a = m.M
	q = gR
bf:
	if q != 0 {
		goto bg
	}
	aW = 0
	ba = aW
	bb = aW
	bc = aW
	bd = 253
	be = t
	bf = aW
	goto K
a4:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bh
	}
	gx = m.G22
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cH, gy)
	a = m.M
	if gz == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cI = Fn2454(m, bA)
	a = m.M
	if cI == 0 {
		goto O
	}
	j = cI
	goto R
a8:
	gI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ad = gI - gJ
	goto T
X:
	cR = 0
	if cR <= bI {
		ae = bI
		goto m
	}
	fF = 0
	fG = i
	fH = cR
	fI = 252
	fJ = j
	goto M
S:
	gG = m.Env.PyObject_RichCompare(m, i, j, int32(4))
	a = m.M
	gH = Fn2565(m, gG)
	a = m.M
	bI = gH
	goto X
a5:
	gE = m.G10
	if cJ != gE {
		goto S
	}
	gF = Fn2564(m, i, j)
	a = m.M
	bI = gF
	goto X
a6:
	cK = 3
	bD = ab & cK
	cL = bC & cK
	if !(uint32(bD) <= uint32(cL)) {
		aV = -1
		goto v
	}
	if !(uint32(cL) <= uint32(bD)) {
		aV = 1
		goto v
	}
	cM = 3
	cN = int32(uint32(ab) >> (uint(cM) % 32))
	cO = (cN - int32(uint32(bC)>>(uint(cM)%32))) * (1 - bD)
	if cO != 0 {
		aV = cO
		goto v
	}
	ac = cN
	goto a7
ba:
	cS = 0 - ad
	goto bb
Y:
	Y = 253
	Z = aU
	goto d
Z:
	ca = 0
	bg = ca
	bh = q
	bi = b
	bj = ca
	bk = R
	bl = 255
	bm = ca
	goto J
bc:
	dq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g2 = m.G14
	if dq == g2 {
		goto bi
	}
	g3 = m.G13
	if dq != g3 {
		goto bj
	}
bi:
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		ds = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dr + 1
	ds = 0
bk:
	h = p
	du = 0
	bN = ds
bl:
	dv = b + 116
	dw = 0
	f = dw
	g = dw
	k = du
c:
	if bN != 0 {
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g6 = m.G14
	dx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g5 != g6 {
		goto bn
	}
	if dx <= k {
		goto n
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g7+k<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dy < 1073741824 {
		bQ = bO
		dA = dy
		goto aa
	}
	bR = bO
ab:
	c = bR
	z = k + 1
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hb = m.G13
	if dK == hb {
		goto bp
	}
	hc = m.G14
	if dK != hc {
		goto bq
	}
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dL != 2 {
		ai = dL
		goto ac
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dN {
		dO = dM
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dN + 1
	hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dO = hd
br:
	bS = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dP <= 1073741823 {
		bV = bS
		dW = aZ
		dX = dP
		goto ad
	}
	aj = bS
	ak = aZ
ae:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		e = aj
		d = ak
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ == 0 {
		d5 = c
		d6 = aj
		d7 = ak
		goto af
	}
	e = aj
	d = ak
o:
	if g == 0 {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto w
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ec = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[17])))
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[21])))
	hp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bX, hp)
	a = m.M
	if am == 0 {
		goto bs
	}
	ed = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ed {
		u = am
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ed + 1
	u = am
ag:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hu = m.G12
	if ht == hu {
		goto bt
	}
	an = u
	ek = -2147483646
	V = 0
	el = dv
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	r = Fn2440(m, an, el, ek)
	a = m.M
	if V == 0 {
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < em {
		goto y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = en
	if en != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ah:
	a1 = 0
	eq = 260
	if r == a1 {
		fu = eq
		goto ai
	}
	hv = m.G18
	if r == hv {
		goto aj
	}
	hw = m.G17
	if r == hw {
		goto aj
	}
	hx = m.G5
	if r != hx {
		goto bv
	}
aj:
	hy = m.G18
	et = base.B2i32(r == hy)
bw:
	eu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eu {
		goto ak
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ev
	if ev != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	if et == 0 {
		goto bx
	}
	hz = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[16])))
	hA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if ex == 0 {
		goto by
	}
	hB = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, s, ew)
	a = m.M
	G = hB
bz:
	ey = 261
	if G == 0 {
		fu = ey
		goto ai
	}
	ez = 0
	eA = m.Env.PySequence_Contains(m, G, d)
	a = m.M
	if eA < ez {
		fr = G
		fs = ey
		ft = ez
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eB {
		goto am
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eC
	if eC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	if eA != 1 {
		goto bA
	}
	eD = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[17])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[19])))
	hE = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hD, b0, hE)
	a = m.M
	if ao == 0 {
		goto bB
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eE {
		v = ao
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eE + 1
	v = ao
an:
	hI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[20])))
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eI == 0 {
		goto bC
	}
	hK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, v, eH)
	a = m.M
	w = hK
bD:
	if w != 0 {
		goto bE
	}
	eJ = 0
	a4 = e
	aw = v
	a5 = d
	a6 = 262
	a7 = h
	a8 = eJ
	a9 = eJ
	goto u
bd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto bF
	}
	gM = m.G22
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cZ, gN)
	a = m.M
	if gO == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c0 = Fn2454(m, bJ)
	a = m.M
	if c0 == 0 {
		goto Y
	}
	t = c0
	goto W
be:
	gS = m.Env.PyObject_GetAttr(m, t, c1)
	a = m.M
	q = gS
	goto bf
bg:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	c5 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[17])))
	bK = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[18])))
	gU = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bK, gU)
	a = m.M
	if ag == 0 {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		T = ag
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6 + 1
	T = ag
ap:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gZ = m.G12
	if gY == gZ {
		goto bH
	}
	U = 0
	ah = q
	dd = b + 116
	de = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g1
	aX = Fn2440(m, ah, dd, de)
	a = m.M
	if U == 0 {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto z
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dg
	if dg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if aX != 0 {
		goto bJ
	}
	Y = 253
	Z = 0
	goto d
bG:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto bK
	}
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, c7, gW)
	a = m.M
	if gX == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	c8 = Fn2454(m, bK)
	a = m.M
	if c8 == 0 {
		goto Z
	}
	T = c8
	goto ap
bH:
	bL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c9 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c9 + 1
bL:
	da = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < da {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = da + 1
bM:
	db = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	U = bM
	ah = bL
	dd = b + 112
	de = 3
	goto bI
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		l = b
		o = dn
		goto a
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	l = b
	o = dp
	goto a
bN:
	av = 0
	I = av
	J = av
	K = av
	L = 259
	N = aY
	O = av
	P = av
	goto e
bj:
	aY = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aY == 0 {
		Y = 259
		Z = aU
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	if dt == 0 {
		goto bN
	}
	h = aY
	du = -1
	bN = dt
	goto bl
f:
	I = f
	J = as
	K = g
	L = at
	N = h
	O = 0
	P = au
	goto e
au:
	fx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fx {
		goto av
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fy
	if fy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	h8 = Fn2567(m)
	a = m.M
	if h8 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw
	fz = m.G1
	if F != 0 {
		goto bP
	}
	fA = 27635
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz + fA
	h9 = m.G9
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fz+53039, b+64)
	a = m.M
bO:
	I = f
	J = 0
	K = g
	L = d0
	N = h
	O = F
	P = 0
	goto e
b:
	I = e
	J = A
	K = d
	L = B
	N = h
	O = C
	P = D
	goto e
aw:
	b9 = 0
	A = b9
	B = 260
	C = b9
	D = b9
	goto b
ai:
	fv = 0
	A = fv
	B = fu
	C = fv
	D = a1
	goto b
al:
	A = fr
	B = fs
	C = 0
	D = ft
	goto b
A:
	b8 = 0
	A = b8
	B = 262
	C = b8
	D = b8
	goto b
ax:
	b7 = 0
	A = b7
	B = fq
	C = b7
	D = b7
	goto b
bR:
	fp = 0
	A = fp
	B = 266
	C = fp
	D = a1
	goto b
n:
	dE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dE {
		goto ay
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dF
	if dF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	dG = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < dH {
		dJ = dG
		goto bS
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = dH + 1
	dJ = dI
bS:
	aK = f
	aL = b
	aM = dJ
	aN = g
	goto H
bm:
	dB = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if dB != 0 {
		c = dB
		z = k
		goto bo
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto n
	}
	g8 = m.G25
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = Fn2475(m, dC, g9)
	a = m.M
	if ha != 0 {
		goto bT
	}
	dD = 0
	as = dD
	at = 259
	au = dD
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dA + 1
	bR = bQ
	goto ab
bn:
	if dx <= k {
		goto n
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h+16+k<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dz {
		bR = bP
		goto ab
	}
	bQ = bP
	dA = dz
	goto aa
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
af:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	e = d6
	d = d7
	goto o
bq:
	d0 = 259
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto bU
	}
	as = c
	at = d0
	au = 0
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dX + 1
	aj = bV
	ak = dW
	goto ae
bV:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dU + 1
bW:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741824 <= dV {
		aj = bU
		ak = a0
		goto ae
	}
	bV = bU
	dW = a0
	dX = dV
	goto ad
ac:
	if ai < 3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	he = m.G1
	hf = m.G9
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, he+124945, b+32)
	a = m.M
	as = c
	at = 259
	au = 0
	goto f
bp:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dQ == 2 {
		goto bV
	}
	ai = dQ
	goto ac
bX:
	bT = 0
	dR = 259
	if ai < bT {
		as = c
		at = dR
		au = bT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	dS = m.G1
	if ai == 1 {
		goto bY
	}
	dT = 27635
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS + dT
	hi = m.G9
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, dS+53039, b+48)
	a = m.M
	as = c
	at = dR
	au = bT
	goto f
bY:
	dT = 125320
	goto bZ
bU:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	hl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(hl)+112))
	F = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if F == 0 {
		fw = 0
		goto au
	}
	al = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if al == 0 {
		fw = 1
		goto au
	}
	hm = m.T0[bW].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hn = Fn2566(m, hm)
	a = m.M
	if !(0 <= hn) {
		a4 = f
		aw = al
		a5 = g
		a6 = 259
		a7 = h
		a8 = F
		a9 = n
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		e = al
		d = F
		goto o
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		e = al
		d = F
		goto o
	}
	d5 = n
	d6 = al
	d7 = F
	goto af
bs:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto b0
	}
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, ee, hr)
	a = m.M
	if hs == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	ef = Fn2454(m, bX)
	a = m.M
	if ef == 0 {
		goto aw
	}
	u = ef
	goto ag
bt:
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eg + 1
b1:
	eh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eh + 1
b2:
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	an = bY
	ek = 3
	V = bZ
	el = b + 112
	goto bu
bv:
	er = 0
	es = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if er <= es {
		et = es
		goto bw
	}
	A = r
	B = eq
	C = er
	D = 0
	goto b
aB:
	goto bR
B:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	f = e
	g = d
	k = z
	goto c
bx:
	e4 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[17])))
	b3 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[19])))
	hW = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b3, hW)
	a = m.M
	if aq == 0 {
		goto b3
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e5 {
		x = aq
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e5 + 1
	x = aq
aC:
	h0 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[20])))
	h1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if e9 == 0 {
		goto b4
	}
	h2 = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, x, e8)
	a = m.M
	y = h2
b5:
	fa = 266
	if y != 0 {
		goto b6
	}
	A = 0
	B = fa
	C = x
	D = a1
	goto b
by:
	hC = m.Env.PyObject_GetAttr(m, s, ew)
	a = m.M
	G = hC
	goto bz
bA:
	hQ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[16])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if eZ == 0 {
		goto b7
	}
	hS = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, s, eY)
	a = m.M
	H = hS
b8:
	e0 = 264
	if H == 0 {
		fq = e0
		goto ax
	}
	e1 = 0
	hU = m.Env.PyObject_SetItem(m, H, d, e)
	a = m.M
	if hU < e1 {
		fr = H
		fs = e0
		ft = e1
		goto al
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e2 {
		f = e
		g = d
		k = z
		goto c
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e3
	if e3 != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = H
	goto B
bB:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto b9
	}
	hF = m.G22
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eF, hG)
	a = m.M
	if hH == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eG = Fn2454(m, b0)
	a = m.M
	if eG == 0 {
		goto A
	}
	v = eG
	goto an
bC:
	hL = m.Env.PyObject_GetAttr(m, v, eH)
	a = m.M
	w = hL
	goto bD
bE:
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto aD
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aD:
	hM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hN = m.G12
	if hM == hN {
		goto ca
	}
	ap = w
	eQ = -2147483646
	W = 0
	eR = dv
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	a2 = Fn2440(m, ap, eR, eQ)
	a = m.M
	if W == 0 {
		goto C
	}
	eS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eS {
		goto C
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eT
	if eT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto aE
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	if eV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	if a2 == 0 {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		f = e
		g = d
		k = z
		goto c
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX
	if eX != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = a2
	goto B
ca:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eM {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eM + 1
cc:
	eN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eN + 1
cd:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aF:
	ap = b1
	eQ = 3
	W = b2
	eR = b + 112
	goto cb
b7:
	hT = m.Env.PyObject_GetAttr(m, s, eY)
	a = m.M
	H = hT
	goto b8
b3:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto ce
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, e6, hY)
	a = m.M
	if hZ == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	e7 = Fn2454(m, b3)
	a = m.M
	if e7 == 0 {
		goto aB
	}
	x = e7
	goto aC
b4:
	h3 = m.Env.PyObject_GetAttr(m, x, e8)
	a = m.M
	y = h3
	goto b5
b6:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	h4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h5 = m.G12
	if h4 == h5 {
		goto cf
	}
	ar = y
	fh = -2147483645
	X = 0
	fi = b + 112 | 4
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h7
	a3 = Fn2440(m, ar, fi, fh)
	a = m.M
	if X == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	fl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	if a3 == 0 {
		fq = fa
		goto ax
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fn {
		f = e
		g = d
		k = z
		goto c
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fo
	if fo != 0 {
		f = e
		g = d
		k = z
		goto c
	}
	b6 = a3
	goto B
cf:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fd {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fd + 1
ch:
	fe = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fe {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fe + 1
ci:
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto aI
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	ar = b4
	fh = 4
	X = b5
	fi = b + 112
	goto cg
bP:
	fA = 125320
	goto bQ
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hJ = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 46100
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 27635
	fJ = m.G15
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, bc+124861, b+16)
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
	Fn3457(m, fz+46043, 479, fz+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 46100
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 27635
	hG = m.G15
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, bt+124861, b+48)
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
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[27])))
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
	Fn3457(m, fj+46043, bX, fj+4472)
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
	fC = Fn3584(m, l3, l1+l2<<2, b+96, bA, b+72, l2, bx, fB+46100, bA)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[27])))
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
	fR = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[28])))
	bE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[29])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[30])))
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
	n = Fn3468(m, av, ct, cu, cv)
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
	dr = Fn3676(m, c, f)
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
	ds = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[30])))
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
	Fn3457(m, fe+46043, x, fe+4472)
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
	ck = Fn3476(m, bE)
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[31])))
	hs = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ht = m.G27
	if hs == ht {
		F = bn
		goto bj
	}
	ep = Fn3608(m, bn, hr)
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
	dP = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[32])))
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
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[31])))
	gk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gl = m.G27
	if gk == gl {
		G = bi
		goto bt
	}
	cY = Fn3608(m, bi, gj)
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[31])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	gs = m.G27
	if gr == gs {
		P = bj
		goto bv
	}
	c3 = Fn3608(m, bj, gq)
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
	gt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[34])))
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
	ax = Fn3675(m, b+96, 4, gv+gw+28, c8<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c8)>>(uint(db)%32))&dc|(c7<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c7)>>(uint(db)%32))&dc))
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
	gf = Fn3495(m, cS, ge)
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
	ay = Fn3468(m, gy, b+92, -2147483647, dh)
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
	Fn3505(m, ay, bQ, bQ, bQ)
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
	dC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[35])))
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
	az = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[36])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[36])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[32])))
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
	hg = m.Env.PyErr_Format(m, hf, hd+65850, b)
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
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d8
	hb = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[38])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[31])))
	hj = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	hk = m.G27
	if hj == hk {
		R = bm
		goto aA
	}
	ec = Fn3608(m, bm, hi)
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
	hl = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	hn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aE = Fn3675(m, b+96, 3, hn+33, eg<<25>>31+int32(uint32(eg)>>2)&7)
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
	aF = Fn3468(m, hp, b+92, -2147483647, bV)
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
	Fn3505(m, aF, aG, aG, aG)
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
	aI = Fn3468(m, hF, b+92, -2147483647, bW)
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
	Fn3505(m, aI, at, at, at)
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
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[31])))
	hy = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	hz = m.G27
	if hy == hz {
		U = bo
		goto aH
	}
	ev = Fn3608(m, bo, hx)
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[41])))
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
	aH = Fn3675(m, b+96, 3, hC+hD+26, ez<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ez)>>(uint(eC)%32))&eD|(ey<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ey)>>(uint(eC)%32))&eD))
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
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, er, b, es, aO, aP, bu, et, eu, V, ak, ev, ew, ex, al, bv int32
	var c, ey, bw, ez, bx, eA, am, eB, eC, eD, by, bz, eE, H, bA, eF int32
	var bB, eG, bC, eH, eI, ae, bD, bE, bF, bG, eJ, bH, eK, an, eL, D int32
	var bI, bJ, eM, eN, eO, bK, I, eP, bL, eQ, bM, eR, eS, J, g, aQ int32
	var eT, bN, eU, bO, eV, eW, W, aR, bP, bQ, bR, r, bS, bT, bU, bV int32
	var aS, eX, bW, bX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, ao int32
	var bY, bZ, b0, e9, aT, ap, b1, e, b2, fa, aU, fb, af, b3, b4, fc int32
	var fd, fe, b5, K, ff, b6, fg, b7, fh, fi, L, b8, b9, fj, ca, fk int32
	var cb, fl, fm, X, cc, cd, ce, s, cf, cg, ch, ci, aV, fn, cj, ck int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, aq, cl, fz, aW, ar int32
	var cm, h, cn, fA, aX, fB, ag, co, cp, fC, fD, fE, cq, N, fF, cr int32
	var fG, cs, fH, fI, O, aY, fJ, ct, fK, cu, fL, fM, Y, cv, cw, t int32
	var cx, cy, cz, cA, aZ, fN, cB, cC, fO, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, as, cD, fZ, a0, at, cE, E, a1, cF, f0, f1, cG, au int32
	var f2, f3, f4, cH, a2, a3, a4, cI, av, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, f5, f6, f7, cR, Z, f8, cS, f9, cT, ga, gb, P, q, gc, cU int32
	var gd, cV, ge, gf, aa, cW, cX, cY, cZ, c0, u, c1, c2, c3, c4, c5 int32
	var c6, c7, a5, gg, c8, c9, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, aw, gt, a6, ax, da, d, db, gu, a7, gv, ah, dc, dd, gw, gx int32
	var gy, de, Q, gz, df, gA, dg, gB, gC, R, a8, gD, dh, gE, di, gF int32
	var gG, ab, dj, dk, dl, v, dm, dn, do, dp, a9, gH, dq, dr, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, ay, ds, dt, du, dv, dw, gT int32
	var ba, az, dx, f, dy, gU, bb, gV, ai, dz, dA, gW, gX, gY, dB, S int32
	var gZ, dC, g0, dD, g1, g2, T, dE, g3, dF, g4, dG, g5, g6, ac, dH int32
	var dI, w, dJ, dK, dL, dM, bc, g7, dN, dO, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, aA, hj, bd, aB, dP, p, hk, dQ, hl, dR, hm int32
	var hn, ad, be, dS, dT, F, ho, bf, dU, hp, hq, dV, hr, bg, hs, dW int32
	var ht, hu, bh, dX, hv, hw, hx, hy, bi, dY, x, dZ, d0, bj, hz, d1 int32
	var d2, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, aC, hL, bk, aD int32
	var d3, G, bl, bm, hM, hN, d4, hO, hP, hQ, hR, d5, aE, aF, aG, aH int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bn, eh, bo, bp, bq int32
	var br, aI, aJ, aK, ei, bs, aL, aM, ej, ek, el, em, y, z, A, B int32
	var C, i, j, k, l, n, o, en, U, aN, eo, ep, eq, aj int32
	var hS int64
	_, _ = ex, eD
	bt = 0
	er = m.G0
	b = er - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	es = m.G1
	hS = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hS
	if l3 == bt {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 74211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 125320
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, am+124861, b)
	a = m.M
c:
	eq = m.G1
	Fn7921(m, eq+74159, 157, eq+2740)
	a = m.M
	aj = 0
d:
	m.G0 = b + 112
	return aj
s:
	bA = 159
	if H != 0 {
		goto aA
	}
	aL = 0
	aM = bA
i:
	ej = aL
	ek = 0
	el = aM
aB:
	em = 0
	y = ej
	z = em
	A = ek
	B = em
	C = el
b:
	i = 0
	j = y
	k = z
	l = A
	n = B
	o = C
a:
	Fn7887(m, i)
	a = m.M
	Fn7887(m, k)
	a = m.M
	Fn7887(m, n)
	a = m.M
	Fn7887(m, l)
	a = m.M
	Fn7887(m, j)
	a = m.M
	en = m.G1
	Fn7921(m, en+74159, o, en+2740)
	a = m.M
	U = 0
e:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		aj = U
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eo {
		aj = U
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep
	if ep != 0 {
		aj = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aj = U
	goto d
aC:
	eE = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	H = eE
	goto s
aD:
	if V == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
j:
	ey = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[43])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bx == 0 {
		goto aC
	}
	eA = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	H = eA
	goto s
q:
	if l2 != 1 {
		goto az
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	c = al
	goto j
r:
	et = m.G1
	eu = Fn8050(m, l3, l1+l2<<2, b+64, b+60, l2, aO, et+74211)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eu < 0 {
		goto aD
	}
	if l2 != 0 {
		c = V
		goto j
	}
	if V != 0 {
		c = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 74211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 125320
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ak+124861, b+32)
	a = m.M
	goto c
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	goto r
aA:
	eF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[44])))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bC == 0 {
		goto aG
	}
	eH = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, H, bB)
	a = m.M
	ae = eH
aH:
	if ae == 0 {
		bY = H
		bZ = bA
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	eJ = m.G5
	bH = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[45])))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[46])))
	eL = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eK, an, eL)
	a = m.M
	if ae != eJ {
		goto aI
	}
	if D == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		I = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bI + 1
	I = D
w:
	eP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[43])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bM == 0 {
		goto aK
	}
	eR = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	J = eR
aL:
	g = 160
	if J != 0 {
		goto aM
	}
	aQ = 0
	y = aQ
	z = I
	A = aQ
	B = aQ
	C = g
	goto b
aG:
	eI = m.Env.PyObject_GetAttr(m, H, bB)
	a = m.M
	ae = eI
	goto aH
x:
	aL = 0
	aM = 160
	goto i
y:
	bs = 0
	y = bs
	z = bs
	A = bs
	B = e
	C = g
	goto b
f:
	ei = 0
	y = ei
	z = ei
	A = aI
	B = aJ
	C = aK
	goto b
k:
	y = bo
	z = 0
	A = bp
	B = bq
	C = br
	goto b
z:
	aL = 0
	aM = 163
	goto i
A:
	ej = 0
	ek = d
	el = q
	goto aB
g:
	dy = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[45])))
	bb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[46])))
	gV = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bb, gV)
	a = m.M
	if ai == 0 {
		goto aN
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		S = ai
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
	S = ai
B:
	gZ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[43])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dD == 0 {
		goto aO
	}
	g1 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	T = g1
aP:
	dE = 0
	if T != 0 {
		goto aQ
	}
	i = S
	j = 0
	k = dE
	l = d
	n = f
	o = q
	goto a
C:
	if 1073741823 < ba {
		f = az
		goto g
	}
	dx = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		f = az
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = az
	goto g
aR:
	gT = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = gT
	az = ay
	goto C
D:
	dw = 0
	i = ds
	j = dt
	k = dw
	l = du
	n = dw
	o = dv
	goto a
aI:
	if D == 0 {
		goto aS
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		Z = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cP + 1
	Z = D
E:
	f8 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[43])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cT == 0 {
		goto aT
	}
	ga = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	P = ga
aU:
	q = 163
	if P != 0 {
		goto aV
	}
	cW = 0
aW:
	cX = 0
	c1 = cW
	c2 = cX
	c3 = cX
aX:
	i = Z
	j = c1
	k = 0
	l = c2
	n = c3
	o = q
	goto a
h:
	b2 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[45])))
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[46])))
	fb = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aU, fb)
	a = m.M
	if af == 0 {
		goto aY
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b3 {
		K = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b3 + 1
	K = af
F:
	ff = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[43])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b7 == 0 {
		goto aZ
	}
	fh = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	L = fh
a0:
	b8 = 0
	if L != 0 {
		goto a1
	}
	b9 = 0
	i = K
	j = b8
	k = b9
	l = b9
	n = e
	o = g
	goto a
G:
	if 1073741823 < aT {
		e = ap
		goto h
	}
	b1 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		e = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = ap
	goto h
a2:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = e9
	ap = ao
	goto G
t:
	b0 = 0
	ds = bY
	dt = b0
	du = b0
	dv = bZ
	goto D
aJ:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto a3
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bJ, eN)
	a = m.M
	if eO == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bK = Fn7926(m, an)
	a = m.M
	if bK == 0 {
		goto x
	}
	I = bK
	goto w
aK:
	eS = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	J = eS
	goto aL
aM:
	eT = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[47])))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bO == 0 {
		goto a4
	}
	eV = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, J, bN)
	a = m.M
	W = eV
a5:
	if W != 0 {
		goto a6
	}
	aR = 0
	i = J
	j = aR
	k = I
	l = aR
	n = aR
	o = g
	goto a
a4:
	eW = m.Env.PyObject_GetAttr(m, J, bN)
	a = m.M
	W = eW
	goto a5
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	r = Fn7914(m, I, b+68, -2147483647)
	a = m.M
	if r == 0 {
		y = bR
		z = I
		A = 0
		B = W
		C = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G27
	if aS != eX {
		goto a7
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if bW <= 1073741823 {
		goto a8
	}
	e = r
	goto h
a7:
	eY = m.G26
	if aS != eY {
		goto a9
	}
	eZ = m.G26
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+44))
	e1 = m.T0[e0].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ao = e1
K:
	if ao != 0 {
		goto a2
	}
	bY = r
	bZ = g
	goto t
a8:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	aT = bX
	ap = r
	goto G
a9:
	e2 = m.G10
	if aS == e2 {
		e3 = m.G10
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
		e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ao = e5
		goto K
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[48])))
	e8 = m.Env.PyObject_Format(m, r, e7)
	a = m.M
	ao = e8
	goto K
aY:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ba
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b4, fd)
	a = m.M
	if fe == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b5 = Fn7926(m, aU)
	a = m.M
	if b5 == 0 {
		goto y
	}
	K = b5
	goto F
aZ:
	fi = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	L = fi
	goto a0
a1:
	fj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[49])))
	fk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cb == 0 {
		goto bb
	}
	fl = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, L, ca)
	a = m.M
	X = fl
bc:
	if X != 0 {
		goto bd
	}
	i = K
	j = b8
	k = L
	l = 0
	n = e
	o = g
	goto a
bb:
	fm = m.Env.PyObject_GetAttr(m, L, ca)
	a = m.M
	X = fm
	goto bc
bd:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	s = Fn7914(m, K, b+68, -2147483647)
	a = m.M
	if s == 0 {
		i = K
		j = ce
		k = 0
		l = X
		n = e
		o = g
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto N
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fn = m.G27
	if aV != fn {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if cj <= 1073741823 {
		goto bf
	}
	h = s
l:
	cn = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[45])))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[46])))
	fB = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fA, aX, fB)
	a = m.M
	if ag == 0 {
		goto bg
	}
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		N = ag
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = co + 1
	N = ag
O:
	fF = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[43])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cs == 0 {
		goto bh
	}
	fH = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	O = fH
bi:
	aY = 0
	if O == aY {
		y = aY
		z = N
		A = h
		B = e
		C = g
		goto b
	}
	fJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[50])))
	fK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cu == 0 {
		goto bj
	}
	fL = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, O, ct)
	a = m.M
	Y = fL
bk:
	if Y == 0 {
		i = O
		j = aY
		k = N
		l = h
		n = e
		o = g
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn7914(m, N, b+68, -2147483647)
	a = m.M
	if t != 0 {
		goto bl
	}
	y = Y
	z = N
	A = h
	B = e
	C = g
	goto b
Q:
	if 1073741823 < aW {
		h = ar
		goto l
	}
	cm = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		h = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = ar
	goto l
be:
	fo = m.G26
	if aV != fo {
		goto bm
	}
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
	fr = m.T0[fq].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aq = fr
R:
	if aq != 0 {
		goto bn
	}
	cl = 0
	y = cl
	z = s
	A = cl
	B = e
	C = g
	goto b
bf:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	aW = ck
	ar = s
	goto Q
bm:
	fs = m.G10
	if aV == fs {
		ft = m.G10
		fu = *(*int32)(unsafe.Add(a, uint32(ft)+44))
		fv = m.T0[fu].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		aq = fv
		goto R
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[48])))
	fy = m.Env.PyObject_Format(m, s, fx)
	a = m.M
	aq = fy
	goto R
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = fz
	ar = aq
	goto Q
bg:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bo
	}
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cp, fD)
	a = m.M
	if fE == 0 {
		aI = h
		aJ = e
		aK = g
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cq = Fn7926(m, aX)
	a = m.M
	if cq == 0 {
		aI = h
		aJ = e
		aK = g
		goto f
	}
	N = cq
	goto O
bh:
	fI = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	O = fI
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, O, ct)
	a = m.M
	Y = fM
	goto bk
bl:
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G27
	if aZ != fN {
		goto bp
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if cB <= 1073741823 {
		goto bq
	}
	E = t
m:
	a1 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	au = 7
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = 25
	a3 = 31
	a4 = 2
	cI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = Fn7912(m, b+64, au, f2+f3+f4+9, cH<<(uint(a2)%32)>>(uint(a3)%32)+int32(uint32(cH)>>(uint(a4)%32))&au|(cG<<(uint(a2)%32)>>(uint(a3)%32)+int32(uint32(cG)>>(uint(a4)%32))&au)|(cI<<(uint(a2)%32)>>(uint(a3)%32)+int32(uint32(cI)>>(uint(a4)%32))&au))
	a = m.M
	if av == 0 {
		bo = E
		bp = h
		bq = e
		br = g
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if cN <= 1073741823 {
		goto br
	}
	U = av
	goto e
W:
	if 1073741823 < a0 {
		E = at
		goto m
	}
	cE = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		E = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	E = at
	goto m
bp:
	fO = m.G26
	if aZ != fO {
		goto bs
	}
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	as = fR
X:
	if as != 0 {
		goto bt
	}
	cD = 0
	i = t
	j = cD
	k = cD
	l = h
	n = e
	o = g
	goto a
bq:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	a0 = cC
	at = t
	goto W
bs:
	fS = m.G10
	if aZ == fS {
		fT = m.G10
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		as = fV
		goto X
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[48])))
	fY = m.Env.PyObject_Format(m, t, fX)
	a = m.M
	as = fY
	goto X
bt:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = fZ
	at = as
	goto W
br:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		U = av
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	U = av
	goto e
aS:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bu
	}
	f5 = m.G22
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f6)
	a = m.M
	if f7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cR = Fn7926(m, an)
	a = m.M
	if cR == 0 {
		goto z
	}
	Z = cR
	goto E
aT:
	gb = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	P = gb
	goto aU
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto Z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gg = m.G27
	if a5 != gg {
		goto bw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c8 <= 1073741823 {
		goto bx
	}
	d = u
n:
	db = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[45])))
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[46])))
	gv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gu, a7, gv)
	a = m.M
	if ah == 0 {
		goto by
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		Q = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	Q = ah
aa:
	gz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[43])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dg == 0 {
		goto bz
	}
	gB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	R = gB
bA:
	a8 = 0
	if R == a8 {
		bo = Q
		bp = d
		bq = a8
		br = q
		goto k
	}
	gD = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[49])))
	gE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if di == 0 {
		goto bB
	}
	gF = m.T0[di].(func(*base.Module, int32, int32) int32)(m, R, dh)
	a = m.M
	ab = gF
bC:
	if ab != 0 {
		goto bD
	}
	i = R
	j = Q
	k = 0
	l = d
	n = a8
	o = q
	goto a
bE:
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	u = Fn7914(m, Z, b+68, -2147483647)
	a = m.M
	if u != 0 {
		goto bv
	}
	c1 = 0
	c2 = aa
	c3 = c0
	goto aX
aV:
	gc = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[47])))
	gd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cV == 0 {
		goto bF
	}
	ge = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, P, cU)
	a = m.M
	aa = ge
bG:
	if aa != 0 {
		goto bE
	}
	cW = P
	goto aW
bF:
	gf = m.Env.PyObject_GetAttr(m, P, cU)
	a = m.M
	aa = gf
	goto bG
ac:
	if 1073741823 < a6 {
		d = ax
		goto n
	}
	da = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		d = ax
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = ax
	goto n
bw:
	gh = m.G26
	if a5 != gh {
		goto bH
	}
	gi = m.G26
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+44))
	gk = m.T0[gj].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aw = gk
ad:
	if aw == 0 {
		aL = u
		aM = q
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = gt
	ax = aw
	goto ac
bx:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	a6 = c9
	ax = u
	goto ac
bH:
	gl = m.G10
	if a5 == gl {
		gm = m.G10
		gn = *(*int32)(unsafe.Add(a, uint32(gm)+44))
		gp = m.T0[gn].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		aw = gp
		goto ad
	}
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[48])))
	gs = m.Env.PyObject_Format(m, u, gr)
	a = m.M
	aw = gs
	goto ad
by:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bI
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dd, gx)
	a = m.M
	if gy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	de = Fn7926(m, a7)
	a = m.M
	if de == 0 {
		goto A
	}
	Q = de
	goto aa
bz:
	gC = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	R = gC
	goto bA
bB:
	gG = m.Env.PyObject_GetAttr(m, R, dh)
	a = m.M
	ab = gG
	goto bC
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dl
	v = Fn7914(m, Q, b+68, -2147483647)
	a = m.M
	if v == 0 {
		y = Q
		z = dl
		A = d
		B = ab
		C = q
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gH = m.G27
	if a9 != gH {
		goto bJ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if dq <= 1073741823 {
		goto bK
	}
	f = v
	goto g
bJ:
	gI = m.G26
	if a9 != gI {
		goto bL
	}
	gJ = m.G26
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ay = gL
ah:
	if ay != 0 {
		goto aR
	}
	ds = v
	dt = 0
	du = d
	dv = q
	goto D
bK:
	dr = dq + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	ba = dr
	az = v
	goto C
bL:
	gM = m.G10
	if a9 == gM {
		gN = m.G10
		gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
		gP = m.T0[gO].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		ay = gP
		goto ah
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[48])))
	gS = m.Env.PyObject_Format(m, v, gR)
	a = m.M
	ay = gS
	goto ah
aN:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bM
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dA, gX)
	a = m.M
	if gY == 0 {
		aI = d
		aJ = f
		aK = q
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dB = Fn7926(m, bb)
	a = m.M
	if dB == 0 {
		aI = d
		aJ = f
		aK = q
		goto f
	}
	S = dB
	goto B
aO:
	g2 = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	T = g2
	goto aP
aQ:
	g3 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[50])))
	g4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dG == 0 {
		goto bN
	}
	g5 = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, T, dF)
	a = m.M
	ac = g5
bO:
	if ac == 0 {
		i = S
		j = T
		k = dE
		l = d
		n = f
		o = q
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dI
	if dI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	w = Fn7914(m, S, b+68, -2147483647)
	a = m.M
	if w != 0 {
		goto bP
	}
	i = S
	j = 0
	k = ac
	l = d
	n = f
	o = q
	goto a
bN:
	g6 = m.Env.PyObject_GetAttr(m, T, dF)
	a = m.M
	ac = g6
	goto bO
bP:
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g7 = m.G27
	if bc != g7 {
		goto bQ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if dN <= 1073741823 {
		goto bR
	}
	p = w
o:
	hk = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[54])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dR == 0 {
		goto bS
	}
	hm = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	ad = hm
bT:
	if ad != 0 {
		goto bU
	}
	y = 0
	z = p
	A = d
	B = f
	C = 164
	goto b
al:
	if 1073741823 < bd {
		p = aB
		goto o
	}
	dP = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		p = aB
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = aB
	goto o
bQ:
	g8 = m.G26
	if bc != g8 {
		goto bV
	}
	g9 = m.G26
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+44))
	hb = m.T0[ha].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aA = hb
am:
	if aA == 0 {
		bo = w
		bp = d
		bq = f
		br = q
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = hj
	aB = aA
	goto al
bR:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	bd = dO
	aB = w
	goto al
bV:
	hc = m.G10
	if bc == hc {
		hd = m.G10
		he = *(*int32)(unsafe.Add(a, uint32(hd)+44))
		hf = m.T0[he].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		aA = hf
		goto am
	}
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[48])))
	hi = m.Env.PyObject_Format(m, w, hh)
	a = m.M
	aA = hi
	goto am
bS:
	hn = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	ad = hn
	goto bT
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = Fn7914(m, ad, b+64|4, -2147483648)
	a = m.M
	if be == 0 {
		eh = ad
		goto an
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F != 0 {
		goto bW
	}
	i = be
	j = 0
	k = p
	l = d
	n = f
	o = 164
	goto a
an:
	y = eh
	z = p
	A = d
	B = f
	C = 164
	goto b
bW:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = be
	ho = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[55])))
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dU {
		dV = bf
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dU + 1
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[55])))
	dV = hq
bX:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = dV
	hr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[56])))
	hs = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dW == 0 {
		goto bY
	}
	ht = m.G1
	hu = m.Env.Py_EnterRecursiveCall(m, ht+12782)
	a = m.M
	if hu != 0 {
		eh = F
		goto an
	}
	bh = 0
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, bg, F, bh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dX != 0 {
		x = dX
		goto ap
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv != 0 {
		bn = bh
		goto aq
	}
	hw = m.G1
	hx = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	m.Env.PyErr_SetString(m, hy, hw+51519)
	a = m.M
	bn = bh
aq:
	i = bn
	j = F
	k = p
	l = d
	n = f
	o = 164
	goto a
ap:
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hz = m.G27
	if bj != hz {
		goto bZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d1 <= 1073741823 {
		goto b0
	}
	G = x
p:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	hM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	hO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = 25
	aF = 31
	aG = 2
	aH = 7
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d8 = Fn7912(m, b+64, 9, hO+hP+hQ+hR+12, d5<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d5)>>(uint(aG)%32))&aH|(d4<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d4)>>(uint(aG)%32))&aH)|(d6<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d6)>>(uint(aG)%32))&aH)|(d7<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d7)>>(uint(aG)%32))&aH))
	a = m.M
	if d8 == 0 {
		y = G
		z = p
		A = d
		B = f
		C = q
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto at
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	U = d8
	goto e
bY:
	bi = 0
	dY = m.Env.PyObject_Call(m, bg, F, bi)
	a = m.M
	if dY == bi {
		bn = bi
		goto aq
	}
	x = dY
	goto ap
aw:
	if 1073741823 < bk {
		G = aD
		goto p
	}
	d3 = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		G = aD
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	G = aD
	goto p
bZ:
	hA = m.G26
	if bj != hA {
		goto b1
	}
	hB = m.G26
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+44))
	hD = m.T0[hC].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aC = hD
ax:
	if aC != 0 {
		goto b2
	}
	i = x
	j = 0
	k = p
	l = d
	n = f
	o = 164
	goto a
b0:
	d2 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	bk = d2
	aD = x
	goto aw
b1:
	hE = m.G10
	if bj == hE {
		hF = m.G10
		hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
		hH = m.T0[hG].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aC = hH
		goto ax
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[48])))
	hK = m.Env.PyObject_Format(m, x, hJ)
	a = m.M
	aC = hK
	goto ax
b2:
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = hL
	aD = aC
	goto aw
}
func Fn8690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 27635
	fE = m.G15
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+124861, b)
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
	Fn8573(m, fA+108306, 300, fA+1635)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 27635
	ho = m.G15
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+124861, b+32)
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
	U = Fn8566(m, A, aV, aW)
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
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[60])))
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
	ay = 304
	az = co
	aA = co
h:
	ak = ay
	al = az
	am = 0
	an = aA
c:
	e3 = m.G1
	Fn8573(m, e3+108306, ak, e3+1635)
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
	fI = Fn8678(m, l3, b3, b+80, b+64, l2, aT, fH+109833)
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
	fD = Fn8678(m, l3, b3, b+80, b+64, l2, aT, fC+109833)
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
	Fn8573(m, ff+108306, be, ff+1635)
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
	e8 = 304
	goto N
x:
	cL = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[61])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[62])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[63])))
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
	ba = 308
	goto M
aK:
	cK = m.G1
	Fn8573(m, cK+108306, 301, cK+1635)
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
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[61])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[64])))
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
	cs = Fn8576(m, by)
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
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[60])))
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
	e8 = 305
	goto N
a8:
	f3 = m.Env.PyObject_GetAttr(m, f, cB)
	a = m.M
	W = f3
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[65])))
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
	ay = 305
	az = cJ
	aA = cJ
	goto h
V:
	ay = 308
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
	cO = Fn8576(m, bz)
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
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[68])))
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
	bZ = 308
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
	ay = 310
	az = c
	aA = d
	goto h
aa:
	aM = g
	aN = c
	aO = 0
	aP = d
	aQ = 310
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
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[61])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[61])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[70])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[71])))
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
	y = 310
	goto a
bl:
	c9 = 0
	da = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c9 <= da {
		db = da
		goto bm
	}
	ak = 309
	al = c
	am = c9
	an = d
	goto c
A:
	hh = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[72])))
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
	y = 311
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
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[61])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[70])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[73])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dR == 0 {
		goto bA
	}
	gX = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l, dQ)
	a = m.M
	H = gX
bB:
	dS = 317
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
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[63])))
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
	df = Fn8576(m, aX)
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
	dj = Fn8576(m, bG)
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
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[63])))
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
	a4 = 310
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
	G = Fn8566(m, at, dv, dw)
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
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[61])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[70])))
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
	ak = 311
	al = c
	am = G
	an = d
	goto c
am:
	dI = Fn8576(m, bK)
	a = m.M
	if dI != 0 {
		p = dI
		goto A
	}
	ak = 311
	al = c
	am = G
	an = d
	goto c
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
C:
	ay = 317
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
	dL = Fn8576(m, aX)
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
	eC = 317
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
	dP = Fn8576(m, bL)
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
	I = Fn8566(m, aw, d2, d3)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[61])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[70])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[74])))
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
	aQ = 318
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
	ak = 318
	al = c
	am = I
	an = d
	goto c
at:
	ef = Fn8576(m, bO)
	a = m.M
	if ef != 0 {
		n = ef
		goto ar
	}
	ak = 318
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
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[75])))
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
	aj = 318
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
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[75])))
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
	bZ = 311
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
func Fn8722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, fF, b, ct, a2, cu, bC, cv, bD, cw, bE, cx, fG, fH, bF, cy int32
	var bG, cz, bH, cA, a3, fI, fJ, fK, fL, fM, cB, cC, bI, bJ, fN, bK int32
	var bL, V, W, fO, fP, fQ, fR, cD, bM, h, X, fS, i, fT, Y, bN int32
	var cE, fU, c, Z, aj, cF, cG, cH, fV, bO, fW, ak, cI, cJ, fX, fY int32
	var fZ, f0, f1, cK, cL, cM, j, f2, cN, f3, cO, f4, f5, e, f6, a4 int32
	var cP, cQ, cR, f7, bP, f8, al, cS, cT, f9, ga, gb, gc, gd, cU, cV int32
	var k, ge, cW, gf, cX, gg, gh, l, gi, bQ, cY, cZ, gj, gk, bR, bS int32
	var c0, c1, c2, c3, c4, aa, am, c5, d, c6, c7, c8, c9, gl, gm, gn int32
	var gp, gq, gr, da, db, dc, dd, v, de, df, n, gs, gt, bT, bU, dg int32
	var dh, di, dj, an, ab, dk, dl, f, dm, dn, do, dp, dq, dr, gu, bV int32
	var ds, w, gv, bW, x, gw, dt, bX, du, bY, dv, gx, bZ, o, p, dw int32
	var gy, gz, b0, b1, dx, dy, dz, dA, ac, dB, dC, ao, t, dD, dE, dF int32
	var dG, gA, dH, gB, b2, gC, ap, dI, dJ, gD, gE, gF, gG, gH, dK, dL int32
	var gI, aq, y, b3, b4, gJ, dM, gK, gL, gM, gN, gO, b5, gP, dN, b6 int32
	var dO, gQ, dP, b7, b8, ar, b9, dQ, gR, gS, ca, ad, gT, a5, dR, a6 int32
	var dS, dT, dU, dV, q, gU, dW, gV, dX, gW, gX, g, gY, cb, dY, dZ int32
	var cc, ae, gZ, g0, g1, g2, af, d0, g3, g4, cd, ce, d1, d2, d3, d4 int32
	var z, ag, d5, d6, g5, A, d7, ah, d8, d9, ea, eb, ec, ed, ee, ef int32
	var cf, eg, eh, ei, g6, ej, ek, g7, g8, cg, el, em, en, g9, ch, ha int32
	var as, eo, ep, hb, hc, hd, he, hf, eq, er, r, hg, es, hh, et, hi int32
	var hj, s, hk, eu, ev, ew, hl, hm, ci, cj, ex, ey, ez, eA, ai, eB int32
	var B, eC, hn, C, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, ho int32
	var eO, eP, eQ, eR, a7, eS, eT, eU, eV, eW, eX, ck, cl, cm, eY, eZ int32
	var e0, e1, e2, a8, a9, ba, bb, bc, bd, at, au, av, aw, ax, ay, az int32
	var aA, e3, be, e4, e5, e6, e7, e8, e9, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, fa, fb, aB, aC, aD, aE, aF, D, aG, aH, fc, fd, bo, bp int32
	var bq, br, bs, bt, bu, fe, ff, aI, aJ, aK, aL, aM, aN, cn, co, cp int32
	var cq, cr, aO, aP, aQ, aR, aS, aT, aU, fg, fh, E, F, G, H, I int32
	var J, K, L, N, fi, fj, fk, fl, O, P, Q, R, S, T, U, hp int32
	var u, aV, aW, aX, aY, fm, fn, fo, fp, fq, fr, bv, fs, ft, bw, fu int32
	var fv, bx, fw, fx, aZ, by, hq, hr, hs, bz, fy, fz, bA, fA, fB, bB int32
	var fC, fD, fE, a0, a1 int32
	var ht, hu int64
	_, _ = fK, hs
	cs = 0
	fF = m.G0
	b = fF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ct = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hu
	if l3 == cs {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto d
	}
	if a2 == 0 {
		goto N
	}
	cu = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 27635
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, a3+124861, b)
	a = m.M
e:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bA == 0 {
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fA {
		goto j
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fB
	if fB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bB == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
k:
	fE = m.G1
	Fn8573(m, fE+109225, 798, fE+1635)
	a = m.M
	a0 = b
	a1 = 0
f:
	m.G0 = a0 + 96
	return a1
d:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz == 0 {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fy {
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fz
	if fz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = by + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by + 27635
	hq = m.G15
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, by+124861, b+32)
	a = m.M
	goto d
aD:
	aZ = W + 2
	goto b
aE:
	aZ = W + 3
	goto b
aF:
	aZ = l2 + bJ
	goto b
g:
	bM = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fS = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fS
	i = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[79])))
	Y = Fn8558(m, fT, b+64, 1, i, i)
	a = m.M
	if Y != 0 {
		goto aG
	}
	bN = 0
	O = b
	P = bN
	Q = bN
	R = bN
	S = bM + 1635
	T = i
	U = 801
a:
	hp = m.G1
	Fn8573(m, hp+109225, U, S)
	a = m.M
	u = O
	aV = P
	aW = Q
	aX = R
	aY = T
aH:
	if aV == 0 {
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fm {
		goto l
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fn
	if fn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
l:
	if aW == 0 {
		goto m
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fo {
		goto m
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	if fp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	if aX == 0 {
		goto n
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto n
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(u)+80))
	if bv == 0 {
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fs {
		goto o
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ft
	if ft != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if bw == 0 {
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fv
	if fv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	bx = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if bx == 0 {
		a0 = u
		a1 = aY
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fw {
		a0 = u
		a1 = aY
		goto f
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fx
	if fx != 0 {
		a0 = u
		a1 = aY
		goto f
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	a0 = u
	a1 = aY
	goto f
Q:
	cB = 3
	cC = l2 & cB
	if cC == cB {
		bL = l2
		goto aI
	}
	bI = b + 80 + l2<<2
	bJ = 0
aJ:
	fN = *(*int32)(unsafe.Add(a, uint32(bI)))
	if fN == 0 {
		goto aF
	}
	bK = bJ + 1
	if cC^bK != 3 {
		bI = bI + 4
		bJ = bK
		goto aJ
	}
	bL = l2 + bK
aI:
	if uint32(l2) < 3 {
		goto g
	}
	V = b + 80 + bL<<2
	W = bL
aK:
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if fO == 0 {
		aZ = W
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if fP != 0 {
		goto aL
	}
	aZ = W + 1
	goto b
aA:
	fL = m.G1
	fM = Fn8678(m, l3, cu, b+64, b+80, l2, a2, fL+109833)
	a = m.M
	if fM < 0 {
		goto d
	}
	goto Q
N:
	if l2 != 3 {
		goto aC
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cy {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cy + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cz + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	goto g
O:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	fG = m.G1
	fH = Fn8678(m, l3, cu, b+64, b+80, l2, a2, fG+109833)
	a = m.M
	if fH < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto Q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	goto O
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	goto P
aL:
	fQ = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if fQ == 0 {
		goto aD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if fR == 0 {
		goto aE
	}
	cD = W + 4
	if cD != 3 {
		V = V + 16
		W = cD
		goto aK
	}
	goto g
aG:
	cE = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[78])))
	c = Fn8559(m, Y, fU)
	a = m.M
	if c != 0 {
		goto aS
	}
	Z = 0
	bf = Z
	bg = Z
	bh = Z
	bi = Z
	bj = Z
	bk = Z
	bl = cE + 1635
	bm = Y
	bn = 801
aT:
	fa = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fa {
		aB = bf
		aC = bg
		aD = bh
		aE = bi
		aF = bj
		D = bk
		aG = bl
		aH = bn
		goto q
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fb
	if fb != 0 {
		aB = bf
		aC = bg
		aD = bh
		aE = bi
		aF = bj
		D = bk
		aG = bl
		aH = bn
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aB = bf
	aC = bg
	aD = bh
	aE = bi
	aF = bj
	D = bk
	aG = bl
	aH = bn
q:
	if D == 0 {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto r
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if aD == 0 {
		aI = aB
		aJ = aC
		aK = aE
		aL = aF
		aM = aG
		aN = aH
		goto s
	}
	bo = aB
	bp = aC
	bq = aD
	br = aE
	bs = aF
	bt = aG
	bu = aH
aU:
	fe = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fe {
		aI = bo
		aJ = bp
		aK = br
		aL = bs
		aM = bt
		aN = bu
		goto s
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ff
	if ff != 0 {
		aI = bo
		aJ = bp
		aK = br
		aL = bs
		aM = bt
		aN = bu
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aI = bo
	aJ = bp
	aK = br
	aL = bs
	aM = bt
	aN = bu
s:
	cn = 0
	if aJ == cn {
		E = aI
		F = cn
		G = b
		H = c
		I = aK
		J = aL
		K = aM
		L = i
		N = aN
		goto t
	}
	aO = aI
	aP = aJ
	aQ = cn
	aR = aK
	aS = aL
	aT = aM
	aU = aN
R:
	fg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fg {
		E = aO
		F = aQ
		G = b
		H = c
		I = aR
		J = aS
		K = aT
		L = i
		N = aU
		goto t
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fh
	if fh != 0 {
		E = aO
		F = aQ
		G = b
		H = c
		I = aR
		J = aS
		K = aT
		L = i
		N = aU
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	E = aO
	F = aQ
	G = b
	H = c
	I = aR
	J = aS
	K = aT
	L = i
	N = aU
t:
	if E == 0 {
		goto u
	}
	fi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fi {
		goto u
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fj
	if fj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if F == 0 {
		O = G
		P = H
		Q = I
		R = J
		S = K
		T = L
		U = N
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fk {
		O = G
		P = H
		Q = I
		R = J
		S = K
		T = L
		U = N
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fl
	if fl != 0 {
		O = G
		P = H
		Q = I
		R = J
		S = K
		T = L
		U = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	O = G
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	goto a
v:
	cr = 0
	aO = cr
	aP = e
	aQ = co
	aR = cr
	aS = cr
	aT = cp
	aU = cq
	goto R
aS:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	if aj == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		goto S
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	cH = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[61])))
	bO = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[70])))
	fW = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bO, fW)
	a = m.M
	if ak == 0 {
		goto aV
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cI {
		j = ak
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI + 1
	j = ak
T:
	f2 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[80])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cO == 0 {
		goto aW
	}
	f4 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, j, cN)
	a = m.M
	e = f4
aX:
	f6 = m.G1
	if e != 0 {
		goto aY
	}
	a4 = 0
	bo = a4
	bp = a4
	bq = j
	br = a4
	bs = a4
	bt = f6 + 1635
	bu = 804
	goto aU
aV:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto U
	}
	fX = m.G1
	fY = m.G22
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cJ, fZ)
	a = m.M
	if f0 != 0 {
		goto aZ
	}
	cL = fX + 1635
a0:
	cM = 0
	O = b
	P = c
	Q = cM
	R = cM
	S = cL
	T = i
	U = 804
	goto a
U:
	f1 = m.G1
	cK = Fn8576(m, bO)
	a = m.M
	if cK != 0 {
		j = cK
		goto T
	}
	cL = f1 + 1635
	goto a0
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aW:
	f5 = m.Env.PyObject_GetAttr(m, j, cN)
	a = m.M
	e = f5
	goto aX
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto V
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	cR = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[61])))
	bP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bP, f8)
	a = m.M
	if al == 0 {
		goto a1
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		k = al
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cS + 1
	k = al
W:
	ge = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[82])))
	gf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cX == 0 {
		goto a2
	}
	gg = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, k, cW)
	a = m.M
	l = gg
a3:
	gi = m.G1
	bQ = 804
	if l != 0 {
		goto a4
	}
	co = k
	cp = gi + 1635
	cq = bQ
	goto v
a1:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto X
	}
	f9 = m.G1
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_GivenExceptionMatches(m, cT, gb)
	a = m.M
	if gc != 0 {
		goto a5
	}
	cV = f9 + 1635
a6:
	co = 0
	cp = cV
	cq = 804
	goto v
X:
	gd = m.G1
	cU = Fn8576(m, bP)
	a = m.M
	if cU != 0 {
		k = cU
		goto W
	}
	cV = gd + 1635
	goto a6
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a2:
	gh = m.Env.PyObject_GetAttr(m, k, cW)
	a = m.M
	l = gh
	goto a3
a4:
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cY {
		goto Y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cZ
	if cZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	gj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gk = m.G12
	if gj == gk {
		goto a7
	}
	c4 = b + 68
	aa = 0
	am = l
	c5 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	d = Fn8566(m, am, c4, c5)
	a = m.M
	if aa == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		goto Z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	gl = m.G1
	if d != 0 {
		goto a9
	}
	co = 0
	cp = gl + 1635
	cq = bQ
	goto v
a7:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c0 + 1
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c1 + 1
bb:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto aa
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	c4 = b + 64
	aa = bS
	am = bR
	c5 = 2
	goto a8
a9:
	gm = m.G18
	if d == gm {
		goto ab
	}
	gn = m.G17
	if d == gn {
		goto ab
	}
	gp = m.G5
	if d != gp {
		goto bc
	}
ab:
	gq = m.G18
	dd = base.B2i32(d == gq)
bd:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd != 0 {
		goto be
	}
	if 1073741823 < v {
		goto ac
	}
	de = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < df {
		n = X
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = df + 1
	n = X
c:
	gs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gt = m.G12
	if gs == gt {
		goto bf
	}
	an = e
	ab = 0
	dk = b + 68
	dl = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	f = Fn8566(m, an, dk, dl)
	a = m.M
	if ab == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto ad
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	gu = m.G1
	if f != 0 {
		goto bh
	}
	O = b
	P = c
	Q = 0
	R = 0
	S = gu + 1635
	T = i
	U = 804
	goto a
bc:
	gr = m.G1
	da = 0
	db = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if da <= db {
		dd = db
		goto bd
	}
	dc = 0
	aO = d
	aP = e
	aQ = dc
	aR = dc
	aS = da
	aT = gr + 1635
	aU = bQ
	goto R
be:
	if 1073741823 < v {
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	if v == 1073741823 {
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = d
	goto c
bf:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dg {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dg + 1
bi:
	dh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dh {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dh + 1
bj:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		goto af
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	an = bT
	ab = bU
	dk = b + 64
	dl = 2
	goto bg
bh:
	bV = b + 68
	if f != 0 {
		goto bk
	}
	ds = 804
bl:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bW = gv
bm:
	x = *(*int32)(unsafe.Add(a, uint32(bW)))
	if x == 0 {
		goto bn
	}
	gw = m.G5
	if x != gw {
		goto bo
	}
bn:
	dt = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if dt != 0 {
		bW = dt
		goto bm
	}
	bX = 0
	bZ = bX
	o = bX
	p = bX
bp:
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dw + 1
bq:
	gy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gz = m.G12
	if gy == gz {
		goto br
	}
	ac = 0
	dB = bV
	dC = -2147483647
	ao = h
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	t = Fn8566(m, ao, dB, dC)
	a = m.M
	if ac == 0 {
		goto z
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dD {
		goto z
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dE
	if dE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto ag
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	gA = m.G1
	if t == 0 {
		goto bt
	}
	dH = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[61])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[70])))
	gC = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gB, b2, gC)
	a = m.M
	if ap == 0 {
		goto bu
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		q = ap
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI + 1
	q = ap
ah:
	gU = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[83])))
	gV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dX == 0 {
		goto bv
	}
	gW = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, q, dW)
	a = m.M
	g = gW
bw:
	gY = m.G1
	cb = 814
	if g != 0 {
		goto bx
	}
	eY = 0
	eZ = q
	e0 = gY + 1635
	e1 = cb
by:
	e2 = 0
	a8 = eY
	a9 = eZ
	ba = e2
	bb = e2
	bc = e0
	bd = e1
A:
	at = a8
	au = a9
	av = ba
	aw = t
	ax = bb
	ay = bc
	az = 0
	aA = bd
B:
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	be = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = bZ
	if be == 0 {
		goto C
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e4 {
		goto C
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e5
	if e5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
C:
	if o == 0 {
		goto D
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e6 {
		goto D
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e7
	if e7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto E
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if az == 0 {
		aB = at
		aC = au
		aD = av
		aE = f
		aF = aw
		D = ax
		aG = ay
		aH = aA
		goto q
	}
	bf = at
	bg = au
	bh = av
	bi = f
	bj = aw
	bk = ax
	bl = ay
	bm = az
	bn = aA
	goto aT
bk:
	ds = 0
	goto bl
bo:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = du + 1
bz:
	bY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dv + 1
bA:
	gx = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	bZ = x
	o = bY
	p = gx
	goto bp
br:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dx {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dx + 1
bB:
	dy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dy {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dy + 1
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	ac = b1
	dB = b + 64
	dC = 2
	ao = b0
	goto bs
F:
	eY = ck
	eZ = 0
	e0 = cl
	e1 = cm
	goto by
aj:
	eR = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bZ
	if a7 == 0 {
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eS {
		goto G
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eT
	if eT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eU {
		goto H
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eV
	if eV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if p == 0 {
		goto I
	}
	eW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eW {
		goto I
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eX
	if eX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	u = b
	aV = c
	aW = f
	aX = eQ
	aY = eP
	goto aH
ak:
	ck = 0
	cl = dV
	cm = 814
	goto F
bt:
	dL = 0
	gI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if aq != 0 {
		goto bD
	}
	b7 = gI + 1635
	b8 = 808
al:
	ar = 0
	at = dL
	au = ar
	av = ar
	aw = ar
	ax = ar
	ay = b7
	az = ar
	aA = b8
	goto B
bu:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto am
	}
	gD = m.G1
	gE = m.G22
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, dJ, gF)
	a = m.M
	if gG != 0 {
		goto bE
	}
	dV = gD + 1635
	goto ak
am:
	gH = m.G1
	dK = Fn8576(m, b2)
	a = m.M
	if dK != 0 {
		q = dK
		goto ah
	}
	dV = gH + 1635
	goto ak
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
h:
	dU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dU + 1
bF:
	eP = f
	eQ = 0
	goto aj
an:
	dS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dS {
		goto h
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dT
	if dT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto h
J:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dR
	if a5 == dR {
		goto h
	}
	a6 = a5
	goto an
K:
	ad = 0
	if ca == ad {
		at = dL
		au = ad
		av = ad
		aw = ad
		ax = ad
		ay = b4
		az = ad
		aA = b3
		goto B
	}
	gT = *(*int32)(unsafe.Add(a, uint32(w)+88))
	a5 = gT
	goto J
i:
	gS = m.Env.PyErr_GivenExceptionMatches(m, y, c)
	a = m.M
	ca = gS
	goto K
bG:
	b9 = y
bH:
	if b9 == 0 {
		goto bI
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if dQ != c {
		b9 = dQ
		goto bH
	}
	a5 = aq
	goto J
bD:
	y = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if y == c {
		*(*int32)(unsafe.Add(a, uint32(w)+88)) = 0
		a6 = aq
		goto an
	}
	if t != 0 {
		goto bJ
	}
	b3 = 808
bK:
	if t != 0 {
		goto bL
	}
	b4 = gA + 1635
bM:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gJ)+84))
	if dM&67108864 == 0 {
		goto bN
	}
	gK = Fn8687(m, y, c)
	a = m.M
	ca = gK
	goto K
bJ:
	b3 = ds
	goto bK
bL:
	b4 = 0
	goto bM
bN:
	gL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+84))
	if -1 < gM {
		goto i
	}
	if -1 < dM {
		goto i
	}
	gN = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if gN&1073741824 == 0 {
		goto i
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if gO&64 == 0 {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if b5 == 0 {
		goto bG
	}
	gP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if !(1 <= dN) {
		b7 = gP + 1635
		b8 = 808
		goto al
	}
	b6 = b5 + 16
	dO = dN
bO:
	gQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if gQ == c {
		a5 = aq
		goto J
	}
	dP = dO + -1
	if dP != 0 {
		b6 = b6 + 4
		dO = dP
		goto bO
	}
	b7 = b4
	b8 = b3
	goto al
bI:
	gR = m.G24
	ca = base.B2i32(c == gR)
	goto K
bv:
	gX = m.Env.PyObject_GetAttr(m, q, dW)
	a = m.M
	g = gX
	goto bw
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	cc = 0
	ae = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[84])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[85])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[61])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	af = Fn8563(m, ae+897120, cc, gZ, cc, g0, g1, g2)
	a = m.M
	if af == 0 {
		d0 = 0
		a8 = cc
		a9 = d0
		ba = d0
		bb = g
		bc = ae + 1635
		bd = 815
		goto A
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g4 = m.G12
	if g3 == g4 {
		goto bP
	}
	z = 0
	ag = g
	d5 = -2147483648
	d6 = bV
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	g5 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[87])))
	if A == 0 {
		eg = af
		eh = z
		ei = ag
		goto bR
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d7 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = d7 + 1
bS:
	ah = m.Env.PyObject_Vectorcall(m, ag, d6, d5, A)
	a = m.M
	if z == 0 {
		goto L
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d8 {
		goto L
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d9
	if d9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		goto ap
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eb
	if eb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	ec = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		goto ar
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ef
	if ef != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	if ah != 0 {
		goto bT
	}
	cf = 0
	eg = cf
	eh = cf
	ei = cf
bR:
	g6 = m.G1
	a8 = 0
	a9 = eg
	ba = eh
	bb = ei
	bc = g6 + 1635
	bd = cb
	goto A
bP:
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < d1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = d1 + 1
bU:
	d2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < d2 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = d2 + 1
bV:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	z = ce
	ag = cd
	d5 = 1
	d6 = b + 64
	goto bQ
bT:
	ej = 0
	ek = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[88])))
	g8 = m.Env.PyObject_SetItem(m, f, g7, ah)
	a = m.M
	if !(ej <= g8) {
		cg = 0
		at = ej
		au = cg
		av = cg
		aw = t
		ax = cg
		ay = ek + 1635
		az = ah
		aA = cb
		goto B
	}
	el = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < el {
		goto at
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = em
	if em != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	en = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[61])))
	ch = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[70])))
	ha = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g9, ch, ha)
	a = m.M
	if as == 0 {
		goto bW
	}
	eo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eo {
		r = as
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eo + 1
	r = as
au:
	hg = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[89])))
	hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if et == 0 {
		goto bX
	}
	hi = m.T0[et].(func(*base.Module, int32, int32) int32)(m, r, es)
	a = m.M
	s = hi
bY:
	hk = m.G1
	eu = 817
	if s != 0 {
		goto bZ
	}
	ck = r
	cl = hk + 1635
	cm = eu
	goto F
bW:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto av
	}
	hb = m.G1
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_GivenExceptionMatches(m, ep, hd)
	a = m.M
	if he != 0 {
		goto b0
	}
	er = hb + 1635
b1:
	ck = 0
	cl = er
	cm = 817
	goto F
av:
	hf = m.G1
	eq = Fn8576(m, ch)
	a = m.M
	if eq != 0 {
		r = eq
		goto au
	}
	er = hf + 1635
	goto b1
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bX:
	hj = m.Env.PyObject_GetAttr(m, r, es)
	a = m.M
	s = hj
	goto bY
bZ:
	ev = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	hl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hm = m.G12
	if hl == hm {
		goto b2
	}
	ai = s
	eB = -2147483648
	B = 0
	eC = bV
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	hn = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[90])))
	if C == 0 {
		eM = ai
		eN = B
		goto b4
	}
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eD + 1
b5:
	eE = m.Env.PyObject_Vectorcall(m, ai, eC, eB, C)
	a = m.M
	if B == 0 {
		goto M
	}
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	eJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	if eE != 0 {
		eP = eE
		eQ = t
		goto aj
	}
	eL = 0
	eM = eL
	eN = eL
b4:
	ho = m.G1
	eO = 0
	a8 = eO
	a9 = eM
	ba = eO
	bb = eN
	bc = ho + 1635
	bd = eu
	goto A
b2:
	ci = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ex {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ex + 1
b6:
	ey = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ey {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ey + 1
b7:
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ez {
		goto az
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	if eA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	ai = ci
	eB = 1
	B = cj
	eC = b + 64
	goto b3
}
func Fn9854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fM, b, bT, aJ, bU, a4, bV, a5, bW, a6, bX, fN, fO, a7, bY int32
	var a8, bZ, a9, b0, aK, fP, fQ, fR, fS, fT, b1, b2, ba, bb, fU, bc int32
	var bd, ad, ae, fV, fW, fX, fY, b3, b4, af, fZ, be, f0, ao, b5, b6 int32
	var f1, f2, f3, b7, i, f4, b8, f5, b9, f6, f7, c, j, ca, cb, f8 int32
	var cc, f9, cd, ga, gb, e, s, ce, gc, bf, gd, ap, cf, cg, ge, gf int32
	var gg, ch, k, gh, ci, gi, cj, gj, gk, d, aq, ck, cl, cm, gl, bg int32
	var gm, ar, cn, co, gn, gp, gq, cp, l, gr, cq, gs, cr, gt, gu, g int32
	var bh, cs, ct, cu, gv, cv, gw, cw, gx, gy, v, gz, gA, bi, bj, cx int32
	var cy, cz, cA, w, cB, ag, cC, gB, x, cD, as, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, bk, cM, cN, cO, cP, gC, bl, gD, at, cQ, cR, gE, gF int32
	var gG, cS, n, gH, cT, gI, cU, gJ, gK, o, cV, bm, cW, cX, gL, gM int32
	var bn, bo, cY, cZ, c0, c1, ah, c2, y, c3, c4, gN, z, c5, bp, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, A, dg, gO, gP, bq, br, dh int32
	var di, dj, dk, dl, dm, ai, B, bs, gQ, gR, C, dn, t, do, dp, dq int32
	var dr, ds, dt, du, dv, bt, dw, dx, dy, au, dz, gS, bu, gT, av, dA int32
	var dB, gU, gV, gW, dC, p, gX, dD, gY, dE, gZ, g0, f, aL, dF, dG int32
	var dH, g1, bv, g2, aw, dI, dJ, g3, g4, g5, dK, q, g6, dL, g7, dM int32
	var g8, g9, r, dN, dO, dP, dQ, ha, hb, bw, bx, dR, dS, dT, dU, D int32
	var dV, dW, aj, dX, hc, E, dY, ak, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, aM, hd, he, by, bz, d8, d9, ea, eb, ec, F, ed, al, hf, hg int32
	var G, ee, am, ef, eg, eh, ei, ej, ek, el, em, bA, en, eo, ep, eq int32
	var hh, hi, bB, bC, er, es, et, eu, ev, h, ew, an, hj, H, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bD int32
	var bE, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, ax, bF, bG, bH int32
	var bI, bJ, bK, bL, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, ay, bM, bN, bO, bP, bQ, bR, az, aA, aB, aC, aD, aE, aF int32
	var fd, I, J, K, L, u, N, O, P, Q, R, S, fe, ff, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, fg, fh, T, U, V, W, X, Y int32
	var Z, aa, ab, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, ac, fy, aG, aX, fz, fA, aY, fB, fC, aZ, fD, fE, aH int32
	var a0, hk, hl, hm, a1, fF, fG, a2, fH, fI, a3, fJ, fK, fL, aI int32
	var hn, ho int64
	_, _ = fR, hm
	bS = 0
	fM = m.G0
	b = fM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bT = m.G1
	hn = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ho
	if l3 == bS {
		goto C
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto C
	}
	bU = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 27635
	fP = m.G15
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, aK+124861, b)
	a = m.M
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a2 == 0 {
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fH {
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fI
	if fI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 0 {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fJ {
		goto j
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fK
	if fK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
j:
	fL = m.G1
	Fn9657(m, fL+109296, 2140, fL+2429)
	a = m.M
	aI = 0
f:
	m.G0 = b + 96
	return aI
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 == 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto e
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0 + 27635
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, a0+124861, b+32)
	a = m.M
	goto d
aD:
	aH = ae + 2
	goto b
aE:
	aH = ae + 3
	goto b
aF:
	aH = l2 + bb
	goto b
g:
	b4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[93])))
	be = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[94])))
	f0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, be, f0)
	a = m.M
	if ao == 0 {
		goto aG
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b5 {
		i = ao
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b5 + 1
	i = ao
F:
	f4 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[95])))
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if b9 == 0 {
		goto aH
	}
	f6 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, i, b8)
	a = m.M
	c = f6
aI:
	if c != 0 {
		goto aJ
	}
	j = 0
	I = j
	J = j
	K = j
	L = j
	u = i
	N = j
	O = j
	P = 2142
	Q = j
	R = j
	S = j
c:
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fe {
		goto G
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	if ff != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if Q == 0 {
		T = I
		U = J
		V = K
		W = L
		X = N
		Y = O
		Z = P
		aa = R
		ab = S
		goto k
	}
	aN = I
	aO = J
	aP = K
	aQ = L
	aR = N
	aS = O
	aT = P
	aU = Q
	aV = R
	aW = S
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fg {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = aS
		Z = aT
		aa = aV
		ab = aW
		goto k
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fh
	if fh != 0 {
		T = aN
		U = aO
		V = aP
		W = aQ
		X = aR
		Y = aS
		Z = aT
		aa = aV
		ab = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	T = aN
	U = aO
	V = aP
	W = aQ
	X = aR
	Y = aS
	Z = aT
	aa = aV
	ab = aW
k:
	if ab == 0 {
		goto l
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fi {
		goto l
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fj
	if fj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	if aa == 0 {
		goto m
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fk {
		goto m
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fl
	if fl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	if U == 0 {
		goto n
	}
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto n
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if X == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	if T == 0 {
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	if V == 0 {
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fs {
		goto q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ft
	if ft != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	if W == 0 {
		goto r
	}
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		goto r
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if Y == 0 {
		ac = Z
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fw {
		ac = Z
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fx
	if fx != 0 {
		ac = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	ac = Z
a:
	fy = m.G1
	Fn9657(m, fy+109296, ac, fy+2429)
	a = m.M
	aG = 0
aL:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fA
	if fA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto t
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fB {
		goto t
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fC
	if fC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		aI = aG
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fD {
		aI = aG
		goto f
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	if fE != 0 {
		aI = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aI = aG
	goto f
H:
	b1 = 3
	b2 = l2 & b1
	if b2 == b1 {
		bd = l2
		goto aM
	}
	ba = b + 64 + l2<<2
	bb = 0
aN:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fU == 0 {
		goto aF
	}
	bc = bb + 1
	if b2^bc != 3 {
		ba = ba + 4
		bb = bc
		goto aN
	}
	bd = l2 + bc
aM:
	if uint32(l2) < 3 {
		goto g
	}
	ad = b + 64 + bd<<2
	ae = bd
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fV == 0 {
		aH = ae
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if fW != 0 {
		goto aP
	}
	aH = ae + 1
	goto b
aA:
	fS = m.G1
	fT = Fn9762(m, l3, bU, b+80, b+64, l2, aJ, fS+109833)
	a = m.M
	if fT < 0 {
		goto d
	}
	goto H
C:
	if l2 != 3 {
		goto aC
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bY {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bY + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bZ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bZ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	goto g
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	fN = m.G1
	fO = Fn9762(m, l3, bU, b+80, b+64, l2, aJ, fN+109833)
	a = m.M
	if fO < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto H
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bW + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	goto D
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	goto E
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if fX == 0 {
		goto aD
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	if fY == 0 {
		goto aE
	}
	b3 = ae + 4
	if b3 != 3 {
		ad = ad + 16
		ae = b3
		goto aO
	}
	goto g
aG:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto I
	}
	f1 = m.G22
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, b6, f2)
	a = m.M
	if f3 != 0 {
		goto aW
	}
	ac = 2142
	goto a
I:
	b7 = Fn9660(m, be)
	a = m.M
	if b7 != 0 {
		i = b7
		goto F
	}
	ac = 2142
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aH:
	f7 = m.Env.PyObject_GetAttr(m, i, b8)
	a = m.M
	c = f7
	goto aI
aJ:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto J
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	f8 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[96])))
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cd == 0 {
		goto aX
	}
	ga = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, af, cc)
	a = m.M
	e = ga
aY:
	if e != 0 {
		goto aZ
	}
	s = 0
	aN = s
	aO = s
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = 2143
	aU = c
	aV = s
	aW = s
	goto aK
aX:
	gb = m.Env.PyObject_GetAttr(m, af, cc)
	a = m.M
	e = gb
	goto aY
aZ:
	ce = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[93])))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[94])))
	gd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gc, bf, gd)
	a = m.M
	if ap == 0 {
		goto a0
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cf {
		k = ap
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cf + 1
	k = ap
K:
	gh = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[97])))
	gi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gi)+72))
	if cj == 0 {
		goto a1
	}
	gj = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	d = gj
a2:
	if d != 0 {
		goto a3
	}
	aq = 0
	az = aq
	aA = k
	aB = aq
	aC = aq
	aD = aq
	aE = aq
	aF = 2144
h:
	fd = 0
	I = az
	J = aA
	K = aB
	L = aC
	u = e
	N = aD
	O = aE
	P = aF
	Q = c
	R = fd
	S = fd
	goto c
u:
	az = bM
	aA = 0
	aB = bN
	aC = bO
	aD = bP
	aE = bQ
	aF = bR
	goto h
L:
	ay = 0
	bM = ay
	bN = ay
	bO = ay
	bP = ay
	bQ = ay
	bR = 2144
	goto u
a0:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a4
	}
	ge = m.G22
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cg, gf)
	a = m.M
	if gg == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	ch = Fn9660(m, bf)
	a = m.M
	if ch == 0 {
		goto L
	}
	k = ch
	goto K
a1:
	gk = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	d = gk
	goto a2
a3:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	cm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[93])))
	bg = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[94])))
	gm = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bg, gm)
	a = m.M
	if ar == 0 {
		goto a5
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		l = ar
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cn + 1
	l = ar
N:
	gr = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[98])))
	gs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cr == 0 {
		goto a6
	}
	gt = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, l, cq)
	a = m.M
	g = gt
a7:
	bh = 2146
	if g != 0 {
		goto a8
	}
	cs = 0
	e9 = l
	fa = cs
	fb = cs
	fc = bh
a9:
	bM = 0
	bN = e9
	bO = fa
	bP = d
	bQ = fb
	bR = fc
	goto u
O:
	e9 = 0
	fa = e6
	fb = e7
	fc = e8
	goto a9
P:
	e5 = 0
	e6 = e5
	e7 = e5
	e8 = 2146
	goto O
a5:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto ba
	}
	gn = m.G22
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, co, gp)
	a = m.M
	if gq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cp = Fn9660(m, bg)
	a = m.M
	if cp == 0 {
		goto P
	}
	l = cp
	goto N
a6:
	gu = m.Env.PyObject_GetAttr(m, l, cq)
	a = m.M
	g = gu
	goto a7
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto Q
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	gv = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[99])))
	gw = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cw == 0 {
		goto bb
	}
	gx = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, af, cv)
	a = m.M
	v = gx
bc:
	if v != 0 {
		goto bd
	}
	e6 = g
	e7 = 0
	e8 = bh
	goto O
bb:
	gy = m.Env.PyObject_GetAttr(m, af, cv)
	a = m.M
	v = gy
	goto bc
bd:
	gz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gA = m.G12
	if gz == gA {
		goto be
	}
	w = 0
	cB = b + 84
	ag = g
	cC = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	gB = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[100])))
	if x == 0 {
		cM = w
		cN = v
		cO = ag
		goto bg
	}
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cD + 1
bh:
	as = m.Env.PyObject_Vectorcall(m, ag, cB, cC, x)
	a = m.M
	if w == 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto v
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto S
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	if as != 0 {
		goto bi
	}
	bk = 0
	cM = bk
	cN = bk
	cO = bk
bg:
	bM = cM
	bN = cN
	bO = cO
	bP = d
	bQ = 0
	bR = bh
	goto u
be:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	w = bj
	cB = b + 80
	ag = bi
	cC = 1
	goto bf
bi:
	cP = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[93])))
	bl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[94])))
	gD = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gC, bl, gD)
	a = m.M
	if at == 0 {
		goto bl
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cQ {
		n = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cQ + 1
	n = at
V:
	gH = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[101])))
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cU == 0 {
		goto bm
	}
	gJ = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, n, cT)
	a = m.M
	o = gJ
bn:
	cV = 2147
	if o != 0 {
		goto bo
	}
	bm = 0
	az = bm
	aA = as
	aB = n
	aC = bm
	aD = d
	aE = bm
	aF = cV
	goto h
W:
	e4 = 0
	az = e4
	aA = as
	aB = e4
	aC = e1
	aD = d
	aE = e2
	aF = e3
	goto h
X:
	e0 = 0
	e1 = e0
	e2 = e0
	e3 = 2147
	goto W
bl:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bp
	}
	gE = m.G22
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cR, gF)
	a = m.M
	if gG == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cS = Fn9660(m, bl)
	a = m.M
	if cS == 0 {
		goto X
	}
	n = cS
	goto V
bm:
	gK = m.Env.PyObject_GetAttr(m, n, cT)
	a = m.M
	o = gK
	goto bn
bo:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	gL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gM = m.G12
	if gL == gM {
		goto bq
	}
	ah = o
	c2 = b + 84
	y = 0
	c3 = -2147483648
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	c4 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gN
	z = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[103])))
	if z == 0 {
		dd = ah
		de = y
		goto bs
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c5 + 1
bt:
	bp = m.Env.PyObject_Vectorcall(m, ah, c2, c3, z)
	a = m.M
	if y == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c6 {
		goto w
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c7
	if c7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto Z
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Z:
	da = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < da {
		goto aa
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = db
	if db != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aa:
	if bp != 0 {
		goto bu
	}
	dc = 0
	dd = dc
	de = dc
bs:
	df = 0
	az = dd
	aA = as
	aB = df
	aC = df
	aD = d
	aE = de
	aF = cV
	goto h
bq:
	bn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cY {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cY + 1
bv:
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cZ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cZ + 1
bw:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	ah = bn
	c2 = b + 80
	y = bo
	c3 = 1
	goto br
bu:
	A = m.Env.PyList_New(m, int32(2))
	a = m.M
	if A == 0 {
		e1 = bp
		e2 = 0
		e3 = 2145
		goto W
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(dg))) = as
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G12
	if gO == gP {
		goto bx
	}
	dl = b + 80 | 4
	dm = -2147483647
	ai = d
	B = 0
by:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	bs = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gR
	C = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[106])))
	if C == 0 {
		dw = A
		dx = ai
		dy = B
		goto bz
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dn + 1
bA:
	t = m.Env.PyObject_Vectorcall(m, ai, dl, dm, C)
	a = m.M
	if B == 0 {
		goto x
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dq {
		goto ac
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dr
	if dr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	ds = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	du = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if t != 0 {
		goto bB
	}
	bt = 0
	dw = bt
	dx = bt
	dy = bt
bz:
	au = 0
	I = dw
	J = au
	K = au
	L = au
	u = e
	N = dx
	O = au
	P = 2144
	Q = c
	R = dy
	S = au
	goto c
bx:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dh + 1
bC:
	di = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < di {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto af
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if dk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	dl = b + 80
	dm = 2
	ai = bq
	B = br
	goto by
bB:
	dz = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[93])))
	bu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[94])))
	gT = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bu, gT)
	a = m.M
	if av == 0 {
		goto bE
	}
	dA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dA {
		p = av
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dA + 1
	p = av
ag:
	gX = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[107])))
	gY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dE == 0 {
		goto bF
	}
	gZ = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, p, dD)
	a = m.M
	f = gZ
bG:
	if f != 0 {
		goto bH
	}
	aL = 0
	bF = p
	bG = aL
	bH = aL
	bI = aL
	bJ = aL
	bK = 2152
	bL = c
ah:
	eZ = 0
	I = bF
	J = eZ
	K = bG
	L = bH
	u = e
	N = bI
	O = bJ
	P = bK
	Q = bL
	R = eZ
	S = t
	goto c
ai:
	ax = 0
	bF = ax
	bG = ax
	bH = ax
	bI = ax
	bJ = ax
	bK = 2152
	bL = c
	goto ah
bE:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bI
	}
	gU = m.G22
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dB, gV)
	a = m.M
	if gW == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dC = Fn9660(m, bu)
	a = m.M
	if dC == 0 {
		goto ai
	}
	p = dC
	goto ag
bF:
	g0 = m.Env.PyObject_GetAttr(m, p, dD)
	a = m.M
	f = g0
	goto bG
bH:
	dF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dF {
		goto aj
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dG
	if dG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	dH = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[93])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[94])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bv, g2)
	a = m.M
	if aw == 0 {
		goto bJ
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dI {
		q = aw
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI + 1
	q = aw
ak:
	g6 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[101])))
	g7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dM == 0 {
		goto bK
	}
	g8 = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, q, dL)
	a = m.M
	r = g8
bL:
	dN = 2153
	if r != 0 {
		goto bM
	}
	dO = 0
	eO = q
	eP = dO
	eQ = dO
	eR = dN
bN:
	eS = 0
	eT = eO
	eU = eP
	eV = eQ
	eW = eR
	eX = f
bO:
	eY = 0
	I = eS
	J = eY
	K = eT
	L = eU
	u = e
	N = eY
	O = eV
	P = eW
	Q = c
	R = eX
	S = t
	goto c
al:
	bE = 0
	eO = bE
	eP = bE
	eQ = bE
	eR = 2153
	goto bN
bJ:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bP
	}
	g3 = m.G22
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g4)
	a = m.M
	if g5 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dK = Fn9660(m, bv)
	a = m.M
	if dK == 0 {
		goto al
	}
	q = dK
	goto ak
bK:
	g9 = m.Env.PyObject_GetAttr(m, q, dL)
	a = m.M
	r = g9
	goto bL
bM:
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dP {
		goto am
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dQ
	if dQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ha = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hb = m.G12
	if ha == hb {
		goto bQ
	}
	D = 0
	dV = b + 84
	dW = -2147483648
	aj = r
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	dX = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hc
	E = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[103])))
	if E == 0 {
		d6 = D
		d7 = aj
		goto bS
	}
	dY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dY + 1
bT:
	ak = m.Env.PyObject_Vectorcall(m, aj, dV, dW, E)
	a = m.M
	if D == 0 {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	if ak != 0 {
		goto bU
	}
	d5 = 0
	d6 = d5
	d7 = d5
bS:
	aM = 0
	I = aM
	J = d6
	K = aM
	L = aM
	u = e
	N = aM
	O = d7
	P = dN
	Q = c
	R = f
	S = t
	goto c
bQ:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dR + 1
bV:
	dS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dS + 1
bW:
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto ap
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dU
	if dU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	D = bx
	dV = b + 80
	dW = 1
	aj = bw
	goto bR
bU:
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	he = m.G12
	if hd == he {
		goto bX
	}
	ec = b + 84
	F = 0
	ed = -2147483647
	al = f
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hf = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	hg = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[108])))
	if G == 0 {
		en = ak
		eo = F
		ep = al
		goto bZ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ee + 1
b0:
	am = m.Env.PyObject_Vectorcall(m, al, ec, ed, G)
	a = m.M
	if F == 0 {
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	eh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eh {
		goto aq
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ei
	if ei != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	el = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < el {
		goto as
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = em
	if em != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
as:
	if am != 0 {
		goto b1
	}
	bA = 0
	en = bA
	eo = bA
	ep = bA
bZ:
	eq = 0
	eS = en
	eT = eq
	eU = eo
	eV = eq
	eW = 2152
	eX = ep
	goto bO
bX:
	by = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d8 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d8 + 1
b2:
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < d9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = d9 + 1
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	ec = b + 80
	F = bz
	ed = 2
	al = by
	goto bY
b1:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = m.G12
	if hh == hi {
		goto b4
	}
	ev = b + 80 | 4
	h = 0
	ew = -2147483648
	an = c
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	hj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[109])))
	if H == 0 {
		goto b6
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ex + 1
b7:
	ey = m.Env.PyObject_Vectorcall(m, an, ev, ew, H)
	a = m.M
	if h == 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto A
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto au
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eD {
		goto av
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eE
	if eE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	eF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eF {
		goto aw
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eG
	if eG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aw:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto ax
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	eJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eJ {
		goto ay
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eK
	if eK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	if ey != 0 {
		aG = ey
		goto aL
	}
	ac = 2142
	goto a
b4:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < er {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = er + 1
b8:
	es = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < es {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = es + 1
b9:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto az
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	ev = b + 80
	h = bC
	ew = 1
	an = bB
	goto b5
b6:
	eL = 0
	if h == eL {
		goto B
	}
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eM {
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eN
	if eN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bD = 0
	bF = bD
	bG = bD
	bH = bD
	bI = am
	bJ = eL
	bK = 2142
	bL = an
	goto ah
}
func Fn10437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, er, b, es, aO, aP, bu, et, eu, V, ak, ev, ew, ex, al, bv int32
	var c, ey, bw, ez, bx, eA, am, eB, eC, eD, by, bz, eE, H, bA, eF int32
	var bB, eG, bC, eH, eI, ae, bD, bE, bF, bG, eJ, bH, eK, an, eL, D int32
	var bI, bJ, eM, eN, eO, bK, I, eP, bL, eQ, bM, eR, eS, J, g, aQ int32
	var eT, bN, eU, bO, eV, eW, W, aR, bP, bQ, bR, r, bS, bT, bU, bV int32
	var aS, eX, bW, bX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, ao int32
	var bY, bZ, b0, e9, aT, ap, b1, e, b2, fa, aU, fb, af, b3, b4, fc int32
	var fd, fe, b5, K, ff, b6, fg, b7, fh, fi, L, b8, b9, fj, ca, fk int32
	var cb, fl, fm, X, cc, cd, ce, s, cf, cg, ch, ci, aV, fn, cj, ck int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, aq, cl, fz, aW, ar int32
	var cm, h, cn, fA, aX, fB, ag, co, cp, fC, fD, fE, cq, N, fF, cr int32
	var fG, cs, fH, fI, O, aY, fJ, ct, fK, cu, fL, fM, Y, cv, cw, t int32
	var cx, cy, cz, cA, aZ, fN, cB, cC, fO, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, as, cD, fZ, a0, at, cE, E, a1, cF, f0, f1, cG, au int32
	var f2, f3, f4, cH, a2, a3, a4, cI, av, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, f5, f6, f7, cR, Z, f8, cS, f9, cT, ga, gb, P, q, gc, cU int32
	var gd, cV, ge, gf, aa, cW, cX, cY, cZ, c0, u, c1, c2, c3, c4, c5 int32
	var c6, c7, a5, gg, c8, c9, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, aw, gt, a6, ax, da, d, db, gu, a7, gv, ah, dc, dd, gw, gx int32
	var gy, de, Q, gz, df, gA, dg, gB, gC, R, a8, gD, dh, gE, di, gF int32
	var gG, ab, dj, dk, dl, v, dm, dn, do, dp, a9, gH, dq, dr, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, ay, ds, dt, du, dv, dw, gT int32
	var ba, az, dx, f, dy, gU, bb, gV, ai, dz, dA, gW, gX, gY, dB, S int32
	var gZ, dC, g0, dD, g1, g2, T, dE, g3, dF, g4, dG, g5, g6, ac, dH int32
	var dI, w, dJ, dK, dL, dM, bc, g7, dN, dO, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, aA, hj, bd, aB, dP, p, hk, dQ, hl, dR, hm int32
	var hn, ad, be, dS, dT, F, ho, bf, dU, hp, hq, dV, hr, bg, hs, dW int32
	var ht, hu, bh, dX, hv, hw, hx, hy, bi, dY, x, dZ, d0, bj, hz, d1 int32
	var d2, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, aC, hL, bk, aD int32
	var d3, G, bl, bm, hM, hN, d4, hO, hP, hQ, hR, d5, aE, aF, aG, aH int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, bn, eh, bo, bp, bq int32
	var br, aI, aJ, aK, ei, bs, aL, aM, ej, ek, el, em, y, z, A, B int32
	var C, i, j, k, l, n, o, en, U, aN, eo, ep, eq, aj int32
	var hS int64
	_, _ = ex, eD
	bt = 0
	er = m.G0
	b = er - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	es = m.G1
	hS = *(*int64)(unsafe.Add(a, uint32(es)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hS
	if l3 == bt {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto c
	}
	if aO == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 74211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 125320
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, am+124861, b)
	a = m.M
c:
	eq = m.G1
	Fn10282(m, eq+74187, 119, eq+2765)
	a = m.M
	aj = 0
d:
	m.G0 = b + 112
	return aj
s:
	bA = 123
	if H != 0 {
		goto aA
	}
	aL = 0
	aM = bA
i:
	ej = aL
	ek = 0
	el = aM
aB:
	em = 0
	y = ej
	z = em
	A = ek
	B = em
	C = el
b:
	i = 0
	j = y
	k = z
	l = A
	n = B
	o = C
a:
	Fn10248(m, i)
	a = m.M
	Fn10248(m, k)
	a = m.M
	Fn10248(m, n)
	a = m.M
	Fn10248(m, l)
	a = m.M
	Fn10248(m, j)
	a = m.M
	en = m.G1
	Fn10282(m, en+74187, o, en+2765)
	a = m.M
	U = 0
e:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		aj = U
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eo {
		aj = U
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep
	if ep != 0 {
		aj = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aj = U
	goto d
aC:
	eE = m.Env.PyObject_GetAttr(m, c, bw)
	a = m.M
	H = eE
	goto s
aD:
	if V == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
j:
	ey = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[111])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bx == 0 {
		goto aC
	}
	eA = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, c, bw)
	a = m.M
	H = eA
	goto s
q:
	if l2 != 1 {
		goto az
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	c = al
	goto j
r:
	et = m.G1
	eu = Fn10416(m, l3, l1+l2<<2, b+64, b+60, l2, aO, et+74211)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eu < 0 {
		goto aD
	}
	if l2 != 0 {
		c = V
		goto j
	}
	if V != 0 {
		c = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 74211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 125320
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ak+124861, b+32)
	a = m.M
	goto c
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	goto r
aA:
	eF = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[112])))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bC == 0 {
		goto aG
	}
	eH = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, H, bB)
	a = m.M
	ae = eH
aH:
	if ae == 0 {
		bY = H
		bZ = bA
		goto t
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	eJ = m.G5
	bH = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[113])))
	an = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[114])))
	eL = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eK, an, eL)
	a = m.M
	if ae != eJ {
		goto aI
	}
	if D == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bI {
		I = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bI + 1
	I = D
w:
	eP = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[111])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bM == 0 {
		goto aK
	}
	eR = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	J = eR
aL:
	g = 124
	if J != 0 {
		goto aM
	}
	aQ = 0
	y = aQ
	z = I
	A = aQ
	B = aQ
	C = g
	goto b
aG:
	eI = m.Env.PyObject_GetAttr(m, H, bB)
	a = m.M
	ae = eI
	goto aH
x:
	aL = 0
	aM = 124
	goto i
y:
	bs = 0
	y = bs
	z = bs
	A = bs
	B = e
	C = g
	goto b
f:
	ei = 0
	y = ei
	z = ei
	A = aI
	B = aJ
	C = aK
	goto b
k:
	y = bo
	z = 0
	A = bp
	B = bq
	C = br
	goto b
z:
	aL = 0
	aM = 127
	goto i
A:
	ej = 0
	ek = d
	el = q
	goto aB
g:
	dy = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[113])))
	bb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[114])))
	gV = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bb, gV)
	a = m.M
	if ai == 0 {
		goto aN
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		S = ai
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
	S = ai
B:
	gZ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[111])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dD == 0 {
		goto aO
	}
	g1 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	T = g1
aP:
	dE = 0
	if T != 0 {
		goto aQ
	}
	i = S
	j = 0
	k = dE
	l = d
	n = f
	o = q
	goto a
C:
	if 1073741823 < ba {
		f = az
		goto g
	}
	dx = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		f = az
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	f = az
	goto g
aR:
	gT = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = gT
	az = ay
	goto C
D:
	dw = 0
	i = ds
	j = dt
	k = dw
	l = du
	n = dw
	o = dv
	goto a
aI:
	if D == 0 {
		goto aS
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		Z = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cP + 1
	Z = D
E:
	f8 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[111])))
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cT == 0 {
		goto aT
	}
	ga = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	P = ga
aU:
	q = 127
	if P != 0 {
		goto aV
	}
	cW = 0
aW:
	cX = 0
	c1 = cW
	c2 = cX
	c3 = cX
aX:
	i = Z
	j = c1
	k = 0
	l = c2
	n = c3
	o = q
	goto a
h:
	b2 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[113])))
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[114])))
	fb = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aU, fb)
	a = m.M
	if af == 0 {
		goto aY
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b3 {
		K = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b3 + 1
	K = af
F:
	ff = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[111])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b7 == 0 {
		goto aZ
	}
	fh = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, c, b6)
	a = m.M
	L = fh
a0:
	b8 = 0
	if L != 0 {
		goto a1
	}
	b9 = 0
	i = K
	j = b8
	k = b9
	l = b9
	n = e
	o = g
	goto a
G:
	if 1073741823 < aT {
		e = ap
		goto h
	}
	b1 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		e = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = ap
	goto h
a2:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = e9
	ap = ao
	goto G
t:
	b0 = 0
	ds = bY
	dt = b0
	du = b0
	dv = bZ
	goto D
aJ:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto a3
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, bJ, eN)
	a = m.M
	if eO == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bK = Fn10285(m, an)
	a = m.M
	if bK == 0 {
		goto x
	}
	I = bK
	goto w
aK:
	eS = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	J = eS
	goto aL
aM:
	eT = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[115])))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bO == 0 {
		goto a4
	}
	eV = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, J, bN)
	a = m.M
	W = eV
a5:
	if W != 0 {
		goto a6
	}
	aR = 0
	i = J
	j = aR
	k = I
	l = aR
	n = aR
	o = g
	goto a
a4:
	eW = m.Env.PyObject_GetAttr(m, J, bN)
	a = m.M
	W = eW
	goto a5
a6:
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto H
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bQ
	if bQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	r = Fn10275(m, I, b+68, -2147483647)
	a = m.M
	if r == 0 {
		y = bR
		z = I
		A = 0
		B = W
		C = g
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto J
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eX = m.G27
	if aS != eX {
		goto a7
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if bW <= 1073741823 {
		goto a8
	}
	e = r
	goto h
a7:
	eY = m.G26
	if aS != eY {
		goto a9
	}
	eZ = m.G26
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+44))
	e1 = m.T0[e0].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ao = e1
K:
	if ao != 0 {
		goto a2
	}
	bY = r
	bZ = g
	goto t
a8:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	aT = bX
	ap = r
	goto G
a9:
	e2 = m.G10
	if aS == e2 {
		e3 = m.G10
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
		e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		ao = e5
		goto K
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[116])))
	e8 = m.Env.PyObject_Format(m, r, e7)
	a = m.M
	ao = e8
	goto K
aY:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ba
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b4, fd)
	a = m.M
	if fe == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b5 = Fn10285(m, aU)
	a = m.M
	if b5 == 0 {
		goto y
	}
	K = b5
	goto F
aZ:
	fi = m.Env.PyObject_GetAttr(m, c, b6)
	a = m.M
	L = fi
	goto a0
a1:
	fj = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[117])))
	fk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cb == 0 {
		goto bb
	}
	fl = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, L, ca)
	a = m.M
	X = fl
bc:
	if X != 0 {
		goto bd
	}
	i = K
	j = b8
	k = L
	l = 0
	n = e
	o = g
	goto a
bb:
	fm = m.Env.PyObject_GetAttr(m, L, ca)
	a = m.M
	X = fm
	goto bc
bd:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	s = Fn10275(m, K, b+68, -2147483647)
	a = m.M
	if s == 0 {
		i = K
		j = ce
		k = 0
		l = X
		n = e
		o = g
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cf {
		goto M
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cg
	if cg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto N
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fn = m.G27
	if aV != fn {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if cj <= 1073741823 {
		goto bf
	}
	h = s
l:
	cn = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[113])))
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[114])))
	fB = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fA, aX, fB)
	a = m.M
	if ag == 0 {
		goto bg
	}
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		N = ag
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = co + 1
	N = ag
O:
	fF = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[111])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cs == 0 {
		goto bh
	}
	fH = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	O = fH
bi:
	aY = 0
	if O == aY {
		y = aY
		z = N
		A = h
		B = e
		C = g
		goto b
	}
	fJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[118])))
	fK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cu == 0 {
		goto bj
	}
	fL = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, O, ct)
	a = m.M
	Y = fL
bk:
	if Y == 0 {
		i = O
		j = aY
		k = N
		l = h
		n = e
		o = g
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	t = Fn10275(m, N, b+68, -2147483647)
	a = m.M
	if t != 0 {
		goto bl
	}
	y = Y
	z = N
	A = h
	B = e
	C = g
	goto b
Q:
	if 1073741823 < aW {
		h = ar
		goto l
	}
	cm = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		h = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = ar
	goto l
be:
	fo = m.G26
	if aV != fo {
		goto bm
	}
	fp = m.G26
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+44))
	fr = m.T0[fq].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aq = fr
R:
	if aq != 0 {
		goto bn
	}
	cl = 0
	y = cl
	z = s
	A = cl
	B = e
	C = g
	goto b
bf:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	aW = ck
	ar = s
	goto Q
bm:
	fs = m.G10
	if aV == fs {
		ft = m.G10
		fu = *(*int32)(unsafe.Add(a, uint32(ft)+44))
		fv = m.T0[fu].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		aq = fv
		goto R
	}
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[116])))
	fy = m.Env.PyObject_Format(m, s, fx)
	a = m.M
	aq = fy
	goto R
bn:
	fz = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = fz
	ar = aq
	goto Q
bg:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bo
	}
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cp, fD)
	a = m.M
	if fE == 0 {
		aI = h
		aJ = e
		aK = g
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cq = Fn10285(m, aX)
	a = m.M
	if cq == 0 {
		aI = h
		aJ = e
		aK = g
		goto f
	}
	N = cq
	goto O
bh:
	fI = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	O = fI
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, O, ct)
	a = m.M
	Y = fM
	goto bk
bl:
	cx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cx {
		goto S
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cy
	if cy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto T
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fN = m.G27
	if aZ != fN {
		goto bp
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if cB <= 1073741823 {
		goto bq
	}
	E = t
m:
	a1 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	au = 7
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = 25
	a3 = 31
	a4 = 2
	cI = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = Fn10273(m, b+64, au, f2+f3+f4+9, cH<<(uint(a2)%32)>>(uint(a3)%32)+int32(uint32(cH)>>(uint(a4)%32))&au|(cG<<(uint(a2)%32)>>(uint(a3)%32)+int32(uint32(cG)>>(uint(a4)%32))&au)|(cI<<(uint(a2)%32)>>(uint(a3)%32)+int32(uint32(cI)>>(uint(a4)%32))&au))
	a = m.M
	if av == 0 {
		bo = E
		bp = h
		bq = e
		br = g
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if cN <= 1073741823 {
		goto br
	}
	U = av
	goto e
W:
	if 1073741823 < a0 {
		E = at
		goto m
	}
	cE = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		E = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	E = at
	goto m
bp:
	fO = m.G26
	if aZ != fO {
		goto bs
	}
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
	fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	as = fR
X:
	if as != 0 {
		goto bt
	}
	cD = 0
	i = t
	j = cD
	k = cD
	l = h
	n = e
	o = g
	goto a
bq:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cC
	a0 = cC
	at = t
	goto W
bs:
	fS = m.G10
	if aZ == fS {
		fT = m.G10
		fU = *(*int32)(unsafe.Add(a, uint32(fT)+44))
		fV = m.T0[fU].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		as = fV
		goto X
	}
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[116])))
	fY = m.Env.PyObject_Format(m, t, fX)
	a = m.M
	as = fY
	goto X
bt:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = fZ
	at = as
	goto W
br:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		U = av
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	U = av
	goto e
aS:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bu
	}
	f5 = m.G22
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, cQ, f6)
	a = m.M
	if f7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cR = Fn10285(m, an)
	a = m.M
	if cR == 0 {
		goto z
	}
	Z = cR
	goto E
aT:
	gb = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	P = gb
	goto aU
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto Z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gg = m.G27
	if a5 != gg {
		goto bw
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c8 <= 1073741823 {
		goto bx
	}
	d = u
n:
	db = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[113])))
	a7 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[114])))
	gv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gu, a7, gv)
	a = m.M
	if ah == 0 {
		goto by
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		Q = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	Q = ah
aa:
	gz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[111])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dg == 0 {
		goto bz
	}
	gB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	R = gB
bA:
	a8 = 0
	if R == a8 {
		bo = Q
		bp = d
		bq = a8
		br = q
		goto k
	}
	gD = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[117])))
	gE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if di == 0 {
		goto bB
	}
	gF = m.T0[di].(func(*base.Module, int32, int32) int32)(m, R, dh)
	a = m.M
	ab = gF
bC:
	if ab != 0 {
		goto bD
	}
	i = R
	j = Q
	k = 0
	l = d
	n = a8
	o = q
	goto a
bE:
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	u = Fn10275(m, Z, b+68, -2147483647)
	a = m.M
	if u != 0 {
		goto bv
	}
	c1 = 0
	c2 = aa
	c3 = c0
	goto aX
aV:
	gc = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[115])))
	gd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cV == 0 {
		goto bF
	}
	ge = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, P, cU)
	a = m.M
	aa = ge
bG:
	if aa != 0 {
		goto bE
	}
	cW = P
	goto aW
bF:
	gf = m.Env.PyObject_GetAttr(m, P, cU)
	a = m.M
	aa = gf
	goto bG
ac:
	if 1073741823 < a6 {
		d = ax
		goto n
	}
	da = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		d = ax
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = ax
	goto n
bw:
	gh = m.G26
	if a5 != gh {
		goto bH
	}
	gi = m.G26
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+44))
	gk = m.T0[gj].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	aw = gk
ad:
	if aw == 0 {
		aL = u
		aM = q
		goto i
	}
	gt = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = gt
	ax = aw
	goto ac
bx:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	a6 = c9
	ax = u
	goto ac
bH:
	gl = m.G10
	if a5 == gl {
		gm = m.G10
		gn = *(*int32)(unsafe.Add(a, uint32(gm)+44))
		gp = m.T0[gn].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		aw = gp
		goto ad
	}
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[116])))
	gs = m.Env.PyObject_Format(m, u, gr)
	a = m.M
	aw = gs
	goto ad
by:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bI
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, dd, gx)
	a = m.M
	if gy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	de = Fn10285(m, a7)
	a = m.M
	if de == 0 {
		goto A
	}
	Q = de
	goto aa
bz:
	gC = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	R = gC
	goto bA
bB:
	gG = m.Env.PyObject_GetAttr(m, R, dh)
	a = m.M
	ab = gG
	goto bC
bD:
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dl
	v = Fn10275(m, Q, b+68, -2147483647)
	a = m.M
	if v == 0 {
		y = Q
		z = dl
		A = d
		B = ab
		C = q
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dm {
		goto af
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dn
	if dn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto ag
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gH = m.G27
	if a9 != gH {
		goto bJ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(v)))
	if dq <= 1073741823 {
		goto bK
	}
	f = v
	goto g
bJ:
	gI = m.G26
	if a9 != gI {
		goto bL
	}
	gJ = m.G26
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = m.T0[gK].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ay = gL
ah:
	if ay != 0 {
		goto aR
	}
	ds = v
	dt = 0
	du = d
	dv = q
	goto D
bK:
	dr = dq + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = dr
	ba = dr
	az = v
	goto C
bL:
	gM = m.G10
	if a9 == gM {
		gN = m.G10
		gO = *(*int32)(unsafe.Add(a, uint32(gN)+44))
		gP = m.T0[gO].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		ay = gP
		goto ah
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[116])))
	gS = m.Env.PyObject_Format(m, v, gR)
	a = m.M
	ay = gS
	goto ah
aN:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto bM
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dA, gX)
	a = m.M
	if gY == 0 {
		aI = d
		aJ = f
		aK = q
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dB = Fn10285(m, bb)
	a = m.M
	if dB == 0 {
		aI = d
		aJ = f
		aK = q
		goto f
	}
	S = dB
	goto B
aO:
	g2 = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	T = g2
	goto aP
aQ:
	g3 = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[118])))
	g4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dG == 0 {
		goto bN
	}
	g5 = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, T, dF)
	a = m.M
	ac = g5
bO:
	if ac == 0 {
		i = S
		j = T
		k = dE
		l = d
		n = f
		o = q
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dI
	if dI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	w = Fn10275(m, S, b+68, -2147483647)
	a = m.M
	if w != 0 {
		goto bP
	}
	i = S
	j = 0
	k = ac
	l = d
	n = f
	o = q
	goto a
bN:
	g6 = m.Env.PyObject_GetAttr(m, T, dF)
	a = m.M
	ac = g6
	goto bO
bP:
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto aj
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	dL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dL {
		goto ak
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g7 = m.G27
	if bc != g7 {
		goto bQ
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if dN <= 1073741823 {
		goto bR
	}
	p = w
o:
	hk = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[122])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dR == 0 {
		goto bS
	}
	hm = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	ad = hm
bT:
	if ad != 0 {
		goto bU
	}
	y = 0
	z = p
	A = d
	B = f
	C = 128
	goto b
al:
	if 1073741823 < bd {
		p = aB
		goto o
	}
	dP = bd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	if dP != 0 {
		p = aB
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = aB
	goto o
bQ:
	g8 = m.G26
	if bc != g8 {
		goto bV
	}
	g9 = m.G26
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+44))
	hb = m.T0[ha].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aA = hb
am:
	if aA == 0 {
		bo = w
		bp = d
		bq = f
		br = q
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	bd = hj
	aB = aA
	goto al
bR:
	dO = dN + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = dO
	bd = dO
	aB = w
	goto al
bV:
	hc = m.G10
	if bc == hc {
		hd = m.G10
		he = *(*int32)(unsafe.Add(a, uint32(hd)+44))
		hf = m.T0[he].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		aA = hf
		goto am
	}
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[116])))
	hi = m.Env.PyObject_Format(m, w, hh)
	a = m.M
	aA = hi
	goto am
bS:
	hn = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	ad = hn
	goto bT
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = Fn10275(m, ad, b+64|4, -2147483648)
	a = m.M
	if be == 0 {
		eh = ad
		goto an
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dS {
		goto ao
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT
	if dT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F != 0 {
		goto bW
	}
	i = be
	j = 0
	k = p
	l = d
	n = f
	o = 128
	goto a
an:
	y = eh
	z = p
	A = d
	B = f
	C = 128
	goto b
bW:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = be
	ho = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[123])))
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dU {
		dV = bf
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dU + 1
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[123])))
	dV = hq
bX:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = dV
	hr = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[124])))
	hs = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dW == 0 {
		goto bY
	}
	ht = m.G1
	hu = m.Env.Py_EnterRecursiveCall(m, ht+12782)
	a = m.M
	if hu != 0 {
		eh = F
		goto an
	}
	bh = 0
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, bg, F, bh)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dX != 0 {
		x = dX
		goto ap
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv != 0 {
		bn = bh
		goto aq
	}
	hw = m.G1
	hx = m.G20
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	m.Env.PyErr_SetString(m, hy, hw+51519)
	a = m.M
	bn = bh
aq:
	i = bn
	j = F
	k = p
	l = d
	n = f
	o = 128
	goto a
ap:
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto ar
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hz = m.G27
	if bj != hz {
		goto bZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if d1 <= 1073741823 {
		goto b0
	}
	G = x
p:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	hM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	hO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = 25
	aF = 31
	aG = 2
	aH = 7
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d8 = Fn10273(m, b+64, 9, hO+hP+hQ+hR+12, d5<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d5)>>(uint(aG)%32))&aH|(d4<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d4)>>(uint(aG)%32))&aH)|(d6<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d6)>>(uint(aG)%32))&aH)|(d7<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(d7)>>(uint(aG)%32))&aH))
	a = m.M
	if d8 == 0 {
		y = G
		z = p
		A = d
		B = f
		C = q
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto as
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	if ea != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto at
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	ed = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
au:
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	U = d8
	goto e
bY:
	bi = 0
	dY = m.Env.PyObject_Call(m, bg, F, bi)
	a = m.M
	if dY == bi {
		bn = bi
		goto aq
	}
	x = dY
	goto ap
aw:
	if 1073741823 < bk {
		G = aD
		goto p
	}
	d3 = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		G = aD
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	G = aD
	goto p
bZ:
	hA = m.G26
	if bj != hA {
		goto b1
	}
	hB = m.G26
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+44))
	hD = m.T0[hC].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aC = hD
ax:
	if aC != 0 {
		goto b2
	}
	i = x
	j = 0
	k = p
	l = d
	n = f
	o = 128
	goto a
b0:
	d2 = d1 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	bk = d2
	aD = x
	goto aw
b1:
	hE = m.G10
	if bj == hE {
		hF = m.G10
		hG = *(*int32)(unsafe.Add(a, uint32(hF)+44))
		hH = m.T0[hG].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		aC = hH
		goto ax
	}
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[116])))
	hK = m.Env.PyObject_Format(m, x, hJ)
	a = m.M
	aC = hK
	goto ax
b2:
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = hL
	aD = aC
	goto aw
}
func Fn10563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b5, b, g, aD, b6, J, aE, ai, aF, aj, aG, b7, b8, ak, aH int32
	var al, aI, K, b9, ca, cb, cc, cd, aJ, am, an, aK, ce, aL, aM, ao int32
	var t, u, cf, cg, ch, ci, aN, cj, d, c, ck, cl, cm, aO, aP, ap int32
	var aQ, B, cn, aR, co, cp, aq, cq, aS, i, cr, cs, ct, cu, cv, L int32
	var aT, aU, cw, aV, cx, N, ar, aW, aX, aY, aZ, C, a0, as, at, au int32
	var cy, cz, a1, a2, cA, av, cB, a3, j, cC, cD, cE, cF, cG, O, a4 int32
	var a5, cH, cI, cJ, cK, cL, a6, cM, cN, cO, cP, cQ, a7, cR, cS, cT int32
	var cU, k, cV, cW, cX, cY, cZ, P, a8, a9, aw, ax, n, c0, c1, ba int32
	var Q, bb, bc, ay, bd, v, o, c2, c3, c4, be, bf, e, bg, bh, c5 int32
	var c6, c7, c8, c9, da, db, dc, R, bi, bj, bk, dd, S, bl, bm, bn int32
	var f, D, p, de, df, dg, bo, bp, l, bq, br, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, bs, bt, E, w, dw, dx int32
	var bu, dy, h, bv, bw, bx, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, by, bz, bA, dO, dP, dQ, bB, bC, bD, dR, bE int32
	var dS, dT, az, dU, dV, bF, dW, bG, dX, dY, dZ, d0, aA, aB, aC, bH int32
	var x, y, T, U, V, bI, bJ, W, X, Y, bK, bL, r, s, Z, aa int32
	var bM, bN, z, bO, ab, bP, bQ, q, bR, A, ac, bS, bT, ad, bU, bV int32
	var bW, bX, F, ae, d1, d2, d3, af, bY, bZ, ag, b0, b1, b2, b3, b4 int32
	var G int32
	var d4 int64
	var d5, d6, H, I float64
	_, _, _, _ = cb, dv, dN, d3
	ah = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ah {
		G = ah
		goto k
	}
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	d4 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto l
	}
	if J == 0 {
		goto u
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto v
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 56109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+124861, b+32)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= b2 {
		goto w
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	b4 = m.G1
	Fn10502(m, b4+56090, 169, b4+3312)
	a = m.M
	G = ah
k:
	m.G0 = b + 112
	return G
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae + 56109
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae + 27635
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+124861, b+64)
	a = m.M
	goto l
T:
	F = t + 2
	goto h
U:
	F = t + 3
	goto h
n:
	cj = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == c {
		goto x
	}
	ck = m.G17
	if c == ck {
		goto x
	}
	cl = m.G5
	if c != cl {
		goto V
	}
x:
	cm = m.G18
	aP = base.B2i32(c == cm)
W:
	if aP != 0 {
		goto X
	}
	ap = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ap != 0 {
		goto Y
	}
	q = 171
c:
	bR = m.G1
	Fn10502(m, bR+56090, q, bR+3312)
	a = m.M
	A = 0
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bW {
		G = A
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		G = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	G = A
	goto k
y:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 88 + l2<<2
	aK = aJ
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if ce == 0 {
		F = am
		goto h
	}
	aL = am + 1
	aM = aK + -1
	if aM != 0 {
		am = aL
		an = an + 4
		aK = aM
		goto aa
	}
	ao = aL
Z:
	if uint32(l2+1) < 3 {
		goto n
	}
	t = ao
	u = b + 88 + ao<<2
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if cf == 0 {
		F = t
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cg != 0 {
		goto ac
	}
	F = t + 1
	goto h
Q:
	cc = m.G1
	cd = Fn10544(m, l3, aE, b+96, g, b+88, l2, J, cc+56109, 1)
	a = m.M
	if cd < 0 {
		goto l
	}
	goto y
u:
	if l2 != 2 {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	goto n
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	b7 = m.G1
	b8 = Fn10544(m, l3, aE, b+96, g, b+88, l2, J, b7+56109, 1)
	a = m.M
	if b8 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto y
R:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	goto v
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ch == 0 {
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if ci == 0 {
		goto U
	}
	aN = t + 4
	if aN != 2 {
		t = aN
		u = u + 16
		goto ab
	}
	goto n
V:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto W
	}
	q = 170
	goto c
s:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto ah
	}
	z = 178
i:
	bO = m.G1
	Fn10502(m, bO+56090, z, bO+3312)
	a = m.M
	ab = 0
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		A = ab
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		A = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = ab
	goto p
X:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G10
	if B != cn {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G10
	if aR != co {
		goto ak
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(d5, d6) != 0 {
		goto b
	}
a:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto al
	}
	q = 175
	goto c
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = d
	v = ap
	goto s
b:
	ay = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto an
	}
	q = 173
	goto c
z:
	if ba != 0 {
		goto b
	}
	goto a
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c0-c1 == 0 {
		goto b
	}
	goto a
d:
	if 0 <= n {
		ba = n
		goto z
	}
	q = 172
	goto c
t:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	n = ax
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if k != 0 {
		goto ap
	}
	q = 172
	goto c
aj:
	cw = m.G26
	if B != cw {
		goto aq
	}
	if c == d {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G26
	if aV != cx {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != ar {
		goto as
	}
	C = int32(uint32(N) >> 3)
at:
	if C == 0 {
		goto b
	}
	if C == 1 {
		goto ao
	}
	a0 = C<<2 + 8
	as = C
	at = d + a0
	au = c + a0
au:
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	a1 = cy - cz
	if uint32(as) < 2 {
		goto av
	}
	a2 = -4
	if a1 == 0 {
		as = as + -1
		at = at + a2
		au = au + a2
		goto au
	}
av:
	if a1 == 0 {
		goto b
	}
	goto a
ak:
	cp = m.G26
	if aR != cp {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aq) {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(H, base.F64_convert_i32_s(cq*(1-aq&3))) != 0 {
		goto b
	}
	goto a
aw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto a
	}
	aS = aq & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(aS) {
		goto a
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
ay:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if i != 0 {
		goto az
	}
	q = 172
	goto c
ax:
	if aS == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ay
az:
	cr = m.G18
	if i == cr {
		goto A
	}
	cs = m.G17
	if i == cs {
		goto A
	}
	ct = m.G5
	if i != ct {
		goto aA
	}
A:
	cu = m.G18
	L = base.B2i32(i == cu)
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		n = L
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU == 0 {
		aw = i
		ax = L
		goto t
	}
	n = L
	goto d
aA:
	cv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	L = cv
	goto aB
aq:
	cH = m.G27
	if B != cH {
		goto aC
	}
	if c == d {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G27
	if cI != cJ {
		goto e
	}
	cK = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cK != 0 {
		goto b
	}
	goto a
ar:
	cA = m.G10
	if aV != cA {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(av) {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(I, base.F64_convert_i32_s(cB*(1-av&3))) != 0 {
		goto a
	}
	goto b
as:
	aW = 3
	aX = N & aW
	if aX != ar&aW {
		goto a
	}
	aY = 3
	aZ = int32(uint32(N) >> (uint(aY) % 32))
	if base.B2i32(aZ-int32(uint32(ar)>>(uint(aY)%32)) != 0)&base.B2i32(aX != 1) != 0 {
		goto a
	}
	C = aZ
	goto at
aD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto a
	}
	a3 = av & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aE
	}
	if 1 < uint32(a3) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto a
	}
aF:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if j != 0 {
		goto aG
	}
	q = 172
	goto c
aE:
	if a3 == 0 {
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aF
aG:
	cC = m.G18
	if j == cC {
		goto B
	}
	cD = m.G17
	if j == cD {
		goto B
	}
	cE = m.G5
	if j != cE {
		goto aH
	}
B:
	cF = m.G18
	O = base.B2i32(j == cF)
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		n = O
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 == 0 {
		aw = j
		ax = O
		goto t
	}
	n = O
	goto d
aH:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	O = cG
	goto aI
aC:
	cL = m.G31
	if B != cL {
		goto aJ
	}
	if c == d {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G31
	if a6 != cM {
		goto aK
	}
	cN = Fn10564(m, c, d)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto a
aJ:
	cQ = m.G32
	if B != cQ {
		goto e
	}
	if c == d {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G32
	if a7 != cR {
		goto aL
	}
	cS = Fn10566(m, c, d)
	a = m.M
	if cS != 0 {
		goto b
	}
	goto a
aK:
	cO = m.G32
	if a6 != cO {
		goto e
	}
	cP = Fn10565(m, c, d)
	a = m.M
	if cP != 0 {
		goto b
	}
	goto a
aL:
	cT = m.G31
	if a7 != cT {
		goto e
	}
	cU = Fn10567(m, c, d)
	a = m.M
	ba = cU
	goto z
ap:
	cV = m.G18
	if k == cV {
		goto C
	}
	cW = m.G17
	if k == cW {
		goto C
	}
	cX = m.G5
	if k != cX {
		goto aM
	}
C:
	cY = m.G18
	P = base.B2i32(k == cY)
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		n = P
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		n = P
		goto d
	}
	aw = k
	ax = P
	goto t
aM:
	cZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	P = cZ
	goto aN
al:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = d
	v = Q
	goto s
an:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = c
	v = ay
	goto s
ah:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[128])))
	c4 = m.Env.PyObject_GetOptionalAttr(m, d, c3, b+96)
	a = m.M
	if c4 != 0 {
		goto aR
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
aS:
	e = o
aT:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	c5 = m.G5
	if e != c5 {
		goto aU
	}
	c6 = m.G1
	c7 = m.G15
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+62604)
	a = m.M
	c9 = m.G5
	Z = c9
	aa = 178
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		z = aa
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		z = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	z = aa
	goto i
f:
	if r == 0 {
		z = s
		goto i
	}
	Z = r
	aa = s
	goto aV
E:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		r = X
		s = Y
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		r = X
		s = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	r = X
	s = Y
	goto f
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 0 {
		e = bf
		goto aT
	}
	W = o
	X = 0
	Y = 178
	goto E
aU:
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G16
	if da != db {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if dc != 1 {
		goto aX
	}
	f = e
j:
	D = 179
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		bH = D
		goto F
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	dg = m.Env.PyObject_GetOptionalAttr(m, c, df, b+96)
	a = m.M
	if dg != 0 {
		goto aY
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
aZ:
	l = p
a0:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dh = m.G5
	if l != dh {
		goto a1
	}
	di = m.G1
	dj = m.G15
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetString(m, dk, di+62604)
	a = m.M
	dl = m.G5
	T = dl
	U = 0
	V = D
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if T == 0 {
		r = U
		s = V
		goto f
	}
	W = T
	X = U
	Y = V
	goto E
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = bn
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	dd = m.G16
	S = Fn10497(m, dd, b+100, -2147483647, bk)
	a = m.M
	if S != 0 {
		goto a2
	}
	r = e
	s = 177
	goto f
aX:
	R = m.Env.PyDict_Copy(m, e)
	a = m.M
	if R == 0 {
		r = e
		s = 178
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = R
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		bn = R
		goto J
	}
	f = R
	goto j
a2:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		f = S
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		f = S
		goto j
	}
	bn = S
	goto J
g:
	T = 0
	U = x
	V = y
	goto H
F:
	x = 0
	y = bH
	goto g
aY:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		x = p
		y = D
		goto g
	}
	l = bp
	goto a0
a1:
	dm = m.Env.PyDict_Update(m, f, l)
	a = m.M
	if -1 < dm {
		goto a3
	}
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_ExceptionMatches(m, do)
	a = m.M
	if dp == 0 {
		aB = l
		aC = D
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ds = m.G1
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+55495, b)
	a = m.M
	aB = l
	aC = D
K:
	T = aB
	U = 0
	V = aC
	goto H
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	E = 180
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		bH = E
		goto F
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[128])))
	bu = m.Env.PyDict_GetItemWithError(m, g, dx)
	a = m.M
	if bu != 0 {
		h = bu
		goto a4
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		aB = w
		aC = E
		goto K
	}
	h = w
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	dz = m.G5
	if h == dz {
		dA = m.G1
		dB = m.G15
		dC = *(*int32)(unsafe.Add(a, uint32(dB)))
		m.Env.PyErr_SetString(m, dC, dA+62604)
		a = m.M
		dD = m.G5
		x = dD
		y = E
		goto g
	}
	dE = m.Env.PyDict_Update(m, f, h)
	a = m.M
	if -1 < dE {
		goto a6
	}
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_ExceptionMatches(m, dG)
	a = m.M
	if dH == 0 {
		x = h
		y = E
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	dK = m.G1
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+55495, b+16)
	a = m.M
	x = h
	y = E
	goto g
a6:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bA = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[128])))
	dQ = m.Env.PyDict_SetItem(m, g, dP, f)
	a = m.M
	if !(bA <= dQ) {
		x = bA
		y = 177
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bD = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR
	bE = b + 96 | 4
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[130])))
	dT = m.G8
	az = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dS != az {
		goto a7
	}
	bF = 24
a8:
	dW = m.G8
	bG = *(*int32)(unsafe.Add(a, uint32(dW+bF)))
	if bG == 0 {
		goto P
	}
	dX = m.G8
	dY = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, dX, bE, -2147483645, 0)
	a = m.M
	aA = dY
a9:
	if aA != 0 {
		ab = aA
		goto ai
	}
	z = 183
	goto i
P:
	dZ = m.G8
	d0 = m.Env.PyObject_VectorcallDict(m, dZ, bE, int32(-2147483645), int32(0))
	a = m.M
	aA = d0
	goto a9
a7:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(az)+85)))
	if dU&8 == 0 {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)+28))
	bF = dV
	goto a8
}
func Fn11520(m *base.Module) int32 {
	a := m.M
	var a7, b, ag, c, I, a8, a9, ba, bb, ah, J, bc, bd, be, bf, ai int32
	var K, bg, bh, bi, bj, aj, L, bk, bl, bm, bn, ak, N, bo, bp, bq int32
	var br, al, O, bs, bt, bu, bv, am, P, bw, bx, by, bz, an, Q, bA int32
	var bB, bC, bD, ao, R, bE, bF, bG, bH, ap, B, bI, bJ, bK, bL, bM int32
	var aq, y, bN, bO, bP, bQ, bR, bS, ar, r, bT, bU, bV, as, bW, bX int32
	var bY, bZ, b0, at, z, b1, b2, b3, b4, b5, b6, au, v, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, av, S, cf, cg, ch, ci, aw, d, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, ax, h, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, ay, T, cX, cY, cZ, c0, az, n, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, aA, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, aB, w, do, dp, dq, dr, ds, dt int32
	var aC, U, du, dv, dw, dx, aD, V, dy, dz, dA, dB, aE, C, dC, dD int32
	var dE, dF, dG, aF, j, dH, dI, dJ, dK, dL, dM, ab, Z, ac, dN, dO int32
	var dP, aG, p, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aH, k, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aI, s, eb, ec, ed, ee int32
	var aa, aJ, ef, eg, eh, aK, t, ei, ej, ek, el, em, en, eo, ep, eq int32
	var aL, g, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, aM, u, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, aN, e int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, aO, f, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, aP, x, fr, fs, ft, fu, fv, fw, fx, aQ int32
	var l, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, aR, q, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, aS, o, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, f4, aT, D, f5, f6, f7, f8, f9, aU, A, ga int32
	var gb, ad, gc, gd, ge, aV, E, gf, gg, gh, gi, gj, aW, F, gk, gl int32
	var gm, gn, aX, W, gp, gq, gr, gs, aY, G, gt, gu, gv, gw, gx, aZ int32
	var X, gy, gz, gA, a0, H, gB, gC, gD, gE, gF, a1, a2, a3, ae, a4 int32
	var af, a5, a6, Y int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int64
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw int64
	a7 = m.G0
	b = a7 - 480
	m.G0 = b
	ag = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Y = ag
		goto b
	}
	I = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a8
	gG = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	ah = Fn11547(m, b+360, b+368, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136]))) = ah
	if ah == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bc
	gH = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[139])))
	ai = Fn11547(m, b+352, b+368, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140]))) = ai
	if ai == 0 {
		goto a
	}
	K = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gI
	bh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	aj = Fn11547(m, b+344, b+368, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143]))) = aj
	if aj == 0 {
		goto a
	}
	L = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bk
	gJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gJ
	bl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[134])))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	ak = Fn11547(m, b+336, b+368, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146]))) = ak
	if ak == 0 {
		goto a
	}
	N = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bo
	gK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gK
	bp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[149])))
	al = Fn11547(m, b+328, b+368, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150]))) = al
	if al == 0 {
		goto a
	}
	O = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	gL = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gL
	bt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	am = Fn11547(m, b+320, b+368, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153]))) = am
	if am == 0 {
		goto a
	}
	P = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bw
	gM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gM
	bx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[133])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	an = Fn11547(m, b+312, b+368, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158]))) = an
	if an == 0 {
		goto a
	}
	Q = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bA
	gN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gN
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[161])))
	ao = Fn11547(m, b+304, b+368, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162]))) = ao
	if ao == 0 {
		goto a
	}
	R = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bE
	gO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gO
	bF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165])))
	ap = Fn11547(m, b+296, b+368, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bJ
	gP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gP
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	aq = Fn11547(m, b+288, b+368, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171]))) = aq
	if aq == 0 {
		goto a
	}
	y = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bP
	gQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[176])))
	ar = Fn11547(m, b+280, b+368, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[177]))) = ar
	if ar == 0 {
		goto a
	}
	r = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bV
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = as
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bX
	gR = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gR
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	at = Fn11547(m, b+272, b+368, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b3
	gS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	au = Fn11547(m, b+264, b+368, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189]))) = au
	if au == 0 {
		goto a
	}
	v = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cb
	gT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gT
	cc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[195])))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[196])))
	av = Fn11547(m, b+256, b+368, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197]))) = av
	if av == 0 {
		goto a
	}
	S = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cf
	gU = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gU
	cg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[199])))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[200])))
	aw = Fn11547(m, b+248, b+368, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[201]))) = aw
	if aw == 0 {
		goto a
	}
	d = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gV
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	gW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ax = Fn11547(m, b+240, b+368, cK, cJ, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))) = ax
	if ax == 0 {
		goto a
	}
	h = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cP
	gX = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = gX
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cT
	gY = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gY
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	ay = Fn11547(m, b+232, b+368, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239]))) = ay
	if ay == 0 {
		goto a
	}
	T = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cX
	gZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gZ
	cY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[241])))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	az = Fn11547(m, b+224, b+368, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[243]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	g0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	aA = Fn11547(m, b+216, b+368, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253]))) = aA
	if aA == 0 {
		goto a
	}
	i = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dk
	g1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g1
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	aB = Fn11547(m, b+208, b+368, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dq
	g2 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g4
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264])))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[265])))
	aC = Fn11547(m, b+200, b+368, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266]))) = aC
	if aC == 0 {
		goto a
	}
	U = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = du
	g5 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g5
	dv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[268])))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[269])))
	aD = Fn11547(m, b+192, b+368, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[270]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dy
	g6 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g6
	dz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[272])))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[273])))
	aE = Fn11547(m, b+184, b+368, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[274]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dD
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g7
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[277])))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[278])))
	aF = Fn11547(m, b+176, b+368, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[279]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dM
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ab
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ac
	g8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g8
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289])))
	aG = Fn11547(m, b+168, b+368, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[290]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dV
	g9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_rotl(g9, int64(32))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	dX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[295])))
	dY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[296])))
	ha = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	aH = Fn11547(m, b+160, b+368, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d7
	hb = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hb
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303])))
	aI = Fn11547(m, b+152, b+368, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304]))) = aI
	if aI == 0 {
		goto a
	}
	s = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ee
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aJ
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[307])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[308])))
	hc = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hc
	aK = Fn11547(m, b+144, b+368, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[310]))) = aK
	if aK == 0 {
		goto a
	}
	t = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = el
	em = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = em
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = en
	hd = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	aL = Fn11547(m, b+136, b+368, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[317]))) = aL
	if aL == 0 {
		goto a
	}
	g = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eE
	he = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = he
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	aM = Fn11547(m, b+128, b+368, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eN
	hf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hf
	eO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	eP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[331])))
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[332])))
	aN = Fn11547(m, b+120, b+368, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[333]))) = aN
	if aN == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e6
	hg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hg
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
	aO = Fn11547(m, b+112, b+368, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340]))) = aO
	if aO == 0 {
		goto a
	}
	f = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fn
	hh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(hi, int64(32))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347])))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348])))
	aP = Fn11547(m, b+104, b+368, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fu
	hj = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hj
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[353])))
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[354])))
	aQ = Fn11547(m, b+96, b+368, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[355]))) = aQ
	if aQ == 0 {
		goto a
	}
	l = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fG
	hk = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hk
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[358])))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[359])))
	aR = Fn11547(m, b+88, b+368, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[360]))) = aR
	if aR == 0 {
		goto a
	}
	q = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	fS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[361])))
	fT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[362])))
	hl = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	aS = Fn11547(m, b+80, b+368, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[364]))) = aS
	if aS == 0 {
		goto a
	}
	o = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[366])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[367])))
	hm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hm
	aT = Fn11547(m, b+72, b+368, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[369]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f6
	hn = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[372])))
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[373])))
	aU = Fn11547(m, b+64, b+368, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[374]))) = aU
	if aU == 0 {
		goto a
	}
	A = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gb
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ad
	ho = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ho
	gc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[376])))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[377])))
	aV = Fn11547(m, b+56, b+368, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[378]))) = aV
	if aV == 0 {
		goto a
	}
	E = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gg
	hp = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hp
	gh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	gi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	gj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[380])))
	aW = Fn11547(m, b+48, b+368, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[381]))) = aW
	if aW == 0 {
		goto a
	}
	F = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gk
	hq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
	gl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	gm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	gn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[383])))
	aX = Fn11547(m, b+40, b+368, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[384]))) = aX
	if aX == 0 {
		goto a
	}
	W = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gp
	hs = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hs
	gq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	gr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[241])))
	gs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[242])))
	aY = Fn11547(m, b+32, b+368, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[386]))) = aY
	if aY == 0 {
		goto a
	}
	G = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gu
	ht = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ht
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[389])))
	gx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[390])))
	aZ = Fn11547(m, b+24, b+368, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[391]))) = aZ
	if aZ == 0 {
		goto a
	}
	X = m.G1
	hu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	gy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	gz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[393])))
	gA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[394])))
	a0 = Fn11547(m, b+16, b+368, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[395]))) = a0
	if a0 == 0 {
		goto a
	}
	H = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gC
	hw = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hw
	gD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	gE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[398])))
	gF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[399])))
	a1 = Fn11547(m, b+8, b+368, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[400]))) = a1
	if a1 == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		Y = 0
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	ae = 0
	if a3 == ae {
		a6 = ae
		goto c
	}
	Y = ae
b:
	m.G0 = b + 480
	return Y
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = a6
	goto b
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		Y = ag
		goto b
	}
	af = -1
	a5 = a4 + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		Y = af
		goto b
	}
	a6 = af
	goto c
}
