//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p69"
	"unsafe"
)

func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27185
	fm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aD
	}
	b9 = O + 6388
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 2 {
		goto aF
	}
	ca = 5
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, O+122245, b)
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
	Fn750(m, eO+40492, 160, eO+3987)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 40702
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 27185
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, aE+122245, b+32)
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
	Fn750(m, er+40492, 168, er+3987)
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
	eV = Fn797(m, by, b+64, aR, b+124, eU+40702)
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
	eY = Fn798(m, l3, b+64, b+96, l2, aa, eX+40702, 1)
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
	b9 = O + 6849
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
	fx = m.G27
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
	fy = Fn742(m, P, cq, cr, be)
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
	Fn750(m, dM+40492, V, dM+3987)
	a = m.M
	Fn805(m, Q, b+124, b+120, b+116)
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
	gp = m.G22
	if j == gp {
		goto aj
	}
	gq = m.G21
	if j == gq {
		goto aj
	}
	gr = m.G5
	if j != gr {
		goto by
	}
aj:
	gs = m.G22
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
	Fn806(m, gu, K, p, L)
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
	fT = m.G27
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
	fP = m.G13
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_GivenExceptionMatches(m, cT, fQ)
	a = m.M
	if fR != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto ao
at:
	bl = Fn752(m, bk)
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
	f0 = m.G28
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
	gb = m.Env.Py_EnterRecursiveCall(m, ga+12537)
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
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+50997)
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
	gj = m.Env.Py_EnterRecursiveCall(m, gi+12537)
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
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetString(m, gn, gl+50997)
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
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bc + 45543
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc + 27185
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, bc+122245, b+16)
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
	Fn2709(m, fz+45486, 479, fz+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 45543
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 27185
	hG = m.G10
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, bt+122245, b+48)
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
	Fn2709(m, fj+45486, bX, fj+4148)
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
	fH = m.G21
	b8 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < b8 {
		goto aR
	}
	fI = m.G21
	*(*int32)(unsafe.Add(a, uint32(fI))) = b8 + 1
aR:
	b9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	W = b9
	goto g
F:
	bA = 0
	fB = m.G1
	fC = Fn2835(m, l3, l1+l2<<2, b+96, bA, b+72, l2, bx, fB+45543, bA)
	a = m.M
	if fC < bA {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 != 0 {
		bb = b3
		goto aS
	}
	fD = m.G21
	b4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b4 {
		goto aT
	}
	fE = m.G21
	*(*int32)(unsafe.Add(a, uint32(fE))) = b4 + 1
aT:
	b5 = m.G21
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
	f2 = m.G27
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
	n = Fn2720(m, av, ct, cu, cv)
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
	f3 = m.G28
	if cE == f3 {
		goto a3
	}
	f4 = m.G29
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
	f8 = m.G21
	f9 = m.G22
	cM = base.B2i32(W == f9)
	h = 0
	N = bh
R:
	if aw != 0 {
		goto a6
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = m.G28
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
	dr = Fn2927(m, c, f)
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
	Fn2709(m, fe+45486, x, fe+4148)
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
	fT = m.G13
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cj, fU)
	a = m.M
	if fV == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ck = Fn2728(m, bE)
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
	ht = m.G26
	if hs == ht {
		F = bn
		goto bj
	}
	ep = Fn2859(m, bn, hr)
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
	hv = m.G26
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
	gh = m.G26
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
	gl = m.G26
	if gk == gl {
		G = bi
		goto bt
	}
	cY = Fn2859(m, bi, gj)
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
	gn = m.G26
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
	gs = m.G26
	if gr == gs {
		P = bj
		goto bv
	}
	c3 = Fn2859(m, bj, gq)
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
	ax = Fn2926(m, b+96, 4, gv+gw+28, c8<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c8)>>(uint(db)%32))&dc|(c7<<(uint(c9)%32)>>(uint(da)%32)+int32(uint32(c7)>>(uint(db)%32))&dc))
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
	gd = m.G18
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = Fn2747(m, cS, ge)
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
	gx = m.G17
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	ay = Fn2720(m, gy, b+92, -2147483647, dh)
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
	Fn2757(m, ay, bQ, bQ, bQ)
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
	gE = m.G26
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
	gW = m.G26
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
	gP = m.G22
	if H == gP {
		goto aq
	}
	gQ = m.G21
	if H == gQ {
		goto aq
	}
	gR = m.G5
	if H != gR {
		goto bH
	}
aq:
	gS = m.G22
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
	gM = m.G25
	if bS == gM {
		goto m
	}
	gN = m.G24
	if bS != gN {
		goto bJ
	}
	if j != az {
		goto m
	}
	aA = 1
	goto n
bJ:
	gO = m.G26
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
	he = m.G10
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, hd+64768, b)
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
	hk = m.G26
	if hj == hk {
		R = bm
		goto aA
	}
	ec = Fn2859(m, bm, hi)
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
	aE = Fn2926(m, b+96, 3, hn+33, eg<<25>>31+int32(uint32(eg)>>2)&7)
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
	ho = m.G17
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aF = Fn2720(m, hp, b+92, -2147483647, bV)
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
	Fn2757(m, aF, aG, aG, aG)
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
	hE = m.G17
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	aI = Fn2720(m, hF, b+92, -2147483647, bW)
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
	Fn2757(m, aI, at, at, at)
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
	hz = m.G26
	if hy == hz {
		U = bo
		goto aH
	}
	ev = Fn2859(m, bo, hx)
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
	aH = Fn2926(m, b+96, 3, hC+hD+26, ez<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ez)>>(uint(eC)%32))&eD|(ey<<(uint(eA)%32)>>(uint(eB)%32)+int32(uint32(ey)>>(uint(eC)%32))&eD))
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
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	hl = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 81402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 27185
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aA+122245, b)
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
	Fn4944(m, fp+81351, 834, fp+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 81402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 27185
	hi = m.G10
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, aX+122245, b+32)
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
	fE = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[34])))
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
	fK = m.G27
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
	h = Fn4931(m, X, cc, cd)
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
	fL = m.G22
	if h == fL {
		goto F
	}
	fM = m.G21
	if h == fM {
		goto F
	}
	fN = m.G5
	if h != fN {
		goto aN
	}
F:
	fO = m.G22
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
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	if cm == 0 {
		goto aP
	}
	fQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[35])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[36])))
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
	Fn4944(m, e8+81351, s, e8+3579)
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
	fy = Fn5146(m, l3, bU, b+64, b+56, l2, az, fx+81402)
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
	ft = Fn5146(m, l3, bU, b+64, b+56, l2, az, fs+81402)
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
	fG = m.G13
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, b6, fH)
	a = m.M
	if fI == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	b7 = Fn4947(m, a7)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[33])))
	bx = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[35])))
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
	ep = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[36])))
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[37])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[38])))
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
	gl = m.G27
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
	e = Fn4931(m, ad, dg, dh)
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
	fS = m.G13
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cr, fT)
	a = m.M
	if fU == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cs = Fn4947(m, ba)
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
	gc = m.G27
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
	aa = Fn4931(m, Z, cO, cP)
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
	cx = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[39])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[40])))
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
		f9 = Fn4948(m, k, d)
		a = m.M
		l = f9
		goto ae
	}
