//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p69"
	"unsafe"
)

func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 3987
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 21592
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, au+102398, b)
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
	Fn359(m, fa+3960, 551, fa+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 3987
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 21592
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, aX+102398, b+32)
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
	fS = m.G28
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
	Fn359(m, eI+3960, ai, eI+2146)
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
	fv = m.G24
	b5 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b5 {
		goto a3
	}
	fw = m.G24
	*(*int32)(unsafe.Add(a, uint32(fw))) = b5 + 1
a3:
	b6 = m.G24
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
	fe = Fn490(m, l3, l1+l2<<2, b+96, a7, b+64, l2, a4, fd+3987, a7)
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
	fk = m.G24
	bY = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bY {
		goto bb
	}
	fl = m.G24
	*(*int32)(unsafe.Add(a, uint32(fl))) = bY + 1
bb:
	bZ = m.G24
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
	Fn531(m, ad, b+144, b+140, b+136)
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
	fW = m.G35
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
	fY = Fn541(m, B, r)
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
	f7 = m.G15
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
	f9 = Fn541(m, C, s)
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
	gi = m.G46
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
	gk = Fn541(m, D, t)
	a = m.M
	bv = gk
ar:
	if bv == 0 {
		i = h
		goto b
	}
a:
	dg = m.G1
	Fn359(m, dg+3960, h, dg+2146)
	a = m.M
	Fn531(m, O, b+156, b+152, b+148)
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
	gJ = m.G28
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
	fG = m.G17
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, ce, fH)
	a = m.M
	if fI == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	bf = Fn362(m, be)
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
	f4 = m.G20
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
	gf = m.G20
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
	gr = m.G20
	bv = base.B2i32(t == gr)
	goto ar
br:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bO
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, dk, gw)
	a = m.M
	if gx == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dl = Fn362(m, bw)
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
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, do, gB)
	a = m.M
	if gC == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dp = Fn362(m, bx)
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
	gF = m.G17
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
	dt = Fn362(m, by)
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
	gN = m.G28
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
	ac = Fn345(m, H, aF, aE, dQ)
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
	Fn394(m, ac, T, T, T)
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
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gd, b, by, ge, aX, cL, bz, cM, bA, cN, bB, cO, bC, cP, bD, gf int32
	var gg, bE, cQ, bF, cR, bG, cS, bH, cT, aY, gh, gi, gj, bI, gk, gl int32
	var cU, cV, bJ, cW, bK, gm, cX, cY, bL, I, J, gn, gp, gq, gr, cZ int32
	var c0, gs, gt, d, f, c1, gu, c2, gv, c3, gw, gx, x, c4, c5, aZ int32
	var c6, c7, c8, c9, da, gy, bM, gz, ae, db, dc, gA, gB, gC, bN, r int32
	var gD, gE, a0, bO, dd, de, df, dg, dh, af, K, di, dj, h, dk, dl int32
	var dm, dn, do, dp, dq, gF, dr, gG, ds, gH, gI, k, gJ, gK, gL, gM int32
	var dt, du, ag, dv, dw, dx, dy, dz, gN, gO, a1, dA, dB, dC, dD, e int32
	var dE, dF, gP, bP, gQ, ah, dG, dH, gR, gS, gT, dI, n, dJ, gU, bQ int32
	var gV, ai, dK, dL, gW, gX, gY, dM, p, gZ, g0, bR, bS, dN, dO, dP int32
	var dQ, L, aj, dR, dS, dT, ak, dU, dV, dW, dX, g1, g2, a2, bT, dY int32
	var dZ, d0, d1, d2, N, d3, al, g3, d4, i, d5, d6, d7, d8, d9, ea int32
	var eb, g4, g5, a3, c, ec, ed, g6, g7, g8, g9, ha, hb, ee, ef, eg int32
	var hc, hd, bU, he, hf, eh, hg, bV, hh, am, ei, ej, hi, hj, hk, ek int32
	var o, el, bW, hl, hm, O, em, en, eo, hn, ho, bX, bY, ep, eq, er int32
	var es, P, an, et, eu, hp, hq, ev, g, ew, ex, ey, ez, eA, eB, eC int32
	var eD, hr, hs, eE, Q, eF, eG, eH, ht, hu, j, eI, eJ, eK, eL, eM int32
	var eN, hv, hw, s, eO, eP, bZ, eQ, eR, R, eS, eT, eU, eV, eW, eX int32
	var hx, hy, q, hz, eY, hA, eZ, hB, hC, l, e0, e1, e2, e3, b0, hD int32
	var hE, S, e4, e5, e6, e7, ao, T, e8, e9, hF, hG, b1, b2, fa, fb int32
	var fc, fd, fe, a4, ff, U, hH, t, fg, ap, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var fs, ft, fu, hI, hJ, fv, fw, fx, ce, cf, cg, ch, ci, cj, ck, cl int32
	var fy, aq, ar, as, at, au, av, aw, ax, ay, az, fz, fA, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, u, v, w, fB, y, cz, cA, cB, cC, cD, cE, cF, cG int32
	var a5, cH, fC, fD, a6, a7, a8, a9, ba, bb, bc, bd, be, fE, fF, V int32
	var W, X, Y, Z, aa, ab, ac, bf, bg, bh, bi, bj, bk, bl, bm, fG int32
	var fH, aJ, aK, aL, aM, bn, aN, z, fI, fJ, fK, cI, aO, aP, aQ, aR int32
	var aS, aT, fL, fM, A, B, C, D, E, fN, fO, fP, fQ, fR, fS, F int32
	var G, fT, ad, aU, hK, cJ, cK, bo, fU, H, bp, fV, fW, bq, fX, fY int32
	var br, fZ, f0, bs, f1, f2, aV, bt, hL, hM, hN, bu, f3, f4, bv, f5 int32
	var f6, bw, f7, f8, bx, f9, ga, gb, aW int32
	var gc, hO, hP int64
	_, _ = gj, hN
	gd = m.G0
	b = gd - 128
	m.G0 = b
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	by = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ge
	hO = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hP
	if l3 == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto d
	}
	if aX == 0 {
		goto G
	}
	cL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 21592
	gh = m.G15
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aY+102398, b)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bw == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bx == 0 {
		goto l
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f9 {
		goto l
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ga
	if ga != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	gb = m.G1
	Fn632(m, gb+51073, 266, gb+1605)
	a = m.M
	aW = 0
f:
	m.G0 = b + 128
	return aW
d:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bu == 0 {
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 21592
	hL = m.G15
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, bt+102398, b+32)
	a = m.M
	goto d
aH:
	aV = J + 2
	goto c
aI:
	aV = J + 3
	goto c
g:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c1 + 1
aJ:
	gu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[18])))
	gv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c3 == 0 {
		goto aK
	}
	gw = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, f, c2)
	a = m.M
	x = gw
aL:
	if x != 0 {
		goto aM
	}
	F = f
	G = 268
b:
	fT = m.G1
	Fn632(m, fT+51073, G, fT+1605)
	a = m.M
	ad = F
	aU = 0
h:
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = ad
	cK = hK
	bo = aU
