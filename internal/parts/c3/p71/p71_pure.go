//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p70"
	"unsafe"
)

func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fb, b, an, fc, a4, a5, bN, a6, bO, a7, fd, fe, bP, ff, bQ, fg int32
	var bR, ao, bS, fh, ap, bT, aq, bU, fi, bV, fj, bW, ar, bX, fk, bY int32
	var fl, bZ, as, fm, a8, fn, a9, b0, ba, b1, fo, b2, fp, fq, fr, at int32
	var b3, fs, b4, ft, fu, fv, b5, fw, b6, b7, au, fx, fy, fz, av, aw int32
	var ax, ay, fA, d, V, b8, O, fB, bb, v, fC, b9, bc, ca, bd, cb int32
	var fD, P, j, k, cc, fE, be, fF, W, cd, ce, fG, fH, fI, bf, l int32
	var fJ, cf, fK, cg, fL, fM, n, fN, ch, fO, ci, fP, fQ, f, cj, ck int32
	var fR, fS, az, bg, cl, cm, cn, co, o, g, cp, cq, fT, q, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, w, cB, cC, cD, cE, cF, cG, cH int32
	var cI, fU, fV, bh, cJ, cK, cL, cM, cN, cO, aA, cP, cQ, cR, x, y int32
	var z, cS, cT, h, A, cU, aB, cV, cW, cX, cY, cZ, aC, fW, B, r int32
	var fX, c0, fY, fZ, f0, f1, f2, bi, c1, bj, c2, f3, c3, bk, c4, f4 int32
	var f5, bl, f6, bm, aD, f7, C, s, f8, c5, f9, ga, gb, gc, gd, bn int32
	var c6, bo, c7, ge, c8, bp, c9, gf, gg, bq, gh, br, da, gi, D, t int32
	var gj, db, gk, gl, gm, gn, gp, bs, dc, bt, dd, gq, de, bu, df, gr int32
	var gs, bv, dg, Q, dh, di, gt, bw, gu, X, dj, dk, gv, gw, gx, dl int32
	var c, dm, gy, bx, gz, Y, dn, do, gA, gB, gC, dp, e, dq, gD, by int32
	var gE, Z, dr, ds, gF, gG, gH, dt, E, gI, gJ, bz, bA, du, dv, dw int32
	var dx, R, F, dy, dz, gK, G, dA, bB, dB, dC, dD, dE, dF, dG, dH int32
	var dI, bC, dJ, dK, dL, S, bD, gL, gM, gN, aa, ab, dM, dN, bE, bF int32
	var dO, dP, u, H, aE, aF, dQ, ac, dR, dS, dT, dU, dV, dW, T, dX int32
	var dY, bG, bH, aG, aH, I, J, K, L, N, ad, aI, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, p, bI, gO, ea, eb, bJ, ec, ae, ed int32
	var bK, ee, af, ag, ef, eg, eh, ei, aJ, ej, ek, el, em, en, eo, U int32
	var aK, aL, gP, gQ, aM, ep, eq, er, es, et, eu, bL, i, ev, aN, ew int32
	var ex, ey, ez, ah, eA, eB, ai, aj, aO, eC, eD, aP, eE, eF, aQ, eG int32
	var eH, eI, ak, al, eJ, eK, aR, eL, eM, aS, eN, eO, aT, eP, eQ, aU int32
	var eR, eS, aV, eT, eU, aW, eV, eW, eX, aX, gR, gS, gT, aY, eY, eZ int32
	var aZ, e0, e1, a0, e2, e3, a1, e4, e5, a2, e6, e7, a3, e8, e9, fa int32
	var am int32
	var bM, gU, gV, gW int64
	_, _, _ = fz, gQ, gT
	fb = m.G0
	b = fb - 160
	m.G0 = b
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	an = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fc
	gU = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gW
	if l3 == 0 {
		goto ac
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto o
	}
	if a4 == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 4055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 21920
	fx = m.G12
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, au+104287, b)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aZ == 0 {
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e0 {
		goto p
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e1
	if e1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0 == 0 {
		goto q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e2 {
		goto q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e3
	if e3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a1 == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a2 == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a3 == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	fa = m.G1
	Fn269(m, fa+4028, 551, fa+2151)
	a = m.M
	am = 0
f:
	m.G0 = b + 160
	return am
o:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aY == 0 {
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eY {
		goto e
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eZ
	if eZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 4055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21920
	gR = m.G12
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, aX+104287, b+32)
	a = m.M
	goto o
g:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	b8 = b + 100
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bb = fB
aF:
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	if v == 0 {
		goto aG
	}
	fC = m.G5
	if v != fC {
		goto aH
	}
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if b9 != 0 {
		bb = b9
		goto aF
	}
	bc = 0
	P = bc
	j = bc
	k = bc
aI:
	cc = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[4])))
	be = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[5])))
	fF = *(*int32)(unsafe.Add(a, uint32(be)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fE, be, fF)
	a = m.M
	if W == 0 {
		goto aJ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	l = W
aL:
	fJ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[6])))
	fK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cg == 0 {
		goto aM
	}
	fL = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, d, cf)
	a = m.M
	n = fL
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if n == 0 {
		goto ag
	}
	fN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[7])))
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ci == 0 {
		goto aO
	}
	fP = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, n, ch)
	a = m.M
	f = fP
aP:
	if f == 0 {
		goto ag
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto ah
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	fR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fS = m.G21
	if fR == fS {
		goto aQ
	}
	o = l
	g = 0
	cp = b + 96 | 4
	cq = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	fT = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	if q == 0 {
		goto aS
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cr + 1
aT:
	cs = m.Env.PyObject_Vectorcall(m, o, cp, cq, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cs
	if g == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cu
	if cu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		goto ak
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	w = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs == 0 {
		goto aU
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	if j == cB {
		goto v
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto v
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cD
	if cD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if P == 0 {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto w
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto x
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cH
	if cH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cI + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	bh = m.Env.PyObject_VectorcallMethod(m, fV, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto al
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if bh != 0 {
		goto aW
	}
	ai = 572
	aj = w
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aO == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eE {
		goto z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF
	if eF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aQ == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	eI = m.G1
	Fn269(m, eI+4028, ai, eI+2151)
	a = m.M
	ak = 0
	al = aj
aX:
	if al == 0 {
		goto B
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eJ {
		goto B
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eK
	if eK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS == 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eO
	if eO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT == 0 {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aV == 0 {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aW == 0 {
		am = ak
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eV {
		am = ak
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eW
	if eW != 0 {
		am = ak
		goto f
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	am = ak
	goto f
ac:
	if l2 != 2 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = b0 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	fo = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < b2 {
		goto a0
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = b2 + 1
a0:
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fq
	fr = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[10])))
	b3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b3 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	fs = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < b4 {
		goto a2
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = b4 + 1
a2:
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fu
	fv = m.G10
	b5 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b5 {
		goto a3
	}
	fw = m.G10
	*(*int32)(unsafe.Add(a, uint32(fw))) = b5 + 1
a3:
	b6 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = m.G5
	av = b7
	aw = at
	ax = b7
	ay = b6
	goto g
ad:
	a7 = 0
	fd = m.G1
	fe = Fn401(m, l3, l1+l2<<2, b+96, a7, b+64, l2, a4, fd+4055, a7)
	a = m.M
	if fe < a7 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bP != 0 {
		ao = bP
		goto a4
	}
	ff = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < bQ {
		goto a5
	}
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(fg))) = bQ + 1
a5:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	ao = bR
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS != 0 {
		aq = bS
		goto a6
	}
	fh = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[10])))
	bT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	aq = ap
a6:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bU != 0 {
		ar = bU
		goto a8
	}
	fi = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bV {
		goto a9
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = bV + 1
a9:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	ar = bW
a8:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bX != 0 {
		as = bX
		goto ba
	}
	fk = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bY {
		goto bb
	}
	fl = m.G10
	*(*int32)(unsafe.Add(a, uint32(fl))) = bY + 1
bb:
	bZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	as = bZ
ba:
	if 1 < uint32(l2) {
		av = ao
		aw = aq
		ax = ar
		ay = as
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if fm == 0 {
		eX = l2
		goto af
	}
	a8 = l2 + 1
	if a8 == 2 {
		av = ao
		aw = aq
		ax = ar
		ay = as
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+64+a8<<2)))
	if fn == 0 {
		eX = a8
		goto af
	}
	av = ao
	aw = aq
	ax = ar
	ay = as
	goto g
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bO {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	goto ad
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bN {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bN + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	goto ae
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + 1
be:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cb {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cb + 1
bf:
	fD = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	P = v
	j = bd
	k = fD
	goto aI
b:
	ev = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = P
	if aN == 0 {
		goto H
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ew {
		goto H
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ex
	if ex != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ey {
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ez
	if ez != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ah = 0
	if k == ah {
		ai = i
		aj = ah
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eA {
		ai = i
		aj = ah
		goto h
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eB != 0 {
		ai = i
		aj = ah
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ai = i
	aj = ah
	goto h
i:
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	if K == aI {
		goto J
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	if N == 0 {
		goto K
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d3 {
		goto L
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d4
	if d4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if J == 0 {
		goto M
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d5 {
		goto M
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d6
	if d6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	if I == 0 {
		goto N
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto N
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	p = *(*int32)(unsafe.Add(a, uint32(d9)))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(d9))) = bI
	if p == bI {
		goto bg
	}
	gO = m.G5
	if p != gO {
		goto bh
	}
bg:
	if p == 0 {
		goto O
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	ee = 0
	af = ee
	ag = ee
	ef = bI
bi:
	Fn442(m, ad, b+144, b+140, b+136)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ef
	if aJ == 0 {
		goto P
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	if ag == 0 {
		goto Q
	}
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto Q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	if af == 0 {
		goto R
	}
	en = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aL == 0 {
		goto an
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if gP == U {
		goto an
	}
	gQ = m.Env.PyException_SetTraceback(m, aL, U)
	a = m.M
an:
	aM = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = aL
	if aM == 0 {
		goto S
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
S:
	if aK == 0 {
		goto T
	}
	er = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < er {
		goto T
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = es
	if es != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	if U == 0 {
		goto U
	}
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto U
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	i = 571
	goto b
j:
	aH = 0
	I = aH
	J = aG
	K = aH
	L = aH
	N = aH
	goto i
V:
	aG = 0
	goto j
W:
	bH = 0
	I = bH
	J = bG
	K = c
	L = bH
	N = bH
	goto i
ao:
	bG = 0
	goto W
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ak = bh
	al = w
	goto aX
k:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == cU {
		goto X
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cX
	if A == cX {
		goto Y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cY {
		goto Y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cZ
	if cZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(O)+88))
	fW = m.G22
	if aC == 0 {
		i = h
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	r = *(*int32)(unsafe.Add(a, uint32(fW)))
	if B == r {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if c0&67108864 == 0 {
		goto bj
	}
	fY = Fn452(m, B, r)
	a = m.M
	bl = fY
ap:
	if bl != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O)+88))
	bm = f6
bk:
	if bm == 0 {
		i = h
		goto b
	}
	aD = bm
bl:
	f7 = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f7)))
	if C == s {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f8)+84))
	if c5&67108864 == 0 {
		goto bm
	}
	f9 = Fn452(m, C, s)
	a = m.M
	bq = f9
aq:
	if bq != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(O)+88))
	br = gh
bn:
	if br == 0 {
		i = h
		goto b
	}
	da = br
bo:
	gi = m.G43
	D = *(*int32)(unsafe.Add(a, uint32(da)+4))
	t = *(*int32)(unsafe.Add(a, uint32(gi)))
	if D == t {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if db&67108864 == 0 {
		goto bp
	}
	gk = Fn452(m, D, t)
	a = m.M
	bv = gk
ar:
	if bv == 0 {
		i = h
		goto b
	}
a:
	dg = m.G1
	Fn269(m, dg+4028, h, dg+2151)
	a = m.M
	Fn442(m, O, b+156, b+152, b+148)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh + 1
bq:
	di = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[4])))
	bw = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[11])))
	gu = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bw, gu)
	a = m.M
	if X == 0 {
		goto br
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		c = X
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dj + 1
	c = X
as:
	dm = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[4])))
	bx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[12])))
	gz = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bx, gz)
	a = m.M
	if Y == 0 {
		goto bs
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		e = Y
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn + 1
	e = Y
at:
	dq = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	by = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[13])))
	gE = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gD, by, gE)
	a = m.M
	if Z == 0 {
		goto bt
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		E = Z
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr + 1
	E = Z
au:
	gI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gJ = m.G21
	if gI == gJ {
		goto bu
	}
	R = e
	F = 0
	dy = -2147483647
	dz = b8
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	gK = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[14])))
	if G == 0 {
		dJ = E
		dK = R
		dL = F
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dA + 1
bx:
	bB = m.Env.PyObject_Vectorcall(m, R, dz, dy, G)
	a = m.M
	if F == 0 {
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto Z
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto ax
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	if bB != 0 {
		goto by
	}
	bC = 0
	dJ = bC
	dK = bC
	dL = bC
bw:
	I = dJ
	J = dK
	K = c
	L = dL
	N = 0
	goto i
d:
	cS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cS {
		h = x
		A = z
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cT
	if cT != 0 {
		h = x
		A = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = x
	A = z
	goto k
ag:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cR
	x = 568
	y = l
	z = cR
	goto d
aS:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cO
	aA = 562
	if g == cO {
		x = aA
		y = o
		z = f
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cP {
		x = aA
		y = o
		z = f
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		x = aA
		y = o
		z = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = aA
	y = o
	z = f
	goto d
c:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	h = 562
	A = cN
	goto k
aJ:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto bz
	}
	fG = m.G16
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, ce, fH)
	a = m.M
	if fI == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	bf = Fn272(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	if bf == 0 {
		goto c
	}
	l = bf
	goto aL
aM:
	fM = m.Env.PyObject_GetAttr(m, d, cf)
	a = m.M
	n = fM
	goto aN
aO:
	fQ = m.Env.PyObject_GetAttr(m, n, ch)
	a = m.M
	f = fQ
	goto aP
aQ:
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cl {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cl + 1
bA:
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cm + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	cn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cn {
		goto ay
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = co
	if co != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ay:
	o = az
	g = bg
	cp = b + 96
	cq = 2
	goto aR
aU:
	if w == 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto c
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
bj:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if -1 < f0 {
		goto l
	}
	if -1 < c0 {
		goto l
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if f1&1073741824 == 0 {
		goto l
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if f2&64 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bi == 0 {
		goto bC
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if c1 < 1 {
		aD = aC
		goto bl
	}
	bj = bi + 16
	c2 = c1
bD:
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if f3 == r {
		goto a
	}
	c3 = c2 + -1
	if c3 == 0 {
		bm = aC
		goto bk
	}
	bj = bj + 4
	c2 = c3
	goto bD
l:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, B, r)
	a = m.M
	bl = f5
	goto ap
bC:
	bk = B
bE:
	if bk == 0 {
		goto bF
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if c4 != r {
		bk = c4
		goto bE
	}
	goto a
bF:
	f4 = m.G18
	bl = base.B2i32(r == f4)
	goto ap
bm:
	ga = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+84))
	if -1 < gb {
		goto m
	}
	if -1 < c5 {
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if gc&1073741824 == 0 {
		goto m
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if gd&64 == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bn == 0 {
		goto bG
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if c6 < 1 {
		da = aD
		goto bo
	}
	bo = bn + 16
	c7 = c6
bH:
	ge = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ge == s {
		goto a
	}
	c8 = c7 + -1
	if c8 == 0 {
		br = aD
		goto bn
	}
	bo = bo + 4
	c7 = c8
	goto bH
m:
	gg = m.Env.PyErr_GivenExceptionMatches(m, C, s)
	a = m.M
	bq = gg
	goto aq
bG:
	bp = C
bI:
	if bp == 0 {
		goto bJ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bp)+128))
	if c9 != s {
		bp = c9
		goto bI
	}
	goto a
bJ:
	gf = m.G18
	bq = base.B2i32(s == gf)
	goto aq
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if -1 < gm {
		goto n
	}
	if -1 < db {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if gn&1073741824 == 0 {
		goto n
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if gp&64 == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bs == 0 {
		goto bK
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if dc < 1 {
		i = h
		goto b
	}
	bt = bs + 16
	dd = dc
bL:
	gq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if gq == t {
		goto a
	}
	de = dd + -1
	if de == 0 {
		i = h
		goto b
	}
	bt = bt + 4
	dd = de
	goto bL
n:
	gs = m.Env.PyErr_GivenExceptionMatches(m, D, t)
	a = m.M
	bv = gs
	goto ar
bK:
	bu = D
bM:
	if bu == 0 {
		goto bN
	}
	df = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if df != t {
		bu = df
		goto bM
	}
	goto a
bN:
	gr = m.G18
	bv = base.B2i32(t == gr)
	goto ar
br:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bO
	}
	gv = m.G16
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, dk, gw)
	a = m.M
	if gx == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dl = Fn272(m, bw)
	a = m.M
	if dl == 0 {
		goto V
	}
	c = dl
	goto as
bs:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bP
	}
	gA = m.G16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, do, gB)
	a = m.M
	if gC == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dp = Fn272(m, bx)
	a = m.M
	if dp == 0 {
		goto ao
	}
	e = dp
	goto at
bt:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bQ
	}
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, ds, gG)
	a = m.M
	if gH == 0 {
		bG = e
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dt = Fn272(m, by)
	a = m.M
	if dt == 0 {
		bG = e
		goto W
	}
	E = dt
	goto au
bu:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = du + 1
bR:
	dv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dv + 1
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dw {
		goto az
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dx
	if dx != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	R = bz
	F = bA
	dy = 2
	dz = b + 96
	goto bv
by:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		bD = 0
		I = bD
		J = bD
		K = c
		L = bD
		N = bB
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(gL))) = bB
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gN = m.G21
	if gM == gN {
		goto bT
	}
	u = 0
	H = c
	aE = -2147483646
	aF = b8
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	dQ = 0
	ac = Fn255(m, H, aF, aE, dQ)
	a = m.M
	if u == dQ {
		goto ab
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto ab
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto aA
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dV {
		goto aB
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dW
	if dW != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	if ac == 0 {
		goto V
	}
	T = 0
	Fn304(m, ac, T, T, T)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		aG = T
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY
	if dY != 0 {
		aG = T
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aG = T
	goto j
bT:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dM {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dM + 1
bU:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dN + 1
bV:
	bE = 3
	bF = b + 96
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		u = ab
		H = aa
		aE = bE
		aF = bF
		goto aa
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		u = ab
		H = aa
		aE = bE
		aF = bF
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = ab
	H = aa
	aE = bE
	aF = bF
	goto aa
bh:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ec + 1
bW:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ae != 0 {
		goto bX
	}
	bK = 0
aC:
	af = bK
	ag = bJ
	ef = p
	goto bi
bX:
	ed = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ed {
		bK = ae
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ed + 1
	bK = ae
	goto aC
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ep, b, ag, eq, a7, aH, aI, a8, er, es, a9, et, ba, eu, bb, aJ int32
	var bc, ev, ah, bd, aK, be, ew, bf, ex, bg, aL, bh, ey, bi, ez, bj int32
	var aM, bk, ai, bl, aN, eA, aj, eB, eC, eD, ak, bm, bn, aO, bo, eE int32
	var bp, eF, eG, eH, al, bq, eI, br, eJ, eK, eL, bs, eM, eN, am, bt int32
	var bu, eO, k, G, h, aP, i, c, bv, bw, eP, eQ, eR, eS, eT, an int32
	var eU, eV, eW, ao, bx, by, ap, bz, bA, aq, bB, bC, ar, bD, bE, as int32
	var bF, bG, bH, bI, eX, bJ, eY, bK, bL, eZ, e0, l, bM, bN, e1, e2 int32
	var e3, e4, e5, bO, e6, bP, bQ, bR, e7, e8, e9, fa, fb, bS, fc, bT int32
	var bU, bV, fd, fe, n, bW, bX, ff, fg, fh, fi, fj, bY, fk, bZ, b0 int32
	var b1, b2, fl, aQ, fm, L, b3, b4, fn, fo, fp, fq, fr, b5, aR, fs int32
	var b6, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, at, fE, B, fF int32
	var fG, N, au, b7, fH, fI, O, b8, b9, fJ, ca, cb, fK, cc, cd, ce int32
	var fL, cf, cg, ch, p, fM, ci, fN, cj, fO, fP, P, fQ, ck, cl, fR int32
	var cm, fS, cn, fT, o, co, aS, fU, fV, cp, av, j, aT, cq, cr, cs int32
	var fW, aU, fX, Q, ct, cu, fY, fZ, f0, cv, q, f1, cw, f2, cx, f3 int32
	var f4, C, cy, cz, R, f5, aV, cA, cB, d, cC, f6, aW, f7, S, cD int32
	var cE, f8, f9, ga, cF, r, gb, cG, gc, cH, gd, ge, D, cI, cJ, cK int32
	var cL, cM, gf, gg, cN, gh, gi, aw, cO, cP, cQ, cR, H, cS, gj, gk int32
	var aX, aY, cT, cU, cV, cW, T, I, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var gl, aZ, gm, U, c5, c6, gn, gp, gq, c7, s, gr, c8, gs, c9, gt int32
	var gu, E, da, db, dc, dd, de, gv, gw, gx, gy, df, a0, gz, dg, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, ax, F, gL, gM, V, dh int32
	var di, gN, gO, W, dj, dk, dl, dm, dn, do, dp, dq, gP, gQ, dr, gR int32
	var gS, X, ds, dt, du, ay, gT, gU, dv, gV, gW, dw, dx, dy, J, dz int32
	var gX, a1, gY, Y, dA, dB, gZ, g0, g1, dC, t, g2, dD, g3, dE, g4 int32
	var g5, u, dF, dG, g6, g7, a2, a3, dH, dI, dJ, dK, Z, K, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, az, dT, a4, dU, dV, dW, a5, aa, ab, dX int32
	var dY, aA, dZ, d0, d1, d2, d3, w, x, y, d4, d5, ac, ad, ae, e int32
	var f, g, d6, d7, d8, z, A, v, d9, ea, eb, ec, aB, ed, ee, aC int32
	var ef, eg, aD, eh, ei, aE, ej, ek, aF, el, em, aG, en, eo, af int32
	var a6, g8, g9, ha int64
	_, _ = eD, eW
	ep = m.G0
	b = ep - 128
	m.G0 = b
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	ag = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	g8 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ha
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto h
	}
	if aH == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 19002
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 104833
	eU = m.G12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, an+104287, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA
	if bA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	if bC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto l
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bF {
		goto m
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bG
	if bG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bH = m.G1
	Fn775(m, bH+18984, 15, bH+2437)
	a = m.M
	af = 0
f:
	m.G0 = b + 128
	return af
b:
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		goto E
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aC == 0 {
		goto o
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto r
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		af = v
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		af = v
		goto f
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		af = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = v
	goto f
G:
	z = d7
	A = d8
	v = 0
	goto b
a:
	d6 = m.G1
	Fn775(m, d6+18984, e, d6+2437)
	a = m.M
	d7 = f
	d8 = g
	goto G
d:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	e = ac
	f = ad
	g = c
	goto a
c:
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		e = w
		f = x
		g = c
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		e = w
		f = x
		g = c
		goto a
	}
	ac = w
	ad = x
	ae = y
	goto d
H:
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	d3 = m.G1
	Fn775(m, d3+18984, d0, d3+2437)
	a = m.M
	d7 = dZ
	d8 = c
	goto G
J:
	cC = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[20])))
	aW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[21])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, f6, aW, f7)
	a = m.M
	if S == 0 {
		goto aD
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		r = S
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cD + 1
	r = S
K:
	gb = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[22])))
	gc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cH == 0 {
		goto aE
	}
	gd = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, r, cG)
	a = m.M
	D = gd
aF:
	if D != 0 {
		goto aG
	}
	az = r
	dT = 34
	a4 = 0
aH:
	dU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dU {
		goto L
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dV
	if dV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	dW = m.G1
	Fn775(m, dW+18984, dT, dW+2437)
	a = m.M
	a5 = 0
	if a4 == a5 {
		z = d
		A = c
		v = a5
		goto b
	}
	aa = a5
	ab = a4
M:
	dX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dX {
		z = d
		A = c
		v = aa
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dY
	if dY != 0 {
		z = d
		A = c
		v = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	z = d
	A = c
	v = aa
	goto b
N:
	if 1073741823 < aV {
		goto O
	}
	cB = aV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cB
	if cB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	d = cA
	goto J
s:
	f1 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[22])))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cx == 0 {
		goto aI
	}
	f3 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, q, cw)
	a = m.M
	C = f3
aJ:
	if C != 0 {
		goto aK
	}
	aA = q
	dZ = j
	d0 = 32
	goto H
aL:
	e = 32
	f = o
	g = c
	goto a
t:
	if aT == 0 {
		goto aM
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		d = j
		goto J
	}
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	aV = cr
	cA = j
	goto N
g:
	co = m.G9
	aS = base.B2i32(o == co)
	if o == co {
		av = aS
		goto u
	}
	fU = m.G10
	if o == fU {
		av = aS
		goto u
	}
	fV = m.G5
	if o == fV {
		av = aS
		goto u
	}
	cp = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cp < 0 {
		goto aL
	}
	av = cp
u:
	j = o
	aT = av
	goto t
P:
	eY = m.G5
	if bJ != 0 {
		goto aN
	}
	j = eY
	aT = 0
	goto t
aO:
	bI = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	eX = m.G5
	if 0 <= bI {
		bJ = bI
		goto P
	}
	e = 24
	f = eX
	g = c
	goto a
v:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bw + 1
aQ:
	eP = m.G5
	if G != eP {
		o = G
		goto g
	}
	eQ = m.G9
	if h == eQ {
		goto Q
	}
	eR = m.G10
	if h == eR {
		goto Q
	}
	eS = m.G5
	if h != eS {
		goto aO
	}
Q:
	eT = m.G9
	bJ = base.B2i32(h == eT)
	goto P
C:
	if l2 != 1 {
		goto aC
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bo {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bo + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	eE = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bp {
		goto aS
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bp + 1
aS:
	eG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eG
	eH = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[19])))
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	eI = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < br {
		goto aU
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = br + 1
aU:
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eK
	eL = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bs {
		goto aV
	}
	eM = m.G10
	*(*int32)(unsafe.Add(a, uint32(eM))) = bs + 1
aV:
	eN = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eN
	am = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	bu = m.G5
	eO = m.G10
	k = am
	G = bu
	h = bu
	aP = al
	i = eO
	goto v
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
D:
	er = m.G1
	es = Fn822(m, l3, l1+l2<<2, b+64, b+96, l2, aH, er+19002)
	a = m.M
	if es < 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 != 0 {
		aJ = a9
		goto aX
	}
	et = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ba {
		goto aY
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = ba + 1
aY:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	aJ = bb
aX:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		aK = bc
		goto aZ
	}
	ev = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[19])))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	aK = ah
aZ:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aL = be
		goto a1
	}
	ew = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bf {
		goto a2
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bf + 1
a2:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aL = bg
a1:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		aM = bh
		goto a3
	}
	ey = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bi {
		goto a4
	}
	ez = m.G10
	*(*int32)(unsafe.Add(a, uint32(ez))) = bi + 1
a4:
	bj = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	aM = bj
a3:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk != 0 {
		aN = bk
		goto a5
	}
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	aN = ai
a5:
	if l2 != 0 {
		k = aN
		G = aL
		h = aJ
		aP = aK
		i = aM
		goto v
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eA != 0 {
		k = aN
		G = aL
		h = aJ
		aP = aK
		i = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 19002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104833
	eB = m.G12
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aj+104287, b+32)
	a = m.M
	goto h
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a8 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	goto D
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bK + 1
a8:
	bL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	l = m.Env.PyObject_VectorcallMethod(m, e0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	e1 = m.G5
	if l == 0 {
		e = 25
		f = e1
		g = c
		goto a
	}
	e2 = m.G9
	if l == e2 {
		goto S
	}
	e3 = m.G10
	if l == e3 {
		goto S
	}
	e4 = m.G5
	if l != e4 {
		goto a9
	}
S:
	e5 = m.G9
	bP = base.B2i32(l == e5)
ba:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	e7 = m.G5
	if bP == 0 {
		goto bb
	}
	j = e7
	aT = 0
	goto t
a9:
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	e6 = m.G5
	if 0 <= bO {
		bP = bO
		goto ba
	}
	w = 25
	x = e6
	y = l
	goto c
bb:
	e8 = m.G9
	if i == e8 {
		goto U
	}
	e9 = m.G10
	if i == e9 {
		goto U
	}
	fa = m.G5
	if i != fa {
		goto bc
	}
U:
	fb = m.G9
	bT = base.B2i32(i == fb)
bd:
	if bT == 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
be:
	bV = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	n = m.Env.PyObject_VectorcallMethod(m, fe, b+64, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	ff = m.G5
	if n != 0 {
		goto bf
	}
	e = 27
	f = ff
	g = c
	goto a
bc:
	bS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	fc = m.G5
	if 0 <= bS {
		bT = bS
		goto bd
	}
	e = 27
	f = fc
	g = c
	goto a
w:
	fM = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[23])))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cj == 0 {
		goto bg
	}
	fO = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, p, ci)
	a = m.M
	P = fO
bh:
	fQ = m.G5
	if P != 0 {
		goto bi
	}
	w = 28
	x = fQ
	y = p
	goto c
V:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fs = m.G27
	if aR != fs {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b6 + 1
bk:
	B = h
bl:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[28])))
	N = m.Env.PyUnicode_Concat(m, fG, B)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if N == 0 {
		goto bm
	}
	if 1073741823 < au {
		goto X
	}
	b7 = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	fH = m.G12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	O = Fn778(m, fI, b+68, -2147483647)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	fJ = m.G5
	ca = 30
	if O == 0 {
		e = ca
		f = fJ
		g = c
		goto a
	}
	Fn823(m, O)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	fK = m.G5
	if 1073741823 < cb {
		e = ca
		f = fK
		g = c
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	cd = m.G5
	ce = 30
	if cc == 0 {
		ac = ce
		ad = cd
		ae = O
		goto d
	}
	e = ce
	f = cd
	g = c
	goto a
bf:
	fg = m.G9
	if n == fg {
		goto Z
	}
	fh = m.G10
	if n == fh {
		goto Z
	}
	fi = m.G5
	if n != fi {
		goto bn
	}
Z:
	fj = m.G9
	bZ = base.B2i32(n == fj)
bo:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto aa
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if bZ == 0 {
		goto V
	}
	b2 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[21])))
	fm = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aQ, fm)
	a = m.M
	if L == 0 {
		goto bp
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		p = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b3 + 1
	p = L
	goto w
bn:
	bY = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	fk = m.G5
	if 0 <= bY {
		bZ = bY
		goto bo
	}
	w = 27
	x = fk
	y = n
	goto c
bp:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ab
	}
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.G5
	fq = m.Env.PyErr_GivenExceptionMatches(m, b4, fo)
	a = m.M
	if fq != 0 {
		goto bq
	}
	e = 28
	f = fp
	g = c
	goto a