bw:
	ga = Fn4949(m, k, d)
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
	ge = m.G27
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
	c0 = Fn4931(m, ab, cZ, cY)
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
	gh = m.G13
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, da, gi)
	a = m.M
	if gj == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	db = Fn4947(m, bi)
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
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[41])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[33])))
	bp = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[42])))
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
	gK = m.G27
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
	z = Fn4931(m, af, dK, dL)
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
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[43])))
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
	gF = m.G13
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, dB, gG)
	a = m.M
	if gH == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dC = Fn4947(m, bp)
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
	gM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[33])))
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[44])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[45])))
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
	gO = m.G13
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dU, gP)
	a = m.M
	if gQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn4947(m, bt)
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
	gW = m.G27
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
	g = Fn4931(m, ah, d3, d4)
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
	gX = m.G22
	if g == gX {
		goto ay
	}
	gY = m.G21
	if g == gY {
		goto ay
	}
	gZ = m.G5
	if g != gZ {
		goto b0
	}
ay:
	g0 = m.G22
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
	g5 = m.G13
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, en, g6)
	a = m.M
	if g7 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	eo = Fn4947(m, bx)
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
	es = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[39])))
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
	hh = m.G27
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
	ak = Fn4931(m, aj, eB, eC)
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
func Fn5387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cK, b, cL, am, an, aP, cM, cN, t, ad, cO, cP, cQ, ae, aQ int32
	var O, cR, cS, cT, cU, aR, cV, cW, af, cX, cY, cZ, aS, aT, aU, aV int32
	var aW, j, ag, c0, c1, c2, aX, c3, ao, c4, P, aY, aZ, c5, c6, c7 int32
	var a0, l, c8, c9, ap, aq, a1, a2, a3, a4, a5, Q, A, a6, a7, d int32
	var a8, a9, ba, bb, da, db, bc, dc, dd, de, df, dg, bd, dh, di, be int32
	var bf, dj, bg, bh, bi, bj, ar, n, dk, bk, dl, bl, dm, dn, o, as int32
	var do, bm, dp, bn, dq, dr, p, at, bo, bp, bq, br, bs, bt, bu, au int32
	var bv, bw, bx, by, ds, dt, av, bz, du, aw, ax, bA, bB, dv, dw, dx int32
	var dy, bC, dz, dA, bD, dB, c, bE, dC, ay, dD, R, bF, bG, dE, dF int32
	var dG, dH, dI, bH, e, dJ, dK, dL, dM, bI, bJ, dN, bK, az, dO, bL int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, ah, d0, d1, aA, bM int32
	var d2, d3, q, bN, d4, d5, bO, d6, d7, ai, bP, bQ, r, d8, d9, ea int32
	var k, bR, bS, bT, bU, eb, ec, bV, ed, ee, B, bW, bX, ef, eg, aB int32
	var aC, bY, bZ, b0, b1, b2, C, u, b3, b4, eh, v, b5, S, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ei, ce, aD, cf, ej, cg, ch, ci, ek, aE int32
	var aF, aG, aH, aj, aI, cj, ck, D, E, F, G, H, cl, cm, T, U int32
	var V, W, aJ, aK, aL, aM, aN, I, J, K, L, X, N, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, f, g, h, i, cA, el int32
	var Y, Z, ak, aa, ab, cB, w, x, y, z, cC, cD, cE, cF, cG, cH int32
	var s, al, cI, cJ, ac int32
	var em int64
	_, _ = cQ, cZ
	aO = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	cL = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	if l3 == aO {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 78433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 122704
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, af+122245, b)
	a = m.M
b:
	aW = m.G1
	Fn4944(m, aW+78397, 2793, aW+3579)
	a = m.M
	ac = 0
e:
	m.G0 = b + 96
	return ac
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		ac = s
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		ac = s
		goto e
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		ac = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ac = s
	goto e
s:
	ag = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[48])))
	c2 = m.Env.PyObject_HasAttrWithError(m, O, c1)
	a = m.M
	switch c2 + 1 {
	case 0:
		f = ag
		g = ag
		h = ag
		i = 2797
		goto a
	case 1:
		goto V
	default:
	}
	aX = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[33])))
	ao = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[49])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ao, c4)
	a = m.M
	if P == 0 {
		goto W
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		l = P
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
	l = P
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c9 = m.G27
	if c8 == c9 {
		goto X
	}
	a5 = b + 84
	Q = l
	A = 0
	a6 = -2147483648
Y:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	d = Fn4931(m, Q, a5, a6)
	a = m.M
	if A == a7 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if d == 0 {
		goto i
	}
	da = m.G5
	if j != da {
		goto Z
	}
	db = m.G21
	bc = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bc {
		goto v
	}
	dc = m.G21
	*(*int32)(unsafe.Add(a, uint32(dc))) = bc + 1
v:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[50])))
	dx = m.Env.PyObject_GetOptionalAttr(m, O, dw, b+80)
	a = m.M
	if dx != 0 {
		goto aa
	}
	dy = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < bC {
		goto ab
	}
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(dz))) = bC + 1
ab:
	dA = m.G5
	c = dA
ac:
	bE = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[33])))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[51])))
	dD = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dC, ay, dD)
	a = m.M
	if R == 0 {
		goto ad
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		e = R
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bF + 1
	e = R
w:
	dJ = m.G22
	if c == dJ {
		goto x
	}
	dK = m.G21
	if c == dK {
		goto x
	}
	dL = m.G5
	if c != dL {
		goto ae
	}
x:
	dM = m.G22
	bK = base.B2i32(c == dM)
af:
	if bK == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G26
	if az != dO {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		q = c
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
	q = c
y:
	bN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	bO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d7 = m.G21
	ai = Fn5155(m, b+80, 3, d6+12, bO<<25>>31+int32(uint32(bO)>>2)&7)
	a = m.M
	if ai != 0 {
		goto ai
	}
	I = c
	J = 0
	K = d7
	L = 2810
	X = e
	N = q
z:
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto A
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if N == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	if J == 0 {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cs
	if cs != 0 {
		f = d
		g = I
		h = K
		i = L
		goto a
	}
	ct = I
	cu = J
	cv = K
	cw = L
aj:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	f = d
	g = ct
	h = cv
	i = cw
a:
	cA = m.G1
	Fn4944(m, cA+78397, i, cA+3579)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = f
	Z = g
	ak = el
	aa = h
	ab = ag
B:
	if 1073741823 < ak {
		w = Y
		x = Z
		y = aa
		z = ab
		goto k
	}
	cB = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		w = Y
		x = Z
		y = aa
		z = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = Y
	x = Z
	y = aa
	z = ab
k:
	if w == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto m
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if x == 0 {
		s = z
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		s = z
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		s = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = z
	goto c
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aU != 0 {
		j = aU
		goto s
	}
	aV = m.G1
	Fn4944(m, aV+78397, 2795, aV+3579)
	a = m.M
	s = 0
	goto c
al:
	if t == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
n:
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[47])))
	cT = m.Env.PyObject_GetOptionalAttr(m, O, cS, b+80)
	a = m.M
	if cT != 0 {
		goto ak
	}
	cU = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < aR {
		goto am
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = aR + 1
am:
	cW = m.G5
	j = cW
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	O = ae
	goto n
r:
	cM = m.G1
	cN = Fn5146(m, l3, l1+l2<<2, b+80, b+64, l2, am, cM+78433)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cN < 0 {
		goto al
	}
	if l2 != 0 {
		O = t
		goto n
	}
	if t != 0 {
		O = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 78433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 122704
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, ad+122245, b+32)
	a = m.M
	goto b
T:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aP {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aP + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto r
C:
	cz = 0
	f = cx
	g = cz
	h = cz
	i = cy
	goto a
i:
	cx = 0
	cy = 2798
	goto C
o:
	I = aJ
	J = aK
	K = aL
	L = aM
	X = aN
	N = 0
	goto z
f:
	if W == 0 {
		f = d
		g = T
		h = U
		i = V
		goto a
	}
	aJ = T
	aK = 0
	aL = U
	aM = V
	aN = W
	goto o
g:
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		T = D
		U = E
		V = F
		W = G
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		T = D
		U = E
		V = F
		W = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	T = D
	U = E
	V = F
	W = G
	goto f
D:
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto E
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if aI == 0 {
		T = aE
		U = aF
		V = aG
		W = aH
		goto f
	}
	D = aE
	E = aF
	F = aG
	G = aH
	H = aI
	goto g
F:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if bA <= 1073741823 {
		goto ap
	}
	w = aw
	x = 0
	y = ax
	z = j
	goto k
G:
	dk = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[47])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bl == 0 {
		goto aq
	}
	dm = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, bk)
	a = m.M
	o = dm
ar:
	if o != 0 {
		goto as
	}
	as = 0
	D = as
	E = as
	F = 2802
	G = as
	H = n
	goto g
V:
	bf = 0
	dj = m.G5
	if j != dj {
		aw = bf
		ax = bf
		goto F
	}
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		s = bg
		goto c
	}
	bi = m.G5
	bj = bh + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	ar = 0
	Y = ar
	Z = ar
	ak = bj
	aa = ar
	ab = bi
	goto B
W:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto at
	}
	c5 = m.G13
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, aZ, c6)
	a = m.M
	if c7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	a0 = Fn4947(m, ao)
	a = m.M
	if a0 == 0 {
		goto i
	}
	l = a0
	goto t
X:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + 1
au:
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
av:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	a5 = b + 80
	Q = ap
	A = aq
	a6 = 1
	goto Y
Z:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[54])))
	df = m.Env.PyObject_GetOptionalAttr(m, j, de, b+80)
	a = m.M
	if df != 0 {
		goto aw
	}
	dg = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bd {
		goto ax
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = bd + 1
ax:
	di = m.G5
	n = di
	goto G
aw:
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if be != 0 {
		n = be
		goto G
	}
	cx = d
	cy = 2803
	goto C
aq:
	dn = m.Env.PyObject_GetAttr(m, d, bk)
	a = m.M
	o = dn
	goto ar
as:
	do = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[54])))
	dp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bn == 0 {
		goto ay
	}
	dq = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, o, bm)
	a = m.M
	p = dq
az:
	if p != 0 {
		goto aA
	}
	at = 0
	aE = at
	aF = at
	aG = 2802
	aH = at
	aj = o
	aI = n
	goto D
ay:
	dr = m.Env.PyObject_GetAttr(m, o, bm)
	a = m.M
	p = dr
	goto az
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bq = 0
	br = 2803
	bs = Fn5342(m, p, j)
	a = m.M
	if !(bq <= bs) {
		D = bq
		E = 0
		F = br
		G = p
		H = n
		goto g
	}
	if bs != 0 {
		goto aB
	}
	au = 0
aC:
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	ds = m.G21
	dt = m.G22
	if au != 0 {
		goto aD
	}
	av = ds
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bz {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bz + 1
aF:
	du = m.G22
	if au == 0 {
		goto v
	}
	aw = d
	ax = du
	goto F
aB:
	bt = 0
	bu = Fn5342(m, p, n)
	a = m.M
	if bt <= bu {
		au = bu
		goto aC
	}
	D = bt
	E = 0
	F = br
	G = p
	H = n
	goto g
aD:
	av = dt
	goto aE
ap:
	bB = bA + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	Y = aw
	Z = 0
	ak = bB
	aa = ax
	ab = j
	goto B
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dB = m.G21
	if bD != 0 {
		c = bD
		goto ac
	}
	f = d
	g = 0
	h = dB
	i = 2807
	goto a
ad:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto L
	}
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.G21
	dH = m.Env.PyErr_GivenExceptionMatches(m, bG, dF)
	a = m.M
	if dH != 0 {
		goto aG
	}
	f = d
	g = c
	h = dG
	i = 2808
	goto a
L:
	dI = m.G21
	bH = Fn4947(m, ay)
	a = m.M
	if bH != 0 {
		e = bH
		goto w
	}
	f = d
	g = c
	h = dI
	i = 2808
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ae:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	dN = m.G21
	if bI <= bJ {
		bK = bJ
		goto af
	}
	aJ = c
	aK = bI
	aL = dN
	aM = 2810
	aN = e
	goto o
d:
	d8 = m.G5
	if r != d8 {
		k = r
		goto aH
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	k = ea
aH:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bR + 1
aI:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bU = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ee = m.G21
	B = Fn5155(m, b+80, 3, ed+107, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if B != 0 {
		goto aJ
	}
	I = c
	J = k
	K = ee
	L = 2809
	X = e
	N = 0
	goto z
ag:
	d1 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[58])))
	bM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bM {
		r = aA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bM + 1
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[58])))
	r = d3
	goto d
ah:
	dP = m.G24
	if az != dP {
		goto aK
	}
	dQ = m.G24
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	dS = m.T0[dR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = dS
N:
	d0 = m.G21
	if ah != 0 {
		q = ah
		goto y
	}
	aJ = c
	aK = 0
	aL = d0
	aM = 2810
	aN = e
	goto o
aK:
	dT = m.G25
	if az == dT {
		dU = m.G25
		dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
		dW = m.T0[dV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ah = dW
		goto N
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[59])))
	dZ = m.Env.PyObject_Format(m, c, dY)
	a = m.M
	ah = dZ
	goto N
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		r = ai
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		r = ai
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = ai
	goto d
aJ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto O
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = m.G27
	if ef == eg {
		goto aL
	}
	b2 = b + 72
	C = e
	u = 0
	b3 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	b4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	v = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[61])))
	if v == 0 {
		goto aN
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + 1
aO:
	S = m.Env.PyObject_Vectorcall(m, C, b2, b3, v)
	a = m.M
	if u == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto Q
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ei = m.G21
	ce = 2808
	if S == 0 {
		f = d
		g = c
		h = ei
		i = ce
		goto a
	}
	aD = 0
	Fn4979(m, S, aD, aD, aD)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	ej = m.G21
	if 1073741823 < cf {
		f = d
		g = c
		h = ej
		i = ce
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	ch = m.G21
	ci = 2808
	if cg == 0 {
		ct = c
		cu = S
		cv = ch
		cw = ci
		goto aj
	}
	f = d
	g = c
	h = ch
	i = ci
	goto a
aL:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bY {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bY + 1
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bZ + 1
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	b2 = b + 68
	C = aB
	u = aC
	b3 = 2
	goto aM
aN:
	ek = m.G21
	aE = c
	aF = ek
	aG = 2808
	aH = C
	aj = B
	aI = u
	goto D
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 27185
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+122245, b)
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
	Fn7809(m, fA+106156, 127, fA+1441)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 27185
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+122245, b+32)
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
	fQ = m.G27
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
	U = Fn7802(m, A, aV, aW)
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
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[64])))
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
	Fn7809(m, e3+106156, ak, e3+1441)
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
	fI = Fn7913(m, l3, b3, b+80, b+64, l2, aT, fH+107534)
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
	fD = Fn7913(m, l3, b3, b+80, b+64, l2, aT, fC+107534)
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
	Fn7809(m, ff+106156, be, ff+1441)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[65])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[66])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[67])))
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
	Fn7809(m, cK+106156, 128, cK+1441)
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
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[68])))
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
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cs = Fn7812(m, by)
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
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[64])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[69])))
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
	f8 = m.G13
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cN, f9)
	a = m.M
	if ga == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cO = Fn7812(m, bz)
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
	gg = m.G27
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
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[72])))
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
	gj = m.G22
	if c == gj {
		goto ab
	}
	gk = m.G21
	if c == gk {
		goto ab
	}
	gl = m.G5
	if c != gl {
		goto bl
	}