aN:
	if 1073741823 < cK {
		H = bo
		goto m
	}
	fU = cK + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fU
	if fU != 0 {
		H = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	H = bo
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fV {
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fW
	if fW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bq == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fY
	if fY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if br == 0 {
		goto p
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fZ {
		goto p
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f0
	if f0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs == 0 {
		aW = H
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f1 {
		aW = H
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f2
	if f2 != 0 {
		aW = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aW = H
	goto f
K:
	cU = 0
	cV = (cU - l2) & 3
	if cV == cU {
		bL = l2
		goto aO
	}
	bJ = b + 96 + l2<<2
	cW = cV
	bK = l2
aP:
	gm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gm == 0 {
		aV = bK
		goto c
	}
	cX = bK + 1
	cY = cW + -1
	if cY != 0 {
		bJ = bJ + 4
		cW = cY
		bK = cX
		goto aP
	}
	bL = cX
aO:
	if uint32(l2+-1) < 3 {
		goto g
	}
	I = b + 96 + bL<<2
	J = bL
aQ:
	gn = *(*int32)(unsafe.Add(a, uint32(I)))
	if gn == 0 {
		aV = J
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gp != 0 {
		goto aR
	}
	aV = J + 1
	goto c
aE:
	bI = 0
	gk = m.G1
	gl = Fn760(m, l3, cL, b+64, bI, b+96, l2, aX, gk+51538, bI)
	a = m.M
	if gl < bI {
		goto d
	}
	goto K
G:
	if l2 != 4 {
		goto aG
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cT + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto g
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cP + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = 0
	gf = m.G1
	gg = Fn760(m, l3, cL, b+64, bD, b+96, l2, aX, gf+51538, bD)
	a = m.M
	if gg < bD {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto K
I:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cO + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	goto H
J:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cN {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cN + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	goto I
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cM + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	goto J
aR:
	gq = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gq == 0 {
		goto aH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gr == 0 {
		goto aI
	}
	cZ = 4
	c0 = J + cZ
	if c0 != cZ {
		I = I + 16
		J = c0
		goto aQ
	}
	goto g
aK:
	gx = m.Env.PyObject_GetAttr(m, f, c2)
	a = m.M
	x = gx
	goto aL
aM:
	c4 = 0
	c5 = Fn790(m, x, d)
	a = m.M
	if c4 <= c5 {
		goto a0
	}
	aZ = 0
	ce = f
	cf = x
	cg = c4
	ch = aZ
	ci = 268
	cj = aZ
	ck = aZ
	cl = aZ
L:
	fy = 0
	aq = ce
	ar = cf
	as = cg
	at = ch
	au = fy
	av = ci
	aw = cj
	ax = ck
	ay = cl
	az = fy
M:
	fz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fz {
		aA = aq
		aB = as
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fA
	if fA != 0 {
		aA = aq
		aB = as
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aA = aq
	aB = as
	aC = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
q:
	if aH != 0 {
		goto a1
	}
	V = aA
	W = aF
	X = aB
	Y = aC
	Z = aD
	aa = aE
	ab = aG
	ac = aI
i:
	if Z == 0 {
		aJ = V
		aK = W
		aL = X
		aM = Y
		bn = aa
		aN = ab
		z = ac
		goto r
	}
	bf = V
	bg = W
	bh = X
	bi = Y
	bj = Z
	bk = aa
	bl = ab
	bm = ac
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		bn = bk
		aN = bl
		z = bm
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fH
	if fH != 0 {
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		bn = bk
		aN = bl
		z = bm
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aJ = bf
	aK = bg
	aL = bh
	aM = bi
	bn = bk
	aN = bl
	z = bm
r:
	if z == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	fK = m.G1
	Fn632(m, fK+51073, bn, fK+1605)
	a = m.M
	cI = 0
	if aL == cI {
		A = aJ
		B = aK
		C = cI
		D = aM
		E = aN
		goto t
	}
	aO = aJ
	aP = aK
	aQ = cI
	aR = aL
	aS = aM
	aT = aN
N:
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		A = aO
		B = aP
		C = aQ
		D = aS
		E = aT
		goto t
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	if fM != 0 {
		A = aO
		B = aP
		C = aQ
		D = aS
		E = aT
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	A = aO
	B = aP
	C = aQ
	D = aS
	E = aT
t:
	if D == 0 {
		goto u
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fN {
		goto u
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto v
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if E == 0 {
		ad = A
		aU = C
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fR {
		ad = A
		aU = C
		goto h
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fS
	if fS != 0 {
		ad = A
		aU = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ad = A
	aU = C
	goto h
w:
	F = f
	G = 270
	goto b
O:
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		V = a6
		W = a7
		X = a9
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		V = a6
		W = a7
		X = a9
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	V = a6
	W = a7
	X = a9
	Y = ba
	Z = bb
	aa = bc
	ab = bd
	ac = be
	goto i
P:
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	if cB == 0 {
		V = cz
		W = cA
		X = cC
		Y = cD
		Z = cE
		aa = cF
		ab = cG
		ac = cH
		goto i
	}
	a6 = cz
	a7 = cA
	a8 = cB
	a9 = cC
	ba = cD
	bb = cE
	bc = cF
	bd = cG
	be = cH
	goto O
x:
	y = 0
	cz = e
	cA = y
	cB = y
	cC = y
	cD = y
	cE = y
	cF = 273
	cG = y
	a5 = n
	cH = y
	goto P
a:
	fB = m.G1
	Fn632(m, fB+51073, v, fB+1605)
	a = m.M
	aO = e
	aP = u
	aQ = 0
	aR = i
	aS = c
	aT = w
	goto N
y:
	u = cx
	v = cy
	w = 0
	goto a
z:
	cx = cw
	cy = 279
	goto y
A:
	cz = cm
	cA = cs
	cB = cn
	cC = co
	cD = cp
	cE = cq
	cF = cr
	cG = ct
	a5 = cu
	cH = cv
	goto P
a0:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto R
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if c5 == 0 {
		goto a3
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 <= 1073741823 {
		goto a4
	}
	H = f
	goto m
a3:
	da = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[19])))
	bM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[20])))
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bM, gz)
	a = m.M
	if ae == 0 {
		goto a5
	}
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = db + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	r = ae
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gE = m.G28
	if gD == gE {
		goto a8
	}
	dh = b + 68
	af = r
	K = 0
	di = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dj = 0
	h = Fn628(m, af, dh, di, dj)
	a = m.M
	if K == dj {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto B
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = do
	if h == do {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[21])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if ds == 0 {
		goto ba
	}
	gH = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	k = gH
bb:
	if k != 0 {
		goto bc
	}
	F = h
	G = 271
	goto b
a4:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	cJ = f
	cK = c9
	bo = f
	goto aN
a5:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto U
	}
	gA = m.G17
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto w
U:
	bN = Fn635(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	if bN == 0 {
		goto w
	}
	r = bN
	goto a7
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
be:
	de = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	dh = b + 64
	af = a0
	K = bO
	di = 2
	goto a9
ba:
	gI = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	k = gI
	goto bb
bc:
	gJ = m.G23
	if k == gJ {
		goto W
	}
	gK = m.G24
	if k == gK {
		goto W
	}
	gL = m.G5
	if k != gL {
		goto bg
	}
W:
	gM = m.G23
	dv = base.B2i32(k == gM)
bh:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if dv != 0 {
		goto bi
	}
	e = h
C:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	dF = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[19])))
	bP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[22])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bP, gQ)
	a = m.M
	if ah == dE {
		goto bj
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		n = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG + 1
	n = ah
Y:
	dJ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[23])))
	gV = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bQ, gV)
	a = m.M
	if ai == 0 {
		goto bk
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dK {
		p = ai
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dK + 1
	p = ai
Z:
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g0 = m.G28
	if gZ == g0 {
		goto bl
	}
	L = 0
	aj = p
	dR = b + 64 | 4
	dS = -2147483645
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	dT = 0
	ak = Fn628(m, aj, dR, dS, dT)
	a = m.M
	if L == dT {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if ak == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g2 = m.G28
	if g1 == g2 {
		goto bn
	}
	d2 = b + 68
	N = 0
	d3 = -2147483646
	al = n
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	g3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	d4 = 0
	i = Fn628(m, al, d2, d3, d4)
	a = m.M
	if N == d4 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto ab
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto ac
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	if i != 0 {
		goto bp
	}
	F = e
	G = 273
	goto b
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, hJ, b+64, int32(-2147483644), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if fv == 0 {
		goto bs
	}
	aO = e
	aP = g
	aQ = fv
	aR = i
	aS = c
	aT = j
	goto N
bt:
	cd = 0
	Fn667(m, ap, cd, cd, cd)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto ae
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ft
	if ft != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	u = g
	v = 284
	w = j
	goto a
af:
	cc = 0
	if b4 == cc {
		aA = b3
		aB = b5
		aC = b6
		aD = cc
		aE = b7
		aF = b8
		aG = b9
		aH = ca
		aI = cb
		goto q
	}
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = cc
	av = b7
	aw = b8
	ax = b9
	ay = ca
	az = cb
	goto M
bg:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dt <= du {
		dv = du
		goto bh
	}
	ag = 0
	b3 = h
	b4 = k
	b5 = ag
	b6 = ag
	b7 = 271
	b8 = ag
	b9 = ag
	ca = ag
	cb = dt
	goto af
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dy + 1
bu:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a1 = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto ag
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if a1 == 0 {
		F = h
		G = 272
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dC {
		e = a1
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dD
	if dD != 0 {
		e = a1
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = a1
	goto C
bj:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto ah
	}
	gR = m.G17
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dH, gS)
	a = m.M
	if gT != 0 {
		goto bv
	}
	F = e
	G = 273
	goto b
ah:
	dI = Fn635(m, bP)
	a = m.M
	if dI != 0 {
		n = dI
		goto Y
	}
	F = e
	G = 273
	goto b
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bk:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bw
	}
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dL, gX)
	a = m.M
	if gY == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dM = Fn635(m, bQ)
	a = m.M
	if dM == 0 {
		goto x
	}
	p = dM
	goto Z
bl:
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dN + 1
bx:
	dO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dO {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dO + 1
by:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	L = bS
	aj = bR
	dR = b + 64
	dS = 4
	goto bm
bn:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dY + 1
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dZ + 1
bA:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	d2 = b + 64
	N = a2
	d3 = 3
	al = bT
	goto bo
bp:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eb + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a3 = 0
	c = m.Env.PyObject_VectorcallMethod(m, g5, b+64, int32(-2147483646), a3)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto ak
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	if c == 0 {
		cx = a3
		cy = 275
		goto y
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[27])))
	if g7 == 0 {
		goto bC
	}
	g8 = m.G23
	if c == g8 {
		goto al
	}
	g9 = m.G24
	if c == g9 {
		goto al
	}
	ha = m.G5
	if c != ha {
		goto bD
	}
al:
	hb = m.G23
	eg = base.B2i32(c == hb)
bE:
	if eg == 0 {
		hc = m.G1
		hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[28])))
		bU = 0
		he = m.G44
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		Fn667(m, hf, hd, bU, bU)
		a = m.M
		cx = bU
		cy = 277
		goto y
	}
bC:
	eh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[19])))
	bV = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[22])))
	hh = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bV, hh)
	a = m.M
	if am == 0 {
		goto bF
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ei {
		o = am
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ei + 1
	o = am
am:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bG:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if O != 0 {
		goto bH
	}
	eo = 0
	bf = e
	bg = eo
	bh = i
	bi = c
	bj = o
	bk = 279
	bl = eo
	bm = bW
	goto a2
bD:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ee <= ef {
		eg = ef
		goto bE
	}
	u = 0
	v = 277
	w = ee
	goto a
bF:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bI
	}
	hi = m.G17
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, ej, hj)
	a = m.M
	if hk == 0 {
		cw = a3
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	ek = Fn635(m, bV)
	a = m.M
	if ek == 0 {
		cw = a3
		goto z
	}
	o = ek
	goto am
bH:
	hn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ho = m.G28
	if hn == ho {
		goto bJ
	}
	P = 0
	an = o
	et = -2147483646
	eu = b + 68
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hq
	ev = 0
	g = Fn628(m, an, eu, et, ev)
	a = m.M
	if P == ev {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	ey = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	if g == 0 {
		cw = eA
		goto z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eD + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eE = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto aq
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	if Q != 0 {
		goto bM
	}
	u = g
	v = 280
	w = eE
	goto a
bJ:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ep {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ep + 1
bN:
	eq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eq + 1
bO:
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	P = bY
	an = bX
	et = 3
	eu = b + 64
	goto bK
bM:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eH + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if j == 0 {
		u = g
		v = 281
		w = Q
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eK {
		goto at
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eL
	if eL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
bQ:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eN
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, hw, b+64, int32(-2147483647), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto au
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if s == 0 {
		u = g
		v = 283
		w = j
		goto a
	}
	bZ = 283
	eQ = 0
	eR = m.Env.PyObject_Size(m, i)
	a = m.M
	if eR == -1 {
		ce = e
		cf = s
		cg = i
		ch = c
		ci = bZ
		cj = g
		ck = j
		cl = eQ
		goto L
	}
	R = m.Env.PyLong_FromSsize_t(m, eR)
	a = m.M
	if R == 0 {
		ce = e
		cf = s
		cg = i
		ch = c
		ci = bZ
		cj = g
		ck = j
		cl = eQ
		goto L
	}
	eS = 0
	eT = Fn791(m, s, R)
	a = m.M
	if !(eS <= eT) {
		aq = e
		ar = s
		as = i
		at = c
		au = R
		av = bZ
		aw = g
		ax = j
		ay = eS
		az = 0
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if eT == 0 {
		goto bq
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[34])))
	q = Fn619(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q == 0 {
		u = g
		v = 284
		w = j
		goto a
	}
	hz = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[35])))
	hA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eZ == 0 {
		goto bR
	}
	hB = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, q, eY)
	a = m.M
	l = hB
bS:
	if l != 0 {
		goto bT
	}
	e0 = 0
	a6 = e
	a7 = g
	a8 = q
	a9 = i
	ba = c
	bb = e0
	bc = 284
	bd = j
	be = e0
	goto O
bR:
	hC = m.Env.PyObject_GetAttr(m, q, eY)
	a = m.M
	l = hC
	goto bS
bT:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto ax
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ax:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
bU:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, hE, b+64, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto ay
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	if e5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	e6 = 284
	if S == 0 {
		e7 = 0
		cm = e
		cn = e7
		co = i
		cp = c
		cq = b0
		cr = e6
		cs = g
		ct = j
		cu = l
		cv = e7
		goto A
	}
	ao = 0
	T = Fn792(m, i, ao, b+124, ao, ao, ao)
	a = m.M
	if T == 0 {
		cm = e
		cn = S
		co = i
		cp = c
		cq = ao
		cr = e6
		cs = g
		ct = j
		cu = l
		cv = 0
		goto A
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto az
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	hF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hG = m.G28
	if hF == hG {
		goto bV
	}
	fe = b + 68
	a4 = 0
	ff = -2147483648
	U = l
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	hH = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		fp = a4
		fq = U
		fr = T
		goto bX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fg + 1
bY:
	ap = m.Env.PyObject_Vectorcall(m, U, fe, ff, t)
	a = m.M
	Fn602(m, a4)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aA
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fj {
		goto aB
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fk
	if fk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto aC
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	fo = 0
	if ap != 0 {
		goto bt
	}
	fp = fo
	fq = fo
	fr = fl
bX:
	b3 = e
	b4 = fp
	b5 = i
	b6 = c
	b7 = 284
	b8 = g
	b9 = j
	ca = fq
	cb = fr
	goto af
bV:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fa {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fa + 1
bZ:
	fb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fb {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fb + 1
b0:
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	fe = b + 64
	a4 = b2
	ff = 1
	U = b1
	goto bW
bs:
	u = g
	v = 286
	w = j
	goto a
a1:
	cm = aA
	cn = 0
	co = aB
	cp = aC
	cq = aD
	cr = aE
	cs = aF
	ct = aG
	cu = aH
	cv = aI
	goto A
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eq
	g8 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 18680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 102944
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, an+102398, b)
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
	Fn863(m, bH+18662, 15, bH+2432)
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
	Fn863(m, d6+18662, e, d6+2432)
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
	Fn863(m, d3+18662, d0, d3+2432)
	a = m.M
	d7 = dZ
	d8 = c
	goto G
J:
	cC = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[42])))
	aW = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[43])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[44])))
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
	Fn863(m, dW+18662, dT, dW+2432)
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
	cw = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[44])))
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
	co = m.G23
	aS = base.B2i32(o == co)
	if o == co {
		av = aS
		goto u
	}
	fU = m.G24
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
	eQ = m.G23
	if h == eQ {
		goto Q
	}
	eR = m.G24
	if h == eR {
		goto Q
	}
	eS = m.G5
	if h != eS {
		goto aO
	}