ab:
	fr = m.G5
	b5 = Fn777(m, aQ)
	a = m.M
	if b5 != 0 {
		p = b5
		goto w
	}
	e = 28
	f = fr
	g = c
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bj:
	ft = m.G28
	if aR != ft {
		goto br
	}
	fu = m.G28
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+44))
	fw = m.T0[fv].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	at = fw
ac:
	fE = m.G5
	if at != 0 {
		B = at
		goto bl
	}
	e = 30
	f = fE
	g = c
	goto a
br:
	fx = m.G29
	if aR == fx {
		fy = m.G29
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		at = fA
		goto ac
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[24])))
	fD = m.Env.PyObject_Format(m, h, fC)
	a = m.M
	at = fD
	goto ac
bm:
	fL = m.G5
	if !(au <= 1073741823) {
		e = 30
		f = fL
		g = c
		goto a
	}
	cf = au + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	cg = m.G5
	ch = 30
	if cf != 0 {
		e = ch
		f = cg
		g = c
		goto a
	}
	ac = ch
	ad = cg
	ae = B
	goto d
bg:
	fP = m.Env.PyObject_GetAttr(m, p, ci)
	a = m.M
	P = fP
	goto bh
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	fR = m.G5
	cm = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < cm {
		o = P
		goto g
	}
	fS = m.G5
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = cn
	if cn != 0 {
		o = P
		goto g
	}
	fT = m.G5
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	o = P
	goto g
aM:
	cs = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[20])))
	aU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[21])))
	fX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fW, aU, fX)
	a = m.M
	if Q == 0 {
		goto bs
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		q = Q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct + 1
	q = Q
	goto s
bs:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto ae
	}
	fY = m.G16
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cu, fZ)
	a = m.M
	if f0 != 0 {
		goto bt
	}
	e = 32
	f = j
	g = c
	goto a
ae:
	cv = Fn777(m, aU)
	a = m.M
	if cv != 0 {
		q = cv
		goto s
	}
	e = 32
	f = j
	g = c
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aI:
	f4 = m.Env.PyObject_GetAttr(m, q, cw)
	a = m.M
	C = f4
	goto aJ
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
	if R == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	if R != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	f5 = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = f5
	cA = C
	goto N
aD:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ag
	}
	f8 = m.G16
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_GivenExceptionMatches(m, cE, f9)
	a = m.M
	if ga != 0 {
		goto bu
	}
	e = 34
	f = d
	g = c
	goto a
ag:
	cF = Fn777(m, aW)
	a = m.M
	if cF != 0 {
		r = cF
		goto K
	}
	e = 34
	f = d
	g = c
	goto a
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aE:
	ge = m.Env.PyObject_GetAttr(m, r, cG)
	a = m.M
	D = ge
	goto aF
aG:
	cI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	cK = Fn824(m, d, D)
	a = m.M
	if !(0 <= cK) {
		w = 34
		x = d
		y = D
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	if cK == 0 {
		goto bv
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+87)))
	if gg&8 != 0 {
		goto bw
	}
	H = c
y:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cS + 1
bx:
	gj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gk = m.G21
	if gj == gk {
		goto by
	}
	T = k
	I = 0
	cX = b + 68
	cY = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cZ = Fn778(m, T, cX, cY)
	a = m.M
	if I == 0 {
		goto z
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		goto z
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	if cZ == 0 {
		goto bA
	}
	z = d
	A = H
	v = cZ
	goto b
bv:
	c4 = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[20])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[21])))
	gm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, gl, aZ, gm)
	a = m.M
	if U == 0 {
		goto bB
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c5 {
		s = U
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c5 + 1
	s = U
ak:
	gr = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[23])))
	gs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if c9 == 0 {
		goto bC
	}
	gt = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, s, c8)
	a = m.M
	E = gt
bD:
	if E != 0 {
		goto bE
	}
	w = 38
	x = d
	y = s
	goto c
bw:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483646), int32(0))
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aw == 0 {
		e = 36
		f = d
		g = c
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		H = aw
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		H = aw
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aw
	goto y
by:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cT + 1
bG:
	cU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cU {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cU + 1
bH:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	T = aX
	I = aY
	cX = b + 64
	cY = 2
	goto bz
bA:
	e = 37
	f = d
	g = H
	goto a
bB:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto an
	}
	gn = m.G16
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, c6, gp)
	a = m.M
	if gq != 0 {
		goto bI
	}
	e = 38
	f = d
	g = c
	goto a
an:
	c7 = Fn777(m, aZ)
	a = m.M
	if c7 != 0 {
		s = c7
		goto ak
	}
	e = 38
	f = d
	g = c
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bC:
	gu = m.Env.PyObject_GetAttr(m, s, c8)
	a = m.M
	E = gu
	goto bD
bE:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto ao
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	dc = Fn824(m, d, E)
	a = m.M
	if !(0 <= dc) {
		aA = E
		dZ = d
		d0 = 38
		goto H
	}
	dd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	if dc == 0 {
		goto bJ
	}
	gv = m.G9
	if i == gv {
		goto aq
	}
	gw = m.G10
	if i == gw {
		goto aq
	}
	gx = m.G5
	if i != gx {
		goto bK
	}
aq:
	gy = m.G9
	dp = base.B2i32(i == gy)
bL:
	if dp != 0 {
		goto bM
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	dr = 40
	gR = m.G6
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	X = Fn778(m, gS, b+68, -2147483647)
	a = m.M
	if X == dq {
		e = dr
		f = d
		g = c
		goto a
	}
	Fn823(m, X)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		e = dr
		f = d
		g = c
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	du = 40
	if dt == 0 {
		ac = du
		ad = d
		ae = X
		goto d
	}
	e = du
	f = d
	g = c
	goto a
bJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gz = m.G27
	if a0 != gz {
		goto bN
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		F = d
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dg + 1
	F = d
ar:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[25])))
	V = m.Env.PyUnicode_Concat(m, gM, F)
	a = m.M
	if V != 0 {
		goto bO
	}
	w = 44
	x = d
	y = F
	goto c
bK:
	df = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= df {
		dp = df
		goto bL
	}
	e = 39
	f = d
	g = c
	goto a
bN:
	gA = m.G28
	if a0 != gA {
		goto bP
	}
	gB = m.G28
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ax = gD
as:
	if ax != 0 {
		F = ax
		goto ar
	}
	e = 44
	f = d
	g = c
	goto a
bP:
	gE = m.G29
	if a0 == gE {
		gF = m.G29
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ax = gH
		goto as
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[24])))
	gK = m.Env.PyObject_Format(m, d, gJ)
	a = m.M
	ax = gK
	goto as
bO:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto at
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	gN = m.G12
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	W = Fn778(m, gO, b+68, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	dl = 44
	if W == 0 {
		e = dl
		f = d
		g = c
		goto a
	}
	Fn823(m, W)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		e = dl
		f = d
		g = c
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	do = 44
	if dn == 0 {
		ac = do
		ad = d
		ae = W
		goto d
	}
	e = do
	f = d
	g = c
	goto a
bM:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+87)))
	if gU&8 == 0 {
		goto bQ
	}
	if 1073741823 < ay {
		J = c
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	J = c
av:
	dz = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[20])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[23])))
	gY = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gX, a1, gY)
	a = m.M
	if Y == 0 {
		goto bR
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dA {
		t = Y
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA + 1
	t = Y
aw:
	g2 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[31])))
	g3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dE == 0 {
		goto bS
	}
	g4 = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, t, dD)
	a = m.M
	u = g4
bT:
	if u != 0 {
		goto bU
	}
	az = t
	dT = 42
	a4 = J
	goto aH
bQ:
	if 1073741823 < ay {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
bV:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dw = m.Env.PyObject_VectorcallMethod(m, gW, b+64, int32(-2147483647), dv)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ax
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if dw != 0 {
		J = dw
		goto av
	}
	e = 41
	f = d
	g = c
	goto a
A:
	dS = m.G1
	Fn775(m, dS+18984, 42, dS+2437)
	a = m.M
	aa = 0
	ab = J
	goto M
bR:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bW
	}
	gZ = m.G16
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, dB, g0)
	a = m.M
	if g1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dC = Fn777(m, a1)
	a = m.M
	if dC == 0 {
		goto A
	}
	t = dC
	goto aw
bS:
	g5 = m.Env.PyObject_GetAttr(m, t, dD)
	a = m.M
	u = g5
	goto bT
bU:
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		goto ay
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	g6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g7 = m.G21
	if g6 == g7 {
		goto bX
	}
	Z = u
	K = 0
	dL = b + 68
	dM = -2147483647
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dN = Fn778(m, Z, dL, dM)
	a = m.M
	if K == 0 {
		goto B
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto B
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dQ {
		goto az
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dR
	if dR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	if dN != 0 {
		aa = dN
		ab = J
		goto M
	}
	goto A
bX:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dH + 1
bZ:
	dI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dI + 1
b0:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aA
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	Z = a2
	K = a3
	dL = b + 64
	dM = 2
	goto bY
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var en, b, a3, eo, aF, aG, a4, aH, a5, ep, eq, a6, er, a7, es, a8 int32
	var aI, et, at, eu, ev, ew, au, a9, ba, av, bb, aJ, aK, bc, ex, bd int32
	var ey, be, d, c, bf, r, ez, bg, eA, bh, eB, R, eC, bi, bj, bk int32
	var eD, eE, eF, aw, bl, bm, bn, eG, s, aL, eH, bo, eI, bp, eJ, eK int32
	var k, ax, bq, eL, eM, eN, eO, br, bs, bt, bu, bv, bw, bx, by, eP int32
	var aM, eQ, af, bz, bA, eR, eS, eT, bB, j, eU, bC, eV, bD, eW, eX int32
	var G, aN, bE, eY, aO, eZ, ag, bF, bG, e0, e1, e2, bH, S, e3, e4 int32
	var aP, aQ, bI, bJ, bK, bL, ah, bM, bN, T, t, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, e5, e6, e7, e8, bW, bX, bY, bZ, e9, b0, fa, b1, fb int32
	var fc, y, fd, b2, fe, b3, ff, fg, f, b4, b5, fh, fi, fj, fk, b6 int32
	var b7, N, b8, fl, b9, fm, ca, fn, fo, l, cb, cc, cd, fp, fq, H int32
	var ce, aR, cf, cg, ch, fr, ci, fs, cj, ft, fu, z, ck, cl, fv, cm int32
	var fw, cn, aS, fx, fy, co, fz, fA, fB, fC, cp, I, cq, cr, ai, aT int32
	var n, fD, fE, fF, cs, ct, fG, cu, fH, cv, fI, fJ, A, fK, cw, fL int32
	var cx, fM, fN, o, cy, cz, fO, fP, fQ, fR, cA, cB, cC, cD, fS, cE int32
	var fT, cF, fU, cG, fV, fW, i, fX, cH, fY, cI, fZ, f0, B, f1, cJ int32
	var f2, cK, f3, f4, p, cL, cM, f5, f6, f7, f8, cN, cO, cP, cQ, f9 int32
	var cR, ga, cS, gb, gc, C, gd, cT, ge, cU, gf, gg, O, cV, cW, gh int32
	var gi, gj, cX, cY, gk, cZ, gl, c0, gm, c1, gn, gp, e, gq, c2, gr int32
	var c3, gs, gt, q, ay, gu, gv, gw, gx, c4, c5, c6, c7, gy, c8, gz int32
	var c9, gA, gB, U, da, db, gC, dc, gD, aU, gE, aj, dd, de, gF, gG int32
	var gH, df, u, gI, dg, gJ, dh, gK, gL, V, gM, gN, aV, aW, di, dj int32
	var dk, dl, ak, dm, W, dn, v, do, dp, dq, dr, ds, dt, gO, gP, gQ int32
	var gR, du, dv, dw, dx, dy, gS, aX, gT, al, dz, dA, gU, gV, gW, dB int32
	var w, gX, dC, gY, dD, gZ, g0, X, g1, g2, aY, aZ, dE, dF, dG, dH int32
	var am, dI, Y, dJ, Z, dK, dL, dM, dN, dO, dP, g3, g4, g5, dQ, dR int32
	var g6, dS, g7, dT, g8, dU, g9, ha, x, az, dV, dW, aA, dX, D, E int32
	var F, dY, dZ, g, h, d0, P, aa, ab, ac, d1, d2, an, ao, ap, d3 int32
	var d4, d5, d6, d7, ad, ae, d8, J, K, L, d9, ea, eb, ec, ed, aq int32
	var ar, ee, a0, a1, a2, ef, eg, aB, aC, eh, ei, Q, aD, ej, ek, aE int32
	var el, em, as int32
	var hb int64
	_, _, _ = ew, eC, eF
	en = m.G0
	b = en - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a3 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	hb = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	if l3 == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto o
	}
	if aF == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 71436
	eC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	bi = R + 5130
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 1 {
		goto aI
	}
	bj = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	if l2 < 1 {
		goto aK
	}
	bk = R + 21920
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	eD = m.G12
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, R+104287, b)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	bn = m.G1
	Fn868(m, bn+71417, 200, bn+2649)
	a = m.M
	as = 0
j:
	m.G0 = b + 80
	return as
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		as = Q
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		as = Q
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		as = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	as = Q
	goto j
D:
	eh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eh {
		Q = aB
		goto k
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei
	if ei != 0 {
		Q = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Q = aB
	goto k
E:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto F
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if a2 == 0 {
		Q = a1
		goto k
	}
	aB = a1
	aC = a2
	goto D
r:
	a1 = 0
	a2 = a0
	goto E
f:
	ee = m.G1
	Fn868(m, ee+71417, aq, ee+2649)
	a = m.M
	a0 = ar
	goto r
G:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	aq = ec
	ar = ed
	goto f
d:
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d9 {
		aq = K
		ar = L
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ea
	if ea != 0 {
		aq = K
		ar = L
		goto f
	}
	eb = J
	ec = K
	ed = L
	goto G
e:
	d8 = m.G1
	Fn868(m, d8+71417, ae, d8+2649)
	a = m.M
	a0 = ad
	goto r
H:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	ad = d6
	ae = d7
	goto e
s:
	d3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d3 {
		ad = ao
		ae = ap
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d4
	if d4 != 0 {
		ad = ao
		ae = ap
		goto e
	}
	d5 = an
	d6 = ao
	d7 = ap
	goto H
g:
	d1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d1 {
		goto I
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	if d2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if aa == 0 {
		ad = ab
		ae = ac
		goto e
	}
	an = aa
	ao = ab
	ap = ac
	goto s
a:
	d0 = m.G1
	Fn868(m, d0+71417, h, d0+2649)
	a = m.M
	a0 = g
	goto r
J:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if bv != 0 {
		goto L
	}
	by = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[37])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[38])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aM, eQ)
	a = m.M
	if af == 0 {
		goto aM
	}
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		j = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
	j = af
M:
	eU = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[39])))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bD == 0 {
		goto aN
	}
	eW = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	G = eW
aO:
	aN = 205
	if G != 0 {
		goto aP
	}
	P = j
	aa = 0
	ab = d
	ac = aN
	goto g
aQ:
	bu = m.G1
	Fn868(m, bu+71417, 204, bu+2649)
	a = m.M
	aB = 0
	aC = d
	goto D
N:
	aL = 205
	if s == 0 {
		g = d
		h = aL
		goto a
	}
	eH = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[36])))
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bp == 0 {
		goto aR
	}
	eJ = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, s, bo)
	a = m.M
	k = eJ
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if k == 0 {
		goto aT
	}
	if 1073741823 < ax {
		goto O
	}
	bq = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	eL = m.G9
	if k == eL {
		goto P
	}
	eM = m.G10
	if k == eM {
		goto P
	}
	eN = m.G5
	if k != eN {
		goto aU
	}
P:
	eO = m.G9
	bv = base.B2i32(k == eO)
	goto J
aV:
	eG = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	s = eG
	goto N
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aW:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		goto aQ
	}
	ez = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[35])))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if bh == 0 {
		goto aV
	}
	eB = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	s = eB
	goto N
A:
	switch l2 + -1 {
	case 0:
		aJ = 0
		goto Q
	case 1:
		goto aX
	default:
		goto aF
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto i
B:
	ep = m.G1
	eq = Fn1009(m, l3, l1+l2<<2, b+64, b+56, l2, aF, ep+71436)
	a = m.M
	if eq < 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != 0 {
		aI = a6
		goto aY
	}
	er = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < a7 {
		goto aZ
	}
	es = m.G10
	*(*int32)(unsafe.Add(a, uint32(es))) = a7 + 1
aZ:
	a8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	aI = a8
aY:
	if l2 != 0 {
		d = aI
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if et != 0 {
		d = aI
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 71436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 104833
	eu = m.G12
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, at+104287, b+32)
	a = m.M
	goto o
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a5 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a5 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	goto B
aE:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a4 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	goto C
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bc + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aJ != 0 {
		d = aJ
		goto l
	}
	ex = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bd {
		goto a3
	}
	ey = m.G10
	*(*int32)(unsafe.Add(a, uint32(ey))) = bd + 1
a3:
	be = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	d = be
	goto l
aX:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	aJ = av
	goto Q
aG:
	bi = R + 5883
	goto aH
aI:
	bj = 1
	goto aJ
aK:
	bk = R + 104833
	goto aL
aR:
	eK = m.Env.PyObject_GetAttr(m, s, bo)
	a = m.M
	k = eK
	goto aS
aT:
	if 1073741823 < ax {
		aq = 205
		ar = d
		goto f
	}
	bs = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	bt = 205
	if bs != 0 {
		aq = bt
		ar = d
		goto f
	}
	eb = s
	ec = bt
	ed = d
	goto G
aU:
	br = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= br {
		bv = br
		goto J
	}
	J = k
	K = 205
	L = d
	goto d
b:
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		ad = E
		ae = F
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		ad = E
		ae = F
		goto e
	}
	d5 = D
	d6 = E
	d7 = F
	goto H
R:
	D = dX
	E = d
	F = 206
	goto b
m:
	an = z
	ao = d
	ap = aA
	goto s
n:
	fG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[35])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cv == 0 {
		goto a5
	}
	fI = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	A = fI
a6:
	if A != 0 {
		goto a7
	}
	g = d
	h = 208
	goto a
L:
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[35])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b1 == 0 {
		goto a8
	}
	fb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	y = fb
a9:
	if y != 0 {
		goto ba
	}
	g = d
	h = 206
	goto a
aM:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto bb
	}
	eR = m.G16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bA, eS)
	a = m.M
	if eT == 0 {
		g = d
		h = aL
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	bB = Fn871(m, aM)
	a = m.M
	if bB == 0 {
		g = d
		h = aL
		goto a
	}
	j = bB
	goto M
aN:
	eX = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	G = eX
	goto aO
aP:
	bE = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[37])))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[40])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eY, aO, eZ)
	a = m.M
	if ag == 0 {
		goto bc
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		S = ag
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF + 1
	S = ag
S:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e4 = m.G21
	if e3 == e4 {
		goto bd
	}
	ah = j
	bM = b + 68
	bN = -2147483646
	T = 0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	t = Fn878(m, ah, bM, bN)
	a = m.M
	if T == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		goto U
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
U:
	bU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	if t != 0 {
		goto bf
	}
	g = d
	h = 205
	goto a
bc:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bG, e1)
	a = m.M
	if e2 != 0 {
		goto bg
	}
	P = j
	aa = G
	ab = d
	ac = aN
	goto g
W:
	bH = Fn871(m, aO)
	a = m.M
	if bH != 0 {
		S = bH
		goto S
	}
	P = j
	aa = G
	ab = d
	ac = aN
	goto g
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bI + 1
bh:
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ + 1
bi:
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	ah = aP
	bM = b + 64
	bN = 3
	T = aQ
	goto be