ab:
	gm = m.G22
	db = base.B2i32(c == gm)
bm:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[65])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[73])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[65])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[74])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[75])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[76])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[65])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[74])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[77])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[67])))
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
	gq = m.G13
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	df = Fn7812(m, aX)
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
	gv = m.G13
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, di, gw)
	a = m.M
	if gx == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dj = Fn7812(m, bG)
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
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[67])))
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
	gH = m.G27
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
	G = Fn7802(m, at, dv, dw)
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
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[74])))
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
	gK = m.G13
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
	dI = Fn7812(m, bK)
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
	gN = m.G13
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dK, gO)
	a = m.M
	if gP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dL = Fn7812(m, aX)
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
	gS = m.G13
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dO, gT)
	a = m.M
	if gU == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dP = Fn7812(m, bL)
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
	g4 = m.G27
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
	I = Fn7802(m, aw, d2, d3)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[65])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[78])))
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
	g7 = m.G13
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
	ef = Fn7812(m, bO)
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
	hf = m.G27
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
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[79])))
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
	hm = m.G27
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
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[79])))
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
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hr = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[63])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU + 27185
	fE = m.G10
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aU+122245, b)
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
	Fn7809(m, fA+106007, 300, fA+1441)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi + 27185
	ho = m.G10
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bi+122245, b+32)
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
	fQ = m.G27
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
	U = Fn7802(m, A, aV, aW)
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
	cm = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[64])))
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
	Fn7809(m, e3+106007, ak, e3+1441)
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
	fI = Fn7913(m, l3, b3, b+80, b+64, l2, aT, fH+107534)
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
	fD = Fn7913(m, l3, b3, b+80, b+64, l2, aT, fC+107534)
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
	Fn7809(m, ff+106007, be, ff+1441)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[65])))
	bz = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[66])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[67])))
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
	Fn7809(m, cK+106007, 301, cK+1441)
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
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	by = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[68])))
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
	fX = m.G13
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cs = Fn7812(m, by)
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
	cB = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[64])))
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[69])))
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
	f8 = m.G13
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cN, f9)
	a = m.M
	if ga == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cO = Fn7812(m, bz)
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
	gg = m.G27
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
	gh = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gi
	E = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[72])))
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
	gj = m.G22
	if c == gj {
		goto ab
	}
	gk = m.G21
	if c == gk {
		goto ab
	}
	gl = m.G5
	if c != gl {
		goto bl
	}
ab:
	gm = m.G22
	db = base.B2i32(c == gm)
bm:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[65])))
	aX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[73])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[65])))
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[74])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[81])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[82])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[65])))
	bL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[74])))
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
	dQ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[83])))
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
	dV = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[67])))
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
	gq = m.G13
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	df = Fn7812(m, aX)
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
	gv = m.G13
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, di, gw)
	a = m.M
	if gx == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	dj = Fn7812(m, bG)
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
	dp = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[67])))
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
	gH = m.G27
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
	G = Fn7802(m, at, dv, dw)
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
	gI = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65])))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[74])))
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
	gK = m.G13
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
	dI = Fn7812(m, bK)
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
	gN = m.G13
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dK, gO)
	a = m.M
	if gP == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dL = Fn7812(m, aX)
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
	gS = m.G13
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dO, gT)
	a = m.M
	if gU == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dP = Fn7812(m, bL)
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
	g4 = m.G27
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
	I = Fn7802(m, aw, d2, d3)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[65])))
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[84])))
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
	g7 = m.G13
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
	ef = Fn7812(m, bO)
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
	hf = m.G27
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
	K = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[79])))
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
	hm = m.G27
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
	N = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[79])))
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
func Fn9025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hc = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 27185
	fc = m.G10
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aD+122245, b)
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
	Fn8890(m, e8+107158, 1304, e8+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 27185
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, aR+122245, b+32)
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
	Fn8890(m, bP+107158, 1306, bP+2197)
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
	fg = Fn8994(m, l3, bF, b+64, b+80, l2, aC, ff+107534)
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
	fb = Fn8994(m, l3, bF, b+64, b+80, l2, aC, fa+107534)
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
	fn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[87])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[88])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[87])))
	a6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[90])))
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
	Fn8890(m, eT+107158, aN, eT+2197)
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
	fp = m.G13
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, bS, fq)
	a = m.M
	if fr == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bT = Fn8893(m, a5)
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
	fu = m.G13
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_GivenExceptionMatches(m, bW, fv)
	a = m.M
	if fw == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn8893(m, a6)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[91])))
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
	fG = m.G27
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
	H = Fn8876(m, W, b9, ca)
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
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[92])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[87])))
	a9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[88])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[87])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[89])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[90])))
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
	fM = m.G13
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, co, fN)
	a = m.M
	if fO == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cp = Fn8893(m, a9)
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
	fR = m.G13
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cs, fS)
	a = m.M
	if fT == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ct = Fn8893(m, ba)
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
	cz = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[93])))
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
	f3 = m.G27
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
	K = Fn8876(m, Z, cG, cH)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[94])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[87])))
	bd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[88])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[87])))
	be = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[89])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[90])))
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
	f9 = m.G13
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cV, ga)
	a = m.M
	if gb == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cW = Fn8893(m, bd)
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
	ge = m.G13
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cZ, gf)
	a = m.M
	if gg == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	c0 = Fn8893(m, be)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[95])))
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
	gr = m.G27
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
	O = Fn8876(m, ac, dd, de)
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
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[96])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[87])))
	bh = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[88])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[87])))
	bi = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[89])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[90])))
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
	gx = m.G13
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, ds, gy)
	a = m.M
	if gz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dt = Fn8893(m, bh)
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
	gC = m.G13
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dw, gD)
	a = m.M
	if gE == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn8893(m, bi)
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
	dD = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[97])))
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
	gO = m.G27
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
	R = Fn8876(m, af, dK, dL)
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[98])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[87])))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[89])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[99])))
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
	Fn8890(m, eC+107158, 1312, eC+2197)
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
	gU = m.G13
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dZ, gV)
	a = m.M
	if gW == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	d0 = Fn8893(m, bl)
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
	g6 = m.G27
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
	ai = Fn8876(m, ah, ej, ek)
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
	d5 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[100])))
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
	S = Fn9022(m, d, A)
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
	g8 = m.G27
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
	ev = Fn8876(m, aj, et, eu)
	a = m.M
	Fn8862(m, bq)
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
func Fn9086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	hn = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 27185
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, aK+122245, b)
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
	Fn8890(m, fL+106997, 2140, fL+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0 + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0 + 27185
	hk = m.G10
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, a0+122245, b+32)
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
	fZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[87])))
	be = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[89])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[99])))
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
	Fn8890(m, fy+106997, ac, fy+2197)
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
	fT = Fn8994(m, l3, bU, b+80, b+64, l2, aJ, fS+107534)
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
	fO = Fn8994(m, l3, bU, b+80, b+64, l2, aJ, fN+107534)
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
	f1 = m.G13
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, b6, f2)
	a = m.M
	if f3 != 0 {
		goto aW
	}
	ac = 2142
	goto a