Q:
	eT = m.G23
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
	al = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[41])))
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
	eL = m.G24
	bs = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < bs {
		goto aV
	}
	eM = m.G24
	*(*int32)(unsafe.Add(a, uint32(eM))) = bs + 1
aV:
	eN = m.G24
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
	eO = m.G24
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
	es = Fn910(m, l3, l1+l2<<2, b+64, b+96, l2, aH, er+18680)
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
	ah = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[41])))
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
	ey = m.G24
	bi = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bi {
		goto a4
	}
	ez = m.G24
	*(*int32)(unsafe.Add(a, uint32(ez))) = bi + 1
a4:
	bj = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 18680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 102944
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aj+102398, b+32)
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
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[49])))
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
	e2 = m.G23
	if l == e2 {
		goto S
	}
	e3 = m.G24
	if l == e3 {
		goto S
	}
	e4 = m.G5
	if l != e4 {
		goto a9
	}
S:
	e5 = m.G23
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
	e8 = m.G23
	if i == e8 {
		goto U
	}
	e9 = m.G24
	if i == e9 {
		goto U
	}
	fa = m.G5
	if i != fa {
		goto bc
	}
U:
	fb = m.G23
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
	fd = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[49])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[45])))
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
	fs = m.G11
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[50])))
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
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	O = Fn866(m, fI, b+68, -2147483647)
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
	Fn911(m, O)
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
	fg = m.G23
	if n == fg {
		goto Z
	}
	fh = m.G24
	if n == fh {
		goto Z
	}
	fi = m.G5
	if n != fi {
		goto bn
	}
Z:
	fj = m.G23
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
	fl = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[42])))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[43])))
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
	fn = m.G17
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
	b5 = Fn865(m, aQ)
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
	ft = m.G25
	if aR != ft {
		goto br
	}
	fu = m.G25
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
	fx = m.G22
	if aR == fx {
		fy = m.G22
		fz = *(*int32)(unsafe.Add(a, uint32(fy)+44))
		fA = m.T0[fz].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		at = fA
		goto ac
	}
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[46])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[42])))
	aU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[43])))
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
	fY = m.G17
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
	cv = Fn865(m, aU)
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
	f8 = m.G17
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
	cF = Fn865(m, aW)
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
	cK = Fn912(m, d, D)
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
	gk = m.G28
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
	cZ = Fn866(m, T, cX, cY)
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
	gl = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[42])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[43])))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[45])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[51])))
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
	gn = m.G17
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
	c7 = Fn865(m, aZ)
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
	dc = Fn912(m, d, E)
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
	gv = m.G23
	if i == gv {
		goto aq
	}
	gw = m.G24
	if i == gw {
		goto aq
	}
	gx = m.G5
	if i != gx {
		goto bK
	}
aq:
	gy = m.G23
	dp = base.B2i32(i == gy)
bL:
	if dp != 0 {
		goto bM
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	dr = 40
	gR = m.G6
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	X = Fn866(m, gS, b+68, -2147483647)
	a = m.M
	if X == dq {
		e = dr
		f = d
		g = c
		goto a
	}
	Fn911(m, X)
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
	gz = m.G11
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
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[47])))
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
	gA = m.G25
	if a0 != gA {
		goto bP
	}
	gB = m.G25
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
	gE = m.G22
	if a0 == gE {
		gF = m.G22
		gG = *(*int32)(unsafe.Add(a, uint32(gF)+44))
		gH = m.T0[gG].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		ax = gH
		goto as
	}
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[46])))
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
	gN = m.G15
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	W = Fn866(m, gO, b+68, -2147483647)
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
	Fn911(m, W)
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
	gX = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[42])))
	a1 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[45])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[53])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[54])))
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
	Fn863(m, dS+18662, 42, dS+2432)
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
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, dB, g0)
	a = m.M
	if g1 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dC = Fn865(m, a1)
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
	g7 = m.G28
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
	dN = Fn866(m, Z, dL, dM)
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
func Fn1109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eo = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eo
	hb = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 69953
	eC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aG
	}
	bi = R + 4913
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
	bk = R + 21592
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, R+102398, b)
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
	Fn956(m, bn+69934, 200, bn+2608)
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
	Fn956(m, ee+69934, aq, ee+2608)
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
	Fn956(m, d8+69934, ae, d8+2608)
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
	Fn956(m, d0+69934, h, d0+2608)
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
	eP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[59])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[60])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[61])))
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
	Fn956(m, bu+69934, 204, bu+2608)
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
	bo = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[58])))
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
	eL = m.G23
	if k == eL {
		goto P
	}
	eM = m.G24
	if k == eM {
		goto P
	}
	eN = m.G5
	if k != eN {
		goto aU
	}