bf:
	e5 = m.G9
	if t == e5 {
		goto Y
	}
	e6 = m.G10
	if t == e6 {
		goto Y
	}
	e7 = m.G5
	if t != e7 {
		goto bj
	}
Y:
	e8 = m.G9
	bX = base.B2i32(t == e8)
bk:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto Z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	if bX != 0 {
		goto n
	}
	goto L
bj:
	bW = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto bk
	}
	J = t
	K = 205
	L = d
	goto d
a8:
	fc = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	y = fc
	goto a9
ba:
	fd = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[36])))
	fe = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if b3 == 0 {
		goto bl
	}
	ff = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, y, b2)
	a = m.M
	f = ff
bm:
	if f != 0 {
		goto bn
	}
	P = y
	aa = 0
	ab = d
	ac = 206
	goto g
bl:
	fg = m.Env.PyObject_GetAttr(m, y, b2)
	a = m.M
	f = fg
	goto bm
bn:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b4 {
		goto aa
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b5
	if b5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	fh = m.G9
	if f == fh {
		goto ab
	}
	fi = m.G10
	if f == fi {
		goto ab
	}
	fj = m.G5
	if f != fj {
		goto bo
	}
ab:
	fk = m.G9
	b7 = base.B2i32(f == fk)
bp:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7 != 0 {
		goto bq
	}
	if 1073741823 < N {
		goto ac
	}
	b8 = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	fl = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[41])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if ca == 0 {
		goto br
	}
	fn = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	l = fn
bs:
	cb = 206
	if l == 0 {
		g = d
		h = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cc + 1
bt:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	H = m.Env.PyObject_VectorcallMethod(m, fq, b+64, int32(-2147483647), cd)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto u
	}
	aR = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		cg = aR
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf
bu:
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if H == 0 {
		g = d
		h = cb
		goto a
	}
	fr = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[42])))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cj == 0 {
		goto bv
	}
	ft = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, H, ci)
	a = m.M
	z = ft
bw:
	if z == 0 {
		dX = H
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	fv = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[43])))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fw)+64))
	if cn == 0 {
		goto bx
	}
	aS = 206
	fx = m.G1
	fy = m.Env.Py_EnterRecursiveCall(m, fx+11065)
	a = m.M
	if fy != 0 {
		aA = aS
		goto m
	}
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, z, cm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		I = co
		goto ae
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		aA = aS
		goto m
	}
	fA = m.G1
	fB = m.G19
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+43629)
	a = m.M
	aA = aS
	goto m
bo:
	b6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b6 < 0 {
		dX = f
		goto R
	}
	b7 = b6
	goto bp
c:
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[36])))
	fF = m.Env.PyDict_SetItem(m, r, fE, n)
	a = m.M
	if 0 <= fF {
		goto by
	}
	J = n
	K = 206
	L = d
	goto d
af:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	n = aT
	goto c
bv:
	fu = m.Env.PyObject_GetAttr(m, H, ci)
	a = m.M
	z = fu
	goto bw
bq:
	if 1073741823 < N {
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	if N == 1073741823 {
		n = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		aT = f
		goto af
	}
	n = f
	goto c
br:
	fo = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	l = fo
	goto bs
ae:
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto ag
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		n = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
	if ai == 1073741823 {
		n = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	if ai != 0 {
		n = I
		goto c
	}
	aT = I
	goto af
bx:
	cp = m.Env.PyObject_Call(m, z, cm, int32(0))
	a = m.M
	if cp != 0 {
		I = cp
		goto ae
	}
	aA = 206
	goto m
by:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		goto n
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto n
a5:
	fJ = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	A = fJ
	goto a6
a7:
	fK = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[36])))
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cx == 0 {
		goto bz
	}
	fM = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, A, cw)
	a = m.M
	o = fM
bA:
	if o != 0 {
		goto bB
	}
	J = A
	K = 208
	L = d
	goto d
bz:
	fN = m.Env.PyObject_GetAttr(m, A, cw)
	a = m.M
	o = fN
	goto bA
bB:
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto ah
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	fO = m.G9
	if o == fO {
		goto ai
	}
	fP = m.G10
	if o == fP {
		goto ai
	}
	fQ = m.G5
	if o != fQ {
		goto bC
	}
ai:
	fR = m.G9
	cB = base.B2i32(o == fR)
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	if cB != 0 {
		goto bE
	}
	i = d
v:
	fX = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[35])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cI == 0 {
		goto bF
	}
	fZ = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	B = fZ
bG:
	if B != 0 {
		goto bH
	}
	g = i
	h = 211
	goto a
bC:
	cA = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= cA {
		cB = cA
		goto bD
	}
	D = o
	E = d
	F = 208
	goto b
bE:
	fS = m.G9
	cE = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cE {
		goto bI
	}
	fT = m.G9
	*(*int32)(unsafe.Add(a, uint32(fT))) = cE + 1
bI:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = m.G9
	if 1073741823 < cF {
		i = fU
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	fV = m.G9
	if cG != 0 {
		i = fV
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fW = m.G9
	i = fW
	goto v
bF:
	f0 = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	B = f0
	goto bG
bH:
	f1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[44])))
	f2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cK == 0 {
		goto bJ
	}
	f3 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, B, cJ)
	a = m.M
	p = f3
bK:
	if p != 0 {
		goto bL
	}
	D = B
	E = i
	F = 211
	goto b
bJ:
	f4 = m.Env.PyObject_GetAttr(m, B, cJ)
	a = m.M
	p = f4
	goto bK
bL:
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cL {
		goto ak
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cM
	if cM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	f5 = m.G9
	if p == f5 {
		goto al
	}
	f6 = m.G10
	if p == f6 {
		goto al
	}
	f7 = m.G5
	if p != f7 {
		goto bM
	}
al:
	f8 = m.G9
	cO = base.B2i32(p == f8)
bN:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto am
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ
	if cQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	if cO != 0 {
		goto bO
	}
	e = i
w:
	gq = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[45])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if c3 == 0 {
		goto bP
	}
	gs = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, c, c2)
	a = m.M
	q = gs
bQ:
	ay = 215
	if q != 0 {
		goto bR
	}
	g = e
	h = ay
	goto a
bM:
	cN = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= cN {
		cO = cN
		goto bN
	}
	J = p
	K = 211
	L = i
	goto d
bO:
	f9 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[35])))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cS == 0 {
		goto bS
	}
	gb = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	C = gb
bT:
	if C != 0 {
		goto bU
	}
	g = i
	h = 212
	goto a
bS:
	gc = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	C = gc
	goto bT
bU:
	gd = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[44])))
	ge = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cU == 0 {
		goto bV
	}
	gf = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, C, cT)
	a = m.M
	O = gf
bW:
	if O != 0 {
		goto bX
	}
	J = C
	K = 212
	L = i
	goto d
bV:
	gg = m.Env.PyObject_GetAttr(m, C, cT)
	a = m.M
	O = gg
	goto bW
bX:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto an
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[44])))
	gj = m.Env.PyDict_SetItem(m, r, gi, O)
	a = m.M
	if !(0 <= gj) {
		D = O
		E = i
		F = 212
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto ao
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	gk = m.G9
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cZ {
		goto bY
	}
	gl = m.G9
	*(*int32)(unsafe.Add(a, uint32(gl))) = cZ + 1
bY:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	gm = m.G9
	if 1073741823 < c0 {
		e = gm
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	gn = m.G9
	if c1 != 0 {
		e = gn
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gp = m.G9
	e = gp
	goto w
bP:
	gt = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	q = gt
	goto bQ
bR:
	gu = m.G9
	if q == gu {
		goto ap
	}
	gv = m.G10
	if q == gv {
		goto ap
	}
	gw = m.G5
	if q != gw {
		goto bZ
	}
ap:
	gx = m.G9
	c5 = base.B2i32(q == gx)
b0:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	if c5 == 0 {
		goto b1
	}
	x = e
h:
	az = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if az != 0 {
		goto b2
	}
	g = x
	h = 219
	goto a
bZ:
	c4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto b0
	}
	D = q
	E = e
	F = 215
	goto b
x:
	g = e
	h = 216
	goto a
b1:
	gy = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[46])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if c9 == 0 {
		goto b3
	}
	gA = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	U = gA
b4:
	if U != 0 {
		goto b5
	}
	g = e
	h = ay
	goto a
b3:
	gB = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	U = gB
	goto b4
b5:
	da = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < da {
		goto ar
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = db
	if db != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	gC = m.G5
	if U == gC {
		x = e
		goto h
	}
	dc = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[37])))
	aU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[47])))
	gE = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gD, aU, gE)
	a = m.M
	if aj == 0 {
		goto b6
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		u = aj
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
	u = aj
as:
	gI = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[48])))
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dh == 0 {
		goto b7
	}
	gK = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	V = gK
b8:
	if V != 0 {
		goto b9
	}
	an = u
	ao = e
	ap = 215
	goto s
b6:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto at
	}
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, de, gG)
	a = m.M
	if gH != 0 {
		goto ca
	}
	g = e
	h = ay
	goto a
at:
	df = Fn871(m, aU)
	a = m.M
	if df != 0 {
		u = df
		goto as
	}
	g = e
	h = ay
	goto a
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
b7:
	gL = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	V = gL
	goto b8
b9:
	gM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gN = m.G21
	if gM == gN {
		goto cb
	}
	ak = u
	dm = b + 68
	W = 0
	dn = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	v = Fn878(m, ak, dm, dn)
	a = m.M
	if W == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		goto av
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	if v != 0 {
		goto cd
	}
	g = e
	h = 215
	goto a
cb:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	di = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < di {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = di + 1
ce:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dj + 1
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto aw
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	ak = aV
	dm = b + 64
	W = aW
	dn = 2
	goto cc
cd:
	gO = m.G9
	if v == gO {
		goto ax
	}
	gP = m.G10
	if v == gP {
		goto ax
	}
	gQ = m.G5
	if v != gQ {
		goto cg
	}
ax:
	gR = m.G9
	dv = base.B2i32(v == gR)
ch:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ay
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	if dv == 0 {
		goto ci
	}
	x = e
	goto h
cg:
	du = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if 0 <= du {
		dv = du
		goto ch
	}
	D = v
	E = e
	F = 215
	goto b
ci:
	dy = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[37])))
	aX = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[49])))
	gT = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gS, aX, gT)
	a = m.M
	if al == 0 {
		goto cj
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		w = al
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dz + 1
	w = al
az:
	gX = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[46])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gY)+72))
	if dD == 0 {
		goto ck
	}
	gZ = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	X = gZ
cl:
	if X != 0 {
		goto cm
	}
	P = w
	aa = 0
	ab = e
	ac = 216
	goto g
cj:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto cn
	}
	gU = m.G16
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dA, gV)
	a = m.M
	if gW == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dB = Fn871(m, aX)
	a = m.M
	if dB == 0 {
		goto x
	}
	w = dB
	goto az
ck:
	g0 = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	X = g0
	goto cl
cm:
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g2 = m.G21
	if g1 == g2 {
		goto co
	}
	am = w
	dI = b + 68
	Y = 0
	dJ = -2147483647
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = Fn878(m, am, dI, dJ)
	a = m.M
	if Y == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	dM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	dO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aB:
	if Z == 0 {
		goto x
	}
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[46])))
	g5 = m.Env.PyDict_SetItem(m, r, g4, Z)
	a = m.M
	if 0 <= g5 {
		goto cq
	}
	D = Z
	E = e
	F = 216
	goto b
co:
	aY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dE + 1
cr:
	dF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dF {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dF + 1
cs:
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	am = aY
	dI = b + 64
	Y = aZ
	dJ = 2
	goto cp
cq:
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dQ {
		goto aD
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dR
	if dR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aD:
	g6 = m.G9
	dS = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dS {
		goto ct
	}
	g7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(g7))) = dS + 1
ct:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	g8 = m.G9
	if 1073741823 < dT {
		x = g8
		goto h
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	g9 = m.G9
	if dU != 0 {
		x = g9
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ha = m.G9
	x = ha
	goto h
b2:
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dV + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = r
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dW + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = x
	a1 = az
	a2 = x
	goto E
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fq, b, fr, bf, bg, b3, fs, ft, G, aS, fu, fv, fw, aT, b4 int32
	var f, bh, b5, b6, fx, fy, U, bi, aU, fz, fA, fB, b7, b8, fC, fD int32
	var H, b9, bj, fE, ca, bk, aV, cb, d, cc, cd, ah, fF, ce, fG, bl int32
	var fH, ai, cf, cg, fI, fJ, fK, ch, bm, A, fL, fM, aW, bn, ci, cj int32
	var ck, cl, aj, cm, V, cn, o, co, cp, cq, cr, cs, ct, fN, fO, fP int32
	var fQ, cu, cv, cw, cx, cy, cz, cA, fR, bo, fS, ak, cB, cC, fT, fU int32
	var fV, cD, p, cE, fW, bp, fX, al, cF, cG, fY, fZ, f0, cH, t, f1 int32
	var f2, bq, br, cI, cJ, cK, cL, W, am, cM, cN, f3, cO, cP, cQ, cR int32
	var cS, f4, f5, f6, aX, bs, cT, cU, cV, cW, cX, cY, cZ, an, f7, f8 int32
	var c0, aY, c1, c2, bt, c3, c4, c5, c6, c7, c8, c, f9, ga, q, c9 int32
	var gb, da, gc, gd, ge, gf, db, gg, gh, dc, gi, dd, de, df, dg, I int32
	var dh, di, gj, gk, bu, bv, dj, dk, gl, aZ, a0, ao, bw, bx, dl, gm int32
	var by, gn, ap, dm, dn, gp, gq, gr, do, J, dp, dq, dr, gs, ds, gt int32
	var dt, gu, gv, bz, bA, gw, gx, gy, gz, du, dv, dw, gA, dx, dy, gB int32
	var gC, e, dz, g, gD, gE, u, dA, gF, gG, a1, bB, dB, dC, dD, dE int32
	var aq, bC, dF, dG, r, dH, dI, bD, gH, gI, gJ, gK, dJ, dK, gL, dL int32
	var dM, dN, dO, gM, gN, B, gO, gP, bE, bF, dP, dQ, dR, dS, bG, dT int32
	var ar, dU, dV, dW, dX, bH, dY, dZ, d0, gQ, gR, d1, d2, d3, gS, gT int32
	var as, at, d4, d5, bI, bJ, d6, d7, a2, K, a3, au, d8, d9, ea, gU int32
	var bK, L, eb, av, ec, ed, a4, v, ee, ef, eg, X, w, x, gV, aw int32
	var eh, ei, ax, ej, ek, bL, el, gW, bM, gX, ay, em, en, gY, gZ, g0 int32
	var eo, y, g1, g2, a5, bN, ep, eq, er, es, az, et, eu, ev, g3, a6 int32
	var ew, ex, ey, ez, g4, eA, eB, g5, bO, g6, aA, eC, eD, g7, g8, g9 int32
	var eE, z, ha, hb, a7, bP, eF, eG, eH, eI, aB, eJ, eK, eL, Y, a8 int32
	var eM, eN, eO, eP, a9, hc, eQ, eR, eS, eT, eU, eV, bQ, eW, ba, aC int32
	var aD, aE, eX, eY, bb, eZ, e0, Z, aa, ab, ac, ad, N, aF, aG, aH int32
	var aI, aJ, e1, e2, e3, bR, bS, bT, bU, bV, bW, bX, bY, aK, aL, aM int32
	var aN, aO, aP, aQ, e4, e5, ae, af, ag, e6, h, i, j, k, l, n int32
	var bc, e7, e8, bZ, b0, b1, e9, O, P, s, Q, R, S, bd, fa, fb int32
	var fc, fd, fe, C, D, T, E, F, ff, fg, fh, fi, fj, fk, fl, fm int32
	var be, fn, fo, fp, aR int32
	var hd int64
	_, _, _ = fw, fB, ge
	b2 = 0
	fq = m.G0
	b = fq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	fr = m.G1
	hd = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hd
	if l3 == b2 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto c
	}
	if bf == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU + 8160
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU + 104833
	fz = m.G12
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aU+104287, b+16)
	a = m.M
c:
	fp = m.G1
	Fn868(m, fp+8141, 976, fp+2649)
	a = m.M
	aR = 0
g:
	m.G0 = b + 96
	return aR
e:
	if E == 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		goto l
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fg
	if fg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fh {
		goto m
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fi
	if fi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fj {
		goto n
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fk
	if fk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	fl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fl {
		goto K
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fm
	if fm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if be == 0 {
		aR = D
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fn {
		aR = D
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fo
	if fo != 0 {
		aR = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aR = D
	goto g
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fe = m.G1
	Fn868(m, fe+8141, S, fe+2649)
	a = m.M
	C = O
	D = 0
	T = P
	E = Q
	F = R
	goto e
q:
	e9 = 0
	O = bZ
	P = b0
	s = e9
	Q = d
	R = e9
	S = b1
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e7 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e8
	if e8 != 0 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	O = h
	P = i
	s = j
	Q = k
	R = l
	S = n
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[51])))
	H = Fn855(m, U, fD)
	a = m.M
	if H != 0 {
		goto aD
	}
	b9 = 0
	Z = U
	aa = f
	ab = b9
	ac = 977
	ad = b9
f:
	N = Z
	aF = aa
	aG = 0
	aH = ab
	aI = ac
	aJ = ad
h:
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto L
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	e3 = 0
	bR = e3
	bS = aF
	bT = aG
	bU = aH
	bV = e3
	bW = aI
	bX = aJ
aE:
	if bX == 0 {
		h = bR
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		goto a
	}
	aK = bR
	aL = bS
	aM = bT
	aN = bU
	aO = bV
	aP = bW
	aQ = bX
M:
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aK
	i = aL
	j = aM
	k = aN
	l = aO
	n = aP
	goto a
aF:
	if G == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
r:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aG:
	b6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[52])))
	U = Fn854(m, fy, b+72, 1)
	a = m.M
	if U != 0 {
		goto aC
	}
	bi = 0
	h = bi
	i = f
	j = bh
	k = bi
	l = bi
	n = 977
	goto a
I:
	if l2 != 1 {
		goto aB
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	f = aT
	goto r
J:
	fs = m.G1
	ft = Fn1009(m, l3, l1+l2<<2, b+72, b+68, l2, bf, fs+8160)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ft < 0 {
		goto aF
	}
	if l2 != 0 {
		f = G
		goto r
	}
	if G != 0 {
		f = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 8160
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS + 104833
	fu = m.G12
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aS+104287, b+48)
	a = m.M
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	goto J
d:
	e6 = 0
	h = e6
	i = ae
	j = af
	k = d
	l = e6
	n = ag
	goto a
s:
	ae = f
	af = 0
	ag = 980
	goto d
t:
	bY = 0
	aK = bY
	aL = f
	aM = bY
	aN = d
	aO = bY
	aP = 980
	aQ = p
	goto M
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fE != 0 {
		bk = bj
		aV = 0
		goto N
	}
	if bj <= 1073741823 {
		goto aJ
	}
	d = H
u:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	ah = 0
	fF = m.Env.PyObject_IsInstance(m, f, d)
	a = m.M
	switch fF + 1 {
	case 0:
		h = ah
		i = f
		j = ah
		k = d
		l = ah
		n = 979
		goto a
	case 1:
		goto aK
	default:
	}
aL:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[37])))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[53])))
	fS = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bo, fS)
	a = m.M
	if ak == cz {
		goto aM
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		p = ak
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	p = ak
P:
	cE = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[37])))
	bp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[54])))
	fX = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bp, fX)
	a = m.M
	if al == 0 {
		goto aN
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		t = al
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cF + 1
	t = al
Q:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G21
	if f1 == f2 {
		goto aO
	}
	W = 0
	am = t
	cM = b + 76
	cN = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	f3 = Fn878(m, am, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f3
	if W == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto R
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cS == 0 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f5 = m.G21
	if f4 == f5 {
		goto aQ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cX = f6
	cY = b + 76
	cZ = -2147483646
	an = p
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f8
	c0 = Fn878(m, an, cY, cZ)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aY == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c5 {
		goto T
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c6
	if c6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if c0 == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	c = c0
aS:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+87)))
	if ga&32 == 0 {
		goto aT
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto aU
	}
	ae = c
	af = ah
	ag = 983
	goto d
N:
	if 1073741823 < bk {
		d = aV
		goto u
	}
	cb = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cb
	if cb != 0 {
		d = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = aV
	goto u
aJ:
	ca = bj + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	bk = ca
	aV = H
	goto N
aK:
	ce = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[37])))
	bl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[56])))
	fH = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bl, fH)
	a = m.M
	if ai == 0 {
		goto aV
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	A = ai
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fM = m.G21
	if fL == fM {
		goto aY
	}
	aj = A
	cm = b + 76
	V = 0
	cn = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	o = Fn878(m, aj, cm, cn)
	a = m.M
	if V == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	if o != 0 {
		goto a0
	}
	ct = cs
a1:
	bZ = ct
	b0 = f
	b1 = 979
	goto q
a0:
	fN = m.G9
	if o == fN {
		goto W
	}
	fO = m.G10
	if o == fO {
		goto W
	}
	fP = m.G5
	if o != fP {
		goto a2
	}
W:
	fQ = m.G9
	cw = base.B2i32(o == fQ)
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if cw == 0 {
		c = f
		goto aS
	}
	goto aL
aV:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto Y
	}
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cg, fJ)
	a = m.M
	if fK != 0 {
		goto a4
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	ct = ch
	goto a1
Y:
	bm = Fn871(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	if bm != 0 {
		A = bm
		goto aX
	}
	bZ = 0
	b0 = f
	b1 = 979
	goto q
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	aj = aW
	cm = b + 72
	V = bn
	cn = 2
	goto aZ
a2:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cu <= cv {
		cw = cv
		goto a3
	}
	Z = o
	aa = f
	ab = d
	ac = 979
	ad = cu
	goto f
aM:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto a7
	}
	fT = m.G16
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cC, fU)
	a = m.M
	if fV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cD = Fn871(m, bo)
	a = m.M
	if cD == 0 {
		goto s
	}
	p = cD
	goto P
aN:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto a8
	}
	fY = m.G16
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cG, fZ)
	a = m.M
	if f0 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cH = Fn871(m, bp)
	a = m.M
	if cH == 0 {
		goto t
	}
	t = cH
	goto Q
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	W = br
	am = bq
	cM = b + 72
	cN = 2
	goto aP
aQ:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bb:
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cU + 1
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	cX = aX
	cY = b + 72
	cZ = 3
	an = bs
	goto aR
ac:
	if aE == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	bb = 983
	if aC == 0 {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eZ {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e0
	if e0 != 0 {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	N = q
	aF = c
	aG = aD
	aH = d
	aI = bb
	aJ = v
	goto h
i:
	aC = ax
	aD = ba
	aE = aw
	goto ac
z:
	eW = 0
	C = eW
	D = bQ
	T = c
	E = d
	F = eW
	goto e
ad:
	eg = b + 76
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	w = X
	x = X
A:
	gV = Fn1027(m, v, ef, b+92, b+84, b+88, ee)
	a = m.M
	switch gV + 1 {
	case 0:
		aC = w
		aD = X
		aE = x
		goto ac
	case 1:
		goto bd
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto C
	}
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto C
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	el = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[37])))
	bM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[49])))
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gW, bM, gX)
	a = m.M
	if ay == bL {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < em {
		y = ay
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = em + 1
	y = ay
ae:
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g2 = m.G21
	if g1 == g2 {
		goto bf
	}
	az = y
	et = 0
	eu = -2147483647
	ev = eg
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = et
	g3 = Fn878(m, az, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g3
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto D
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ew {
		goto D
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ex
	if ex != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g4 == 0 {
		goto E
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	eB = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[37])))
	bO = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[49])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if aA == eA {
		goto bh
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		z = aA
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC + 1
	z = aA
ag:
	ha = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hb = m.G21
	if ha == hb {
		goto bi
	}
	aB = z
	eJ = 0
	eK = -2147483647
	eL = eg
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eJ
	Y = Fn878(m, aB, eL, eK)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eO {
		goto ah
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eP
	if eP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	if Y != 0 {
		goto bk
	}
E:
	ba = 0
	goto i
ai:
	v = I
	ee = dg
	ef = 0
	goto ad
aT:
	dl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[37])))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[40])))
	gn = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gm, by, gn)
	a = m.M
	if ap == 0 {
		goto bl
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dm {
		J = ap
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm + 1
	J = ap
aj:
	dp = m.Env.PyObject_IsInstance(m, c, J)
	a = m.M
	if dp != -1 {
		goto bm
	}
	Z = J
	aa = c
	ab = d
	ac = 984
	ad = 0
	goto f
aU:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	gb = m.G5
	if c == gb {
		da = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = da + 16426
		gc = m.G4
		gd = *(*int32)(unsafe.Add(a, uint32(gc)))
		ge = m.Env.PyErr_Format(m, gd, da+104538, b)
		a = m.M
		gf = m.G5
		Z = q
		aa = gf
		ab = d
		ac = 983
		ad = c9
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G11
	gh = m.G1
	if db == gg {
		goto bn
	}
	dc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[57])))
	gi = m.G33
	if db != gi {
		goto bo
	}
bn:
	dd = m.Env.PyDict_Size(m, c)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de <= 1073741823 {
		goto bp
	}
	ao = c
	bw = 1
	bx = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	if ao != 0 {
		v = ao
		ee = bw
		ef = bx
		goto ad
	}
	Z = q
	aa = c
	ab = d
	ac = 983
	ad = 0
	goto f