I:
	b7 = Fn8893(m, be)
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
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[103])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[87])))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[89])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[104])))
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
	ge = m.G13
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, cg, gf)
	a = m.M
	if gg == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	ch = Fn8893(m, bf)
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
	gl = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[87])))
	bg = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[89])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[105])))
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
	gn = m.G13
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, co, gp)
	a = m.M
	if gq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cp = Fn8893(m, bg)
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
	cv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[106])))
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
	gA = m.G27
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
	x = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[107])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[87])))
	bl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[89])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[108])))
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
	gE = m.G13
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_GivenExceptionMatches(m, cR, gF)
	a = m.M
	if gG == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cS = Fn8893(m, bl)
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
	gM = m.G27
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
	gN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gN
	z = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[110])))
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
	gP = m.G27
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
	gQ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gR
	C = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[113])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[87])))
	bu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[89])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[114])))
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
	gU = m.G13
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dB, gV)
	a = m.M
	if gW == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dC = Fn8893(m, bu)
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
	g1 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[87])))
	bv = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[89])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[108])))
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
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g4)
	a = m.M
	if g5 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dK = Fn8893(m, bv)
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
	hb = m.G27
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
	hc = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hc
	E = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[110])))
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
	he = m.G27
	if hd == he {
		goto bX
	}
	ec = b + 84
	F = 0
	ed = -2147483647
	al = f
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	hf = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	hg = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[115])))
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
	hi = m.G27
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
	H = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[116])))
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
func Fn10745(m *base.Module) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a8
	gG = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[120])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	ah = Fn10772(m, b+360, b+368, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122]))) = ah
	if ah == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bc
	gH = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gH
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[119])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	ai = Fn10772(m, b+352, b+368, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126]))) = ai
	if ai == 0 {
		goto a
	}
	K = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bg
	gI = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gI
	bh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
	bi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[120])))
	bj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[128])))
	aj = Fn10772(m, b+344, b+368, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129]))) = aj
	if aj == 0 {
		goto a
	}
	L = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bk
	gJ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gJ
	bl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[119])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	ak = Fn10772(m, b+336, b+368, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132]))) = ak
	if ak == 0 {
		goto a
	}
	N = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bo
	gK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gK
	bp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[120])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	al = Fn10772(m, b+328, b+368, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136]))) = al
	if al == 0 {
		goto a
	}
	O = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	gL = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gL
	bt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[119])))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	bv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	am = Fn10772(m, b+320, b+368, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[139]))) = am
	if am == 0 {
		goto a
	}
	P = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bw
	gM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gM
	bx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[119])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[142])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143])))
	an = Fn10772(m, b+312, b+368, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144]))) = an
	if an == 0 {
		goto a
	}
	Q = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bA
	gN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gN
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	ao = Fn10772(m, b+304, b+368, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[148]))) = ao
	if ao == 0 {
		goto a
	}
	R = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bE
	gO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gO
	bF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[119])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	bH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	ap = Fn10772(m, b+296, b+368, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[152]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bJ
	gP = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gP
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[119])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[156])))
	aq = Fn10772(m, b+288, b+368, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[157]))) = aq
	if aq == 0 {
		goto a
	}
	y = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bP
	gQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gQ
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	ar = Fn10772(m, b+280, b+368, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163]))) = ar
	if ar == 0 {
		goto a
	}
	r = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bV
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = as
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bX
	gR = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gR
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[119])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[168])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[169])))
	at = Fn10772(m, b+272, b+368, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170]))) = at
	if at == 0 {
		goto a
	}
	z = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b3
	gS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gS
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174])))
	au = Fn10772(m, b+264, b+368, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175]))) = au
	if au == 0 {
		goto a
	}
	v = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cb
	gT = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gT
	cc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	av = Fn10772(m, b+256, b+368, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[183]))) = av
	if av == 0 {
		goto a
	}
	S = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cf
	gU = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gU
	cg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[119])))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[186])))
	aw = Fn10772(m, b+248, b+368, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[187]))) = aw
	if aw == 0 {
		goto a
	}
	d = m.G1
	gV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gV
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	gW = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ax = Fn10772(m, b+240, b+368, cK, cJ, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216]))) = ax
	if ax == 0 {
		goto a
	}
	h = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cP
	gX = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = gX
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cT
	gY = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gY
	cU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	ay = Fn10772(m, b+232, b+368, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225]))) = ay
	if ay == 0 {
		goto a
	}
	T = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cX
	gZ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gZ
	cY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[119])))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[227])))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[228])))
	az = Fn10772(m, b+224, b+368, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[229]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	g0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	aA = Fn10772(m, b+216, b+368, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239]))) = aA
	if aA == 0 {
		goto a
	}
	i = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dk
	g1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g1
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[244])))
	aB = Fn10772(m, b+208, b+368, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dq
	g2 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g4
	dr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	ds = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250])))
	dt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[251])))
	aC = Fn10772(m, b+200, b+368, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[252]))) = aC
	if aC == 0 {
		goto a
	}
	U = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = du
	g5 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g5
	dv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[254])))
	dx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[255])))
	aD = Fn10772(m, b+192, b+368, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[256]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dy
	g6 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g6
	dz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[119])))
	dA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[258])))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[259])))
	aE = Fn10772(m, b+184, b+368, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[260]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dD
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g7
	dE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119])))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[263])))
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[264])))
	aF = Fn10772(m, b+176, b+368, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[265]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dM
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ab
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ac
	g8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g8
	dN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	dO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274])))
	dP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	aG = Fn10772(m, b+168, b+368, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dV
	g9 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_rotl(g9, int64(32))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[119])))
	dX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[281])))
	dY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	ha = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha
	aH = Fn10772(m, b+160, b+368, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[284]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d7
	hb = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hb
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[289])))
	aI = Fn10772(m, b+152, b+368, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290]))) = aI
	if aI == 0 {
		goto a
	}
	s = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ee
	aa = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aJ
	ef = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[293])))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[294])))
	hc = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hc
	aK = Fn10772(m, b+144, b+368, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296]))) = aK
	if aK == 0 {
		goto a
	}
	t = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = el
	em = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = em
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = en
	hd = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hd
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	aL = Fn10772(m, b+136, b+368, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[303]))) = aL
	if aL == 0 {
		goto a
	}
	g = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eE
	he = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = he
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	aM = Fn10772(m, b+128, b+368, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314]))) = aM
	if aM == 0 {
		goto a
	}
	u = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eN
	hf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hf
	eO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	eP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[317])))
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[318])))
	aN = Fn10772(m, b+120, b+368, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[319]))) = aN
	if aN == 0 {
		goto a
	}
	e = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e6
	hg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hg
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	aO = Fn10772(m, b+112, b+368, e7, e8, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326]))) = aO
	if aO == 0 {
		goto a
	}
	f = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fn
	hh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(hi, int64(32))
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[333])))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[334])))
	aP = Fn10772(m, b+104, b+368, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[335]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fu
	hj = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hj
	fv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	fw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	fx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	aQ = Fn10772(m, b+96, b+368, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[341]))) = aQ
	if aQ == 0 {
		goto a
	}
	l = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fG
	hk = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hk
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345])))
	aR = Fn10772(m, b+88, b+368, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))) = aR
	if aR == 0 {
		goto a
	}
	q = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	fS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[347])))
	fT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[348])))
	hl = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	aS = Fn10772(m, b+80, b+368, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[350]))) = aS
	if aS == 0 {
		goto a
	}
	o = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[352])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[353])))
	hm = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hm
	aT = Fn10772(m, b+72, b+368, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[355]))) = aT
	if aT == 0 {
		goto a
	}
	D = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f6
	hn = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[358])))
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[359])))
	aU = Fn10772(m, b+64, b+368, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[360]))) = aU
	if aU == 0 {
		goto a
	}
	A = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gb
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ad
	ho = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ho
	gc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[362])))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[363])))
	aV = Fn10772(m, b+56, b+368, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[364]))) = aV
	if aV == 0 {
		goto a
	}
	E = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gg
	hp = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hp
	gh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[119])))
	gi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	gj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[366])))
	aW = Fn10772(m, b+48, b+368, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[367]))) = aW
	if aW == 0 {
		goto a
	}
	F = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gk
	hq = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
	gl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	gm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	gn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[369])))
	aX = Fn10772(m, b+40, b+368, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[370]))) = aX
	if aX == 0 {
		goto a
	}
	W = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gp
	hs = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hs
	gq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[119])))
	gr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[227])))
	gs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
	aY = Fn10772(m, b+32, b+368, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[372]))) = aY
	if aY == 0 {
		goto a
	}
	G = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gu
	ht = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ht
	gv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	gw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[375])))
	gx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[376])))
	aZ = Fn10772(m, b+24, b+368, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[377]))) = aZ
	if aZ == 0 {
		goto a
	}
	X = m.G1
	hu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	gy = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[119])))
	gz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[379])))
	gA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[380])))
	a0 = Fn10772(m, b+16, b+368, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[381]))) = a0
	if a0 == 0 {
		goto a
	}
	H = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gC
	hw = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hw
	gD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	gE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[384])))
	gF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[385])))
	a1 = Fn10772(m, b+8, b+368, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[386]))) = a1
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
func Fn11348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ev, b, az, aA, aB, bn, aC, bo, aD, bp, aE, bq, aF, br, aG int32
	var ew, ex, bs, ey, bt, ez, bu, C, eA, aH, eB, aI, eC, aJ, eD, V int32
	var bv, aK, aL, bw, aM, bx, aN, by, aO, bz, eE, bA, eF, bB, I, eG int32
	var bC, bD, eH, eI, eJ, g, D, h, J, w, bE, eK, eL, eM, bF, bG int32
	var bH, eN, eO, eP, eQ, bI, bJ, bK, eR, W, eS, bL, eT, eU, k, bM int32
	var bN, bO, aP, eV, eW, bP, bQ, aQ, bR, bS, bT, bU, eX, bV, eY, eZ int32
	var l, bW, bX, e0, e1, bY, bZ, aR, b0, b1, b2, f, e2, b3, aS, e3 int32
	var e4, e, b4, b5, e5, e6, b6, e7, b7, e8, b8, b9, ca, e9, cb, cc int32
	var fa, fb, cd, fc, ce, cf, fd, cg, ch, fe, ci, ff, cj, fg, ck, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, K, aT, aU, fr, aV, X, cl int32
	var L, cm, cn, c, fs, ft, fu, fv, co, cp, cq, cr, aW, fw, fx, d int32
	var cs, ct, cu, fy, Y, fz, fA, fB, cv, fC, cw, cx, fD, fE, fF, fG int32
	var cy, cz, fH, cA, cB, fI, cC, fJ, cD, fK, cE, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, aX, fV, cF, cG, fW, cH, cI, fX, fY, fZ, cJ int32
	var f0, cK, cL, f1, f2, cM, f3, f4, f5, cN, cO, f6, cP, f7, cQ, f8 int32
	var cR, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, q, aY, A, cS, cT int32
	var cU, cV, j, gj, gk, gl, gm, cW, cX, cY, cZ, s, c0, gn, c1, gp int32
	var gq, gr, c2, gs, gt, c3, gu, c4, c5, c6, c7, B, c8, c9, da, gv int32
	var gw, aZ, a0, db, dc, gx, Z, aa, N, a1, a2, E, dd, de, a3, x int32
	var y, gy, O, df, dg, P, dh, di, a4, dj, gz, a5, gA, Q, dk, dl int32
	var gB, gC, gD, dm, t, gE, dn, gF, do, gG, gH, u, dp, dq, gI, gJ int32
	var ab, a6, dr, ds, dt, du, dv, R, dw, dx, dy, gK, ac, dz, dA, dB int32
	var dC, a7, v, gL, gM, gN, gO, dD, dE, dF, dG, dH, gP, dI, dJ, ad int32
	var dK, dL, dM, dN, z, dO, dP, a8, a9, F, G, dQ, dR, dS, dT, ba int32
	var bb, bc, bd, ae, be, bf, bg, bh, dU, dV, af, ag, ah, ai, dW, dX int32
	var dY, n, o, p, aj, dZ, d0, H, S, bi, ak, d1, d2, d3, d4, d5 int32
	var gQ, al, bj, bk, d6, r, i, am, d7, d8, an, d9, ea, ao, eb, ec int32
	var ap, ed, ee, aq, ef, eg, ar, as, gR, gS, gT, at, eh, ei, au, ej int32
	var ek, av, el, em, aw, en, eo, ax, ep, eq, er, T, U int32
	var es, gU, gV, gW int64
	var gX, gY, et, bl, gZ, eu, bm, g0 float64
	_, _, _, _, _, _, _ = eG, eJ, fp, fT, gh, gr, gT
	ay = 0
	ev = m.G0
	b = ev - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	az = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gW
	if l3 == ay {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto p
	}
	if aA == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 13698
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27185
	eG = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aL
	}
	bC = I + 6388
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if l2 < 4 {
		goto aN
	}
	bD = 5
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	eH = m.G10
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, I+122245, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if au == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < el {
		goto r
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = em
	if em != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw == 0 {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < en {
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eo
	if eo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ax == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	er = m.G1
	Fn11121(m, er+13671, 901, er+2982)
	a = m.M
	T = 0
	U = b
g:
	m.G0 = U + 192
	return T
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if at == 0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eh {
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ei
	if ei != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as + 13698
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 27185
	gR = m.G10
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, as+122245, b+96)
	a = m.M
	goto p
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	w = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	eK = m.G5
	if w != eK {
		goto u
	}
	eL = m.G5
	if h != eL {
		goto u
	}
	eM = m.G21
	if D != eM {
		goto u
	}
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		r = bF
		i = b
		goto d
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	r = bH
	i = b
d:
	am = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if am == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d7 {
		goto v
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d8
	if d8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if an == 0 {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d9 {
		goto w
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	if ea != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if ao == 0 {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eb {
		goto x
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	if ec != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ap == 0 {
		goto y
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aq == 0 {
		T = r
		U = i
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		T = r
		U = i
		goto g
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		T = r
		U = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	T = r
	U = i
	goto g
V:
	switch l2 + -4 {
	case 0:
		aK = ay
		goto ab
	case 1:
		goto aP
	default:
		goto aK
	}
W:
	aG = 0
	ew = m.G1
	ex = Fn11252(m, l3, l1+l2<<2, b+128, aG, b+160, l2, aA, ew+13698, aG)
	a = m.M
	if ex < aG {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bs != 0 {
		C = bs
		goto aQ
	}
	ey = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bt {
		goto aR
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bt + 1
aR:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	C = bu
aQ:
	if 3 < uint32(l2) {
		g = C
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if eA != 0 {
		goto aS
	}
	ar = l2
	goto h
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < br {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = br + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	goto W
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	goto X
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bp {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	goto Y
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	goto Z
aJ:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bn + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	goto aa
aS:
	aH = l2 + 1
	if aH == 4 {
		g = C
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+160+aH<<2)))
	if eB == 0 {
		ar = aH
		goto h
	}
	aI = l2 + 2
	if aI == 4 {
		g = C
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b+160+aI<<2)))
	if eC == 0 {
		ar = aI
		goto h
	}
	aJ = l2 + 3
	if aJ == 4 {
		g = C
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+160+aJ<<2)))
	if eD == 0 {
		ar = aJ
		goto h
	}
	g = C
	goto c
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = by + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aO
	if aK != 0 {
		g = aK
		goto c
	}
	eE = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bA {
		goto a2
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bA + 1
a2:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	g = bB
	goto c
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	aK = V
	goto ab
aL:
	bC = I + 6849
	goto aM
aN:
	bD = 4
	goto aO
u:
	eN = m.G22
	if D == eN {
		goto ac
	}
	eO = m.G21
	if D == eO {
		goto ac
	}
	eP = m.G5
	if D != eP {
		goto a4
	}
ac:
	eQ = m.G22
	bK = base.B2i32(D == eQ)
a5:
	eR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	W = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if bK == 0 {
		goto a6
	}
	eS = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[390])))
	if W == 0 {
		goto a7
	}
	eT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, J, bL)
	a = m.M
	k = eT
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k
	bM = 913
	if k != 0 {
		goto a9
	}
	bN = 0
	H = bN
	S = bN
	bi = bM
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak == 0 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto A
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	d5 = m.G1
	Fn11121(m, d5+13671, bi, d5+2982)
	a = m.M
	if S != 0 {
		goto ba
	}
	r = 0
	i = b
	goto d
ae:
	if 1073741823 < bj {
		r = al
		i = b
		goto d
	}
	d6 = bj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d6
	if d6 != 0 {
		r = al
		i = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	r = al
	i = b
	goto d
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aj == 0 {
		goto B
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto B
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	H = n
	S = o
	bi = p
	goto ad
a4:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto a5
	}
	n = bI
	o = 0
	p = 912
	goto a
af:
	dY = 0
	n = dY
	o = dY
	p = 915
	goto a
ag:
	e2 = m.G5
	if w == e2 {
		c = f
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b3 + 1
bb:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	e = m.Env.PyObject_VectorcallMethod(m, e4, b+128, int32(-2147483647), aS)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto ai
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	if e != 0 {
		goto bc
	}
	n = aS
	o = f
	p = 918
	goto a
a6:
	eX = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[392])))
	if W == 0 {
		goto bd
	}
	eY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, J, bV)
	a = m.M
	l = eY
be:
	if l == 0 {
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
bf:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	bY = m.Env.PyObject_VectorcallMethod(m, e1, b+128, int32(-2147483647), bX)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bZ < 1073741824 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
C:
	if bY == 0 {
		goto af
	}
	f = bY
	goto ag
a7:
	eU = m.Env.PyObject_GetAttr(m, J, bL)
	a = m.M
	k = eU
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
bh:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	bP = m.Env.PyObject_VectorcallMethod(m, eW, b+128, int32(-2147483647), aP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto D
	}
	aQ = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		bS = aQ
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR
bi:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	if bP != 0 {
		f = bP
		goto ag
	}
	H = bU
	S = aP
	bi = bM
	goto ad
bd:
	eZ = m.Env.PyObject_GetAttr(m, J, bV)
	a = m.M
	l = eZ
	goto be
bg:
	aR = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	b1 = aR
bk:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto C
bj:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0
	goto bk
aj:
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dW {
		n = af
		o = ah
		p = ai
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dX
	if dX != 0 {
		n = af
		o = ah
		p = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	n = af
	o = ah
	p = ai
	goto a
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	if bf == 0 {
		n = be
		o = bg
		p = bh
		goto a
	}
	af = be
	ag = bf
	ah = bg
	ai = bh
	goto aj
E:
	ae = ba
	be = 0
	bf = bb
	bg = bc
	bh = bd
	goto ak
ah:
	fs = m.G22
	if g == fs {
		goto am
	}
	ft = m.G21
	if g == ft {
		goto am
	}
	fu = m.G5
	if g != fu {
		goto bl
	}
am:
	fv = m.G22
	cq = base.B2i32(g == fv)
bm:
	if cq != 0 {
		goto bn
	}
	j = c
F:
	gj = m.G22
	if h == gj {
		goto an
	}
	gk = m.G21
	if h == gk {
		goto an
	}
	gl = m.G5
	if h != gl {
		goto bo
	}
an:
	gm = m.G22
	cY = base.B2i32(h == gm)
bp:
	if cY != 0 {
		goto bq
	}
	z = j
G:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if dO <= 1073741823 {
		goto br
	}
	r = z
	i = b
	goto d
bc:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = m.G24
	if e5 != e6 {
		goto bs
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G24
	if b6 != e7 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b7) {
		goto bt
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = e8 * (1 - b7&3)
	if b8 != 0 {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		aU = f
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	aU = f
ao:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = fr
	X = aU
bv:
	if 1073741823 < aV {
		L = X
		goto i
	}
	cl = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		L = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = X
i:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto ap
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	c = L
	goto ah
aq:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aV = aT
	X = e
	goto bv
ar:
	ba = e
	bb = 0
	bc = f
	bd = 918
	goto E
j:
	if K != 0 {
		aU = K
		goto ao
	}
	goto ar
bs:
	fq = m.Env.PyNumber_InPlaceAnd(m, f, e)
	a = m.M
	K = fq
	goto j
H:
	cg = *(*int32)(unsafe.Add(a, uint32(b6)+48))
	if cg == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	if ch == 0 {
		goto k
	}
	fe = m.G32
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fe != ci {
		K = ci
		goto j
	}
	ff = m.G32
	cj = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < cj {
		goto k
	}
	fg = m.G32
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ck
	if ck != 0 {
		goto k
	}
	fh = m.G32
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15654
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fj
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	fn = m.G10
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+122549, b+80)
	a = m.M
	goto ar
as:
	fc = m.G24
	ce = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	if ce == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	if cf == 0 {
		goto H
	}
	fd = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	K = fd
	goto j
bt:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fb&1 == 0 {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd <= 1073741823 {
		goto bw
	}
	L = e
	goto i
bu:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ca) {
		goto as
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = e9 * (1 - ca&3)
	if cb != 0 {
		goto bx
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc <= 1073741823 {
		goto by
	}
	L = e
	goto i
bx:
	fa = m.Env.PyLong_FromSsize_t(m, cb&b8)
	a = m.M
	K = fa
	goto j
by:
	aT = cc + 1
	goto aq
bw:
	aT = cd + 1
	goto aq
bl:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if co <= cp {
		cq = cp
		goto bm
	}
	n = co
	o = c
	p = 920
	goto a
e:
	af = 0
	ag = d
	ah = c
	ai = 921
	goto aj
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
bz:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	d = m.Env.PyObject_VectorcallMethod(m, fx, b+128, int32(-2147483647), aW)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto at
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	if d == 0 {
		n = aW
		o = c
		p = 921
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G25
	if cu != fy {
		goto bA
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = m.G25
	if Y != fz {
		goto bB
	}
	gX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fA = m.Env.PyFloat_FromDouble(m, base.F64_sub(gX, gY))
	a = m.M
	q = fA
b:
	if q == 0 {
		goto e
	}
	A = q
l:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto au
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		j = A
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		j = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = A
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
	A = c
	goto l
bA:
	fU = m.G24
	if cu != fU {
		goto bC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = m.G24
	if aX != fV {
		goto bD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cF) {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto av
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = fW * (1 - cG&3)
	if cH != 0 {
		goto bF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cI {
		A = c
		goto l
	}
	aY = cI
	goto I
bB:
	fB = m.G24
	if Y != fB {
		goto bG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cv) {
		goto bH
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = fC * (1 - cv&3)
	if cw != 0 {
		goto bI
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx < 1073741824 {
		aY = cx
		goto I
	}
	A = c
	goto l
bG:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if fF&1 == 0 {
		goto J
	}
	fG = m.G25
	cy = *(*int32)(unsafe.Add(a, uint32(fG)+48))
	if cy == 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto J
	}
	fH = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	q = fH
	goto b
K:
	gZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fE = m.Env.PyFloat_FromDouble(m, base.F64_sub(gZ, bl))
	a = m.M
	q = fE
	goto b
bI:
	bl = base.F64_convert_i32_s(cw)
	goto K
bH:
	et = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(et, float64(-1)) != 0 {
		bl = et
		goto K
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		bl = float64(-1)
		goto K
	}
	goto e
J:
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if cA == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto m
	}
	fI = m.G32
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if fI != cC {
		q = cC
		goto b
	}
	fJ = m.G32
	cD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < cD {
		goto m
	}
	fK = m.G32
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = cE
	if cE != 0 {
		goto m
	}
	fL = m.G32
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fN
	fQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+122549, b+48)
	a = m.M
	goto e
bC:
	gi = m.Env.PyNumber_InPlaceSubtract(m, c, d)
	a = m.M
	q = gi
	goto b
L:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+48))
	if cN == 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cO == 0 {
		goto n
	}
	f6 = m.G32
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if f6 != cP {
		q = cP
		goto b
	}
	f7 = m.G32
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cQ {
		goto n
	}
	f8 = m.G32
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cR
	if cR != 0 {
		goto n
	}
	f9 = m.G32
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gb
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+122549, b+64)
	a = m.M
	goto e
bD:
	f2 = m.G25
	if aX != f2 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bJ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = base.F64_convert_i32_s(f3 * (1 - cM&3))
aw:
	g0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bm, g0))
	a = m.M
	q = f5
	goto b
av:
	f0 = m.G24
	cK = *(*int32)(unsafe.Add(a, uint32(f0)+48))
	if cK == 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto L
	}
	f1 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	q = f1
	goto b
bE:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fZ&1 == 0 {
		goto av
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cJ < 1073741824 {
		aY = cJ
		goto I
	}
	A = c
	goto l
bF:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fY = m.Env.PyLong_FromSsize_t(m, fX*(1-cF&3)-cH)
	a = m.M
	q = fY
	goto b
bJ:
	eu = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eu, float64(-1)) != 0 {
		bm = eu
		goto aw
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto e
	}
	bm = float64(-1)
	goto aw
bo:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cW <= cX {
		cY = cX
		goto bp
	}
	n = cW
	o = j
	p = 923
	goto a
ax:
	ba = s
	bb = 0
	bc = j
	bd = 924
	goto E
M:
	if G == 0 {
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if F == 0 {
		goto O
	}
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	ae = s
	be = a9
	bf = E
	bg = j
	bh = 924
	goto ak
P:
	a9 = a8
	F = P
	G = O
	goto M
Q:
	a8 = 0
	goto P
bq:
	cZ = 0
	s = m.Env.PySet_New(m, cZ)
	a = m.M
	if s == 0 {
		n = cZ
		o = j
		p = 924
		goto a
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c0
	gn = m.G5
	if h != gn {
		goto bK
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1 + 19817
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, c1+122409, b+32)
	a = m.M
	c9 = c0
bL:
	ba = s
	bb = c9
	bc = j
	bd = 924
	goto E
ay:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	x = a3
	y = a3
az:
	gy = Fn11264(m, E, de, b+184, b+188, b+180, dd)
	a = m.M
	switch gy + 1 {
	case 0:
		a9 = 0
		F = x
		G = y
		goto M
	case 1:
		goto bM
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if y == 0 {
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if x == 0 {
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dj = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[394])))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[395])))
	gA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, gz, a5, gA)
	a = m.M
	if Q == a4 {
		goto bN
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		t = Q
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk + 1
	t = Q
aA:
	gE = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[396])))
	gF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if do == 0 {
		goto bO
	}
	gG = m.T0[do].(func(*base.Module, int32, int32) int32)(m, t, dn)
	a = m.M
	u = gG
bP:
	if u == 0 {
		a8 = t
		goto P
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto aB
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	gI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gJ = m.G27
	if gI == gJ {
		goto bQ
	}
	dv = -2147483647
	R = u
	dw = 0
	dx = b + 132
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	dy = 0
	gK = Fn11107(m, R, dx, dv, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gK
	ac = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ac == dy {
		goto T
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto T
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dB {
		goto aC
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dC
	if dC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	a7 = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if v == a7 {
		a8 = a7
		goto P
	}
	gL = m.G22
	if v == gL {
		goto aD
	}
	gM = m.G21
	if v == gM {
		goto aD
	}
	gN = m.G5
	if v != gN {
		goto bS
	}
aD:
	gO = m.G22
	dE = base.B2i32(v == gO)
bT:
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto aE
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dH
	if dE == dH {
		x = P
		y = O
		goto az
	}
	gP = m.Env.PySet_Add(m, s, O)
	a = m.M
	if gP == 0 {
		x = P
		y = O
		goto az
	}
	a9 = a7
	F = P
	G = O
	goto M
aF:
	E = B
	dd = c7
	de = 0
	goto ay
U:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	if N != 0 {
		E = N
		dd = a1
		de = a2
		goto ay
	}
	goto ax
o:
	N = Z
	a1 = 0
	a2 = aa
	goto U
bU:
	gx = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = gx
	aa = 0
	goto o
bV:
	da = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gv = m.G29
	if da == gv {
		goto aF
	}
	gw = m.G28
	if da == gw {
		goto aF
	}
	aZ = m.Env.PyObject_GetIter(m, B)
	a = m.M
	a0 = 0
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		Z = aZ
		aa = a0
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dc
	if dc != 0 {
		Z = aZ
		aa = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Z = aZ
	aa = a0
	goto o
bK:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gs = m.G9
	gt = m.G1
	if c2 == gs {
		goto bW
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[397])))
	gu = m.G33
	if c2 != gu {
		goto bX
	}
bW:
	c4 = m.Env.PyDict_Size(m, h)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		N = h
		a1 = 1
		a2 = c4
		goto U
	}
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5 + c6
	N = h
	a1 = c6
	a2 = c4
	goto U
bX:
	if c3 == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	c7 = 0
	B = m.Env.PyObject_VectorcallMethod(m, c3, b+128, int32(-2147483647), c7)
	a = m.M
	if B != 0 {
		goto bV
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c8
	c9 = c8
	goto bL
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto aG
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	Fn11087(m, y)
	a = m.M
	Fn11087(m, x)
	a = m.M
	ad = m.Env.PyNumber_InPlaceSubtract(m, j, s)
	a = m.M
	if ad == 0 {
		goto ax
	}
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		z = ad
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		z = ad
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = ad
	goto G
bN:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bY
	}
	gB = m.G13
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dl, gC)
	a = m.M
	if gD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn11124(m, a5)
	a = m.M
	if dm == 0 {
		goto Q
	}
	t = dm
	goto aA
bO:
	gH = m.Env.PyObject_GetAttr(m, t, dn)
	a = m.M
	u = gH
	goto bP
bQ:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr + 1
bZ:
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ds + 1
b0:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto aI
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	dv = 2
	R = a6
	dw = ab
	dx = b + 128
	goto bR
bS:
	dD = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dD < 0 {
		goto Q
	}
	dE = dD
	goto bT
br:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	al = z
	bj = dP
	bk = z
	goto ae
ba:
	gQ = *(*int32)(unsafe.Add(a, uint32(S)))
	al = 0
	bj = gQ
	bk = S
	goto ae
}