P:
	eO = m.G23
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
	bg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[57])))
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
	eq = Fn1096(m, l3, l1+l2<<2, b+64, b+56, l2, aF, ep+69953)
	a = m.M
	if eq < 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != 0 {
		aI = a6
		goto aY
	}
	er = m.G24
	a7 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < a7 {
		goto aZ
	}
	es = m.G24
	*(*int32)(unsafe.Add(a, uint32(es))) = a7 + 1
aZ:
	a8 = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 69953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 102944
	eu = m.G15
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, at+102398, b+32)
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
	ex = m.G24
	bd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < bd {
		goto a3
	}
	ey = m.G24
	*(*int32)(unsafe.Add(a, uint32(ey))) = bd + 1
a3:
	be = m.G24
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
	bi = R + 5666
	goto aH
aI:
	bj = 1
	goto aJ
aK:
	bk = R + 102944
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
	cu = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[57])))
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
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[57])))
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
	eR = m.G17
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
	bB = Fn959(m, aM)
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
	eY = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[62])))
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
	e4 = m.G28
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
	t = Fn966(m, ah, bM, bN)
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
	e0 = m.G17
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
	bH = Fn959(m, aO)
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
	e5 = m.G23
	if t == e5 {
		goto Y
	}
	e6 = m.G24
	if t == e6 {
		goto Y
	}
	e7 = m.G5
	if t != e7 {
		goto bj
	}
Y:
	e8 = m.G23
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
	b2 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[58])))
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
	fh = m.G23
	if f == fh {
		goto ab
	}
	fi = m.G24
	if f == fi {
		goto ab
	}
	fj = m.G5
	if f != fj {
		goto bo
	}
ab:
	fk = m.G23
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
	b9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[63])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[58])))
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
	ci = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[64])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[65])))
	fw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fw)+64))
	if cn == 0 {
		goto bx
	}
	aS = 206
	fx = m.G1
	fy = m.Env.Py_EnterRecursiveCall(m, fx+10679)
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
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+42561)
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
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[58])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[58])))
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
	fO = m.G23
	if o == fO {
		goto ai
	}
	fP = m.G24
	if o == fP {
		goto ai
	}
	fQ = m.G5
	if o != fQ {
		goto bC
	}
ai:
	fR = m.G23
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
	cH = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[57])))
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
	fS = m.G23
	cE = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cE {
		goto bI
	}
	fT = m.G23
	*(*int32)(unsafe.Add(a, uint32(fT))) = cE + 1
bI:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = m.G23
	if 1073741823 < cF {
		i = fU
		goto v
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	fV = m.G23
	if cG != 0 {
		i = fV
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fW = m.G23
	i = fW
	goto v
bF:
	f0 = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	B = f0
	goto bG
bH:
	f1 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[66])))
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
	f5 = m.G23
	if p == f5 {
		goto al
	}
	f6 = m.G24
	if p == f6 {
		goto al
	}
	f7 = m.G5
	if p != f7 {
		goto bM
	}
al:
	f8 = m.G23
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
	c2 = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[67])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[57])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[66])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[66])))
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
	gk = m.G23
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < cZ {
		goto bY
	}
	gl = m.G23
	*(*int32)(unsafe.Add(a, uint32(gl))) = cZ + 1
bY:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	gm = m.G23
	if 1073741823 < c0 {
		e = gm
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	gn = m.G23
	if c1 != 0 {
		e = gn
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gp = m.G23
	e = gp
	goto w
bP:
	gt = m.Env.PyObject_GetAttr(m, c, c2)
	a = m.M
	q = gt
	goto bQ
bR:
	gu = m.G23
	if q == gu {
		goto ap
	}
	gv = m.G24
	if q == gv {
		goto ap
	}
	gw = m.G5
	if q != gw {
		goto bZ
	}
ap:
	gx = m.G23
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
	c8 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[68])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[59])))
	aU = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[69])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[70])))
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
	gF = m.G17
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
	df = Fn959(m, aU)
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
	gN = m.G28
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
	v = Fn966(m, ak, dm, dn)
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
	gO = m.G23
	if v == gO {
		goto ax
	}
	gP = m.G24
	if v == gP {
		goto ax
	}
	gQ = m.G5
	if v != gQ {
		goto cg
	}
ax:
	gR = m.G23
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
	gS = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[59])))
	aX = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[71])))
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
	dC = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[68])))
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
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dA, gV)
	a = m.M
	if gW == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dB = Fn959(m, aX)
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
	g2 = m.G28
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
	Z = Fn966(m, am, dI, dJ)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[68])))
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
	g6 = m.G23
	dS = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dS {
		goto ct
	}
	g7 = m.G23
	*(*int32)(unsafe.Add(a, uint32(g7))) = dS + 1
ct:
	dT = *(*int32)(unsafe.Add(a, uint32(e)))
	g8 = m.G23
	if 1073741823 < dT {
		x = g8
		goto h
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	g9 = m.G23
	if dU != 0 {
		x = g9
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ha = m.G23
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
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fP
	hY = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT + 21592
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, aT+102398, b+64)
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
	Fn3000(m, fN+49763, 54, fN+1307)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba + 50120
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba + 21592
	hV = m.G15
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, ba+102398, b+96)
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
	cb = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[74])))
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
	Fn3000(m, fw+49763, Q, fw+1307)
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
	fW = Fn3046(m, l3, b0, b+128, b+144, l2, aS, fV+50120)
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
	fR = Fn3046(m, l3, b0, b+128, b+144, l2, aS, fQ+50120)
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
	cg = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[74])))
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
	ga = m.G10
	ab = Fn3005(m, ga, b+132, -2147483647)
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
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+60018, b)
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
	gl = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[75])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[76])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[77])))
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
	gw = m.G28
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
	gx = Fn3005(m, am, cU, cT)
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
	c6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[78])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[75])))
	bt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[80])))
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
	gn = m.G17
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cK, gp)
	a = m.M
	if gq == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cL = Fn3002(m, bq)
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
	gD = m.G17
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, df, gE)
	a = m.M
	if gF == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dg = Fn3002(m, bt)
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
	gQ = m.G20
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
	gW = m.G20
	if af == gW {
		ar = aX
		goto h
	}
	goto g
bC:
	dK = m.G1
	Fn3000(m, dK+49763, 74, dK+1307)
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
	g1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[75])))
	bE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[81])))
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
	g7 = m.G28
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
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g9
	au = Fn3005(m, at, d8, d7)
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
	Fn3055(m, au)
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
	g3 = m.G17
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, d1, g4)
	a = m.M
	if g5 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	d2 = Fn3002(m, bE)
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
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[83])))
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
	he = m.G25
	if hd == he {
		e = a2
		goto b0
	}
	eq = 0
	hf = Fn3056(m, b+156)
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
	ah = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[84])))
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
	hS = m.G15
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, hR+60018, b+32)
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
	eT = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[74])))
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
	ez = Fn3057(m, hm)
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
	eJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[74])))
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
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, hw+7323, b+48)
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[85])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[86])))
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
	hK = m.G15
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if eV != 0 {
		goto ci
	}
	eZ = 37310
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[85])))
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
	eZ = 7323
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
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eN
	g7 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	eW = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto an
	}
	bz = J + 4913
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 2 {
		goto ap
	}
	bA = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	eX = m.G15
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, J+102398, b)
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
	Fn3161(m, eL+74443, 1074, eL+811)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 21592
	g4 = m.G15
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, aB+102398, b+32)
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
	m.Env.PyErr_SetString(m, e2, e0+42410)
	a = m.M
	e = d
	f = 1084
a:
	ej = m.G1
	Fn3161(m, ej+74443, f, ej+811)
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
	eP = Fn3268(m, l3, l1+l2<<2, b+64, b+96, l2, aI, eO+78734)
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
	bz = J + 5666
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
	am = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	aT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[93])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[94])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[95])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[96])))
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
	fc = m.G17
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
	bV = Fn3164(m, aV)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[97])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[98])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[97])))
	ca = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[100])))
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
	fu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[94])))
	aX = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[101])))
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
	fw = m.G17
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
	cn = Fn3164(m, aX)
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
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[102])))
	cr = Fn3355(m, l, fA)
	a = m.M
	if 0 <= cr {
		goto be
	}
	e = d
	f = 1090
	goto a