bo:
	if dc == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	dg = 0
	I = m.Env.PyObject_VectorcallMethod(m, dc, b+72, int32(-2147483647), dg)
	a = m.M
	if I != 0 {
		goto br
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	Z = q
	aa = c
	ab = d
	ac = 983
	ad = dh
	goto f
bp:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = de + df
	ao = c
	bw = df
	bx = dd
	goto ak
j:
	ao = aZ
	bw = 0
	bx = a0
	goto ak
bq:
	gl = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aZ = gl
	a0 = 0
	goto j
br:
	di = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gj = m.G31
	if di == gj {
		goto ai
	}
	gk = m.G32
	if di == gk {
		goto ai
	}
	bu = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bv = 0
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		aZ = bu
		a0 = bv
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		aZ = bu
		a0 = bv
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aZ = bu
	a0 = bv
	goto j
al:
	ae = c
	af = ah
	ag = 984
	goto d
bl:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bs
	}
	gp = m.G16
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, dn, gq)
	a = m.M
	if gr == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	do = Fn871(m, by)
	a = m.M
	if do == 0 {
		goto al
	}
	J = do
	goto aj
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if dp == 0 {
		goto bt
	}
	gs = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[58])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dt == 0 {
		goto bu
	}
	gu = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	bz = gu
bv:
	if bz != 0 {
		bQ = bz
		goto z
	}
	ae = c
	af = 0
	ag = 985
	goto d
bt:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	gx = m.G29
	if bA == gx {
		goto G
	}
	if gw&16777216 != 0 {
		goto G
	}
	gy = m.G29
	gz = m.Env.PyType_IsSubtype(m, bA, gy)
	a = m.M
	if gz != 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if dv&268435456 == 0 {
		goto bw
	}
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bx:
	C = 0
	D = c
	T = c
	E = d
	F = 0
	goto e
bu:
	gv = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	bz = gv
	goto bv
bw:
	if dv&100663296 == 0 {
		goto by
	}
	gA = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[59])))
	dy = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if dy == 0 {
		goto bz
	}
	gB = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	e = gB
bA:
	dz = 0
	if e != 0 {
		goto bB
	}
	ae = c
	af = dz
	ag = 989
	goto d
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if dY == 0 {
		goto bC
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gR = m.G31
	if gQ != gR {
		goto bD
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		L = g
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d1 + 1
	L = g
ap:
	eb = 0
	av = Fn898(m, e, L, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	if av != 0 {
		goto bE
	}
	aK = e
	aL = c
	aM = eb
	aN = d
	aO = g
	aP = 991
	aQ = L
	goto M
by:
	gL = m.G5
	if c != gL {
		goto bF
	}
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		bH = dL
		goto bG
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	bH = dN
bG:
	C = 0
	D = bH
	T = bH
	E = d
	F = 0
	goto e
bz:
	gC = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	e = gC
	goto bA
bB:
	g = Fn1067(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = c
		j = dz
		k = d
		l = 0
		n = 990
		goto a
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[60])))
	u = Fn856(m, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	dA = 991
	if u == 0 {
		O = e
		P = c
		s = 0
		Q = d
		R = g
		S = dA
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gG = m.G21
	if gF == gG {
		goto bH
	}
	aq = u
	bC = 0
	dF = b + 76
	dG = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	r = Fn878(m, aq, dF, dG)
	a = m.M
	Fn836(m, bC)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if r == bD {
		O = e
		P = c
		s = bD
		Q = d
		R = g
		S = dA
		goto b
	}
	gH = m.G9
	if r == gH {
		goto ar
	}
	gI = m.G10
	if r == gI {
		goto ar
	}
	gJ = m.G5
	if r != gJ {
		goto bJ
	}
ar:
	gK = m.G9
	dY = base.B2i32(r == gK)
	goto an
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dB + 1
bK:
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dC {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	aq = a1
	bC = bB
	dF = b + 72
	dG = 2
	goto bI
bJ:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dJ <= dK {
		dY = dK
		goto an
	}
	bR = e
	bS = c
	bT = dJ
	bU = d
	bV = g
	bW = 991
	bX = r
	goto aE
bF:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[54])))
	B = Fn856(m, gN)
	a = m.M
	if B == 0 {
		bZ = dO
		b0 = c
		b1 = 995
		goto q
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gP = m.G21
	if gO == gP {
		goto bM
	}
	bG = 0
	dT = b + 76
	ar = B
	dU = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	dV = Fn878(m, ar, dT, dU)
	a = m.M
	Fn836(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if dV != 0 {
		bQ = dV
		goto z
	}
	ae = c
	af = 0
	ag = 995
	goto d
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dP + 1
bO:
	dQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ + 1
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	bG = bF
	dT = b + 72
	ar = bE
	dU = 2
	goto bN
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	C = e
	D = a4
	T = c
	E = d
	F = g
	goto e
av:
	h = e
	i = c
	j = 0
	k = d
	l = g
	n = 991
	goto a
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d3 + 1
bQ:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gT = m.G21
	if gS == gT {
		goto bR
	}
	a2 = b + 76
	K = e
	a3 = -2147483647
	au = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	d8 = Fn878(m, K, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d8
	Fn836(m, au)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		bK = d8
		goto bS
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bT:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = gU
bS:
	if bK != 0 {
		a4 = bK
		goto k
	}
	goto av
bD:
	d2 = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if d2 != 0 {
		L = d2
		goto ap
	}
	goto av
bR:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = d4 + 1
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d5 + 1
bV:
	bI = 2
	bJ = b + 72
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		a2 = bJ
		K = as
		a3 = bI
		au = at
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		a2 = bJ
		K = as
		a3 = bI
		au = at
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a2 = bJ
	K = as
	a3 = bI
	au = at
	goto H
bE:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		a4 = av
		goto k
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		a4 = av
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a4 = av
	goto k
bd:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	Fn836(m, x)
	a = m.M
	Fn836(m, w)
	a = m.M
	bQ = q
	goto z
be:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto bW
	}
	gY = m.G16
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, en, gZ)
	a = m.M
	if g0 == 0 {
		ba = X
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eo = Fn871(m, bM)
	a = m.M
	if eo == 0 {
		ba = X
		goto i
	}
	y = eo
	goto ae
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ep {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep + 1
bX:
	eq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eq {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eq + 1
bY:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto ax
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	az = bN
	et = a5
	eu = 2
	ev = b + 72
	goto bg
bk:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = m.Env.PyDict_SetItem(m, q, a9, Y)
	a = m.M
	if hc == 0 {
		goto bZ
	}
	ba = Y
	goto i
bh:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, eD, g8)
	a = m.M
	if g9 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn871(m, bO)
	a = m.M
	if eE == 0 {
		goto E
	}
	z = eE
	goto ag
bi:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF + 1
b1:
	eG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eG {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eG + 1
b2:
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	aB = bP
	eJ = a7
	eK = 2
	eL = b + 72
	goto bj
bZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		w = ax
		x = aw
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		w = ax
		x = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	w = ax
	x = aw
	goto A
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eC, b, eD, a7, a8, bI, a9, eE, eF, D, ax, eG, eH, eI, ay int32
	var bJ, g, j, bK, eJ, eK, E, ba, az, eL, eM, eN, bL, bM, eO, eP int32
	var c, aA, ab, bN, bO, aB, eQ, bb, F, eR, bP, bc, bQ, bd, bR, eS int32
	var L, n, o, bS, bT, eT, eU, p, bU, bV, bW, eV, bX, eW, bY, eX int32
	var eY, q, bZ, b0, eZ, b1, e0, b2, e1, e2, b3, be, e3, e4, e5, e6 int32
	var b4, bf, bg, e, b5, b6, b7, e7, e8, b8, b9, aC, ca, e9, cb, aD int32
	var cc, cd, ac, fa, fb, fc, fd, ce, cf, fe, ff, fg, ad, cg, ae, ch int32
	var bh, bi, ci, cj, h, ck, cl, fh, bj, N, af, fi, fj, cm, cn, d int32
	var f, co, cp, cq, cr, cs, ct, cu, cv, fk, fl, O, P, cw, cx, bk int32
	var bl, cy, cz, aE, G, v, aF, cA, k, cB, cC, cD, cE, ag, fm, bm int32
	var H, fn, cF, bn, cG, bo, cH, fo, Q, bp, R, fp, fq, fr, cI, fs int32
	var ft, S, bq, fu, fv, fw, cJ, aG, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var T, cS, br, fx, cT, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var aH, l, bs, fJ, cU, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var aI, r, bt, fV, fW, fX, cV, fY, fZ, cW, cX, cY, cZ, c0, ah, c1 int32
	var c2, c3, c4, bu, f0, f1, ai, c5, c6, c7, aj, c8, c9, ak, bv, bw int32
	var aJ, U, da, db, f2, f3, f4, f5, f6, f7, V, dc, dd, de, df, dg int32
	var f8, dh, di, f9, ga, gb, I, bx, dj, dk, i, dl, aK, dm, dn, w int32
	var do, aL, dp, dq, dr, ds, dt, du, gc, aM, J, x, gd, dv, ge, gf int32
	var gg, gh, gi, by, dw, bz, dx, gj, dy, bA, dz, gk, gl, bB, dA, W int32
	var dB, bC, gm, dC, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aN int32
	var dD, s, dE, gz, gA, gB, dF, al, dG, dH, bD, gC, gD, am, dI, dJ int32
	var an, dK, dL, t, ao, K, dM, dN, dO, u, gE, gF, dP, dQ, dR, bE int32
	var dS, ap, dT, bF, dU, X, Y, bG, dV, dW, dX, aO, dY, dZ, d0, d1 int32
	var d2, d3, Z, aP, aQ, gG, gH, aR, d4, d5, d6, d7, d8, d9, aa, aq int32
	var ea, aS, eb, ec, ed, ee, ef, eg, eh, ei, aT, aU, aV, aW, aX, ej int32
	var aY, aZ, a0, a1, a2, a3, ek, el, ar, as, at, au, av, a4, em, en int32
	var a5, eo, ep, eq, y, z, A, B, C, er, es, et, eu, ev, ew, ex int32
	var ey, a6, ez, eA, eB, aw int32
	var gI int64
	_, _, _, _, _, _ = eI, eN, fd, fg, gb, gH
	bH = 0
	eC = m.G0
	b = eC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	eD = m.G1
	gI = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gI
	if l3 == bH {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto b
	}
	if a7 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az + 46830
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az + 104833
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, az+104287, b+48)
	a = m.M
b:
	eB = m.G1
	Fn1817(m, eB+46812, 122, eB+1609)
	a = m.M
	aw = 0
g:
	m.G0 = b + 176
	return aw
c:
	if z == 0 {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		aw = y
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		aw = y
		goto g
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eA
	if eA != 0 {
		aw = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aw = y
	goto g
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a4 == 0 {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < em {
		goto p
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = en
	if en != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a5 == 0 {
		goto q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		goto q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep
	if ep != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	eq = m.G1
	Fn1817(m, eq+46812, au, eq+1609)
	a = m.M
	y = 0
	z = ar
	A = as
	B = at
	C = av
	goto c
T:
	ek = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ek {
		ar = aZ
		as = a0
		at = a1
		au = a2
		av = a3
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = el
	if el != 0 {
		ar = aZ
		as = a0
		at = a1
		au = a2
		av = a3
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	ar = aZ
	as = a0
	at = a1
	au = a2
	av = a3
	goto d
r:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ej == 0 {
		ar = aT
		as = aU
		at = aV
		au = aW
		av = aX
		goto d
	}
	aY = ej
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	a3 = aX
	goto T
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[62])))
	c = Fn1806(m, E, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c != 0 {
		goto aA
	}
	aA = 0
	aY = E
	aZ = aA
	a0 = aA
	a1 = aA
	a2 = 127
	a3 = aA
	goto T
aB:
	if D == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
s:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	bK = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[63])))
	E = Fn1805(m, eK, b+112, 1)
	a = m.M
	if E != 0 {
		goto az
	}
	ba = 0
	aT = ba
	aU = j
	aV = ba
	aW = 127
	aX = ba
	goto r
R:
	if l2 != 1 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	g = ay
	goto s
S:
	a9 = 0
	eE = m.G1
	eF = Fn1956(m, l3, l1+l2<<2, b+112, a9, b+100, l2, a7, eE+46830, a9)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF < a9 {
		goto aB
	}
	if l2 != 0 {
		g = D
		goto s
	}
	if D != 0 {
		g = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 46830
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 104833
	eG = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ax+104287, b+80)
	a = m.M
	goto b
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	goto S
aA:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
	if ab == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bb = eQ
aE:
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	if F == 0 {
		goto aF
	}
	eR = m.G5
	if F != eR {
		goto aG
	}
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bP != 0 {
		bb = bP
		goto aE
	}
	bc = 0
	L = bc
	n = bc
	o = bc
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bS + 1
aI:
	bT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	p = m.Env.PyObject_VectorcallMethod(m, eU, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if p != 0 {
		goto aJ
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	w = bW
h:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aL == do {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dq
	if dq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dr
	if w == dr {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto v
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	gc = m.G22
	aM = 130
	if du == 0 {
		aq = aM
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(du)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gc)))
	if J == x {
		goto w
	}
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if dv&67108864 == 0 {
		goto aK
	}
	ge = Fn1964(m, J, x)
	a = m.M
	bB = ge
W:
	if bB == 0 {
		aq = aM
		goto i
	}
w:
	dA = m.G1
	Fn1817(m, dA+46812, 130, dA+1609)
	a = m.M
	Fn1959(m, aB, b+172, b+164, b+168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = m.G27
	if bC != gm {
		goto aM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dC + 1
	s = g
X:
	dE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	gB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	al = Fn1960(m, b+112, 3, gB+34, dF<<25>>31+int32(uint32(dF)>>2)&7)
	a = m.M
	if al != 0 {
		goto aN
	}
	t = s
e:
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if t == K {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	u = *(*int32)(unsafe.Add(a, uint32(dO)))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gE
	if u == 0 {
		goto aO
	}
	gF = m.G5
	if u != gF {
		goto aP
	}
aO:
	dP = 0
	if u == dP {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	dU = 0
	X = dU
	Y = dU
	bG = dP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Fn1959(m, ao, b+160, b+156, b+152)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	if aO == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	if Y == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if X == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ == 0 {
		goto Z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if gG == Z {
		goto Z
	}
	gH = m.Env.PyException_SetTraceback(m, aQ, Z)
	a = m.M
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = aQ
	if aR == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	if aP == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	aq = 132
i:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = L
	if aS == 0 {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	ef = 0
	if o == ef {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	ei = 0
	aT = c
	aU = ef
	aV = ei
	aW = aq
	aX = ei
	goto r
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ + 1
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aS:
	eS = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	L = F
	n = bd
	o = eS
	goto aH
aJ:
	eV = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[68])))
	eW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bY == 0 {
		goto aT
	}
	eX = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, p, bX)
	a = m.M
	q = eX
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	if q == 0 {
		I = p
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	eZ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[69])))
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e0)+64))
	if b2 == 0 {
		goto aV
	}
	e1 = m.G1
	e2 = m.Env.Py_EnterRecursiveCall(m, e1+11065)
	a = m.M
	if e2 != 0 {
		goto I
	}
	b3 = 0
	be = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, q, b1, b3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be == b3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	e = be
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G31
	if b7 == e7 {
		goto aY
	}
	e8 = m.G32
	if b7 != e8 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != 2 {
		ac = b8
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ca {
		cb = b9
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = e9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cc + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	bh = aD
	bi = aC
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = bh
	f = bi
J:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	if n == co {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a2:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G21
	if fk != fl {
		aE = -2147483647
		G = c
		v = 0
		aF = b + 116
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cx + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	bk = 2
	bl = b + 112
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		aE = bk
		G = P
		v = O
		aF = bl
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		aE = bk
		G = P
		v = O
		aF = bl
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bk
	G = P
	v = O
	aF = bl
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	cA = 0
	k = Fn1810(m, G, aF, aE, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if v == cA {
		goto O
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if k != 0 {
		goto a5
	}
	ar = c
	as = 0
	at = d
	au = 134
	av = f
	goto d
aT:
	eY = m.Env.PyObject_GetAttr(m, p, bX)
	a = m.M
	q = eY
	goto aU
a:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dl
	aK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aK == dl {
		w = i
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		w = i
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dn
	if dn != 0 {
		w = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	w = i
	goto h
f:
	bx = 0
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		i = bx
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		i = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	i = bx
	goto a
aV:
	bf = 0
	bg = m.Env.PyObject_Call(m, q, b1, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bg
	if bg == bf {
		i = bf
		goto a
	}
	e = bg
	goto aX
I:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	i = b4
	goto a
aW:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		goto I
	}
	e4 = m.G1
	e5 = m.G19
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+43629)
	a = m.M
	goto I
ag:
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	dg = 0
	f8 = Fn1963(m)
	a = m.M
	if f8 != 0 {
		i = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dd
	dh = m.G1
	if N != 0 {
		goto a6
	}
	di = 21920
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh + di
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dh+45284, b+32)
	a = m.M
	i = dg
	goto a
aZ:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h == 0 {
		I = e
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	N = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto a8
	}
	dd = 0
	goto ag
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg + 1
ba:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		bh = ae
		bi = ad
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
	bh = ae
	bi = ad
	goto ad
ac:
	if ac < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fa = m.G1
	fb = m.G22
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, fa+104371, b)
	a = m.M
	I = e
	goto f
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cd == 2 {
		goto a9
	}
	ac = cd
	goto ac
bb:
	if ac < 0 {
		I = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ce = m.G1
	if ac == 1 {
		goto bc
	}
	cf = 21920
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	fe = m.G22
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, ce+45284, b+16)
	a = m.M
	I = e
	goto f
bc:
	cf = 104833
	goto bd
a8:
	af = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	if af == 0 {
		dd = 1
		goto ag
	}
	fi = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fj = Fn1957(m, fi)
	a = m.M
	if fj < 0 {
		i = h
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		d = af
		f = N
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		d = af
		f = N
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = af
	f = N
	goto J
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bm = fm
be:
	H = *(*int32)(unsafe.Add(a, uint32(bm)))
	if H == 0 {
		goto bf
	}
	fn = m.G5
	if H != fn {
		goto bg
	}
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cF != 0 {
		bm = cF
		goto be
	}
	bn = 0
	Q = bn
	bp = bn
	R = bn
bh:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+87)))
	if fq&16 == 0 {
		goto aj
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cI == 0 {
		goto aj
	}
	fs = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	S = fs
bi:
	if S != 0 {
		goto bj
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	fu = m.G4
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn1958(m, ag, fv)
	a = m.M
	if fw != 0 {
		goto bk
	}
	dc = 136
bl:
	Fn1962(m, ag, Q, bp, R)
	a = m.M
	aT = c
	aU = k
	aV = d
	aW = dc
	aX = f
	goto r
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cG + 1
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cH + 1
bn:
	fo = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	Q = bo
	bp = H
	R = fo
	goto bh
aj:
	ft = m.Env.PyObject_GetAttr(m, k, d)
	a = m.M
	S = ft
	goto bi
bk:
	cR = m.G1
	Fn1817(m, cR+46812, 136, cR+1609)
	a = m.M
	Fn1959(m, ag, b+168, b+172, b+164)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cS + 1
bo:
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fx = m.G27
	if br != fx {
		goto bp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		l = f
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cT + 1
	l = f
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = m.G27
	if bs != fJ {
		goto bq
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		r = d
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
	r = d
al:
	bt = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	cV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	fY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cX = 25
	cY = 31
	cZ = 2
	c0 = 7
	ah = Fn1960(m, b+112, 5, fY+fZ+40, cW<<(uint(cX)%32)>>(uint(cY)%32)+int32(uint32(cW)>>(uint(cZ)%32))&c0|(cV<<(uint(cX)%32)>>(uint(cY)%32)+int32(uint32(cV)>>(uint(cZ)%32))&c0))
	a = m.M
	if ah == 0 {
		bv = l
		bw = r
		goto am
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto an
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	f0 = m.G3
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ai = Fn1810(m, f1, b+108, -2147483647, bu)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	c7 = 0
	if ai == c7 {
		bv = bu
		bw = c7
		goto am
	}
	aj = 0
	Fn1853(m, ai, aj, aj, T)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		ak = aj
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		ak = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ak = aj
j:
	bv = ak
	bw = 0
am:
	aJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1787(m, bv)
	a = m.M
	Fn1787(m, bw)
	a = m.M
	Fn1961(m, aJ, b+152, b+156, b+160)
	a = m.M
	Fn1959(m, aJ, b+140, b+144, b+148)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn1962(m, aJ, f2, f3, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1843(m, aJ, f5, f6, f7)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	dc = 138
	goto bl
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	if aG == cK {
		goto P
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cL {
		goto P
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if R == 0 {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = S
	z = c
	A = k
	B = d
	C = f
	goto c
bp:
	fy = m.G28
	if br != fy {
		goto br
	}
	fz = m.G28
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aH = fB
ar:
	if aH != 0 {
		l = aH
		goto ak
	}
	ak = 0
	goto j
br:
	fC = m.G29
	if br == fC {
		fD = m.G29
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+44))
		fF = m.T0[fE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aH = fF
		goto ar
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[73])))
	fI = m.Env.PyObject_Format(m, f, fH)
	a = m.M
	aH = fI
	goto ar
bq:
	fK = m.G28
	if bs != fK {
		goto bs
	}
	fL = m.G28
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aI = fN
as:
	if aI == 0 {
		ak = l
		goto j
	}
	r = aI
	goto al
bs:
	fO = m.G29
	if bs == fO {
		fP = m.G29
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aI = fR
		goto as
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[73])))
	fU = m.Env.PyObject_Format(m, d, fT)
	a = m.M
	aI = fU
	goto as
a6:
	di = 104833
	goto a7
aK:
	gf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto k
	}
	if -1 < dv {
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if gh&1073741824 == 0 {
		goto k
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gi&64 == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if by == 0 {
		goto bt
	}
	dw = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dw < 1 {
		aq = aM
		goto i
	}
	bz = by + 16
	dx = dw
bu:
	gj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gj == x {
		goto w
	}
	dy = dx + -1
	if dy == 0 {
		aq = aM
		goto i
	}
	bz = bz + 4
	dx = dy
	goto bu
k:
	gl = m.Env.PyErr_GivenExceptionMatches(m, J, x)
	a = m.M
	bB = gl
	goto W
bt:
	bA = J
bv:
	if bA == 0 {
		goto bw
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dz != x {
		bA = dz
		goto bv
	}
	goto w
bw:
	gk = m.G18
	bB = base.B2i32(x == gk)
	goto W
aM:
	gn = m.G28
	if bC != gn {
		goto bx
	}
	gp = m.G28
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aN = gr
at:
	dD = 0
	if aN == dD {
		t = dD
		goto e
	}
	s = aN
	goto X
bx:
	gs = m.G29
	if bC == gs {
		gt = m.G29
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aN = gv
		goto at
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[73])))
	gy = m.Env.PyObject_Format(m, g, gx)
	a = m.M
	aN = gy
	goto at
aN:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	gC = m.G3
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	am = Fn1810(m, gD, b+108, -2147483647, bD)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	if am == 0 {
		t = bD
		goto e
	}
	an = 0
	Fn1853(m, am, an, an, W)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		t = an
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		t = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	t = an
	goto e
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
by:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ap != 0 {
		goto bz
	}
	bF = 0
aw:
	X = bF
	Y = bE
	bG = u
	goto aQ
bz:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		bF = ap
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dT + 1
	bF = ap
	goto aw
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bp, b, h, q, r, ac, s, bq, br, ad, bs, ae, bt, af, t int32
	var ag, bu, ah, bv, ai, u, aj, bw, ak, bx, al, v, am, by, an, bz int32
	var ao, w, ap, bA, aq, bB, ar, x, as, bC, at, bD, au, y, av, bE int32
	var aw, bF, ax, z, ay, bG, az, bH, aA, A, aB, bI, aC, bJ, aD, B int32
	var aE, bK, aF, bL, aG, C, bM, l, bN, bO, bP, D, aH, bQ, i, bR int32
	var aI, aJ, bS, aK, bT, bU, aL, E, bV, bW, aM, n, bX, bY, bZ, F int32
	var o, aN, aO, aP, aQ, b0, b1, G, b2, b3, aR, b4, b5, H, b6, b7 int32
	var aS, b8, b9, I, ca, cb, aT, cc, cd, J, ce, cf, aU, cg, ch, K int32
	var ci, cj, aV, ck, cl, L, cm, cn, c, N, O, P, Q, R, S, T int32
	var U, V, W, aW, co, cp, X, cq, j, aX, aY, cr, cs, ct, aZ, e int32
	var cu, cv, Y, Z, a0, a1, a2, a3, d, f, a4, a5, a6, cw, g, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aa, p, bl int32
	var bm, bn, bo int32
	var k, cx, cy, cz, cA, cB, cC int64
	_, _ = bP, bZ
	ab = 0
	bp = m.G0
	b = bp - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.G1
	cx = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cC
	if l3 == ab {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70731
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104833
	bX = m.G12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, n+104287, b)
	a = m.M
b:
	F = 0
r:
	o = *(*int32)(unsafe.Add(a, uint32(b+64+F)))
	if o == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	if aO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	aP = F + 4
	if aP != 44 {
		F = aP
		goto r
	}
	aQ = m.G1
	Fn2648(m, aQ+70705, 3670, aQ+2613)
	a = m.M
	bo = 0
s:
	m.G0 = b + 176
	return bo
d:
	aW = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[80])))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, cp, X, cq)
	a = m.M
	if j == 0 {
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		e = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
	e = j
j:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = m.G21
	if cu == cv {
		goto u
	}
	d = 0
	f = e
	a4 = b + 112 | 4
	a5 = -2147483648
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	a6 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	g = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[83])))
	if g == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a7 + 1
x:
	a8 = m.Env.PyObject_Vectorcall(m, f, a4, a5, g)
	a = m.M
	if d == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if a8 == 0 {
		goto a
	}
	bk = a8
y:
	aa = 0
z:
	p = *(*int32)(unsafe.Add(a, uint32(b+64+aa)))
	if p == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	bn = aa + 4
	if bn != 44 {
		aa = bn
		goto z
	}
	bo = bk
	goto s
m:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	if 1073741823 < G {
		goto A
	}
	b3 = m.G5
	aR = G + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = aR
	H = aR
B:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if 1073741823 < H {
		goto C
	}
	b7 = m.G5
	aS = H + 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	I = aS
D:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	if 1073741823 < I {
		goto E
	}
	cb = m.G5
	aT = I + 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = aT
	J = aT
F:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	if 1073741823 < J {
		goto G
	}
	cf = m.G5
	aU = J + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = aU
	K = aU
H:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	if 1073741823 < K {
		goto I
	}
	cj = m.G5
	aV = K + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = aV
	L = aV
J:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	if 1073741823 < L {
		goto K
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = L + 1
K:
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	N = c
	O = c
	P = c
	Q = c
	R = c
	S = c
	T = c
	U = c
	V = c
	W = c
	goto d
n:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	G = b1
	goto m
h:
	if l2 != 1 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aH + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bQ = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if i < 1073741824 {
		goto M
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
N:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = bS
O:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	if 1073741823 < E {
		goto n
	}
	bW = m.G5
	aM = E + 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aM
	G = aM
	goto m
i:
	s = 0
	bq = m.G1
	br = Fn2754(m, l3, l1+l2<<2, b+112, s, b+64, l2, q, bq+70731, s)
	a = m.M
	if br < s {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		t = ad
		goto P
	}
	bs = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ae {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ae + 1
Q:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	t = af
P:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		u = ag
		goto R
	}
	bu = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ah {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ah + 1
S:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	u = ai
R:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		v = aj
		goto T
	}
	bw = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ak {
		goto U
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ak + 1
U:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	v = al
T:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		w = am
		goto V
	}
	by = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < an {
		goto W
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = an + 1
W:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	w = ao
V:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		x = ap
		goto X
	}
	bA = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aq {
		goto Y
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aq + 1
Y:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	x = ar
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		y = as
		goto Z
	}
	bC = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < at {
		goto aa
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = at + 1
aa:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	y = au
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av != 0 {
		z = av
		goto ab
	}
	bE = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aw {
		goto ac
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aw + 1
ac:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	z = ax
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay != 0 {
		A = ay
		goto ad
	}
	bG = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < az {
		goto ae
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = az + 1
ae:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	A = aA
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB != 0 {
		B = aB
		goto af
	}
	bI = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < aC {
		goto ag
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aC + 1
ag:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	B = aD
af:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		C = aE
		goto ah
	}
	bK = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aF {
		goto ai
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aF + 1
ai:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	C = aG
ah:
	if l2 != 0 {
		N = t
		O = C
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		W = B
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		N = t
		O = C
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		W = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 104833
	bN = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, l+104287, b+32)
	a = m.M
	goto b
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	goto i
ak:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if i < 1073741822 {
		goto al
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bT
	goto n
M:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if i != 1073741823 {
		goto ak
	}
	goto N
al:
	bU = m.G5
	aL = i + 3
	*(*int32)(unsafe.Add(a, uint32(bU))) = aL
	E = aL
	goto O
A:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	H = b5
	goto B
C:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	I = b9
	goto D
E:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	J = cd
	goto F
G:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	K = ch
	goto H
I:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	L = cl
	goto J
a:
	bj = m.G1
	Fn2648(m, bj+70705, 3711, bj+2613)
	a = m.M
	bk = 0
	goto y
t:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto am
	}
	cr = m.G16
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aY, cs)
	a = m.M
	if ct == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aZ = Fn2664(m, X)
	a = m.M
	if aZ == 0 {
		goto a
	}
	e = aZ
	goto j
u:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a1 + 1
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	d = Z
	f = Y
	a4 = b + 112
	a5 = 1
	goto v
w:
	if d == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fO, b, bZ, fP, aS, b0, bd, b1, be, b2, fQ, fR, bf, b3, bg, b4 int32
	var aT, fS, fT, fU, fV, fW, b5, bh, bi, b6, fX, b7, b8, bj, Z, aa int32
	var fY, fZ, f0, f1, b9, q, v, ca, f2, cb, f3, cc, f4, f5, V, aU int32
	var cd, ce, cf, f6, cg, f7, ch, f8, f9, W, ci, ga, ab, cj, ck, cl int32
	var bk, cm, cn, co, cp, c, bl, aV, cq, cr, bm, gb, cs, aj, ct, ak int32
	var cu, cv, gc, d, cw, cx, gd, ge, gf, gg, gh, cy, cz, cA, cB, cC int32
	var cD, cE, w, gi, bn, X, gj, cF, bo, cG, bp, cH, gk, ac, y, z int32
	var cI, gl, bq, gm, al, cJ, cK, gn, gp, gq, cL, x, gr, cM, gs, cN int32
	var gt, gu, A, aW, cO, gv, gw, br, bs, cP, cQ, cR, cS, ad, am, cT int32
	var cU, gx, cV, cW, cX, cY, an, cZ, c0, c1, c2, c3, c4, c5, gy, c6 int32
	var gz, c7, gA, c8, B, c9, da, ae, db, ao, dc, r, f, dd, gB, bt int32
	var gC, ap, de, df, gD, gE, gF, dg, C, gG, dh, gH, di, gI, gJ, i int32
	var dj, dk, gK, gL, gM, gN, dl, gO, dm, bu, dn, do, bv, dp, gP, dq int32
	var bw, dr, gQ, aq, ds, bx, by, dt, gR, du, bz, af, gS, gT, gU, aX int32
	var bA, dv, bB, dw, gV, dx, bC, dy, gW, dz, ar, bD, gX, aY, dA, dB int32
	var gY, gZ, aZ, dC, dD, dE, dF, dG, dH, dI, dJ, dK, s, dL, dM, g0 int32
	var dN, t, dO, R, dP, dQ, dR, dS, a0, dT, dU, dV, dW, D, S, dX int32
	var dY, dZ, g1, bE, g2, as, d0, d1, g3, g4, g5, d2, E, g6, g7, bF int32
	var bG, d3, d4, d5, d6, at, ag, d7, d8, g8, g9, au, d9, ea, eb, ec int32
	var a1, av, ed, ee, ha, u, ef, eg, eh, hb, hc, ei, aw, ej, bH, ek int32
	var el, em, en, eo, g, ep, a2, hd, he, eq, hf, hg, e, er, hh, hi int32
	var ah, hj, ax, bI, es, bJ, et, eu, ev, ew, ay, ex, bK, bL, bM, hk int32
	var hl, bN, ey, hm, ez, hn, ho, az, eA, a3, eB, ai, eC, bO, hp, eD int32
	var bP, eE, aA, hq, T, eF, eG, eH, eI, hr, eJ, hs, eK, ht, hu, U int32
	var bQ, bR, eL, eM, eN, hv, hw, hx, hy, hz, eO, hA, hB, hC, eP, eQ int32
	var eR, eS, hD, eT, hE, eU, hF, hG, F, hH, eV, eW, eX, eY, hI, hJ int32
	var hK, hL, eZ, hM, e0, hN, hO, hP, e1, e2, e3, e4, e5, e6, e7, hQ int32
	var hR, hS, hT, hU, e8, G, H, I, J, e9, a4, fa, fb, fc, fd, fe int32
	var ff, a5, fg, fh, a6, aB, aC, aD, aE, aF, aG, aH, bS, bT, aI, bU int32
	var bV, bW, bX, bY, fi, fj, aJ, fk, fl, fm, fn, fo, fp, fq, fr, j int32
	var h, k, l, n, o, p, a7, fs, ft, fu, fv, K, L, N, O, P int32
	var Q, fw, aK, aL, Y, aM, aN, aO, fx, fy, fz, fA, fB, fC, fD, fE int32
	var a8, fF, fG, a9, fH, fI, aP, ba, hV, hW, hX, bb, fJ, fK, bc, fL int32
	var fM, fN, aQ, aR int32
	var hY int64
	_, _, _, _, _, _, _ = fU, gh, gZ, hz, hM, hU, hX
	fO = m.G0
	b = fO - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bZ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fP
	hY = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hY
	if l3 == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto j
	}
	if aS == 0 {
		goto Q
	}
	b0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto R
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT + 21920
	fS = m.G12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, aT+104287, b+64)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bc == 0 {
		goto r
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		goto r
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	fN = m.G1
	Fn2920(m, fN+51066, 54, fN+1339)
	a = m.M
	aQ = 0
	aR = b
l:
	m.G0 = aR + 160
	return aQ
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb == 0 {
		goto k
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fJ {
		goto k
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fK
	if fK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba + 21920
	hV = m.G12
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, ba+104287, b+96)
	a = m.M
	goto j
aH:
	aP = Z + 2
	goto e
aI:
	aP = Z + 3
	goto e
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + 1
aJ:
	f2 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[86])))
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cc == 0 {
		goto aK
	}
	f4 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, q, cb)
	a = m.M
	V = f4
aL:
	if V != 0 {
		goto aM
	}
	aU = 0
	j = aU
	h = b
	k = v
	l = aU
	n = aU
	o = 64
	p = aU
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if a7 == 0 {
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		goto s
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	if p == 0 {
		K = j
		L = h
		N = k
		O = l
		P = n
		Q = o
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fu {
		K = j
		L = h
		N = k
		O = l
		P = n
		Q = o
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fv
	if fv != 0 {
		K = j
		L = h
		N = k
		O = l
		P = n
		Q = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	K = j
	L = h
	N = k
	O = l
	P = n
	Q = o
b:
	fw = m.G1
	Fn2920(m, fw+51066, Q, fw+1339)
	a = m.M
	aK = K
	aL = 0
	Y = L
	aM = N
	aN = O
	aO = P
aN:
	if aN == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fz {
		goto u
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fA
	if fA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	if aK == 0 {
		goto v
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fB {
		goto v
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC
	if fC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fD {
		goto w
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fE
	if fE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	if a8 == 0 {
		goto x
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fF {
		goto x
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fG
	if fG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	if a9 == 0 {
		aQ = aL
		aR = Y
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fH {
		aQ = aL
		aR = Y
		goto l
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fI
	if fI != 0 {
		aQ = aL
		aR = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aQ = aL
	aR = Y
	goto l
S:
	b5 = (2 - l2) & 3
	if b5 == 0 {
		bj = l2
		goto aO
	}
	bh = l2
	bi = b + 144 + l2<<2
	b6 = b5
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fX == 0 {
		aP = bh
		goto e
	}
	b7 = bh + 1
	b8 = b6 + -1
	if b8 != 0 {
		bh = b7
		bi = bi + 4
		b6 = b8
		goto aP
	}
	bj = b7
aO:
	if uint32(l2+1) < 3 {
		goto m
	}
	Z = bj
	aa = b + 144 + bj<<2
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fY == 0 {
		aP = Z
		goto e
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fZ != 0 {
		goto aR
	}
	aP = Z + 1
	goto e
aE:
	fV = m.G1
	fW = Fn2966(m, l3, b0, b+128, b+144, l2, aS, fV+51423)
	a = m.M
	if fW < 0 {
		goto j
	}
	goto S
Q:
	if l2 != 2 {
		goto aG
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	goto m
R:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	fQ = m.G1
	fR = Fn2966(m, l3, b0, b+128, b+144, l2, aS, fQ+51423)
	a = m.M
	if fR < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto S
aF:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bd
	goto R
aR:
	f0 = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if f0 == 0 {
		goto aH
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if f1 == 0 {
		goto aI
	}
	b9 = Z + 4
	if b9 != 2 {
		Z = b9
		aa = aa + 16
		goto aQ
	}
	goto m
aK:
	f5 = m.Env.PyObject_GetAttr(m, q, cb)
	a = m.M
	V = f5
	goto aL
aM:
	cd = m.Env.PyObject_Size(m, V)
	a = m.M
	if cd != -1 {
		goto aW
	}
	fg = V
	fh = 64
aX:
	a6 = 0
	aB = a6
	aC = a6
	aD = fg
	aE = v
	aF = a6
	aG = a6
	aH = fh
n:
	bS = aB
	bT = aC
	aI = aD
	bU = aE
	bV = aF
	bW = aG
	bX = aH
	bY = 0
T:
	fi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	aJ = bT
	fk = bU
	fl = bV
	fm = bS
	fn = bW
	fo = bX
	fp = bY
aY:
	if aJ == 0 {
		goto y
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fq {
		goto y
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fr
	if fr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	j = fm
	h = b
	k = fk
	l = fl
	n = fn
	o = fo
	p = fp
	goto a
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if 1 <= cd {
		goto aZ
	}
	c = v
a0:
	bl = m.Env.PyObject_Size(m, c)
	a = m.M
	if bl != -1 {
		goto a1
	}
	aV = 0
	j = aV
	h = b
	k = c
	l = aV
	n = aV
	o = 68
	p = aV
	goto a
aZ:
	f6 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[86])))
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if ch == 0 {
		goto a2
	}
	f8 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, q, cg)
	a = m.M
	W = f8
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	ci = 0
	if W == ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	ga = m.G35
	ab = Fn2925(m, ga, b+132, -2147483647)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ab != 0 {
		goto a5
	}
a4:
	cl = 0
	K = ci
	L = b
	N = v
	O = cl
	P = cl
	Q = 65
	goto b
a2:
	f9 = m.Env.PyObject_GetAttr(m, q, cg)
	a = m.M
	W = f9
	goto a3
a5:
	bk = m.Env.PyNumber_Add(m, ab, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	if bk == 0 {
		fg = ab
		fh = 65
		goto aX
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cm {
		goto X
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn
	if cn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = bk
	goto a0
a1:
	cq = base.I32_div_s(bl, int32(4))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cr)+56))
	if bm == 0 {
		goto Z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if gb == 0 {
		goto Z
	}
	cs = 2
	aj = m.Env.PyLong_FromSsize_t(m, (cq-base.B2i32(bl < cq<<(uint(cs)%32)))<<(uint(cs)%32))
	a = m.M
	if aj == 0 {
		goto z
	}
	ct = m.G5
	ak = m.Env.PySlice_New(m, ct, aj, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto aa
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if ak == 0 {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	if d != 0 {
		goto a6
	}
	cz = 0
a7:
	cA = 0
	K = cz
	L = b
	N = c
	O = cA
	P = cA
	Q = 69
	goto b
a6:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = m.Env.PyObject_Size(m, d)
	a = m.M
	if cC != -1 {
		goto a8
	}
	K = cB
	L = b
	N = c
	O = d
	P = 0
	Q = 72
	goto b
z:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = cy
	goto a7
Z:
	gd = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	ge = m.G1
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+61493, b)
	a = m.M
	goto z
a8:
	cD = 0
	if cC < 1 {
		g = cD
		goto ac
	}
	cE = b + 132
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bn = gi
a9:
	X = *(*int32)(unsafe.Add(a, uint32(bn)))
	if X == 0 {
		goto ba
	}
	gj = m.G5
	if X != gj {
		goto bb
	}
ba:
	cF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cF != 0 {
		bn = cF
		goto a9
	}
	bo = 0
	ac = bo
	y = bo
	z = bo
bc:
	cI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[87])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[88])))
	gm = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gl, bq, gm)
	a = m.M
	if al == 0 {
		goto bd
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cJ {
		x = al
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ + 1
	x = al
ad:
	gr = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[89])))
	gs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cN == 0 {
		goto be
	}
	gt = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, x, cM)
	a = m.M
	A = gt
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if A == 0 {
		goto bg
	}
	if 1073741823 < aW {
		goto ae
	}
	cO = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	gv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gw = m.G21
	if gv == gw {
		goto bh
	}
	ad = 0
	am = A
	cT = -2147483647
	cU = cE
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	gx = Fn2925(m, am, cU, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gx
	if ad == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto af
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if an == 0 {
		goto d
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	if y == cZ {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto B
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if z == 0 {
		goto D
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c5
	if c5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	gy = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[90])))
	gz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if c7 == 0 {
		goto bj
	}
	gA = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, q, c6)
	a = m.M
	u = gA
bk:
	ef = 78
	if u != 0 {
		goto bl
	}
	eg = 0
	j = eg
	h = b
	k = c
	l = d
	n = an
	o = ef
	p = eg
	goto a
c:
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = ac
	if a4 == 0 {
		goto E
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fa {
		goto E
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fb
	if fb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
E:
	if y == 0 {
		goto F
	}
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fc {
		goto F
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fd
	if fd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if z == 0 {
		goto G
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto G
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a5 = 0
	if H != 0 {
		bS = a5
		bT = G
		aI = H
		bU = c
		bV = d
		bW = a5
		bX = I
		bY = J
		goto T
	}
	aJ = G
	fk = c
	fl = d
	fm = a5
	fn = a5
	fo = I
	fp = J
	goto aY
ag:
	G = 0
	H = r
	I = 75
	J = B
	goto c
ah:
	G = 0
	H = D
	I = 76
	J = s
	goto c
ac:
	ep = m.Env.PyObject_Size(m, c)
	a = m.M
	if ep == -1 {
		e8 = cD
		goto ai
	}
	a2 = m.Env.PyLong_FromSsize_t(m, ep&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	if a2 != 0 {
		goto bm
	}
	K = 0
	L = b
	N = c
	O = d
	P = g
	Q = 81
	goto b
bb:
	cG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cG + 1
bn:
	bp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cH + 1
bo:
	gk = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	ac = X
	y = bp
	z = gk
	goto bc
bj:
	ha = m.Env.PyObject_GetAttr(m, q, c6)
	a = m.M
	u = ha
	goto bk
d:
	B = *(*int32)(unsafe.Add(a, uint32(w)+88))
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	if B != 0 {
		goto bp
	}
	da = 0
	r = da
	f = da
H:
	dd = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[87])))
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[91])))
	gC = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bt, gC)
	a = m.M
	if ap == 0 {
		goto bq
	}
	de = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < de {
		C = ap
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = de + 1
	C = ap
aj:
	gG = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[92])))
	gH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if di == 0 {
		goto br
	}
	gI = m.T0[di].(func(*base.Module, int32, int32) int32)(m, C, dh)
	a = m.M
	i = gI
bs:
	if i != 0 {
		goto bt
	}
	G = C
	H = r
	I = 75
	J = B
	goto c
bd:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bu
	}
	gn = m.G16
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cK, gp)
	a = m.M
	if gq == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cL = Fn2922(m, bq)
	a = m.M
	if cL == 0 {
		goto d
	}
	x = cL
	goto ad
be:
	gu = m.Env.PyObject_GetAttr(m, x, cM)
	a = m.M
	A = gu
	goto bf
bg:
	if 1073741823 < aW {
		goto d
	}
	c8 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
bh:
	br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cP + 1
bv:
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cQ + 1
bw:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	ad = bs
	am = br
	cT = 2
	cU = b + 128
	goto bi
bp:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = db + 1
bx:
	ao = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ao == 0 {
		r = 0
		f = ae
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		r = ao
		f = ae
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc + 1
	r = ao
	f = ae
	goto H
bq:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto by
	}
	gD = m.G16
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, df, gE)
	a = m.M
	if gF == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dg = Fn2922(m, bt)
	a = m.M
	if dg == 0 {
		goto ag
	}
	C = dg
	goto aj
br:
	gJ = m.Env.PyObject_GetAttr(m, C, dh)
	a = m.M
	i = gJ
	goto bs
bt:
	dj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if f == i {
		aY = 1
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if -1 < gL {
		goto I
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gM&64 == 0 {
		goto I
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gN)+84))
	if -1 < dl {
		goto am
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if gO&64 == 0 {
		goto am
	}
	dm = 1
	if f == i {
		aq = dm
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bu == 0 {
		goto bz
	}
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if do < 1 {
		aq = dn
		goto f
	}
	bv = bu + 16
	dp = do
bA:
	gP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if gP == i {
		goto bB
	}
	dq = dp + -1
	if dq == 0 {
		aq = dn
		goto f
	}
	bv = bv + 4
	dp = dq
	goto bA
o:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if B == 0 {
		goto ao
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if gY == r {
		goto ao
	}
	gZ = m.Env.PyException_SetTraceback(m, B, r)
	a = m.M
ao:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = B
	if aZ == 0 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dC {
		goto J
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dD
	if dD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	if f == 0 {
		goto K
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dG {
		goto L
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dH
	if dH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dI
	if aY != 0 {
		goto bC
	}
	dJ = 0
	G = dJ
	H = dI
	I = 74
	J = dJ
	goto c
I:
	gX = m.Env.PyErr_GivenExceptionMatches(m, f, i)
	a = m.M
	aY = gX
	goto o
am:
	if dl&67108864 == 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 1 <= bx {
		goto bD
	}
	bD = 0
ap:
	aY = bD
	goto o
aq:
	aY = ds
	goto o
f:
	ds = aq
	goto aq
bz:
	bw = f
bE:
	if bw == 0 {
		goto bF
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if dr != i {
		bw = dr
		goto bE
	}
	aq = dm
	goto f
bB:
	ds = 1
	goto aq
bF:
	gQ = m.G18
	aq = base.B2i32(i == gQ)
	goto f
bD:
	by = i + 16
	dt = bx
bG:
	gR = *(*int32)(unsafe.Add(a, uint32(by)))
	if f == gR {
		goto bH
	}
	du = dt + -1
	if du != 0 {
		by = by + 4
		dt = du
		goto bG
	}
	bz = 0
bI:
	af = *(*int32)(unsafe.Add(a, uint32(i+16+bz<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+84))
	if -1 < gT {
		goto g
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if gU&64 == 0 {
		goto g
	}
	aX = 1
	if f == af {
		ar = aX
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bA == 0 {
		goto bJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if dv < 1 {
		goto g
	}
	bB = bA + 16
	dw = dv
bK:
	gV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if gV == af {
		ar = aX
		goto h
	}
	dx = dw + -1
	if dx == 0 {
		goto g
	}
	bB = bB + 4
	dw = dx
	goto bK
bH:
	bD = 1
	goto ap
h:
	bD = ar
	goto ap
bL:
	ar = 0
	goto h
g:
	dz = bz + 1
	if dz != bx {
		bz = dz
		goto bI
	}
	goto bL
bJ:
	bC = f
bM:
	if bC == 0 {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dy != af {
		bC = dy
		goto bM
	}
	ar = aX
	goto h
bN:
	gW = m.G18
	if af == gW {
		ar = aX
		goto h
	}
	goto g
bC:
	dK = m.G1
	Fn2920(m, dK+51066, 74, dK+1339)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(w)+88))
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dL
	if s != 0 {
		goto bO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+92))
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dN
	D = dL
	S = g0
p:
	if S == 0 {
		goto M
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto M
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dZ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[87])))
	bE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[93])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bE, g2)
	a = m.M
	if as == 0 {
		goto bP
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d0 {
		E = as
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d0 + 1
	E = as
ar:
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	g7 = m.G21
	if g6 == g7 {
		goto bQ
	}
	at = E
	ag = 0
	d7 = -2147483647
	d8 = cE
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g9
	au = Fn2925(m, at, d8, d7)
	a = m.M
	if ag == 0 {
		goto N
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto N
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	eb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eb {
		goto as
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ec
	if ec != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	a1 = 76
	av = 0
	if au == av {
		G = av
		H = D
		I = a1
		J = s
		goto c
	}
	Fn2975(m, au)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ed {
		G = av
		H = D
		I = a1
		J = s
		goto c
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ee
	if ee != 0 {
		G = av
		H = D
		I = a1
		J = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	G = av
	H = D
	I = a1
	J = s
	goto c
bO:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dO {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dO + 1
bS:
	R = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	if R == 0 {
		goto at
	}
	dP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dP + 1
at:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dQ + 1
bT:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dR + 1
bU:
	dS = *(*int32)(unsafe.Add(a, uint32(w)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = R
	dT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dT {
		goto au
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dU
	if dU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if R == 0 {
		D = t
		S = a0
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dV {
		D = t
		S = a0
		goto p
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dW
	if dW != 0 {
		D = t
		S = a0
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = t
	S = a0
	goto p
bP:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bV
	}
	g3 = m.G16
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, d1, g4)
	a = m.M
	if g5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d2 = Fn2922(m, bE)
	a = m.M
	if d2 == 0 {
		goto ah
	}
	E = d2
	goto ar
bQ:
	bF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
bW:
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4 + 1
bX:
	d5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	at = bF
	ag = bG
	d7 = 2
	d8 = b + 128
	goto bR
bl:
	eh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eh + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	ei = 0
	aw = m.Env.PyObject_VectorcallMethod(m, hc, b+128, int32(-2147483646), ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aw
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto O
	}
	bH = ej + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		el = bH
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto O
	}
	el = ek
bZ:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = em
	if em != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if aw == 0 {
		j = ei
		h = b
		k = c
		l = d
		n = an
		o = ef
		p = 0
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g = an
	goto ac
ai:
	j = 0
	h = b
	k = c
	l = d
	n = g
	o = 81
	p = e8
	goto a
bm:
	hd = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	he = m.G28
	if hd == he {
		e = a2
		goto b0
	}
	eq = 0
	hf = Fn2976(m, b+156)
	a = m.M
	if hf < eq {
		e8 = eq
		goto ai
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	e = hg
b0:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = er
	hh = m.G5
	hi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[96])))
	if e == hh {
		goto ax
	}
	hj = m.G5
	if ah == hj {
		goto ax
	}
	if e == ah {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ax != bI {
		goto b1
	}
	ay = int32(uint32(ax) >> 3)
b2:
	if ay == 0 {
		goto q
	}
	if ay == 1 {
		goto b3
	}
	ex = ay<<2 + 8
	bK = ay
	bL = e + ex
	bM = ah + ex
b4:
	hk = *(*int32)(unsafe.Add(a, uint32(bL)))
	hl = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = hk - hl
	if uint32(bK) < 2 {
		az = bN
		goto ay
	}
	ey = -4
	if bN == 0 {
		bK = bK + -1
		bL = bL + ey
		bM = bM + ey
		goto b4
	}
	az = bN
ay:
	if az == 0 {
		goto q
	}
	if ax&2 != 0 {
		goto b5
	}
	eA = az
b6:
	a3 = eA
P:
	eB = base.B2i32(0 < a3)
b7:
	if eB == 0 {
		goto q
	}
	ai = m.Env.PyNumber_Negative(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	if ai != 0 {
		goto b8
	}
	K = e
	L = b
	N = c
	O = d
	P = g
	Q = 83
	goto b
az:
	hQ = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hQ
	hR = m.G1
	hS = m.G12
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, hR+61493, b+32)
	a = m.M
	j = e
	h = b
	k = c
	l = d
	n = g
	o = 83
	p = 0
	goto a
i:
	e4 = 88
	e5 = 0
	e6 = m.Env.PyObject_Size(m, c)
	a = m.M
	if e6 == -1 {
		j = e
		h = b
		k = c
		l = d
		n = g
		o = e4
		p = e5
		goto a
	}
	e7 = m.Env.PyLong_FromSsize_t(m, e6)
	a = m.M
	if e7 != 0 {
		aK = e
		aL = e7
		Y = b
		aM = c
		aN = d
		aO = g
		goto aN
	}
	j = e
	h = b
	k = c
	l = d
	n = g
	o = e4
	p = e5
	goto a
aA:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	goto i
q:
	hD = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[86])))
	hE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if eU == 0 {
		goto b9
	}
	hF = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, q, eT)
	a = m.M
	F = hF
ca:
	if F != 0 {
		goto cb
	}
	j = e
	h = b
	k = c
	l = d
	n = g
	o = 85
	p = 0
	goto a
b3:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	az = hn - ho
	goto ay
ax:
	hm = m.Env.PyObject_RichCompare(m, e, ah, int32(4))
	a = m.M
	ez = Fn2977(m, hm)
	a = m.M
	if 0 <= ez {
		eB = ez
		goto b7
	}
	j = e
	h = b
	k = c
	l = d
	n = g
	o = 82
	p = er
	goto a
b1:
	es = 3
	bJ = ax & es
	et = bI & es
	if !(uint32(bJ) <= uint32(et)) {
		a3 = -1
		goto P
	}
	if !(uint32(et) <= uint32(bJ)) {
		a3 = 1
		goto P
	}
	eu = 3
	ev = int32(uint32(ax) >> (uint(eu) % 32))
	ew = (ev - int32(uint32(bI)>>(uint(eu)%32))) * (1 - bJ)
	if ew != 0 {
		a3 = ew
		goto P
	}
	ay = ev
	goto b2
b5:
	eA = 0 - az
	goto b6
b8:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eC)+56))
	if bO == 0 {
		goto az
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if hp == 0 {
		goto az
	}
	eD = 83
	bP = 0
	eE = m.G5
	aA = m.Env.PySlice_New(m, ai, eE, eE)
	a = m.M
	if aA == bP {
		j = e
		h = b
		k = c
		l = d
		n = g
		o = eD
		p = bP
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	T = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, aA)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	if T == 0 {
		j = e
		h = b
		k = c
		l = d
		n = g
		o = eD
		p = bP
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	hr = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[86])))
	hs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if eK == 0 {
		goto cc
	}
	ht = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, q, eJ)
	a = m.M
	U = ht
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	bQ = 0
	bR = 83
	if U == bQ {
		aB = e
		aC = bQ
		aD = T
		aE = c
		aF = d
		aG = g
		aH = bR
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+56))
	if eM == 0 {
		goto ce
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if eN != 0 {
		goto cf
	}
ce:
	hv = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hv
	hw = m.G1
	hx = m.G12
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+7554, b+48)
	a = m.M
	aB = e
	aC = bQ
	aD = T
	aE = c
	aF = d
	aG = g
	aH = bR
	goto n
cc:
	hu = m.Env.PyObject_GetAttr(m, q, eJ)
	a = m.M
	U = hu
	goto cd
cf:
	eO = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[97])))
	hC = m.T0[eN].(func(*base.Module, int32, int32, int32) int32)(m, U, hB, T)
	a = m.M
	if !(eO <= hC) {
		bS = e
		bT = 0
		aI = T
		bU = c
		bV = d
		bW = g
		bX = bR
		bY = eO
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eP {
		goto aD
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eQ
	if eQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS == 0 {
		e3 = T
		goto aA
	}
	goto i
b9:
	hG = m.Env.PyObject_GetAttr(m, q, eT)
	a = m.M
	F = hG
	goto ca
cb:
	hH = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[98])))
	eW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eX == 0 {
		goto cg
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if eY != 0 {
		goto ch
	}
cg:
	hI = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hI
	hJ = m.G1
	hK = m.G12
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if eV != 0 {
		goto ci
	}
	eZ = 38009
cj:
	hM = m.Env.PyErr_Format(m, hL, hJ+eZ, b+16)
	a = m.M
	aB = e
	aC = 0
	aD = F
	aE = c
	aF = d
	aG = g
	aH = 85
	goto n
ch:
	e0 = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[97])))
	hP = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, F, hO, eV)
	a = m.M
	if e0 <= hP {
		goto ck
	}
	aB = e
	aC = e0
	aD = F
	aE = c
	aF = d
	aG = g
	aH = 85
	goto n
ci:
	eZ = 7554
	goto cj
ck:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto i
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto i
	}
	e3 = F
	goto aA
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eM, b, Z, eN, G, aI, aJ, ba, aK, bb, aL, bc, aM, bd, eO, eP int32
	var be, eQ, bf, eR, bg, aa, bh, ab, bi, ac, bj, ad, bk, ae, bl, af int32
	var bm, ag, eS, aN, eT, aO, ah, bn, bo, ai, bp, aP, aQ, aR, bq, aS int32
	var br, eU, bs, eV, bt, bu, aj, bv, bw, ak, bx, al, by, J, eW, bz int32
	var bA, eX, eY, eZ, l, q, K, L, d, bB, v, e0, e1, e2, c, bC int32
	var bD, bE, am, aT, e3, e4, e5, bF, bG, e6, e7, j, bH, bI, bJ, bK int32
	var bL, e8, e9, an, bM, aU, bN, bO, bP, bQ, bR, bS, fa, aV, fb, N int32
	var bT, bU, fc, fd, fe, bV, r, ff, bW, fg, bX, fh, fi, bY, bZ, b0 int32
	var b1, b2, b3, b4, fj, b5, fk, fl, b6, b7, b8, b9, ca, fm, cb, fn int32
	var fo, cc, fp, cd, ce, s, fq, cf, fr, cg, fs, ft, ch, aW, ci, cj int32
	var ck, fu, aX, fv, O, cl, cm, fw, fx, fy, cn, w, co, cp, cq, fz int32
	var fA, cr, fB, aY, fC, cs, fD, fE, fF, fG, H, P, ct, fH, fI, Q int32
	var cu, cv, cw, cx, cy, fJ, cz, fK, cA, fL, fM, cB, cC, cD, cE, fN int32
	var cF, fO, fP, cG, fQ, cH, fR, cI, fS, fT, cJ, cK, cL, cM, fU, cN int32
	var fV, fW, cO, fX, cP, fY, cQ, fZ, f0, cR, cS, cT, cU, f1, cV, f2 int32
	var f3, cW, x, f4, cX, f5, cY, f6, f7, cZ, aZ, c0, c1, f8, f9, c2 int32
	var c3, ga, gb, ao, c4, c5, c6, c7, g, c8, c9, y, da, gc, gd, I int32
	var db, dc, dd, de, df, o, ge, gf, k, a0, dg, p, gg, gh, i, a1 int32
	var gi, dh, di, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, ap, gv int32
	var aq, a2, dj, n, dk, gw, gx, dl, gy, gz, R, dm, dn, do, dp, gA int32
	var gB, a3, a4, dq, dr, ds, dt, S, du, a5, dv, T, dw, dx, dy, dz int32
	var dA, dB, dC, dD, gC, gD, dE, gE, gF, dF, U, gG, gH, t, gI, gJ int32
	var a6, a7, dG, dH, dI, dJ, a8, dK, V, dL, gK, gL, W, dM, dN, dO int32
	var dP, dQ, gM, gN, z, gO, dR, gP, dS, gQ, gR, dT, dU, dV, gS, dW int32
	var gT, dX, gU, gV, gW, gX, dY, gY, dZ, gZ, d0, g0, g1, g2, g3, d1 int32
	var d2, d3, d4, d5, d6, A, B, C, d7, d8, d9, ea, eb, ec, ed, ee int32
	var h, u, D, E, F, ef, eg, ar, as, at, eh, ei, e, f, ej, au int32
	var X, ek, el, av, em, en, aw, eo, ep, ax, eq, er, ay, es, et, az int32
	var eu, ev, aA, ew, ex, ey, aB, g4, g5, g6, aC, ez, eA, aD, eB, eC int32
	var aE, eD, eE, aF, eF, eG, aG, eH, eI, aH, eJ, eK, eL, Y int32
	var a9, g7, g8, g9 int64
	_, _, _ = eW, eZ, g6
	eM = m.G0
	b = eM - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	Z = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eN
	g7 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g9
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto g
	}
	if aI == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	eW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bz = J + 5130
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 2 {
		goto ap
	}
	bA = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	eX = m.G12
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, J+104287, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aD == 0 {
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eB {
		goto h
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eC
	if eC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eD {
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eE
	if eE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 0 {
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eF {
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eG
	if eG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG == 0 {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eH {
		goto k
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eI
	if eI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
l:
	eL = m.G1
	Fn3081(m, eL+75952, 1074, eL+843)
	a = m.M
	Y = 0
e:
	m.G0 = b + 128
	return Y
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aC == 0 {
		goto d
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ez {
		goto d
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eA
	if eA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21920
	g4 = m.G12
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, aB+104287, b+32)
	a = m.M
	goto g
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
ar:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto as
	}
	e0 = m.G1
	e1 = m.G6
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.Env.PyErr_SetString(m, e2, e0+43478)
	a = m.M
	e = d
	f = 1084
a:
	ej = m.G1
	Fn3081(m, ej+75952, f, ej+843)
	a = m.M
	au = e
	X = 0
at:
	ek = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ek {
		goto E
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = el
	if el != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av == 0 {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < em {
		goto m
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = en
	if en != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw == 0 {
		goto n
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eo {
		goto n
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ep
	if ep != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ax == 0 {
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eq {
		goto o
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = er
	if er != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if az == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aA == 0 {
		Y = X
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ew {
		Y = X
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ex
	if ex != 0 {
		Y = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	Y = X
	goto e
y:
	aO = 0
	switch l2 + -2 {
	case 0:
		aP = aO
		aQ = aO
		goto F
	case 1:
		bo = aO
		goto G
	case 2:
		goto au
	default:
		goto am
	}
z:
	eO = m.G1
	eP = Fn3189(m, l3, l1+l2<<2, b+64, b+96, l2, aI, eO+80351)
	a = m.M
	if eP < 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be != 0 {
		aa = be
		goto av
	}
	eQ = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < bf {
		goto aw
	}
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(eR))) = bf + 1
aw:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	aa = bg
av:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh != 0 {
		ac = bh
		goto ax
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	ac = ab
ax:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj != 0 {
		ae = bj
		goto az
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bk + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = ad
az:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bl != 0 {
		ag = bl
		goto aB
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ag = af
aB:
	if 1 < uint32(l2) {
		l = ac
		q = aa
		K = ae
		L = ag
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if eS == 0 {
		ey = l2
		goto D
	}
	aN = l2 + 1
	if aN == 2 {
		l = ac
		q = aa
		K = ae
		L = ag
		goto f
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+96+aN<<2)))
	if eT == 0 {
		ey = aN
		goto D
	}
	l = ac
	q = aa
	K = ae
	L = ag
	goto f
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bd + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	goto z
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bc + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bb + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	goto B
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ba + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	goto C
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	if aQ != 0 {
		bu = aQ
		goto aJ
	}
	eU = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < bs {
		goto aK
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = bs + 1
aK:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = bt
aJ:
	if aP != 0 {
		bw = aP
		goto aL
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	bw = aj
aL:
	ak = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(G)+16))
	by = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = by + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	l = bw
	q = bu
	K = ak
	L = al
	goto f
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	aP = bo
	aQ = ai
	goto F
au:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	bo = ah
	goto G
an:
	bz = J + 5883
	goto ao
ap:
	bA = 2
	goto aq
as:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bC + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bD = b + 68
	bE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[103])))
	aT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[104])))
	if aT != e3 {
		goto aS
	}
	bF = 24
aT:
	bG = *(*int32)(unsafe.Add(a, uint32(am+bF)))
	if bG == 0 {
		goto H
	}
	e6 = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, am, bD, -2147483646, 0)
	a = m.M
	j = e6
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bJ = 1084
	if j == 0 {
		e = d
		f = bJ
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bK + 1
aV:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = m.Env.PyObject_VectorcallMethod(m, e9, b+64, int32(-2147483647), bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto r
	}
	aU = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		bO = aU
		goto aW
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN
aW:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if an == 0 {
		e = d
		f = bJ
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	bS = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[106])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[107])))
	fb = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, fa, aV, fb)
	a = m.M
	if N == 0 {
		goto aX
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		r = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bT + 1
	r = N
K:
	ff = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[108])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fg)+76))
	if bX == 0 {
		goto aY
	}
	fh = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, r)
	a = m.M
	bY = fh
aZ:
	bZ = 0
	if bZ <= bY {
		goto a0
	}
	u = r
	D = d
	E = 1085
	F = bZ
c:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ef {
		goto L
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eg
	if eg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if F == 0 {
		e = D
		f = E
		goto a
	}
	ar = D
	as = E
	at = F
a1:
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eh {
		e = ar
		f = as
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ei
	if ei != 0 {
		e = ar
		f = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = ar
	f = as
	goto a
H:
	e7 = m.Env.PyObject_VectorcallDict(m, am, bD, int32(-2147483646), int32(0))
	a = m.M
	j = e7
	goto aU
aS:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+85)))
	if e4&8 == 0 {
		goto H
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	bF = e5
	goto aT
aX:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto M
	}
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bU, fd)
	a = m.M
	if fe != 0 {
		goto a2
	}
	e = d
	f = 1085
	goto a
M:
	bV = Fn3084(m, aV)
	a = m.M
	if bV != 0 {
		r = bV
		goto K
	}
	e = d
	f = 1085
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aY:
	fi = m.Env.PyObject_SetAttr(m, c, bW, r)
	a = m.M
	bY = fi
	goto aZ
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[109])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[110])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if b5 == 0 {
		goto a3
	}
	fk = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, c, b4, b3)
	a = m.M
	b6 = fk
a4:
	b7 = 1086
	if b6 < 0 {
		e = d
		f = b7
		goto a
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109])))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[111])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fm)+76))
	if cb == 0 {
		goto a5
	}
	fn = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, c, ca, b9)
	a = m.M
	cc = fn