bf:
	fJ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[103])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[104])))
	fC = m.G5
	if aY == fC {
		goto bj
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(cs)+84))
	fE = m.G11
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
	fH = m.G35
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	Q = Fn3151(m, fI, b+68, -2147483647, ct)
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
	Fn3198(m, Q, cw, cw)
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
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[97])))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[105])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[106])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[97])))
	cM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[107])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[108])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[97])))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[109])))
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
	cX = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[110])))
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
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[111])))
	I = Fn3143(m, gd)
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
	ga = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[113])))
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
	db = Fn3384(m, y, I)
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[114])))
	k = Fn3143(m, gf)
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
	p = Fn3385(m, dg)
	a = m.M
	if p == 0 {
		goto Z
	}
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[111])))
	i = Fn3143(m, gh)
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[115])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[116])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[114])))
	t = Fn3143(m, gH)
	a = m.M
	if t == 0 {
		h = U
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gJ = m.G28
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
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	W = Fn3151(m, V, dK, dL, 0)
	a = m.M
	Fn3129(m, a8)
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
	Fn3198(m, W, dO, dO)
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
	gi = m.G11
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
	gw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	dl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	gz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	R = Fn3309(m, b+64, 4, gy+gz+36, dl<<25>>31+int32(uint32(dl)>>2)&7)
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
	gj = m.G25
	if a1 != gj {
		goto bP
	}
	gk = m.G25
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
	gn = m.G22
	if a1 == gn {
		gp = m.G22
		gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
		gr = m.T0[gq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ap = gr
		goto ad
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[120])))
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
	gB = m.G28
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
	T = Fn3151(m, S, du, dv, 0)
	a = m.M
	Fn3129(m, a5)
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
	Fn3198(m, T, dA, dA)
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[121])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[122])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[123])))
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
	dZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[124])))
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
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a0, b, V, s, W, D, X, E, Y, F, Z, a1, a2, G, aa int32
	var H, ab, I, ac, t, a3, a4, a5, a6, a7, ad, ae, J, K, a8, L int32
	var N, g, h, a9, ba, bb, bc, af, c, ag, bd, d, be, bf, bg, bh int32
	var ah, ai, bi, O, aj, bj, bk, ak, bl, P, bm, l, al, am, bn, bo int32
	var bp, an, e, bq, br, Q, R, ao, ap, aq, ar, n, i, as, at, u int32
	var au, av, aw, ax, ay, az, aA, bs, aB, bt, aC, bu, bv, j, S, bw int32
	var bx, by, aD, aE, aF, aG, aH, T, aI, aJ, v, o, p, aK, k, f int32
	var aL, aM, w, aN, aO, x, aP, aQ, y, aR, aS, q, z, bz, bA, bB int32
	var A, aT, aU, B, aV, aW, C, aX, aY, aZ, r int32
	var bC, bD int64
	_, _ = a5, bB
	U = 0
	a0 = m.G0
	b = a0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	if l3 == U {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 9519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+102398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	aZ = m.G1
	Fn3936(m, aZ+9506, 140, aZ+2554)
	a = m.M
	r = 0
e:
	m.G0 = b + 112
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 9519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21592
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, z+102398, b+32)
	a = m.M
	goto c
D:
	q = h + 2
	goto a
E:
	q = h + 3
	goto a
F:
	q = l2 + K
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
G:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	be = m.G23
	if c == be {
		goto q
	}
	bf = m.G24
	if c == bf {
		goto q
	}
	bg = m.G5
	if c != bg {
		goto H
	}
q:
	bh = m.G23
	ai = base.B2i32(c == bh)
I:
	if ai != 0 {
		goto J
	}
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[127])))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		k = c
		f = O
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[127])))
	k = c
	f = bk
j:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		r = f
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		r = f
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = f
	goto e
s:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		N = l2
		goto K
	}
	J = b + 64 + l2<<2
	K = 0
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a8 == 0 {
		goto F
	}
	L = K + 1
	if ae^L != 3 {
		J = J + 4
		K = L
		goto L
	}
	N = l2 + L
K:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 64 + N<<2
	h = N
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a9 == 0 {
		q = h
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ba != 0 {
		goto N
	}
	q = h + 1
	goto a
A:
	a6 = m.G1
	a7 = Fn3991(m, l3, W, b+80, b+64, l2, s, a6+9519)
	a = m.M
	if a7 < 0 {
		goto c
	}
	goto s
n:
	if l2 != 3 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a1 = m.G1
	a2 = Fn3991(m, l3, W, b+80, b+64, l2, s, a1+9519)
	a = m.M
	if a2 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto o
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto p
N:
	bb = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bb == 0 {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bc == 0 {
		goto E
	}
	af = h + 4
	if af != 3 {
		g = g + 16
		h = af
		goto M
	}
	goto f
b:
	aK = m.G1
	Fn3936(m, aK+9506, p, aK+2554)
	a = m.M
	k = o
	f = 0
	goto j
H:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto I
	}
	o = c
	p = 141
	goto b
J:
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[128])))
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[129])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if l == 0 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		e = l
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	e = l
t:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G28
	if bq == br {
		goto V
	}
	n = e
	i = 0
	as = b + 84
	at = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	u = Fn3935(m, n, as, at)
	a = m.M
	if i == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if u != 0 {
		goto X
	}
	o = c
	p = 143
	goto b
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Y
	}
	o = c
	p = 143
	goto b
v:
	an = Fn3943(m, P)
	a = m.M
	if an != 0 {
		e = an
		goto t
	}
	o = c
	p = 143
	goto b
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
V:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	n = Q
	i = R
	as = b + 80
	at = 2
	goto W
X:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
ab:
	bs = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[130])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aC == 0 {
		goto ac
	}
	bu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	j = bu
ad:
	if j == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	S = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aD = m.Env.PyObject_VectorcallMethod(m, by, b+80, int32(-2147483642), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if aD == 0 {
		goto af
	}
	k = u
	f = aD
	goto j
ac:
	bv = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	j = bv
	goto ad
g:
	o = u
	p = v
	goto b
ae:
	T = 144
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		v = T
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		v = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = T
	goto g
af:
	v = 144
	goto g
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7217(m, l0)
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
	hl = m.G30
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
	*(*int32)(unsafe.Add(a, uint32(b))) = eP + 38916
	hB = m.G6
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	T = m.Env.PyObject_CallFunction(m, hC, eP+21592, b)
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
	Fn7208(m, eV+92072, c, eV+924)
	a = m.M
	goto d
aU:
	Fn7227(m, l0+16)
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
	he = m.G28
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
	ap = Fn7234(m, ao, d7, d8)
	a = m.M
	Fn7196(m, ba)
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
	ec = Fn7304(m, l0, ap, b+44)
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
	ha = m.G28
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
	hb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hc
	K = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[136])))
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
	g4 = m.G28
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
	ah = Fn7234(m, ag, ds, dt)
	a = m.M
	Fn7196(m, a3)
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
	dx = Fn7304(m, l0, ah, b+44)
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
	f4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[137])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[138])))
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
	ga = m.G28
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
	F = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[139])))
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
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[140])))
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
	bW = Fn7304(m, l0, aa, b+44)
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
	fw = m.G9
	fx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[141])))
	if bF == fw {
		goto bf
	}
	fy = m.G33
	if bF != fy {
		goto bg
	}
bf:
	fz = Fn7303(m, aD, bG)
	a = m.M
	e = fz
bh:
	if e == 0 {
		c = bt
		goto a
	}
	fB = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[142])))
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
	V = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[143])))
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
	ff = m.G23
	if s == ff {
		goto ac
	}
	fg = m.G24
	if s == fg {
		goto ac
	}
	fh = m.G5
	if s != fh {
		goto bk
	}
ac:
	fi = m.G23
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
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	m.Env.PyErr_SetString(m, e2, e0+56199)
	a = m.M
	c = bq
	goto a
bm:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	e3 = m.G9
	e4 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[144])))
	if br == e3 {
		goto bn
	}
	e5 = m.G33
	if br != e5 {
		goto bo
	}
bn:
	e6 = Fn7303(m, ay, bs)
	a = m.M
	f = e6
bp:
	bt = 11
	if f == 0 {
		c = bt
		goto a
	}
	e8 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[142])))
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
	fb = m.G22
	if az == fb {
		goto t
	}
	fc = m.G25
	if az != fc {
		goto br
	}
	if f == U {
		goto q
	}
	goto t
br:
	fd = m.G11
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
	fq = m.G23
	if t == fq {
		goto ae
	}
	fr = m.G24
	if t == fr {
		goto ae
	}
	fs = m.G5
	if t != fs {
		goto bt
	}
ae:
	ft = m.G23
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
	fn = m.G22
	if aB == fn {
		goto r
	}
	fo = m.G25
	if aB != fo {
		goto bv
	}
	if f != V {
		goto r
	}
	W = 1
	goto s
bv:
	fp = m.G11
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
	Y = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[145])))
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
	fE = m.G22
	if aE == fE {
		goto p
	}
	fF = m.G25
	if aE != fF {
		goto by
	}
	if e == X {
		goto n
	}
	goto p
by:
	fG = m.G11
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
	fI = m.G23
	if u == fI {
		goto ai
	}
	fJ = m.G24
	if u == fJ {
		goto ai
	}
	fK = m.G5
	if u != fK {
		goto bz
	}
ai:
	fL = m.G23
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
	fQ = m.G22
	if aG == fQ {
		goto u
	}
	fR = m.G25
	if aG != fR {
		goto bD
	}
	if e != Y {
		goto u
	}
	Z = 1
	goto v
bD:
	fS = m.G11
	if aG != fS {
		goto u
	}
	if e != Y {
		goto bB
	}
	Z = 1
	goto v
bC:
	fT = m.G23
	if v == fT {
		goto ak
	}
	fU = m.G24
	if v == fU {
		goto ak
	}
	fV = m.G5
	if v != fV {
		goto bE
	}
ak:
	fW = m.G23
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
	f6 = m.G17
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b7, f7)
	a = m.M
	if f8 != 0 {
		goto bG
	}
	c = 12
	goto a
am:
	b8 = Fn7249(m, aJ)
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
	cp = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[146])))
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
	gh = m.G23
	if p == gh {
		goto ao
	}
	gi = m.G24
	if p == gi {
		goto ao
	}
	gj = m.G5
	if p != gj {
		goto bM
	}
ao:
	gk = m.G23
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
	gl = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[137])))
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[147])))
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
	gn = m.G17
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, cy, gp)
	a = m.M
	if gq != 0 {
		goto bR
	}
	c = 14
	goto a