a6:
	if cc < 0 {
		e = d
		f = b7
		goto a
	}
	fp = m.G5
	if q != fp {
		goto a7
	}
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd != 0 {
		s = cd
		goto s
	}
	e = d
	f = 1088
	goto a
a3:
	fl = m.Env.PyObject_SetAttr(m, c, b4, b3)
	a = m.M
	b6 = fl
	goto a4
a5:
	fo = m.Env.PyObject_SetAttr(m, c, ca, b9)
	a = m.M
	cc = fo
	goto a6
s:
	fq = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[112])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fr)+76))
	if cg == 0 {
		goto a8
	}
	fs = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, c, cf, s)
	a = m.M
	ch = fs
a9:
	aW = 0
	if aW <= ch {
		goto ba
	}
	u = s
	D = d
	E = 1088
	F = aW
	goto c
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ce {
		s = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ce + 1
	s = q
	goto s
a8:
	ft = m.Env.PyObject_SetAttr(m, c, cf, s)
	a = m.M
	ch = ft
	goto a9
ba:
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ci {
		goto O
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cj
	if cj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	ck = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[106])))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[113])))
	fv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aX, fv)
	a = m.M
	if O == 0 {
		goto bb
	}
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cl {
		w = O
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cl + 1
	w = O
P:
	co = m.Env.PyObject_IsInstance(m, l, w)
	a = m.M
	if co != -1 {
		goto bc
	}
	u = w
	D = d
	E = 1090
	F = aW
	goto c
bb:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto Q
	}
	fw = m.G16
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, cm, fx)
	a = m.M
	if fy != 0 {
		goto bd
	}
	e = d
	f = 1090
	goto a
Q:
	cn = Fn3084(m, aX)
	a = m.M
	if cn != 0 {
		w = cn
		goto P
	}
	e = d
	f = 1090
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto R
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	if co == 0 {
		goto S
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[114])))
	cr = Fn3276(m, l, fA)
	a = m.M
	if 0 <= cr {
		goto be
	}
	e = d
	f = 1090
	goto a
bf:
	fJ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[115])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fK)+76))
	if cA == 0 {
		goto bg
	}
	fL = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, l)
	a = m.M
	cB = fL
bh:
	if 0 <= cB {
		goto bi
	}
	e = d
	f = 1092
	goto a
S:
	fB = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[116])))
	fC = m.G5
	if aY == fC {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	fE = m.G27
	if cs == fE {
		goto T
	}
	if fD&268435456 == 0 {
		goto T
	}
bj:
	fF = m.Env.PyNumber_Remainder(m, aY, l)
	a = m.M
	H = fF
bk:
	P = 1091
	if H == 0 {
		e = d
		f = P
		goto a
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fH = m.G22
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	Q = Fn3071(m, fI, b+68, -2147483647, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if Q == 0 {
		e = d
		f = P
		goto a
	}
	cw = 0
	Fn3118(m, Q, cw, cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cx {
		e = d
		f = P
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cy
	if cy != 0 {
		e = d
		f = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = d
	f = P
	goto a
be:
	if cr == 0 {
		goto bf
	}
	goto S
T:
	fG = m.Env.PyUnicode_Format(m, aY, l)
	a = m.M
	H = fG
	goto bk
bg:
	fM = m.Env.PyObject_SetAttr(m, c, cz, l)
	a = m.M
	cB = fM
	goto bh
bi:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[109])))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[117])))
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fN)+76))
	if cF == 0 {
		goto bl
	}
	fO = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, cD)
	a = m.M
	cG = fO
bm:
	if 0 <= cG {
		goto bn
	}
	e = d
	f = 1093
	goto a
bl:
	fP = m.Env.PyObject_SetAttr(m, c, cE, cD)
	a = m.M
	cG = fP
	goto bm
bn:
	fQ = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[118])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fR)+76))
	if cI == 0 {
		goto bo
	}
	fS = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, c, cH, K)
	a = m.M
	cJ = fS
bp:
	if 0 <= cJ {
		goto bq
	}
	e = d
	f = 1095
	goto a
bo:
	fT = m.Env.PyObject_SetAttr(m, c, cH, K)
	a = m.M
	cJ = fT
	goto bp
bq:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[109])))
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[119])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fU)+76))
	if cN == 0 {
		goto br
	}
	fV = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, c, cM, cL)
	a = m.M
	cO = fV
bs:
	if 0 <= cO {
		goto bt
	}
	e = d
	f = 1096
	goto a
br:
	fW = m.Env.PyObject_SetAttr(m, c, cM, cL)
	a = m.M
	cO = fW
	goto bs
bt:
	fX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[120])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fY)+76))
	if cQ == 0 {
		goto bu
	}
	fZ = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, c, cP, L)
	a = m.M
	cR = fZ
bv:
	if 0 <= cR {
		goto bw
	}
	e = d
	f = 1098
	goto a
bu:
	f0 = m.Env.PyObject_SetAttr(m, c, cP, L)
	a = m.M
	cR = f0
	goto bv
bw:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[109])))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[121])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(f1)+76))
	if cV == 0 {
		goto bx
	}
	f2 = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, c, cU, cT)
	a = m.M
	cW = f2
by:
	if 0 <= cW {
		goto bz
	}
	e = d
	f = 1099
	goto a
bx:
	f3 = m.Env.PyObject_SetAttr(m, c, cU, cT)
	a = m.M
	cW = f3
	goto by
bz:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		e = d
		f = 1102
		goto a
	}
	f4 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[122])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(f5)+76))
	if cY == 0 {
		goto bA
	}
	f6 = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, c, cX, x)
	a = m.M
	cZ = f6
bB:
	aZ = 0
	if aZ <= cZ {
		goto bC
	}
	u = x
	D = d
	E = 1102
	F = aZ
	goto c
bA:
	f7 = m.Env.PyObject_SetAttr(m, c, cX, x)
	a = m.M
	cZ = f7
	goto bB
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+87)))
	if f9&16 != 0 {
		goto bD
	}
	g = d
t:
	c8 = 1107
	c9 = m.Env.PyObject_Size(m, g)
	a = m.M
	if c9 == -1 {
		h = c8
		goto b
	}
	y = m.Env.PyLong_FromSsize_t(m, c9)
	a = m.M
	if y == 0 {
		h = c8
		goto b
	}
	da = 1107
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[123])))
	I = Fn3063(m, gd)
	a = m.M
	if I != 0 {
		goto bE
	}
	u = y
	D = g
	E = da
	F = aZ
	goto c
bD:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 + 1
bF:
	c3 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, gb, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		goto W
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c5
	if c5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if ao == 0 {
		e = d
		f = 1106
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		g = ao
		goto t
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		g = ao
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ao
	goto t
b:
	e = g
	f = h
	goto a
bE:
	db = Fn3305(m, y, I)
	a = m.M
	if !(0 <= db) {
		u = y
		D = g
		E = da
		F = I
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto X
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if db == 0 {
		goto bG
	}
	o = 1108
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[126])))
	k = Fn3063(m, gf)
	a = m.M
	if k == 0 {
		h = o
		goto b
	}
	a0 = 0
	dg = m.Env.PyObject_Size(m, g)
	a = m.M
	if dg == -1 {
		goto Z
	}
	p = Fn3306(m, dg)
	a = m.M
	if p == 0 {
		goto Z
	}
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[123])))
	i = Fn3063(m, gh)
	a = m.M
	if i != 0 {
		goto bH
	}
	A = 0
	B = p
	C = a0
u:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	if A == 0 {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		goto v
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eb {
		goto w
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ec
	if ec != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if C == 0 {
		h = o
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		h = o
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h = o
	goto b
Z:
	d6 = 0
	A = d6
	B = d6
	C = a0
	goto u
bG:
	dD = 1109
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[127])))
	dE = m.Env.PySequence_Contains(m, g, gD)
	a = m.M
	if dE < 0 {
		h = dD
		goto b
	}
	if dE == 1 {
		goto bI
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[128])))
	dF = m.Env.PySequence_Contains(m, g, gF)
	a = m.M
	if dF < 0 {
		h = dD
		goto b
	}
	if dF != 1 {
		goto bJ
	}
bI:
	U = 1110
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[126])))
	t = Fn3063(m, gH)
	a = m.M
	if t == 0 {
		h = U
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gJ = m.G21
	if gI == gJ {
		goto bK
	}
	a8 = 0
	dK = b + 68
	V = t
	dL = -2147483647
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	W = Fn3071(m, V, dK, dL, 0)
	a = m.M
	Fn3049(m, a8)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto ab
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ab:
	if W == 0 {
		h = U
		goto b
	}
	dO = 0
	Fn3118(m, W, dO, dO)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dP {
		h = U
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dQ
	if dQ != 0 {
		h = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = g
	f = U
	goto a
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gi = m.G27
	if a1 != gi {
		goto bM
	}
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if dh <= 1073741823 {
		goto bN
	}
	n = i
x:
	dk = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	dl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	gz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = Fn3230(m, b+64, 4, gy+gz+36, dl<<25>>31+int32(uint32(dl)>>2)&7)
	a = m.M
	if R != 0 {
		goto bO
	}
	A = 0
	B = p
	C = n
	goto u
ac:
	if 1073741823 < a2 {
		n = aq
		goto x
	}
	dj = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		n = aq
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = aq
	goto x
bM:
	gj = m.G28
	if a1 != gj {
		goto bP
	}
	gk = m.G28
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+44))
	gm = m.T0[gl].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ap = gm
ad:
	if ap == 0 {
		A = i
		B = p
		C = a0
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = ap
	a2 = gv
	goto ac
bN:
	di = dh + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	aq = i
	a2 = di
	goto ac
bP:
	gn = m.G29
	if a1 == gn {
		gp = m.G29
		gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
		gr = m.T0[gq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ap = gr
		goto ad
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[132])))
	gu = m.Env.PyObject_Format(m, i, gt)
	a = m.M
	ap = gu
	goto ad
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto ae
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	gA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gB = m.G21
	if gA == gB {
		goto bQ
	}
	S = k
	du = b + 124
	a5 = 0
	dv = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	T = Fn3071(m, S, du, dv, 0)
	a = m.M
	Fn3049(m, a5)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dw {
		goto ag
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dx
	if dx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dy {
		goto ah
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dz
	if dz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if T == 0 {
		h = o
		goto b
	}
	dA = 0
	Fn3118(m, T, dA, dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		h = o
		goto b
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		h = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = g
	f = o
	goto a
bQ:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dq {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dq + 1
bS:
	dr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dr {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dr + 1
bT:
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ai:
	S = a3
	du = b + 120
	a5 = a4
	dv = 2
	goto bR
bJ:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[133])))
	z = m.Env.PyNumber_Add(m, gN, g)
	a = m.M
	if z != 0 {
		goto bU
	}
	e = g
	f = 1111
	goto a
bK:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dG {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dG + 1
bV:
	dH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dH {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dH + 1
bW:
	dI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dI {
		goto aj
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dJ
	if dJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	a8 = a7
	dK = b + 64
	V = a6
	dL = 2
	goto bL
bU:
	gO = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[134])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if dS == 0 {
		goto bX
	}
	gQ = m.T0[dS].(func(*base.Module, int32, int32, int32) int32)(m, c, dR, z)
	a = m.M
	dT = gQ
bY:
	if 0 <= dT {
		goto bZ
	}
	ar = g
	as = 1111
	at = z
	goto a1
bX:
	gR = m.Env.PyObject_SetAttr(m, c, dR, z)
	a = m.M
	dT = gR
	goto bY
bZ:
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dU {
		goto ak
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dV
	if dV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	gS = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[135])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gT)+76))
	if dX == 0 {
		goto b0
	}
	gU = m.G5
	gV = m.T0[dX].(func(*base.Module, int32, int32, int32) int32)(m, c, dW, gU)
	a = m.M
	dY = gV
b1:
	if 0 <= dY {
		goto b2
	}
	e = g
	f = 1112
	goto a
b0:
	gW = m.G5
	gX = m.Env.PyObject_SetAttr(m, c, dW, gW)
	a = m.M
	dY = gX
	goto b1
b2:
	gY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[136])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gZ)+76))
	if d0 == 0 {
		goto b3
	}
	g0 = m.G5
	g1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, c, dZ, g0)
	a = m.M
	d1 = g1
b4:
	if 0 <= d1 {
		goto b5
	}
	e = g
	f = 1113
	goto a
b3:
	g2 = m.G5
	g3 = m.Env.PyObject_SetAttr(m, c, dZ, g2)
	a = m.M
	d1 = g3
	goto b4
b5:
	d2 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < d3 {
		d5 = d2
		goto b6
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 + 1
	d5 = d4
b6:
	au = g
	X = d5
	goto at
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, eX, b, d, eY, eZ, bq, e0, e1, e2, ay, br, e3, e4, bs, e5 int32
	var e6, e7, f, bt, e8, U, e9, fa, az, fb, fc, fd, fe, s, ff, fg int32
	var fh, fi, fj, aA, bu, bv, bw, bx, fk, V, fl, fm, aB, fn, fo, fp int32
	var t, fq, fr, fs, ft, fu, aC, by, bz, bA, fv, W, bB, bC, bD, bE int32
	var aD, bF, fw, fx, bG, fy, fz, fA, e, fB, X, fC, fD, aE, fE, fF int32
	var fG, fH, bH, u, fI, fJ, fK, fL, fM, aF, bI, bJ, bK, bL, fN, Y int32
	var fO, fP, aG, fQ, fR, fS, bM, v, fT, fU, fV, fW, fX, aH, bN, bO int32
	var bP, fY, Z, bQ, bR, L, bS, fZ, f0, f1, f2, f3, aa, bT, bU, bV int32
	var bW, bX, bY, aI, bZ, b0, au, b1, b2, b3, b4, b5, f4, aJ, f5, ab int32
	var b6, b7, f6, f7, f8, b8, w, f9, ga, aK, aL, b9, ca, cb, cc, E int32
	var N, cd, ce, gb, gc, F, cf, ac, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, gd, cp, ge, cq, gf, gg, p, gh, gi, gj, gk, cr, cs, ct, cu int32
	var cv, cw, gl, aM, gm, ad, cx, cy, gn, gp, gq, cz, q, cA, av, cB int32
	var gr, gs, gt, aN, cC, gu, gv, gw, gx, cD, aO, gy, cE, gz, gA, G int32
	var cF, cG, cH, cI, cJ, gB, cK, aP, gC, cL, gD, gE, j, cM, gF, gG int32
	var cN, gH, gI, cO, cP, cQ, gJ, cR, aQ, gK, cS, gL, cT, cU, gM, cV int32
	var aR, gN, cW, gO, gP, aS, gQ, aT, aU, ae, cX, gR, cY, gS, gT, H int32
	var cZ, gU, gV, c0, c1, c2, c3, aV, c4, c5, gW, gX, B, gY, gZ, aW int32
	var aX, c6, c7, c8, c9, O, aw, da, db, g0, dc, g1, I, dd, af, de int32
	var df, dg, dh, di, dj, dk, aY, aZ, a0, g, h, i, dl, dm, dn, g2 int32
	var C, g3, g4, a1, a2, do, dp, dq, dr, a3, ds, ag, dt, g5, g6, g7 int32
	var ah, du, dv, dw, dx, dy, dz, a4, dA, dB, dC, dD, dE, g8, P, Q int32
	var ai, aj, dF, dG, x, g9, ha, a5, a6, dH, dI, dJ, dK, J, R, dL int32
	var dM, a7, hb, hc, K, dN, D, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var ak, al, am, an, dX, dY, dZ, d0, d1, d2, hd, he, a8, a9, d3, d4 int32
	var d5, d6, ba, ao, d7, d8, hf, hg, hh, ap, d9, ea, eb, ec, ed, ee int32
	var bb, ef, eg, eh, ei, hi, c, hj, aq, bc, hk, k, hl, l, hm, hn int32
	var ho, hp, ej, hq, ek, bd, el, be, bf, em, en, bg, eo, hr, ar, ep int32
	var bh, bi, eq, hs, er, bj, S, ht, hu, hv, ax, bk, es, bl, et, hw int32
	var eu, bm, ev, hx, ew, as, bn, hy, bo, hz, n, ex, ey, hA, ez, o int32
	var eA, r, eB, eC, eD, eE, at, eF, eG, eH, eI, y, z, A, eJ, eK int32
	var eL, eM, eN, eO, eP, hB, hC, T, eQ, eR, hD, hE, eS, eT, eU, eV int32
	var hF, eW int32
	bp = 0
	eX = m.G0
	b = eX - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eY {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	default:
		eW = bp
	}
aL:
	m.G0 = b + 48
	return eW
k:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eW = hF
	goto aL
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7578(m, l0)
	a = m.M
	goto k
a:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if hj == 0 {
		goto d
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if bc != 0 {
		goto aM
	}
	k = 0
aN:
	hl = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(hl)))
	if k == l {
		n = bc
		goto aO
	}
	hm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < hn {
		goto x
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ho&64 == 0 {
		goto x
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(hp)+84))
	if -1 < ej {
		goto I
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if hq&64 == 0 {
		goto I
	}
	ek = 1
	if k == l {
		ar = ek
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bd == 0 {
		goto aP
	}
	el = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if 1 <= el {
		goto aQ
	}
	ep = 0
aR:
	bo = ep
J:
	if bo == 0 {
		goto e
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	n = hz
aO:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+88)) = ex
	if n != 0 {
		goto aS
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	hA = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	y = hA
	z = ez
	A = ex
g:
	if y == 0 {
		goto y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if A == 0 {
		goto z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eL {
		goto z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eM
	if eM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	if z == 0 {
		goto A
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eN {
		goto A
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eO
	if eO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eP + 39615
	hB = m.G6
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	T = m.Env.PyObject_CallFunction(m, hC, eP+21920, b)
	a = m.M
	if T != 0 {
		goto aT
	}
	if n == 0 {
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		goto e
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR == 0 {
		eU = n
		goto K
	}
e:
	eV = m.G1
	Fn7569(m, eV+93909, c, eV+956)
	a = m.M
	goto d
aU:
	Fn7588(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
l:
	eh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ei {
		goto d
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = ei + 1
	goto d
aV:
	hd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	he = m.G21
	if hd == he {
		goto aW
	}
	ba = 0
	ao = D
	d7 = b + 16 | 4
	d8 = -2147483645
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	hf = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hg
	ap = Fn7595(m, ao, d7, d8)
	a = m.M
	Fn7557(m, ba)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	eb = 14
	if ap == 0 {
		c = eb
		goto a
	}
	ec = Fn7666(m, l0, ap, b+44)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ed {
		goto M
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ee
	if ee != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if ec == 1 {
		goto aU
	}
	if ec != 0 {
		c = eb
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ef = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ef {
		goto l
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eg
	if eg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto l
N:
	if ak == 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	if an == 0 {
		c = am
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d1 {
		c = am
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d2
	if d2 != 0 {
		c = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	c = am
	goto a
D:
	g9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ha = m.G21
	if g9 == ha {
		goto aY
	}
	J = 0
	R = x
	dL = b + 20
	dM = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	a7 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hc
	K = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[139])))
	if K == 0 {
		dV = J
		dW = R
		goto a0
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dN + 1
a1:
	D = m.Env.PyObject_Vectorcall(m, R, dL, dM, K)
	a = m.M
	if J == 0 {
		goto E
	}
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto E
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dQ {
		goto O
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dR
	if dR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	dS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dS {
		goto P
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dT
	if dT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	if D != 0 {
		goto aV
	}
	dU = 0
	dV = dU
	dW = dU
a0:
	ak = dV
	al = 0
	am = 14
	an = dW
	goto N
F:
	dF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dF {
		c = aj
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dG
	if dG != 0 {
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	c = aj
	goto a
h:
	if P == 0 {
		c = Q
		goto a
	}
	ai = P
	aj = Q
	goto F
c:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < dE {
		goto d
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = dE + 1
	goto d
Q:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	dn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dn {
		C = af
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dn + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = g2
a3:
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g4 = m.G21
	if g3 == g4 {
		goto a4
	}
	a3 = 0
	ds = b + 16 | 4
	ag = C
	dt = -2147483645
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g6
	ah = Fn7595(m, ag, ds, dt)
	a = m.M
	Fn7557(m, a3)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < du {
		goto R
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	dw = 20
	if ah == 0 {
		c = dw
		goto a
	}
	dx = Fn7666(m, l0, ah, b+44)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dy {
		goto S
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	if dx == 1 {
		goto a6
	}
	if dx != 0 {
		c = dw
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dA {
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dB
	if dB == 0 {
		dC = a4
		goto Q
	}
	goto c
b:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		P = g
		Q = i
		goto h
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		P = g
		Q = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	P = g
	Q = i
	goto h
m:
	b5 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[140])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[141])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aJ, f5)
	a = m.M
	if ab == 0 {
		goto a7
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		w = ab
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6 + 1
	w = ab
T:
	f9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ga = m.G21
	if f9 == ga {
		goto a8
	}
	E = 0
	N = w
	cd = b + 20
	ce = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	gb = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	gc = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[142])))
	if F == 0 {
		cn = E
		co = N
		goto ba
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cf + 1
bb:
	ac = m.Env.PyObject_Vectorcall(m, N, cd, ce, F)
	a = m.M
	if E == 0 {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	if ac != 0 {
		goto bc
	}
	cm = 0
	cn = cm
	co = cm
ba:
	ak = cn
	al = co
	am = 12
	an = 0
	goto N
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto m
W:
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bS + 1
bd:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f0
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	aa = m.Env.PyObject_VectorcallMethod(m, f3, b+16, int32(-2147483644), int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	bV = 22
	if aa == 0 {
		c = bV
		goto a
	}
	bW = Fn7666(m, l0, aa, b+44)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto Y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	if bW == 1 {
		goto be
	}
	if bW != 0 {
		c = bV
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bZ {
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = b0
	if b0 != 0 {
		goto c
	}
	dC = aI
	goto Q
o:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fw = m.G11
	fx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[144])))
	if bF == fw {
		goto bf
	}
	fy = m.G33
	if bF != fy {
		goto bg
	}
bf:
	fz = Fn7665(m, aD, bG)
	a = m.M
	e = fz
bh:
	if e == 0 {
		c = bt
		goto a
	}
	fB = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[145])))
	fC = m.G5
	if X != fC {
		goto bi
	}
	fD = m.G5
	if e != fD {
		goto p
	}
	goto n
q:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto o
Z:
	g = 0
	h = f
	i = 11
	goto b
aa:
	if bx != 0 {
		goto q
	}
	fk = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[146])))
	fl = m.G5
	if V != fl {
		goto bj
	}
	fm = m.G5
	if f != fm {
		goto r
	}
	W = 1
s:
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	if W == 0 {
		goto W
	}
	goto o
t:
	s = m.Env.PyObject_RichCompare(m, f, U, int32(2))
	a = m.M
	if s == 0 {
		goto Z
	}
	ff = m.G9
	if s == ff {
		goto ac
	}
	fg = m.G10
	if s == fg {
		goto ac
	}
	fh = m.G5
	if s != fh {
		goto bk
	}
ac:
	fi = m.G9
	aA = base.B2i32(s == fi)
bl:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto ad
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	bw = 0
	if bw <= aA {
		bx = aA
		goto aa
	}
	g = bw
	h = f
	i = 11
	goto b
aK:
	if l2 != 0 {
		goto c
	}
	c = 22
	goto a
aJ:
	if l2 != 0 {
		goto c
	}
	c = 20
	goto a
aI:
	if l2 != 0 {
		goto l
	}
	c = 14
	goto a
aH:
	eZ = m.G5
	if l2 == eZ {
		goto bm
	}
	bq = 10
	if l2 == 0 {
		c = bq
		goto a
	}
	e0 = m.G1
	e1 = m.G12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.Env.PyErr_SetString(m, e2, e0+57674)
	a = m.M
	c = bq
	goto a
bm:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e3 = m.G11
	e4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[147])))
	if br == e3 {
		goto bn
	}
	e5 = m.G33
	if br != e5 {
		goto bo
	}
bn:
	e6 = Fn7665(m, ay, bs)
	a = m.M
	f = e6
bp:
	bt = 11
	if f == 0 {
		c = bt
		goto a
	}
	e8 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[145])))
	e9 = m.G5
	if U != e9 {
		goto bq
	}
	fa = m.G5
	if f != fa {
		goto t
	}
	goto q
bo:
	e7 = m.Env.PyObject_GetItem(m, ay, bs)
	a = m.M
	f = e7
	goto bp
bq:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = m.G29
	if az == fb {
		goto t
	}
	fc = m.G28
	if az != fc {
		goto br
	}
	if f == U {
		goto q
	}
	goto t
br:
	fd = m.G27
	if az != fd {
		goto t
	}
	if f == U {
		goto q
	}
	fe = m.Env.PyUnicode_Equal(m, f, U)
	a = m.M
	bx = base.B2i32(fe != 0)
	goto aa
bk:
	fj = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aA = fj
	goto bl
bs:
	fv = m.Env.PyUnicode_Equal(m, f, V)
	a = m.M
	W = base.B2i32(fv != 0)
	goto s
r:
	t = m.Env.PyObject_RichCompare(m, f, V, int32(2))
	a = m.M
	if t == 0 {
		goto Z
	}
	fq = m.G9
	if t == fq {
		goto ae
	}
	fr = m.G10
	if t == fr {
		goto ae
	}
	fs = m.G5
	if t != fs {
		goto bt
	}
ae:
	ft = m.G9
	aC = base.B2i32(t == ft)
bu:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto af
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	bA = 0
	if bA <= aC {
		W = aC
		goto s
	}
	g = bA
	h = f
	i = 11
	goto b
bj:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fn = m.G29
	if aB == fn {
		goto r
	}
	fo = m.G28
	if aB != fo {
		goto bv
	}
	if f != V {
		goto r
	}
	W = 1
	goto s
bv:
	fp = m.G27
	if aB != fp {
		goto r
	}
	if f != V {
		goto bs
	}
	W = 1
	goto s
bt:
	fu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aC = fu
	goto bu
bg:
	fA = m.Env.PyObject_GetItem(m, aD, bG)
	a = m.M
	e = fA
	goto bh
ag:
	if bL != 0 {
		goto n
	}
	fN = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[148])))
	fO = m.G5
	if Y != fO {
		goto bw
	}
	fP = m.G5
	if e != fP {
		goto u
	}
	Z = 1
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto ah
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if Z != 0 {
		goto m
	}
	goto W
p:
	bH = 11
	u = m.Env.PyObject_RichCompare(m, e, X, int32(2))
	a = m.M
	if u != 0 {
		goto bx
	}
	g = 0
	h = e
	i = bH
	goto b
bi:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fE = m.G29
	if aE == fE {
		goto p
	}
	fF = m.G28
	if aE != fF {
		goto by
	}
	if e == X {
		goto n
	}
	goto p
by:
	fG = m.G27
	if aE != fG {
		goto p
	}
	if e == X {
		goto n
	}
	fH = m.Env.PyUnicode_Equal(m, e, X)
	a = m.M
	bL = base.B2i32(fH != 0)
	goto ag
bx:
	fI = m.G9
	if u == fI {
		goto ai
	}
	fJ = m.G10
	if u == fJ {
		goto ai
	}
	fK = m.G5
	if u != fK {
		goto bz
	}
ai:
	fL = m.G9
	aF = base.B2i32(u == fL)
bA:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto aj
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	bK = 0
	if aF < bK {
		g = bK
		h = e
		i = bH
		goto b
	}
	bL = aF
	goto ag
bz:
	fM = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aF = fM
	goto bA
bB:
	fY = m.Env.PyUnicode_Equal(m, e, Y)
	a = m.M
	Z = base.B2i32(fY != 0)
	goto v
u:
	bM = 11
	v = m.Env.PyObject_RichCompare(m, e, Y, int32(2))
	a = m.M
	if v != 0 {
		goto bC
	}
	g = 0
	h = e
	i = bM
	goto b
bw:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fQ = m.G29
	if aG == fQ {
		goto u
	}
	fR = m.G28
	if aG != fR {
		goto bD
	}
	if e != Y {
		goto u
	}
	Z = 1
	goto v
bD:
	fS = m.G27
	if aG != fS {
		goto u
	}
	if e != Y {
		goto bB
	}
	Z = 1
	goto v
bC:
	fT = m.G9
	if v == fT {
		goto ak
	}
	fU = m.G10
	if v == fU {
		goto ak
	}
	fV = m.G5
	if v != fV {
		goto bE
	}
ak:
	fW = m.G9
	aH = base.B2i32(v == fW)
bF:
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bN {
		goto al
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bO
	if bO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	bP = 0
	if bP <= aH {
		Z = aH
		goto v
	}
	g = bP
	h = e
	i = bM
	goto b
bE:
	fX = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aH = fX
	goto bF
be:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b1 {
		goto H
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b2
	if b2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto k
a7:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto am
	}
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b7, f7)
	a = m.M
	if f8 != 0 {
		goto bG
	}
	c = 12
	goto a
am:
	b8 = Fn7611(m, aJ)
	a = m.M
	if b8 != 0 {
		w = b8
		goto T
	}
	c = 12
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
a8:
	aK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b9 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9 + 1
bH:
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
bI:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto an
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	E = aL
	N = aK
	cd = b + 16
	ce = 1
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ac
	gd = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[149])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cq == 0 {
		goto bJ
	}
	gf = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, ac, cp)
	a = m.M
	p = gf
bK:
	if p != 0 {
		goto bL
	}
	c = 13
	goto a
bJ:
	gg = m.Env.PyObject_GetAttr(m, ac, cp)
	a = m.M
	p = gg
	goto bK
bL:
	gh = m.G9
	if p == gh {
		goto ao
	}
	gi = m.G10
	if p == gi {
		goto ao
	}
	gj = m.G5
	if p != gj {
		goto bM
	}
ao:
	gk = m.G9
	ct = base.B2i32(p == gk)
bN:
	cu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cu {
		goto ap
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cv
	if cv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	if ct != 0 {
		goto bO
	}
	cw = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[140])))
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[150])))
	gm = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gl, aM, gm)
	a = m.M
	if ad == 0 {
		goto bP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		x = ad
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx + 1
	x = ad
	goto D
aq:
	if aZ == 0 {
		P = aY
		Q = a0
		goto h
	}
	g = aY
	h = aZ
	i = a0
	goto b
bM:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cr <= cs {
		ct = cs
		goto bN
	}
	aY = cr
	aZ = p
	a0 = 13
	goto aq
bO:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto bQ
	}
	c = 16
	goto a
bP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ar
	}
	gn = m.G16
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cy, gp)
	a = m.M
	if gq != 0 {
		goto bR
	}
	c = 14
	goto a
ar:
	cz = Fn7611(m, aM)
	a = m.M
	if cz != 0 {
		x = cz
		goto D
	}
	c = 14
	goto a
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bQ:
	cA = 0
	av = 16
	cB = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[145])))
	gs = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[151])))
	gt = m.Env.PyDict_SetItem(m, q, gr, gs)
	a = m.M
	if gt < cA {
		g = cA
		h = q
		i = av
		goto b
	}
	aN = 0
	cC = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[148])))
	gv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[152])))
	gw = m.Env.PyDict_SetItem(m, q, gu, gv)
	a = m.M
	if gw < aN {
		g = aN
		h = q
		i = av
		goto b
	}
	gx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[144])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gy = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if cE == 0 {
		goto bS
	}
	gz = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, aO, cD)
	a = m.M
	G = gz
bT:
	if G == 0 {
		g = aN
		h = q
		i = av
		goto b
	}
	cF = Fn7665(m, q, G)
	a = m.M
	if cF != 0 {
		goto bU
	}
	g = G
	h = q
	i = av
	goto b
bS:
	gA = m.Env.PyObject_GetAttr(m, aO, cD)
	a = m.M
	G = gA
	goto bT
bU:
	cG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cG {
		goto as
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cH
	if cH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	cI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cI {
		goto at
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ
	if cJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cF
	gB = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[153])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cL == 0 {
		goto bV
	}
	gD = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, aP, cK)
	a = m.M
	j = gD
bW:
	if j != 0 {
		goto bX
	}
	c = 17
	goto a
bV:
	gE = m.Env.PyObject_GetAttr(m, aP, cK)
	a = m.M
	j = gE
	goto bW
bX:
	cM = 17
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[154])))
	cN = Fn7667(m, j, gG, 80)
	a = m.M
	if cN < 0 {
		ai = j
		aj = cM
		goto F
	}
	if cN != 0 {
		goto bY
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[155])))
	cO = Fn7667(m, j, gI, 443)
	a = m.M
	if cO < 0 {
		ai = j
		aj = cM
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cP {
		goto au
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cQ
	if cQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
au:
	if cO != 0 {
		goto w
	}
	gJ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[149])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if cS == 0 {
		goto bZ
	}
	gL = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, aQ, cR)
	a = m.M
	aT = gL
b0:
	if aT != 0 {
		aU = aT
		goto av
	}
	c = 17
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aU
	ae = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cX {
		cY = aU
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cX + 1
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cY = gR
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cY
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gS
	gT = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[156])))
	if H == 0 {
		c3 = ae
		goto b2
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ + 1
b3:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[157])))
	c0 = m.Env.PyObject_VectorcallMethod(m, gV, b+16, int32(-2147483647), H)
	a = m.M
	Fn7557(m, ae)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c1 {
		goto aw
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	if c2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	if c0 != 0 {
		goto b4
	}
	c3 = 0
b2:
	P = c3
	Q = 18
	goto h
bZ:
	gQ = m.Env.PyObject_GetAttr(m, aQ, cR)
	a = m.M
	aT = gQ
	goto b0
w:
	gM = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[158])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if cW == 0 {
		goto b5
	}
	gO = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, aR, cV)
	a = m.M
	aS = gO
b6:
	if aS != 0 {
		aU = aS
		goto av
	}
	c = 17
	goto a
bY:
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto w
b5:
	gP = m.Env.PyObject_GetAttr(m, aR, cV)
	a = m.M
	aS = gP
	goto b6