ar:
	cz = Fn7249(m, aM)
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
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[142])))
	gs = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[148])))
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
	gu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[145])))
	gv = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[149])))
	gw = m.Env.PyDict_SetItem(m, q, gu, gv)
	a = m.M
	if gw < aN {
		g = aN
		h = q
		i = av
		goto b
	}
	gx = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[141])))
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
	cF = Fn7303(m, q, G)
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
	cK = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[150])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[151])))
	cN = Fn7305(m, j, gG, 80)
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
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[152])))
	cO = Fn7305(m, j, gI, 443)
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
	cR = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[146])))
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
	H = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[153])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[154])))
	c0 = m.Env.PyObject_VectorcallMethod(m, gV, b+16, int32(-2147483647), H)
	a = m.M
	Fn7196(m, ae)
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
	cV = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[155])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[156])))
	B = Fn7306(m, gX)
	a = m.M
	if B == 0 {
		c = 19
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gZ = m.G28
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
	g1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	I = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[136])))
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
	Fn7196(m, aw)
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
	Fn7227(m, l0+16)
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
	hr = m.G20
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
	hx = m.G20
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
func Fn9426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, fi, b, c, bN, fj, a4, bO, bP, bQ, S, D, a5, fk, f, bR int32
	var bS, fl, fm, bT, fn, fo, fp, fq, bU, bV, bW, a6, bX, fr, a7, fs int32
	var V, bY, bZ, ft, fu, fv, b0, t, fw, b1, fx, b2, fy, fz, u, b3 int32
	var b4, fA, fB, aq, a8, b5, b6, b7, b8, W, b9, ca, cb, fC, ar, cc int32
	var cd, ce, cf, as, d, cg, ch, fD, fE, fF, fG, ci, cj, ck, cl, at int32
	var cm, fH, fI, cn, a9, co, cp, cq, fJ, ba, fK, X, cr, cs, fL, fM int32
	var fN, ct, bb, bc, bd, be, bf, K, fO, cu, fP, cv, fQ, fR, k, bg int32
	var cw, cx, fS, Y, fT, fU, bh, fV, fW, fX, v, cy, fY, fZ, f0, f1 int32
	var f2, bi, cz, cA, cB, f3, Z, cC, cD, cE, cF, f4, bj, f5, aa, cG int32
	var cH, f6, f7, f8, cI, w, f9, cJ, ga, cK, gb, gc, l, E, cL, cM int32
	var cN, cO, gd, ge, x, cP, bk, cQ, cR, cS, ab, cT, gf, bl, gg, ac int32
	var cU, cV, gh, gi, gj, cW, y, gk, cX, gl, cY, gm, gn, p, cZ, c0 int32
	var c1, c2, gp, gq, z, c3, bm, c4, c5, c6, L, gr, bn, c7, c8, gs int32
	var gt, gu, au, gv, c9, da, gw, gx, gy, av, gz, gA, aw, db, dc, gB int32
	var gC, gD, ax, gE, gF, ay, dd, de, gG, gH, gI, az, gJ, gK, aA, df int32
	var dg, gL, gM, gN, ad, dh, gO, aB, di, gP, gQ, dj, dk, dl, dm, bo int32
	var gR, gS, aC, dn, do, gT, gU, gV, aD, gW, gX, aE, dp, dq, gY, gZ int32
	var g0, ae, dr, g1, aF, ds, g2, g3, af, g4, bp, N, g5, dt, bq, du int32
	var br, dv, g6, n, O, j, dw, dx, g7, bs, g8, ag, dy, dz, g9, ha int32
	var hb, dA, A, hc, dB, hd, dC, he, hf, r, dD, dE, hg, hh, T, U int32
	var dF, dG, bt, bu, dH, dI, aG, F, aH, P, dJ, B, dK, dL, bv, dM int32
	var dN, dO, dP, aI, dQ, hi, hj, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var Q, d0, aJ, d1, d2, d3, aK, d4, d5, bw, d6, d7, d8, hk, e, hl int32
	var R, hm, q, hn, ho, hp, ah, bx, by, d9, ea, bz, bA, eb, bB, hq int32
	var bC, ec, hr, ed, bD, ee, bE, bF, ef, eg, bG, eh, hs, o, aL, ht int32
	var hu, ei, aM, hv, bH, hw, ai, ej, ek, hx, hy, hz, el, C, hA, em int32
	var hB, en, hC, hD, s, eo, ep, eq, er, aN, es, hE, hF, et, eu, aO int32
	var ev, ew, ex, aP, ey, ez, eA, aQ, eB, eC, eD, aR, eE, eF, eG, eH int32
	var eI, eJ, eK, bI, bJ, aj, ak, al, eL, aS, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, G, H, eV, eW, eX, g, h, i, eY, eZ, aT, aU, aV int32
	var aW, aX, aY, e0, e1, bK, e2, bL, am, an, aZ, e3, e4, a0, e5, e6 int32
	var e7, e8, e9, fa, fb, hG, a1, a2, a3, bM, fc, I, J, ao, fd, fe int32
	var ff, fg, fh int32
	_ = fq
	ap = 0
	fi = m.G0
	b = fi - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	c = m.Env.PyList_New(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto aE
	}
	bN = 0
	bc = ap
	bd = 162
	be = bN
	bf = bN
N:
	bK = bc
	e2 = bd
	bL = be
	am = bf
	an = 0
aF:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aZ == 0 {
		goto k
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 == 0 {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		goto l
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
l:
	if am == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto m
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if an == 0 {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e9 {
		goto n
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fa
	if fa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	fb = m.G1
	Fn9284(m, fb+5582, e2, fb+2460)
	a = m.M
	if c != 0 {
		goto aG
	}
	I = bK
	J = bL
	ao = 0
e:
	if I == 0 {
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto o
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		goto p
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	m.G0 = b + 32
	return ao
O:
	if 1073741823 < bM {
		I = a1
		J = a2
		ao = a3
		goto e
	}
	fc = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fc
	if fc != 0 {
		I = a1
		J = a2
		ao = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = a1
	J = a2
	ao = a3
	goto e
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	bK = aU
	e2 = aT
	bL = aW
	am = aV
	an = aX
	goto aF
P:
	eZ = 0
	aT = 166
	aU = f
	aV = eZ
	aW = D
	aX = eZ
	goto f
Q:
	aT = 166
	aU = f
	aV = eY
	aW = D
	aX = 0
	goto f
a:
	aT = g
	aU = f
	aV = h
	aW = d
	aX = i
	goto f
R:
	fO = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[158])))
	fP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cv == 0 {
		goto aH
	}
	fQ = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, K, cu)
	a = m.M
	k = fQ
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	bg = 170
	if k == 0 {
		eW = bg
		eX = as
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto T
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fS = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[159])))
	fT = m.G5
	if Y != fT {
		goto aJ
	}
	fU = m.G5
	if k != fU {
		goto g
	}
	Z = 1
h:
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cE
	if Z == cE {
		goto aK
	}
	cF = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[160])))
	bj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[161])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bj, f5)
	a = m.M
	if aa == 0 {
		goto aL
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		w = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG + 1
	w = aa
V:
	f9 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[162])))
	ga = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cK == 0 {
		goto aM
	}
	gb = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, w, cJ)
	a = m.M
	l = gb
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	E = 171
	if l == 0 {
		G = E
		H = w
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto W
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cN + 1
aO:
	cO = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	x = m.Env.PyObject_VectorcallMethod(m, ge, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if cP < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
r:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if x == ab {
		eW = E
		eX = ab
		goto S
	}
	cT = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[160])))
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[161])))
	gg = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bl, gg)
	a = m.M
	if ac == 0 {
		goto aQ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		y = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU + 1
	y = ac
X:
	gk = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[162])))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if cY == 0 {
		goto aR
	}
	gm = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, y, cX)
	a = m.M
	p = gm
aS:
	if p != 0 {
		goto aT
	}
	g = 172
	h = ab
	i = y
	goto a
aE:
	fj = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	bO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bO + 1
aU:
	fh = 16
	bP = b + fh
	bQ = 0
	S = bQ
	D = bQ
	a5 = fh
aV:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(fk+a5)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bR + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = m.G11
	if bS == fl {
		goto Y
	}
	fm = m.G5
	if f == fm {
		goto Y
	}
	bT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fn
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, bT+21363, b)
	a = m.M
	bU = 0
	aT = 165
	aU = S
	aV = bU
	aW = D
	aX = bU
	goto f
aX:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < co {
		goto Z
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cp
	if cp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Z:
	cq = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[160])))
	ba = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[161])))
	fK = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, ba, fK)
	a = m.M
	if X == 0 {
		goto aY
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cr + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	K = X
	goto R
Y:
	if S == 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a6
	bX = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[160])))
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[161])))
	fs = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a7, fs)
	a = m.M
	if V == a6 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		t = V
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bY + 1
	t = V
aa:
	fw = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[166])))
	fx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if b2 == 0 {
		goto a1
	}
	fy = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, t, b1)
	a = m.M
	u = fy
a2:
	if u == 0 {
		eY = t
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto ab
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	fA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fB = m.G28
	if fA == fB {
		goto a3
	}
	W = u
	b9 = 0
	ca = -2147483647
	cb = bP
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	fC = Fn9278(m, W, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fC
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ar == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ce {
		goto ac
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cf
	if cf != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	as = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == as {
		eY = as
		goto Q
	}
	if D == 0 {
		goto u
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fD = m.G23
	if d == fD {
		goto ad
	}
	fE = m.G24
	if d == fE {
		goto ad
	}
	fF = m.G5
	if d != fF {
		goto a5
	}
ad:
	fG = m.G23
	ck = base.B2i32(d == fG)
a6:
	if ck == 0 {
		goto ae
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cl <= at {
		goto af
	}
	if at <= cl>>1 {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 1
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(fH+at<<2))) = d
ae:
	cn = a5 + 4
	if cn != 28 {
		S = f
		D = d
		a5 = cn
		goto aV
	}
	goto aX
a0:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a8
	}
	ft = m.G17
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bZ, fu)
	a = m.M
	if fv == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b0 = Fn9297(m, a7)
	a = m.M
	if b0 == 0 {
		goto P
	}
	t = b0
	goto aa
a1:
	fz = m.Env.PyObject_GetAttr(m, t, b1)
	a = m.M
	u = fz
	goto a2
a3:
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto ag
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	W = a8
	b9 = aq
	ca = 2
	cb = b + 12
	goto a4
a5:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ci <= cj {
		ck = cj
		goto a6
	}
	g = 167
	h = 0
	i = ci
	goto a
af:
	fI = m.Env.PyList_Append(m, c, d)
	a = m.M
	if fI != -1 {
		goto ae
	}
	g = 167
	h = as
	i = 0
	goto a
aY:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ah
	}
	fL = m.G17
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cs, fM)
	a = m.M
	if fN != 0 {
		goto bb
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ct
	bc = f
	bd = 170
	be = d
	bf = ct
	goto N
ah:
	bb = Fn9297(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bb
	if bb != 0 {
		K = bb
		goto R
	}
	bc = f
	bd = 170
	be = d
	bf = 0
	goto N
bb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aH:
	fR = m.Env.PyObject_GetAttr(m, K, cu)
	a = m.M
	k = fR
	goto aI
S:
	g = eW
	h = eX
	i = 0
	goto a
ai:
	eV = 0
	g = 171
	h = eV
	i = eV
	goto a
c:
	g = G
	h = 0
	i = H
	goto a
bc:
	f3 = m.Env.PyUnicode_Equal(m, k, Y)
	a = m.M
	Z = base.B2i32(f3 != 0)
	goto h
g:
	v = m.Env.PyObject_RichCompare(m, k, Y, int32(2))
	a = m.M
	if v != 0 {
		goto bd
	}
	cy = 0
	g = bg
	h = cy
	i = cy
	goto a
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fV = m.G22
	if bh == fV {
		goto g
	}
	fW = m.G25
	if bh != fW {
		goto be
	}
	if k != Y {
		goto g
	}
	Z = 1
	goto h
be:
	fX = m.G11
	if bh != fX {
		goto g
	}
	if k != Y {
		goto bc
	}
	Z = 1
	goto h
bd:
	fY = m.G23
	if v == fY {
		goto aj
	}
	fZ = m.G24
	if v == fZ {
		goto aj
	}
	f0 = m.G5
	if v != f0 {
		goto bf
	}
aj:
	f1 = m.G23
	bi = base.B2i32(v == f1)
bg:
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cz {
		goto ak
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cA
	if cA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	cB = 0
	if cB <= bi {
		Z = bi
		goto h
	}
	G = bg
	H = cB
	goto c
bf:
	f2 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bi = f2
	goto bg
al:
	g = 172
	h = ab
	i = 0
	goto a
v:
	eU = 0
	g = 175
	h = eU
	i = eU
	goto a
w:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	bp = g4
bh:
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	if N == 0 {
		goto bi
	}
	g5 = m.G5
	if N != g5 {
		goto bj
	}
bi:
	dt = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if dt != 0 {
		bp = dt
		goto bh
	}
	bq = 0
	n = bq
	O = bq
	j = bq
bk:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dw
	dx = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[160])))
	bs = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[161])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bs, g8)
	a = m.M
	if ag == dw {
		goto bl
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dy {
		A = ag
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy + 1
	A = ag
am:
	hc = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[167])))
	hd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dC == 0 {
		goto bm
	}
	he = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, A, dB)
	a = m.M
	r = he
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	if r == 0 {
		Q = A
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto an
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	hg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hh = m.G28
	if hg == hh {
		goto bo
	}
	aG = -2147483648
	F = 0
	aH = bP
	P = r
x:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	B = Fn9278(m, P, aH, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if F == dJ {
		goto y
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dK {
		goto y
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dL
	if dL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dO
	if B == dO {
		Q = bv
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP <= aI {
		goto ap
	}
	if aI <= dP>>1 {
		goto ap
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI + 1
	hi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hi+aI<<2))) = B
bq:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto aq
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dT
	if j == dT {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dV
	if dV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if O == 0 {
		goto A
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto A
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	if n == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dY {
		goto d
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dZ
	if dZ != 0 {
		goto d
	}
br:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if eS <= 1073741823 {
		goto bs
	}
	I = f
	J = d
	ao = c
	goto e
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gS = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[168])))
	if gR <= bo {
		goto bt
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn + 1
bu:
	do = bo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do
	gT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gT+bo<<2))) = aC
	aD = do
bv:
	gW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gX = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[169])))
	if gW <= aD {
		goto bw
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dp + 1
bx:
	dq = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	gY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gY+aD<<2))) = aE
	ae = dq
by:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g1 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[170])))
	if dr <= ae {
		goto ar
	}
	if ae <= dr>>1 {
		goto ar
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ds {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ds + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g2+ae<<2))) = aF
	goto w
aL:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bA
	}
	f6 = m.G17
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cH, f7)
	a = m.M
	if f8 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cI = Fn9297(m, bj)
	a = m.M
	if cI == 0 {
		goto ai
	}
	w = cI
	goto V
aM:
	gc = m.Env.PyObject_GetAttr(m, w, cJ)
	a = m.M
	l = gc
	goto aN
aP:
	bk = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cR = bk
bC:
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto r
bB:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto r
	}
	cR = cQ
	goto bC
aQ:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bD
	}
	gh = m.G17
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, cV, gi)
	a = m.M
	if gj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cW = Fn9297(m, bl)
	a = m.M
	if cW == 0 {
		goto al
	}
	y = cW
	goto X
aR:
	gn = m.Env.PyObject_GetAttr(m, y, cX)
	a = m.M
	p = gn
	goto aS
aT:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cZ {
		goto as
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c1 + 1
bE:
	c2 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	z = m.Env.PyObject_VectorcallMethod(m, gq, b+12, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c3 < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
B:
	L = 0
	if z != 0 {
		goto bG
	}
	g = 172
	h = 0
	i = L
	goto a
bF:
	bm = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c5 = bm
bI:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bH:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto B
	}
	c5 = c4
	goto bI
bG:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gr <= bn {
		goto bJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c7 + 1
bK:
	c8 = bn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c8
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gs+bn<<2))) = x
	au = c8
bL:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gv <= au {
		goto bM
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c9 + 1
bN:
	da = au + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = da
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gw+au<<2))) = z
	av = da
bO:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[173])))
	if gz <= av {
		goto bP
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = db + 1
bQ:
	dc = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	gB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gB+av<<2))) = aw
	ax = dc
bR:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[174])))
	if gE <= ax {
		goto bS
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dd + 1
bT:
	de = ax + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = de
	gG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gG+ax<<2))) = ay
	az = de
bU:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[175])))
	if gJ <= az {
		goto bV
	}
	df = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < df {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = df + 1
bW:
	dg = az + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dg
	gL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+az<<2))) = aA
	ad = dg
bX:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gO = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[176])))
	if dh <= ad {
		goto at
	}
	if ad <= dh>>1 {
		goto at
	}
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad + 1
	gP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gP+ad<<2))) = aB