b4:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c0
	c4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c4 {
		goto ax
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c5
	if c5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ax:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[159])))
	B = Fn7668(m, gX)
	a = m.M
	if B == 0 {
		c = 19
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gZ = m.G21
	if gY == gZ {
		goto b7
	}
	O = B
	aw = 0
	da = b + 20
	db = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	dc = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	I = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[139])))
	if I == 0 {
		dj = O
		dk = aw
		goto b9
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dd + 1
ca:
	af = m.Env.PyObject_Vectorcall(m, O, da, db, I)
	a = m.M
	Fn7557(m, aw)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < de {
		goto ay
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = df
	if df != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ay:
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dg {
		goto az
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dh
	if dh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	if af != 0 {
		goto a2
	}
	di = 0
	dj = di
	dk = di
b9:
	aY = dj
	aZ = dk
	a0 = 19
	goto aq
b7:
	aW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < c6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = c6 + 1
cb:
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c7 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c7 + 1
cc:
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto aA
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	O = aW
	aw = aX
	da = b + 16
	db = 2
	goto b8
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
cd:
	dp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dp {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dp + 1
ce:
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto aB
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	a3 = a2
	ds = b + 16
	ag = a1
	dt = 4
	goto a5
a6:
	Fn7588(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
aY:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dH {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dH + 1
cf:
	dI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dI {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dI + 1
cg:
	dJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dJ {
		goto aC
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dK
	if dK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	J = a6
	R = a5
	dL = b + 16
	dM = 2
	goto aZ
aW:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < d3 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = d3 + 1
ch:
	d4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d4 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = d4 + 1
ci:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto aD
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	ba = a9
	ao = a8
	d7 = b + 16
	d8 = 4
	goto aX
aM:
	hk = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	k = hk
	goto aN
x:
	hy = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	bo = hy
	goto J
I:
	if ej&67108864 == 0 {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= bh {
		goto cj
	}
	bn = 0
aE:
	bo = bn
	goto J
f:
	ep = ar
	goto aR
aP:
	bg = k
ck:
	if bg == 0 {
		goto cl
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if eo != l {
		bg = eo
		goto ck
	}
	ar = ek
	goto f
aQ:
	be = bd + 16
	bf = el + -1
cm:
	em = *(*int32)(unsafe.Add(a, uint32(be)))
	en = base.B2i32(em == l)
	if em == l {
		ar = en
		goto f
	}
	if bf != 0 {
		be = be + 4
		bf = bf + -1
		goto cm
	}
	ar = en
	goto f
cl:
	hr = m.G18
	ar = base.B2i32(l == hr)
	goto f
cj:
	bi = l + 16
	eq = bh
cn:
	hs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if k == hs {
		goto co
	}
	er = eq + -1
	if er != 0 {
		bi = bi + 4
		eq = er
		goto cn
	}
	bj = 0
cp:
	S = *(*int32)(unsafe.Add(a, uint32(l+16+bj<<2)))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+84))
	if -1 < hu {
		goto i
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if hv&64 == 0 {
		goto i
	}
	ax = 1
	if k == S {
		as = ax
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bk == 0 {
		goto cq
	}
	es = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if es < 1 {
		goto i
	}
	bl = bk + 16
	et = es
cr:
	hw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if hw == S {
		as = ax
		goto j
	}
	eu = et + -1
	if eu == 0 {
		goto i
	}
	bl = bl + 4
	et = eu
	goto cr
co:
	bn = 1
	goto aE
j:
	bn = as
	goto aE
cs:
	as = 0
	goto j
i:
	ew = bj + 1
	if ew != bh {
		bj = ew
		goto cp
	}
	goto cs
cq:
	bm = k
ct:
	if bm == 0 {
		goto cu
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if ev != S {
		bm = ev
		goto ct
	}
	as = ax
	goto j
cu:
	hx = m.G18
	if S == hx {
		as = ax
		goto j
	}
	goto i
aS:
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eA + 1
cv:
	r = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	if r == 0 {
		goto aF
	}
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eB + 1
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eC {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eC + 1
cw:
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eD + 1
cx:
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	at = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if r == 0 {
		y = at
		z = 0
		A = o
		goto g
	}
cy:
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eH {
		y = at
		z = r
		A = o
		goto g
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eI
	if eI != 0 {
		y = at
		z = r
		A = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	y = at
	z = r
	A = o
	goto g
aG:
	if r != 0 {
		goto cy
	}
	y = at
	z = 0
	A = o
	goto g
K:
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
	goto e
aT:
	m.Env.PyException_SetCause(m, T, n)
	a = m.M
	hD = m.G6
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetObject(m, hE, T)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eS {
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eT
	if eT != 0 {
		goto e
	}
	eU = T
	goto K
}
func Fn11822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, fc, b, fd, a3, a4, bI, fe, ff, K, ay, fg, fh, fi, az, bJ int32
	var d, a5, fj, bK, fk, a6, A, fl, a7, L, fm, bL, a8, aA, fn, fo int32
	var fp, bM, bN, bO, a9, bP, fq, N, h, p, fr, fs, ft, fu, bQ, bR int32
	var ba, fv, fw, O, bS, bT, fx, bb, bU, fy, bc, fz, ah, bV, bW, fA int32
	var fB, fC, bX, fD, bd, fE, be, fF, bY, aB, bf, fG, fH, fI, bZ, b0 int32
	var fJ, fK, x, b1, fL, fM, b2, b3, P, fN, b4, b5, fO, fP, fQ, fR int32
	var b6, b7, e, fS, b8, b9, Q, ca, cb, cc, aC, fT, R, cd, fU, aD int32
	var bg, ce, cf, cg, ch, ai, ci, W, cj, ck, g, cl, cm, cn, co, cp int32
	var cq, cr, aE, fV, bh, S, fW, cs, bi, ct, bj, cu, fX, T, i, j int32
	var bk, cv, fY, bl, fZ, aj, cw, cx, f0, f1, f2, bm, C, f3, f4, aF int32
	var aG, cy, cz, cA, cB, cC, X, cD, ak, Y, cE, cF, cG, cH, cI, f5 int32
	var cJ, f6, cK, f7, cL, cM, cN, cO, cP, cQ, cR, f8, cS, f9, cT, ga int32
	var aH, cU, cV, aI, cW, cX, cY, Z, aa, ab, ac, gb, cZ, gc, gd, ge int32
	var c0, gf, gg, gh, gi, r, c1, c2, c3, c4, gj, gk, gl, gm, gn, bn int32
	var c5, c6, gp, bo, c7, aJ, c8, c9, da, db, gq, al, aK, dc, gr, dd int32
	var gs, gt, de, df, dg, dh, di, dj, dk, dl, dm, aL, dn, do, dp, dq int32
	var dr, gu, am, ds, gv, dt, gw, gx, gy, gz, du, gA, gB, gC, gD, ad int32
	var dv, dw, bp, dx, dy, gE, gF, dz, gG, bq, br, dA, gH, gI, an, ao int32
	var ap, D, gJ, gK, aM, aN, dB, dC, dD, dE, aq, dF, dG, ae, gL, U int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, gM, gN, dP, dQ, gO, dR, gP, dS int32
	var gQ, gR, dT, ar, dU, dV, dW, dX, dY, s, t, u, dZ, d0, d1, d2 int32
	var d3, d4, d5, k, l, n, o, aO, d6, d7, v, y, z, as, aP, d8 int32
	var d9, aQ, ea, eb, E, bs, ec, af, ed, ag, ee, c, B, ef, gS, bt int32
	var gT, at, eg, eh, gU, gV, gW, ei, f, gX, bu, V, gY, gZ, g0, au int32
	var bv, bw, ej, ek, bx, by, el, bz, g1, bA, em, g2, en, bB, eo, bC int32
	var bD, ep, eq, bE, er, g3, q, aR, g4, g5, av, es, et, g6, g7, aS int32
	var eu, ev, ew, ex, ey, ez, aT, aU, eA, eB, eC, eD, aV, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, w, F, G, eN, eO, aw, eP, eQ, aW, eR int32
	var eS, eT, eU, eV, eW, eX, eY, aX, eZ, e0, aY, e1, e2, e3, g8, bF int32
	var aZ, bG, a0, a1, e4, H, I, J, e5, e6, e7, e8, a2, e9, fa, fb int32
	var ax int32
	var g9 int64
	_, _, _ = fi, fp, g7
	bH = 0
	fc = m.G0
	b = fc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	fd = m.G1
	g9 = *(*int64)(unsafe.Add(a, uint32(fd)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g9
	if l3 == bH {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto d
	}
	if a3 == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 59746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 104833
	fn = m.G12
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+104287, b)
	a = m.M
d:
	fb = m.G1
	Fn11626(m, fb+59738, 254, fb+2932)
	a = m.M
	ax = 0
g:
	m.G0 = b + 80
	return ax
Y:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[162])))
	ft = m.Env.PyObject_HasAttrWithError(m, d, fs)
	a = m.M
	fu = m.G10
	bQ = 0
	switch ft + 1 {
	case 0:
		k = fu
		l = bQ
		n = bQ
		o = 261
		goto b
	case 1:
		goto aJ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aK:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = m.Env.PyObject_VectorcallMethod(m, fw, b+56, int32(-2147483647), ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fx = m.G10
	if O != 0 {
		goto aL
	}
	an = fx
	ao = ba
	ap = 262
h:
	k = an
	l = ao
	n = 0
	o = ap
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO == 0 {
		v = k
		y = l
		z = n
		as = o
		goto i
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d6 {
		v = k
		y = l
		z = n
		as = o
		goto i
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7
	if d7 != 0 {
		v = k
		y = l
		z = n
		as = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	v = k
	y = l
	z = n
	as = o
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aP == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aQ == 0 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ea {
		goto m
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eb
	if eb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(A)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	if E != 0 {
		goto aM
	}
	ec = 0
	c = ec
	B = ec
n:
	ef = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[164])))
	bt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[165])))
	gT = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, gS, bt, gT)
	a = m.M
	if at == 0 {
		goto aN
	}
	eg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eg {
		f = at
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eg + 1
	f = at
aa:
	gX = m.G55
	bu = 0
	if c == f {
		av = bu
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(gX)))
	if c == V {
		av = bu
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto ab
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if g0&64 == 0 {
		goto ab
	}
	if V == 0 {
		goto aO
	}
	au = 1
	if c == V {
		q = au
		goto a
	}
	if c == f {
		q = au
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bv != 0 {
		goto aP
	}
	bw = c
aQ:
	if bw == 0 {
		goto aR
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ej != V {
		bw = ej
		goto aQ
	}
	q = au
a:
	aR = q
o:
	av = base.B2i32(aR == 0)
j:
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		goto ac
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = et
	if et != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	if E == 0 {
		goto ad
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if g6 == B {
		goto ad
	}
	g7 = m.Env.PyException_SetTraceback(m, E, B)
	a = m.M
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = E
	if aS == 0 {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eu {
		goto p
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ev
	if ev != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto q
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if av != 0 {
		aw = aT
		eP = as
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eA
	if aU == eA {
		goto s
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eB {
		goto s
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eC
	if eC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
s:
	eD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = N
	if aV == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if h == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if p == 0 {
		w = v
		F = y
		G = z
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eI {
		w = v
		F = y
		G = z
		goto e
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eJ
	if eJ != 0 {
		w = v
		F = y
		G = z
		goto e
	}
	eK = v
	eL = y
	eM = z
aS:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = eK
	F = eL
	G = eM
e:
	eN = *(*int32)(unsafe.Add(a, uint32(w)))
	if eN <= 1073741823 {
		goto aT
	}
	H = w
	I = F
	J = G
k:
	if J == 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e5 {
		goto v
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e6
	if e6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e7 {
		goto w
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e8
	if e8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 == 0 {
		ax = H
		goto g
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		ax = H
		goto g
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		ax = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ax = H
	goto g
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bO + 1
aV:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bP + 1
aW:
	fq = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	h = a9
	p = fq
	goto Y
aX:
	if K == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
x:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	fj = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < bK {
		goto aY
	}
	fk = m.G10
	*(*int32)(unsafe.Add(a, uint32(fk))) = bK + 1
aY:
	a6 = b + 60
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(A)+92))
	a7 = fl
aZ:
	L = *(*int32)(unsafe.Add(a, uint32(a7)))
	if L == 0 {
		goto a0
	}
	fm = m.G5
	if L != fm {
		goto aU
	}
a0:
	bL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if bL != 0 {
		a7 = bL
		goto aZ
	}
	a8 = 0
	N = a8
	h = a8
	p = a8
	goto Y
W:
	if l2 != 1 {
		goto aI
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bJ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	d = az
	goto x
X:
	fe = m.G1
	ff = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, a3, fe+59746)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ff < 0 {
		goto aX
	}
	if l2 != 0 {
		d = K
		goto x
	}
	if K != 0 {
		d = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 59746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 104833
	fg = m.G12
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ay+104287, b+32)
	a = m.M
	goto d
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bI {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bI + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	goto X
af:
	if 1073741823 < bF {
		H = aZ
		I = a0
		J = a1
		goto k
	}
	e4 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = e4
	if e4 != 0 {
		H = aZ
		I = a0
		J = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	H = aZ
	I = a0
	J = a1
	goto k
ae:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aW = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = N
	if aW == 0 {
		goto y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eR {
		goto y
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eS
	if eS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	if h == 0 {
		goto z
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		goto z
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if p == 0 {
		goto A
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eV {
		goto A
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW
	if eW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eX {
		goto B
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eY
	if eY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX == 0 {
		goto C
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto C
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
C:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aY == 0 {
		goto D
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e1 {
		goto D
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e2
	if e2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	e3 = m.G1
	Fn11626(m, e3+59738, eP, e3+2932)
	a = m.M
	if v != 0 {
		goto a3
	}
	H = 0
	I = y
	J = z
	goto k
ag:
	k = d5
	l = 0
	n = O
	o = 263
	goto b
c:
	if h == 0 {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto E
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d0
	if d0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if N == 0 {
		goto F
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto F
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	if p == 0 {
		w = s
		F = t
		G = u
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d3 {
		w = s
		F = t
		G = u
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d4
	if d4 == 0 {
		eK = s
		eL = t
		eM = u
		goto aS
	}
	w = s
	F = t
	G = u
	goto e
ah:
	gJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gK = m.G21
	if gJ == gK {
		goto a4
	}
	aq = D
	dF = a6
	dG = -2147483648
	ae = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	gL = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[166])))
	if U == 0 {
		goto a6
	}
	dH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dH + 1
a7:
	dI = m.Env.PyObject_Vectorcall(m, aq, dF, dG, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	if ae == 0 {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dL {
		goto ai
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dM
	if dM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if dI != 0 {
		goto a8
	}
a6:
	gM = m.G10
	d5 = gM
	goto ag
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fF
	bY = b + 60
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[168])))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[169])))
	if bf != fG {
		goto a9
	}
	bZ = 24
ba:
	b0 = *(*int32)(unsafe.Add(a, uint32(aB+bZ)))
	if b0 == 0 {
		goto ak
	}
	fJ = m.T0[b0].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, bY, -2147483646, 0)
	a = m.M
	x = fJ
bb:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	fL = m.G10
	if x != 0 {
		goto bc
	}
	v = fL
	y = 0
	z = b1
	as = 266
	goto i
aL:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	bU = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[164])))
	bc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[170])))
	fz = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, fy, bc, fz)
	a = m.M
	if ah == bb {
		goto bd
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bV {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	D = ah
	goto ah
bd:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto al
	}
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, bW, fB)
	a = m.M
	if fC != 0 {
		goto bf
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	fD = m.G10
	k = fD
	l = bX
	n = O
	o = 263
	goto b
al:
	bd = Fn11645(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	fE = m.G10
	if bd != 0 {
		D = bd
		goto ah
	}
	d5 = fE
	goto ag
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
ak:
	fK = m.Env.PyObject_VectorcallDict(m, aB, bY, int32(-2147483646), int32(0))
	a = m.M
	x = fK
	goto bb
a9:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+85)))
	if fH&8 == 0 {
		goto ak
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	bZ = fI
	goto ba
bc:
	fM = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[171])))
	P = m.Env.X_PyType_Lookup(m, b2, b3)
	a = m.M
	if P == 0 {
		goto bg
	}
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fN)+136))
	if b4 != 0 {
		goto bh
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		e = P
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b5 + 1
	e = P
am:
	fS = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[172])))
	Q = m.Env.X_PyType_Lookup(m, b8, b9)
	a = m.M
	if Q == 0 {
		goto bi
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+136))
	if cb != 0 {
		goto bj
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = Q
	cd = ca
bl:
	fU = m.G21
	if cd == fU {
		goto bm
	}
	ai = R
	ci = a6
	W = 0
	cj = -2147483648
bn:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	g = Fn11635(m, ai, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if W == ck {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		goto H
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto an
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	if g == cp {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto ao
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bh = fV
bo:
	S = *(*int32)(unsafe.Add(a, uint32(bh)))
	if S == 0 {
		goto bp
	}
	fW = m.G5
	if S != fW {
		goto bq
	}
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cs != 0 {
		bh = cs
		goto bo
	}
	bi = 0
	T = bi
	i = bi
	j = bi
br:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	cv = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[164])))
	bl = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[170])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bl, fZ)
	a = m.M
	if aj == bk {
		goto bs
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	C = aj
bu:
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f4 = m.G21
	if f3 == f4 {
		goto bv
	}
	cC = -2147483647
	X = 0
	cD = a6
	ak = C
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = Fn11635(m, ak, cD, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	if X == 0 {
		goto J
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto J
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cG {
		goto ap
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cH
	if cH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	if Y == cI {
		goto bx
	}
	f5 = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < cJ {
		goto aq
	}
	f6 = m.G10
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = cK
	if cK != 0 {
		goto aq
	}
	f7 = m.G10
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
aq:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	if j == cL {
		goto K
	}
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	if T == 0 {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	f8 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[173])))
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f9)+64))
	if cT != 0 {
		goto by
	}
	ga = m.Env.PyObject_Call(m, e, cS, int32(0))
	a = m.M
	ad = ga
ar:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if ad != 0 {
		goto bz
	}
	k = Y
	l = g
	n = 0
	o = 266
	goto b
at:
	an = b7
	ao = 0
	ap = 266
	goto h
bh:
	fR = m.G10
	b6 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, P, x, b2)
	a = m.M
	if b6 != 0 {
		e = b6
		goto am
	}
	b7 = fR
	goto at
bg:
	fO = m.G4
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetObject(m, fP, b3)
	a = m.M
	fQ = m.G10
	b7 = fQ
	goto at
I:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = m.G10
	bq = 0
	br = 266
	if 1073741823 < dz {
		an = gG
		ao = bq
		ap = br
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dA
	gH = m.G10
	if dA != 0 {
		an = gH
		ao = bq
		ap = br
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gI = m.G10
	an = gI
	ao = bq
	ap = br
	goto h
bi:
	gE = m.G4
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	m.Env.PyErr_SetObject(m, gF, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto I
bj:
	aC = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, Q, x, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		goto I
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	R = aC
	cd = fT
	goto bl
bm:
	aD = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bA:
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cf {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cf + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto au
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	ai = aD
	ci = b + 56
	W = bg
	cj = 1
	goto bn
bq:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ct + 1
bC:
	bj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cu {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cu + 1
bD:
	fX = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	i = fX
	j = bj
	goto br
by:
	gy = m.G1
	gz = m.Env.Py_EnterRecursiveCall(m, gy+11065)
	a = m.M
	if gz != 0 {
		goto av
	}
	du = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, e, cS, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if du != 0 {
		ad = du
		goto ar
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA != 0 {
		goto av
	}
	gB = m.G1
	gC = m.G19
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+43629)
	a = m.M
av:
	ad = 0
	goto ar
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aI == 0 {
		goto N
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cW {
		goto N
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cX
	if cX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	cY = m.G1
	Fn11626(m, cY+59738, 267, cY+2932)
	a = m.M
	Fn11627(m, aE, b+72, b+68, b+76)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if ac == 0 {
		goto O
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(gb)+64))
	if cZ != 0 {
		goto bE
	}
	gc = m.Env.PyObject_Call(m, e, ac, int32(0))
	a = m.M
	r = gc
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c1 {
		goto ax
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c2
	if c2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto ay
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	if r == 0 {
		goto O
	}
	gj = m.G9
	if r == gj {
		goto az
	}
	gk = m.G10
	if r == gk {
		goto az
	}
	gl = m.G5
	if r != gl {
		goto bF
	}
az:
	gm = m.G9
	bn = base.B2i32(r == gm)
bG:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c5 {
		goto aA
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c6
	if c6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	if bn < 0 {
		goto O
	}
	if bn != 0 {
		goto bH
	}
	gp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, gp, Z, aa, ab)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = T
	if aJ == 0 {
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < c8 {
		goto P
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c9
	if c9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	gq = m.G10
	al = 0
	aK = 266
	if i == al {
		k = gq
		l = g
		n = al
		o = aK
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)))
	gr = m.G10
	if 1073741823 < dc {
		k = gr
		l = g
		n = al
		o = aK
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	gs = m.G10
	if dd != 0 {
		k = gs
		l = g
		n = al
		o = aK
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gt = m.G10
	k = gt
	l = g
	n = al
	o = aK
	goto b
bs:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bI
	}
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cx, f1)
	a = m.M
	if f2 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	bm = Fn11645(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if bm == 0 {
		goto f
	}
	C = bm
	goto bu
bv:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cy {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cy + 1
bJ:
	cz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cz {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cz + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	cA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cA {
		goto aB
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cB
	if cB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	cC = 2
	X = aF
	cD = b + 56
	ak = aG
	goto bw
bx:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH == 0 {
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cU {
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cV
	if cV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
bH:
	if Z == 0 {
		goto R
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < de {
		goto R
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = df
	if df != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	if aa == dg {
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	if ab == dj {
		goto T
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto T
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	dm = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = T
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	if aL == dn {
		goto U
	}
	do = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < do {
		goto U
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp
	if dp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	if j == 0 {
		goto V
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		goto V
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	gu = m.G10
	am = 0
	if i == am {
		s = gu
		t = g
		u = am
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	gv = m.G10
	if 1073741823 < ds {
		s = gv
		t = g
		u = am
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	gw = m.G10
	if dt != 0 {
		s = gw
		t = g
		u = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gx = m.G10
	s = gx
	t = g
	u = am
	goto c
bE:
	gd = m.G1
	ge = m.Env.Py_EnterRecursiveCall(m, gd+11065)
	a = m.M
	if ge != 0 {
		goto aC
	}
	c0 = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c0 != 0 {
		r = c0
		goto aw
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		goto aC
	}
	gg = m.G1
	gh = m.G19
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+43629)
	a = m.M
aC:
	r = 0
	goto aw
bF:
	gn = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bn = gn
	goto bG
bz:
	bp = 0
	dx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dx {
		s = Y
		t = g
		u = bp
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dy
	if dy != 0 {
		s = Y
		t = g
		u = bp
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	s = Y
	t = g
	u = bp
	goto c
a4:
	aM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dB + 1
bL:
	dC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dC + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dD {
		goto aD
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dE
	if dE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	aq = aN
	dF = b + 56
	dG = 1
	ae = aM
	goto a5
a8:
	gN = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < dQ {
		goto aE
	}
	gO = m.G10
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = dR
	if dR != 0 {
		goto aE
	}
	gP = m.G10
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dS + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	dT = 0
	ar = m.Env.PyObject_VectorcallMethod(m, gR, b+56, int32(-2147483646), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		goto aF
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if ar == 0 {
		k = dP
		l = dT
		n = O
		o = 264
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		goto aG
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dY
	s = dP
	t = dY
	u = O
	goto c
aM:
	af = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ed = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ed {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ed + 1
bO:
	ag = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if ag == 0 {
		c = af
		B = 0
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ee {
		c = af
		B = ag
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ee + 1
	c = af
	B = ag
	goto n
aN:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bP
	}
	gU = m.G16
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, eh, gV)
	a = m.M
	if gW == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	ei = Fn11645(m, bt)
	a = m.M
	if ei != 0 {
		f = ei
		goto aa
	}
bQ:
	aw = c
	eP = 268
	goto ae
ab:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, c, V)
	a = m.M
	if g4 != 0 {
		av = bu
		goto j
	}
	g5 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	av = base.B2i32(g5 == 0)
	goto j
aO:
	en = 1
	if c == f {
		q = en
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if bB == 0 {
		goto bR
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if 1 <= eo {
		goto bS
	}
	aR = 0
	goto o
aR:
	g1 = m.G18
	if V == g1 {
		q = au
		goto a
	}
	bA = c
bT:
	if bA == 0 {
		goto bU
	}
	em = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if em != f {
		bA = em
		goto bT
	}
	q = au
	goto a
aP:
	ek = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if !(1 <= ek) {
		aR = 0
		goto o
	}
	bx = bv + 16
	by = ek + -1
bV:
	el = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = base.B2i32(el == V) | base.B2i32(el == f)
	if bz != 0 {
		q = bz
		goto a
	}
	if by != 0 {
		bx = bx + 4
		by = by + -1
		goto bV
	}
	q = bz
	goto a
bU:
	g2 = m.G18
	aR = base.B2i32(f == g2)
	goto o
bR:
	bE = c
bW:
	if bE == 0 {
		goto bX
	}
	er = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if er != f {
		bE = er
		goto bW
	}
	q = en
	goto a
bS:
	bC = bB + 16
	bD = eo + -1
bY:
	ep = *(*int32)(unsafe.Add(a, uint32(bC)))
	eq = base.B2i32(ep == f)
	if ep == f {
		q = eq
		goto a
	}
	if bD != 0 {
		bC = bC + 4
		bD = bD + -1
		goto bY
	}
	q = eq
	goto a
bX:
	g3 = m.G18
	q = base.B2i32(f == g3)
	goto a
aT:
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eO
	bF = eO
	aZ = w
	bG = w
	a0 = F
	a1 = G
	goto af
a3:
	g8 = *(*int32)(unsafe.Add(a, uint32(v)))
	bF = g8
	aZ = 0
	bG = v
	a0 = y
	a1 = z
	goto af
}