bZ:
	dj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dj {
		goto au
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dk
	if dk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto av
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto w
bJ:
	gt = m.Env.PyList_Append(m, c, x)
	a = m.M
	if gt == -1 {
		G = E
		H = L
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = gu
	goto bL
bM:
	gx = m.Env.PyList_Append(m, c, z)
	a = m.M
	if gx == -1 {
		G = E
		H = L
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = gy
	goto bO
bP:
	gC = m.Env.PyList_Append(m, c, aw)
	a = m.M
	if gC == -1 {
		G = E
		H = L
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = gD
	goto bR
bS:
	gH = m.Env.PyList_Append(m, c, ay)
	a = m.M
	if gH == -1 {
		G = E
		H = L
		goto c
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = gI
	goto bU
bV:
	gM = m.Env.PyList_Append(m, c, aA)
	a = m.M
	if gM == -1 {
		G = E
		H = L
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = gN
	goto bX
at:
	gQ = m.Env.PyList_Append(m, c, aB)
	a = m.M
	if gQ == -1 {
		G = E
		H = L
		goto c
	}
	goto bZ
bt:
	gU = m.Env.PyList_Append(m, c, aC)
	a = m.M
	if gU == -1 {
		goto v
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = gV
	goto bv
bw:
	gZ = m.Env.PyList_Append(m, c, aE)
	a = m.M
	if gZ == -1 {
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = g0
	goto by
ar:
	g3 = m.Env.PyList_Append(m, c, aF)
	a = m.M
	if g3 == -1 {
		goto v
	}
	goto w
bj:
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < du {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = du + 1
b0:
	br = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dv + 1
b1:
	g6 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	n = g6
	O = N
	j = br
	goto bk
i:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aJ == d0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto C
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aK == d3 {
		goto D
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto D
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	if Q == bw {
		goto E
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if d8 == 0 {
		e = bw
		goto b2
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	e = hk
b2:
	hl = m.G4
	R = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = m.G55
	if e == R {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(hm)))
	if e == q {
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+84))
	if -1 < ho {
		goto aw
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if hp&64 == 0 {
		goto aw
	}
	if R == 0 {
		goto b3
	}
	ah = 1
	if e == R {
		o = ah
		goto b
	}
	if e == q {
		o = ah
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bx != 0 {
		goto b4
	}
	by = e
b5:
	if by == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if d9 != R {
		by = d9
		goto b5
	}
	o = ah
b:
	aL = o
F:
	ei = aL
b7:
	if ei != 0 {
		goto j
	}
	bI = 179
	bJ = 0
ax:
	aj = bI
	ak = 0
	al = bJ
b8:
	eL = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = O
	if aS == 0 {
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eM {
		goto G
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eN
	if eN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	if j == 0 {
		goto H
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eO {
		goto H
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eP
	if eP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if n == 0 {
		g = aj
		h = ak
		i = al
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		g = aj
		h = ak
		i = al
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR != 0 {
		g = aj
		h = ak
		i = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = aj
	h = ak
	i = al
	goto a
ay:
	Q = 0
	goto i
bl:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto b9
	}
	g9 = m.G17
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dz, ha)
	a = m.M
	if hb == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dA = Fn9297(m, bs)
	a = m.M
	if dA == 0 {
		goto ay
	}
	A = dA
	goto am
bm:
	hf = m.Env.PyObject_GetAttr(m, A, dB)
	a = m.M
	r = hf
	goto bn
bo:
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
ca:
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dG + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	bt = 1
	bu = b + 12
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		aG = bt
		F = T
		aH = bu
		P = U
		goto x
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		aG = bt
		F = T
		aH = bu
		P = U
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aG = bt
	F = T
	aH = bu
	P = U
	goto x
ap:
	hj = m.Env.PyList_Append(m, c, B)
	a = m.M
	if hj == -1 {
		Q = bv
		goto i
	}
	goto bq
j:
	aM = m.G1
	Fn9284(m, aM+5582, 179, aM+2460)
	a = m.M
	Fn9285(m, af, b+24, b+28, b+20)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[160])))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[161])))
	hw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bH, hw)
	a = m.M
	if ai == 0 {
		goto cc
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		C = ai
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej + 1
	C = ai
az:
	hA = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[177])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	en = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if en == 0 {
		goto cd
	}
	hC = m.T0[en].(func(*base.Module, int32, int32) int32)(m, C, em)
	a = m.M
	s = hC
ce:
	eo = 181
	if s != 0 {
		goto cf
	}
	aj = eo
	ak = C
	al = 0
	goto b8
aw:
	ht = m.Env.PyErr_GivenExceptionMatches(m, e, R)
	a = m.M
	if ht != 0 {
		goto j
	}
	hu = m.Env.PyErr_GivenExceptionMatches(m, e, q)
	a = m.M
	ei = hu
	goto b7
b3:
	ed = 1
	if e == q {
		o = ed
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bD == 0 {
		goto cg
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= ee {
		goto ch
	}
	aL = 0
	goto F
b6:
	hq = m.G20
	if R == hq {
		o = ah
		goto b
	}
	bC = e
ci:
	if bC == 0 {
		goto cj
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if ec != q {
		bC = ec
		goto ci
	}
	o = ah
	goto b
b4:
	ea = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if !(1 <= ea) {
		aL = 0
		goto F
	}
	bz = bx + 16
	bA = ea + -1
ck:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = base.B2i32(eb == R) | base.B2i32(eb == q)
	if bB != 0 {
		o = bB
		goto b
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto ck
	}
	o = bB
	goto b
cj:
	hr = m.G20
	aL = base.B2i32(q == hr)
	goto F
cg:
	bG = e
cl:
	if bG == 0 {
		goto cm
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+128))
	if eh != q {
		bG = eh
		goto cl
	}
	o = ed
	goto b
ch:
	bE = bD + 16
	bF = ee + -1
cn:
	ef = *(*int32)(unsafe.Add(a, uint32(bE)))
	eg = base.B2i32(ef == q)
	if ef == q {
		o = eg
		goto b
	}
	if bF != 0 {
		bE = bE + 4
		bF = bF + -1
		goto cn
	}
	o = eg
	goto b
cm:
	hs = m.G20
	o = base.B2i32(q == hs)
	goto b
aA:
	bI = 181
	bJ = 0
	goto ax
cc:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto co
	}
	hx = m.G17
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ek, hy)
	a = m.M
	if hz == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	el = Fn9297(m, bH)
	a = m.M
	if el == 0 {
		goto aA
	}
	C = el
	goto az
cd:
	hD = m.Env.PyObject_GetAttr(m, C, em)
	a = m.M
	s = hD
	goto ce
cf:
	ep = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ep {
		goto aB
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	er = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er <= aN {
		goto aC
	}
	if aN <= er>>1 {
		goto aC
	}
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = es + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aN + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hE+aN<<2))) = s
cq:
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aO == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ev {
		goto I
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ew
	if ew != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP == ex {
		goto J
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto J
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eA
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aQ == eA {
		goto K
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eB {
		goto K
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC
	if eC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
K:
	eD = *(*int32)(unsafe.Add(a, uint32(af)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = O
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE
	if aR == eE {
		goto L
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto L
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
L:
	if j == 0 {
		goto M
	}
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eH {
		goto M
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eI
	if eI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if n == 0 {
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto d
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK == 0 {
		goto br
	}
	goto d
aC:
	hF = m.Env.PyList_Append(m, c, s)
	a = m.M
	if hF == -1 {
		bI = eo
		bJ = s
		goto ax
	}
	goto cq
bs:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	a1 = f
	a2 = d
	a3 = c
	bM = eT
	goto O
aG:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = bK
	a2 = bL
	a3 = 0
	bM = hG
	goto O
}
func Fn11447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g9 = *(*int64)(unsafe.Add(a, uint32(fd)+uint32(_consts[178])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 58271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 102944
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+102398, b)
	a = m.M
d:
	fb = m.G1
	Fn11252(m, fb+58263, 254, fb+2891)
	a = m.M
	ax = 0
g:
	m.G0 = b + 80
	return ax
Y:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[179])))
	ft = m.Env.PyObject_HasAttrWithError(m, d, fs)
	a = m.M
	fu = m.G24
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
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[180])))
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
	fx = m.G24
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
	gS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[181])))
	bt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[182])))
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
	fj = m.G24
	bK = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < bK {
		goto aY
	}
	fk = m.G24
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
	ff = Fn11405(m, l3, l1+l2<<2, b+56, b+52, l2, a3, fe+58271)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 58271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 102944
	fg = m.G15
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ay+102398, b+32)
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
	Fn11252(m, e3+58263, eP, e3+2891)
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
	gK = m.G28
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
	U = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[183])))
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
	gM = m.G24
	d5 = gM
	goto ag
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fF
	bY = b + 60
	aB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[185])))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[186])))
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
	fL = m.G24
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
	fy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[181])))
	bc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[187])))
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
	fA = m.G17
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, bW, fB)
	a = m.M
	if fC != 0 {
		goto bf
	}
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	fD = m.G24
	k = fD
	l = bX
	n = O
	o = 263
	goto b
al:
	bd = Fn11271(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	fE = m.G24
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
	b3 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[188])))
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
	b9 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[189])))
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
	fU = m.G28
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
	g = Fn11261(m, ai, ci, cj)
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
	fY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[181])))
	bl = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[187])))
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
	f4 = m.G28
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
	Y = Fn11261(m, ak, cD, cC)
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
	f5 = m.G24
	cJ = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < cJ {
		goto aq
	}
	f6 = m.G24
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = cK
	if cK != 0 {
		goto aq
	}
	f7 = m.G24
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
	cS = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[190])))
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
	fR = m.G24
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
	fQ = m.G24
	b7 = fQ
	goto at
I:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = m.G24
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
	gH = m.G24
	if dA != 0 {
		an = gH
		ao = bq
		ap = br
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gI = m.G24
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
	gz = m.Env.Py_EnterRecursiveCall(m, gy+10679)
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
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	m.Env.PyErr_SetString(m, gD, gB+42561)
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
	Fn11252(m, cY+58263, 267, cY+2891)
	a = m.M
	Fn11253(m, aE, b+72, b+68, b+76)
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
	gj = m.G23
	if r == gj {
		goto az
	}
	gk = m.G24
	if r == gk {
		goto az
	}
	gl = m.G5
	if r != gl {
		goto bF
	}
az:
	gm = m.G23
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
	Fn11293(m, gp, Z, aa, ab)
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
	gq = m.G24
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
	gr = m.G24
	if 1073741823 < dc {
		k = gr
		l = g
		n = al
		o = aK
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	gs = m.G24
	if dd != 0 {
		k = gs
		l = g
		n = al
		o = aK
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gt = m.G24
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
	f0 = m.G17
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cx, f1)
	a = m.M
	if f2 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	bm = Fn11271(m, bl)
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
	gu = m.G24
	am = 0
	if i == am {
		s = gu
		t = g
		u = am
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	gv = m.G24
	if 1073741823 < ds {
		s = gv
		t = g
		u = am
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	gw = m.G24
	if dt != 0 {
		s = gw
		t = g
		u = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	gx = m.G24
	s = gx
	t = g
	u = am
	goto c
bE:
	gd = m.G1
	ge = m.Env.Py_EnterRecursiveCall(m, gd+10679)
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
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+42561)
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
	gN = m.G24
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dQ = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < dQ {
		goto aE
	}
	gO = m.G24
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = dR
	if dR != 0 {
		goto aE
	}
	gP = m.G24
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
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[191])))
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
	gU = m.G17
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, eh, gV)
	a = m.M
	if gW == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	ei = Fn11271(m, bt)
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
	g1 = m.G20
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
	g2 = m.G20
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
	g3 = m.G20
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
