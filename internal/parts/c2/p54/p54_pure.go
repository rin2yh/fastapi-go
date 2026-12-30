//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p53"
	"unsafe"
)

func Fn614(m *base.Module, l0 int32) int32 {
	Fn608(m, l0)
	return 0
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, fl, b, aJ, aK, aL, bm, aM, bn, aN, bo, fm, fn, bp, fo, bq int32
	var fp, br, ad, bs, fq, bt, fr, bu, ae, bv, fs, bw, ft, bx, af, fu int32
	var aO, fv, ag, by, aP, aQ, bz, aR, bA, fw, bB, fx, bC, bD, fy, bE int32
	var fz, fA, fB, bF, fC, bG, fD, Q, fE, bH, bI, fF, fG, fH, I, B int32
	var l, aS, c, aT, bJ, fI, bK, fJ, aU, fK, R, bL, bM, fL, fM, fN int32
	var bN, fO, aV, fP, aW, fQ, bO, fR, bP, fS, e, bQ, fT, fU, bR, bS int32
	var fV, aX, fW, S, bT, bU, fX, fY, fZ, bV, aY, bW, bX, f0, f1, bY int32
	var bZ, f2, aZ, f3, T, b0, b1, f4, f5, f6, b2, a0, U, b3, b4, b5 int32
	var b6, b7, b8, b9, f7, a1, f8, V, ca, cb, f9, ga, gb, cc, o, gc int32
	var a2, gd, cd, ge, gf, gg, gh, C, ce, cf, cg, a3, gi, gj, J, ch int32
	var ci, cj, ah, ck, cl, cm, cn, co, d, gk, cp, gl, gm, cq, a4, gn int32
	var gp, gq, gr, K, cr, ai, cs, ct, gs, cu, gt, cv, gu, gv, cw, cx int32
	var aj, gw, a5, D, gx, cy, a6, cz, a7, cA, gy, L, p, q, gz, cB int32
	var gA, cC, gB, gC, r, gD, cD, gE, cE, gF, gG, cF, ak, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, gH, a8, gI, W, cQ, cR, cS, al, cT int32
	var cU, cV, am, cW, cX, cY, cZ, gJ, an, E, x, gK, c0, gL, gM, gN int32
	var gO, gP, a9, c1, ba, c2, gQ, c3, bb, c4, gR, gS, bc, bd, c5, gT int32
	var ao, gU, gV, X, be, c6, c7, n, c8, ap, c9, da, db, dc, Y, dd int32
	var de, df, gW, gX, gY, dg, bf, y, gZ, dh, g0, di, g1, g2, N, g3 int32
	var g4, aq, ar, dj, dk, dl, dm, O, Z, dn, do, F, dp, dq, dr, ds int32
	var dt, du, dv, dw, g5, dx, g6, dy, g7, g8, dz, bg, dA, dB, dC, g9 int32
	var dD, ha, dE, hb, hc, s, hd, dF, he, dG, hf, hg, z, dH, dI, dJ int32
	var hh, dK, hi, dL, hj, hk, dM, dN, dO, dP, hl, dQ, hm, dR, hn, ho int32
	var t, hp, dS, hq, dT, hr, hs, A, dU, dV, dW, dX, ht, dY, hu, dZ int32
	var hv, hw, d0, bh, d1, d2, G, d3, hx, d4, hy, d5, hz, hA, d6, d7 int32
	var d8, d9, ea, hB, hC, eb, bi, bj, hD, ec, hE, ed, hF, hG, ee, ef int32
	var bk, eg, eh, bl, hH, hI, H, ei, hJ, ej, hK, ek, hL, hM, el, em int32
	var en, eo, ep, eq, er, es, hN, et, hO, hP, eu, ev, hQ, hR, hS, hT int32
	var ew, ex, ey, ez, hU, hV, u, aa, P, hW, eA, hX, eB, hY, hZ, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, as, v, w, f, g, h int32
	var at, eN, eO, i, j, k, au, eP, eQ, eR, eS, av, eT, eU, eV, ab int32
	var aw, eW, eX, ax, eY, eZ, ay, e0, e1, az, e2, e3, aA, e4, e5, aB int32
	var e6, e7, e8, aC, h0, h1, h2, aD, e9, fa, aE, fb, fc, aF, fd, fe int32
	var aG, ff, fg, aH, fh, fi, fj, ac int32
	var fk, h3, h4, h5 int64
	_, _, _ = fE, fH, h2
	aI = 0
	fl = m.G0
	b = fl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	aJ = m.G1
	h3 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h5
	if l3 == aI {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto k
	}
	if aK == 0 {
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
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21106
	fE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	bH = Q + 4536
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 2 {
		goto aB
	}
	bI = 3
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, Q+104387, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fb {
		goto l
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fc
	if fc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto m
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fd {
		goto m
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto n
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	fj = m.G1
	Fn886(m, fj+74852, 436, fj+2447)
	a = m.M
	ac = 0
f:
	m.G0 = b + 128
	return ac
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e9 {
		goto e
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fa
	if fa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 21106
	h0 = m.G13
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, aC+104387, b+32)
	a = m.M
	goto k
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
aD:
	fI = m.G5
	if B != fI {
		e = B
		goto aE
	}
	bK = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[3])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	fK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, aU, fK)
	a = m.M
	if R == 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		aW = R
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bL + 1
	aW = R
L:
	fQ = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < bO {
		goto M
	}
	fR = m.G5
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = bP
	if bP != 0 {
		goto M
	}
	fS = m.G5
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e = aW
aE:
	bQ = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[5])))
	bR = Fn1003(m, e, fU)
	a = m.M
	if bQ <= bR {
		goto aG
	}
	f = bQ
	g = e
	h = 473
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		i = f
		j = g
		k = h
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		i = f
		j = g
		k = h
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		i = f
		j = g
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	i = f
	j = g
	k = h
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	eV = m.G1
	Fn886(m, eV+74852, k, eV+2447)
	a = m.M
	ab = 0
	aw = j
aH:
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eW {
		goto N
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eX
	if eX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		ac = ab
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		ac = ab
		goto f
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		ac = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = ab
	goto f
G:
	switch l2 + -2 {
	case 0:
		aP = aI
		goto O
	case 1:
		goto aI
	default:
		goto ay
	}
H:
	fm = m.G1
	fn = Fn978(m, l3, l1+l2<<2, b+64, b+96, l2, aK, fm+77019)
	a = m.M
	if fn < 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bp != 0 {
		ad = bp
		goto aJ
	}
	fo = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bq {
		goto aK
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bq + 1
aK:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	ad = br
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs != 0 {
		ae = bs
		goto aL
	}
	fq = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < bt {
		goto aM
	}
	fr = m.G12
	*(*int32)(unsafe.Add(a, uint32(fr))) = bt + 1
aM:
	bu = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	ae = bu
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv != 0 {
		af = bv
		goto aN
	}
	fs = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bw {
		goto aO
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = bw + 1
aO:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	af = bx
aN:
	if 1 < uint32(l2) {
		I = af
		B = ad
		l = ae
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fu == 0 {
		e8 = l2
		goto K
	}
	aO = l2 + 1
	if aO == 2 {
		I = af
		B = ad
		l = ae
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+96+aO<<2)))
	if fv == 0 {
		e8 = aO
		goto K
	}
	I = af
	B = ad
	l = ae
	goto g
I:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	goto H
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	goto I
ax:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	goto J
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	if aP != 0 {
		bD = aP
		goto aU
	}
	fw = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bB {
		goto aV
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bB + 1
aV:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = bC
aU:
	fy = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bE {
		goto aW
	}
	fz = m.G12
	*(*int32)(unsafe.Add(a, uint32(fz))) = bE + 1
aW:
	fA = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fA
	fB = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < bF {
		goto aX
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = bF + 1
aX:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	fD = m.G12
	I = bG
	B = bD
	l = fD
	goto g
aI:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	aP = ag
	goto O
az:
	bH = Q + 5039
	goto aA
aB:
	bI = 2
	goto aC
aF:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto P
	}
	fL = m.G17
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, bM, fM)
	a = m.M
	if fN != 0 {
		goto aZ
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	fO = m.G5
	i = bN
	j = fO
	k = 472
	goto b
P:
	aV = Fn899(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	fP = m.G5
	if aV != 0 {
		aW = aV
		goto L
	}
	i = 0
	j = fP
	k = 472
	goto b
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	if bR == 0 {
		goto a0
	}
	bS = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[6])))
	fW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fV, aX, fW)
	a = m.M
	if S == 0 {
		goto a1
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	cm = S
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = cm
a4:
	gk = m.G5
	if I == gk {
		goto R
	}
	cp = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[7])))
	cq = Fn1003(m, d, gm)
	a = m.M
	if cp <= cq {
		goto a5
	}
	f = cp
	g = d
	h = 477
	goto a
a0:
	bW = 0
	bX = 475
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[5])))
	bY = Fn1045(m, f1, e)
	a = m.M
	if bY < bW {
		f = bW
		g = e
		h = bX
		goto a
	}
	if bY == 0 {
		goto S
	}
	bZ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[6])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, f2, aZ, f3)
	a = m.M
	if T == 0 {
		goto a6
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = T
a8:
	b3 = 0
	b4 = Fn1046(m, e, U)
	a = m.M
	if b4 < b3 {
		f = b3
		g = e
		h = bX
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	if b4 == b7 {
		goto S
	}
	d = e
	goto a4
a1:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto U
	}
	fX = m.G17
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, bU, fY)
	a = m.M
	if fZ != 0 {
		goto a9
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	i = bV
	j = e
	k = 474
	goto b
U:
	aY = Fn899(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if aY != 0 {
		cm = aY
		goto a3
	}
	i = 0
	j = e
	k = 474
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
S:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[6])))
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f7, a1, f8)
	a = m.M
	if V == b8 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		o = V
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ca + 1
	o = V
V:
	gc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[8])))
	gd = m.G5
	if a2 == gd {
		goto bb
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	gf = m.G25
	if cd == gf {
		goto W
	}
	if ge&268435456 == 0 {
		goto W
	}
bb:
	gg = m.Env.PyNumber_Remainder(m, a2, o)
	a = m.M
	C = gg
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	ce = 476
	if C == 0 {
		f = o
		g = e
		h = ce
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	gi = m.G26
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	J = Fn895(m, gj, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	if J == cj {
		f = a3
		g = e
		h = ce
		goto a
	}
	ah = 0
	Fn934(m, J, ah, ah, ah)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	i = ah
	j = e
	k = 476
	goto b
a6:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aa
	}
	f4 = m.G17
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, b1, f5)
	a = m.M
	if f6 != 0 {
		goto bd
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	i = b2
	j = e
	k = 475
	goto b
aa:
	a0 = Fn899(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	if a0 != 0 {
		U = a0
		goto a8
	}
	i = 0
	j = e
	k = 475
	goto b
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ab:
	f = 0
	g = e
	h = 476
	goto a
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto be
	}
	f9 = m.G17
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cb, ga)
	a = m.M
	if gb == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cc = Fn899(m, a1)
	a = m.M
	if cc == 0 {
		goto ab
	}
	o = cc
	goto V
W:
	gh = m.Env.PyUnicode_Format(m, a2, o)
	a = m.M
	C = gh
	goto bc
R:
	gs = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[9])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if cv == 0 {
		goto bf
	}
	gu = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, I)
	a = m.M
	cw = gu
bg:
	cx = 0
	if cx <= cw {
		goto bh
	}
	f = cx
	g = d
	h = 479
	goto a
a5:
	if cq == 0 {
		goto R
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	gq = m.G26
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	K = Fn895(m, gr, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	cr = 478
	if K == 0 {
		i = a4
		j = d
		k = cr
		goto b
	}
	ai = 0
	Fn934(m, K, ai, ai, ai)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	i = ai
	j = d
	k = cr
	goto b
bf:
	gv = m.Env.PyObject_SetAttr(m, c, cu, I)
	a = m.M
	cw = gv
	goto bg
bh:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	a5 = gw
bi:
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	if D == 0 {
		goto bj
	}
	gx = m.G5
	if D != gx {
		goto bk
	}
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cy != 0 {
		a5 = cy
		goto bi
	}
	a6 = 0
	L = a6
	p = a6
	q = a6
bl:
	gz = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[11])))
	gA = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cC == 0 {
		goto bm
	}
	gB = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, aS, cB)
	a = m.M
	r = gB
bn:
	if r == 0 {
		goto h
	}
	gD = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[12])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gE)+76))
	if cE == 0 {
		goto bo
	}
	gF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, r)
	a = m.M
	cF = gF
bp:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if cF < 0 {
		goto bq
	}
	if 1073741823 < ak {
		goto ad
	}
	cG = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	if p == cH {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	cP = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[13])))
	gI = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, gH, a8, gI)
	a = m.M
	if W == cO {
		goto br
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	y = W
bt:
	gZ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[12])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if di == 0 {
		goto bu
	}
	g1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	N = g1
bv:
	if N != 0 {
		goto bw
	}
	dA = 0
bx:
	f = dA
	g = d
	h = 484
	goto a
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cz + 1
by:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cA + 1
bz:
	gy = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	L = D
	p = a7
	q = gy
	goto bl
bm:
	gC = m.Env.PyObject_GetAttr(m, aS, cB)
	a = m.M
	r = gC
	goto bn
c:
	f = v
	g = d
	h = w
	goto a
i:
	i = 0
	j = d
	k = as
	goto b
bA:
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	g9 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[14])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dE == 0 {
		goto bB
	}
	hb = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	s = hb
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s == 0 {
		eM = bg
		goto af
	}
	hd = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[11])))
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dG == 0 {
		goto bD
	}
	hf = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, s, dF)
	a = m.M
	z = hf
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	if z != 0 {
		goto bF
	}
	as = 485
	goto i
bG:
	g5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[14])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(g6)+76))
	if dy == 0 {
		goto bH
	}
	g7 = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, c, dx, F)
	a = m.M
	dz = g7
bI:
	bg = 0
	if bg <= dz {
		goto bA
	}
	dA = bg
	goto bx
ag:
	i = dw
	j = d
	k = 484
	goto b
br:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ah
	}
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, df, gX)
	a = m.M
	if gY != 0 {
		goto bJ
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	dw = dg
	goto ag
h:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cS
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == cS {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == cV {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	gJ = m.G4
	an = 481
	if cZ == cY {
		n = an
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if E == x {
		goto B
	}
	gK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if c0&67108864 == 0 {
		goto bK
	}
	gL = Fn900(m, E, x)
	a = m.M
	bc = gL
ai:
	if bc == 0 {
		n = an
		goto d
	}
B:
	bd = m.G1
	Fn886(m, bd+74852, 481, bd+2447)
	a = m.M
	Fn887(m, aj, b+124, b+116, b+120)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	gT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gT
	ao = 483
	gU = m.G13
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	X = Fn895(m, gV, b+68, -2147483647)
	a = m.M
	if X == c5 {
		n = ao
		goto d
	}
	be = 0
	Fn934(m, X, be, be, be)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		n = ao
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c7
	if c7 != 0 {
		n = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	n = ao
d:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = L
	if ap == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	Y = 0
	if q == Y {
		v = Y
		w = n
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		v = Y
		w = n
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		v = Y
		w = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = Y
	w = n
	goto c
bo:
	gG = m.Env.PyObject_SetAttr(m, c, cD, r)
	a = m.M
	cF = gG
	goto bp
bq:
	if 1073741823 < ak {
		goto h
	}
	cR = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto h
bK:
	gM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if -1 < gN {
		goto j
	}
	if -1 < c0 {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if gO&1073741824 == 0 {
		goto j
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gP&64 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a9 == 0 {
		goto bL
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c1 < 1 {
		n = an
		goto d
	}
	ba = a9 + 16
	c2 = c1
bM:
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if gQ == x {
		goto B
	}
	c3 = c2 + -1
	if c3 == 0 {
		n = an
		goto d
	}
	ba = ba + 4
	c2 = c3
	goto bM
j:
	gS = m.Env.PyErr_GivenExceptionMatches(m, E, x)
	a = m.M
	bc = gS
	goto ai
bL:
	bb = E
bN:
	if bb == 0 {
		goto bO
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c4 != x {
		bb = c4
		goto bN
	}
	goto B
bO:
	gR = m.G19
	bc = base.B2i32(x == gR)
	goto ai
ah:
	bf = Fn899(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	if bf != 0 {
		y = bf
		goto bt
	}
	as = 484
	goto i
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bu:
	g2 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	N = g2
	goto bv
bw:
	g3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g4 = m.G22
	if g3 == g4 {
		goto bP
	}
	O = 0
	Z = y
	dn = -2147483647
	do = b + 68
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	F = Fn895(m, Z, do, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	if O == 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if F != 0 {
		goto bG
	}
	dw = dv
	goto ag
bP:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dj + 1
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dk {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dk + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	O = aq
	Z = ar
	dn = 2
	do = b + 64
	goto bQ
bH:
	g8 = m.Env.PyObject_SetAttr(m, c, dx, F)
	a = m.M
	dz = g8
	goto bI
bB:
	hc = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	s = hc
	goto bC
af:
	f = eM
	g = d
	h = 485
	goto a
bD:
	hg = m.Env.PyObject_GetAttr(m, s, dF)
	a = m.M
	z = hg
	goto bE
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dH {
		goto am
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dI
	if dI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	hh = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[11])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dL == dJ {
		goto bT
	}
	hj = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, z)
	a = m.M
	dM = hj
bU:
	dN = 0
	if dM < dN {
		eM = dN
		goto af
	}
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	hl = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[14])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dR == 0 {
		goto bV
	}
	hn = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	t = hn
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t != 0 {
		goto bX
	}
	as = 486
	goto i
bT:
	hk = m.Env.PyObject_SetAttr(m, c, dK, z)
	a = m.M
	dM = hk
	goto bU
bV:
	ho = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	t = ho
	goto bW
bX:
	hp = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[16])))
	hq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dT == 0 {
		goto bY
	}
	hr = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, t, dS)
	a = m.M
	A = hr
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	dU = 486
	if A != 0 {
		goto b0
	}
	f = 0
	g = d
	h = dU
	goto a
bY:
	hs = m.Env.PyObject_GetAttr(m, t, dS)
	a = m.M
	A = hs
	goto bZ
b0:
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto ao
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dW
	if dW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	ht = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[17])))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hu)+76))
	if dZ == dX {
		goto b1
	}
	hv = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, A)
	a = m.M
	d0 = hv
b2:
	bh = 0
	if d0 < bh {
		v = bh
		w = dU
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	d3 = 487
	if G == 0 {
		v = bh
		w = d3
		goto c
	}
	hx = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[18])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hy)+76))
	if d5 == 0 {
		goto b3
	}
	hz = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, c, d4, G)
	a = m.M
	d6 = hz
b4:
	d7 = 0
	if d6 < d7 {
		v = d7
		w = d3
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = m.G24
	if hB != hC {
		goto b5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eb + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bj = d
b7:
	hD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[19])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if ed == 0 {
		goto b8
	}
	hF = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, bj)
	a = m.M
	ee = hF
b9:
	ef = 0
	if ee < ef {
		eL = ef
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eg {
		goto as
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eh
	if eh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
as:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[20])))
	H = Fn1047(m, d, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	ei = 489
	if H == bl {
		v = bl
		w = ei
		goto c
	}
	hJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[21])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hK)+76))
	if ek == 0 {
		goto ca
	}
	hL = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, c, ej, H)
	a = m.M
	el = hL
cb:
	em = 0
	if el < em {
		v = em
		w = ei
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto at
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[5])))
	es = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[22])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hN)+76))
	if et == ep {
		goto cc
	}
	hO = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, c, es, er)
	a = m.M
	eu = hO
cd:
	ev = 0
	if ev <= eu {
		goto ce
	}
	f = ev
	g = d
	h = 490
	goto a
b1:
	hw = m.Env.PyObject_SetAttr(m, c, dY, A)
	a = m.M
	d0 = hw
	goto b2
b3:
	hA = m.Env.PyObject_SetAttr(m, c, d4, G)
	a = m.M
	d6 = hA
	goto b4
ar:
	f = eL
	g = d
	h = 488
	goto a
b5:
	bi = m.Env.PyNumber_Long(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	if bi == 0 {
		eL = ea
		goto ar
	}
	bj = bi
	goto b7
b8:
	hG = m.Env.PyObject_SetAttr(m, c, ec, bj)
	a = m.M
	ee = hG
	goto b9
ca:
	hM = m.Env.PyObject_SetAttr(m, c, ej, H)
	a = m.M
	el = hM
	goto cb
cc:
	hP = m.Env.PyObject_SetAttr(m, c, es, er)
	a = m.M
	eu = hP
	goto cd
ce:
	hQ = m.G12
	if l == hQ {
		goto au
	}
	hR = m.G11
	if l == hR {
		goto au
	}
	hS = m.G5
	if l != hS {
		goto cf
	}
au:
	hT = m.G12
	ey = base.B2i32(l == hT)
cg:
	if ey != 0 {
		goto ch
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ez + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	P = l
cj:
	hW = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[23])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hX)+76))
	if eB == 0 {
		goto ck
	}
	hY = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, P)
	a = m.M
	eC = hY
cl:
	eD = 0
	if eC < eD {
		eK = eD
		goto av
	}
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eE {
		goto aw
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eF
	if eF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		eJ = eG
		goto cm
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH + 1
	eJ = eI
cm:
	ab = eJ
	aw = d
	goto aH
av:
	f = eK
	g = d
	h = 491
	goto a
cf:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ex < ew {
		eK = ew
		goto av
	}
	ey = ex
	goto cg
ch:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[24])))
	u = Fn1048(m, d, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	if u == 0 {
		as = 491
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa < 1073741824 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
F:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	P = u
	goto cj
cn:
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if aa == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto F
ck:
	hZ = m.Env.PyObject_SetAttr(m, c, eA, P)
	a = m.M
	eC = hZ
	goto cl
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hD, b, cR, hE, aZ, cS, bS, cT, bT, cU, hF, hG, bU, cV, bV, cW int32
	var a0, hH, hI, hJ, hK, hL, cX, bW, bX, cY, hM, cZ, c0, bY, V, W int32
	var hN, hO, hP, hQ, c1, ap, d, X, hR, c2, hS, c3, hT, hU, e, c4 int32
	var hV, c5, hW, c6, hX, hY, c, hZ, c7, h0, c8, h1, h2, F, c9, h3 int32
	var h4, da, db, dc, dd, de, bZ, a1, b0, G, h5, h6, x, df, h7, h8 int32
	var aq, dg, dh, di, dj, dk, dl, dm, dn, do, dp, b1, dq, dr, ds, dt int32
	var du, h9, b2, ia, ar, dv, dw, ib, ic, id, dx, Y, ie, ig, Z, aa int32
	var dy, dz, b3, b4, dA, dB, H, y, a2, a3, as, dC, dD, dE, dF, dG int32
	var dH, b5, dI, dJ, dK, ih, ii, dL, at, dM, dN, dO, dP, b6, dQ, ij int32
	var b7, ik, au, dR, dS, il, im, in, dT, j, io, dU, ip, dV, iq, ir int32
	var a4, is, it, a5, b8, dW, dX, dY, dZ, d0, d1, d2, av, iu, a6, d3 int32
	var d4, b9, d5, d6, d7, d8, k, d9, iv, iw, ea, eb, ec, ed, ee, a7 int32
	var ix, ef, iy, ca, a8, a9, ba, eg, f, bb, aw, cb, cc, z, A, I int32
	var iz, iA, eh, iB, cd, ei, ce, ej, ek, cf, bc, cg, el, iC, iD, iE int32
	var em, en, eo, ep, eq, er, i, es, et, eu, ev, ew, iF, ch, iG, ax int32
	var ex, ey, iH, iI, iJ, ez, ab, iK, iL, ac, ad, eA, eB, ci, cj, eC int32
	var eD, B, J, bd, be, ay, eE, eF, eG, eH, eI, eJ, eK, eL, eM, ae int32
	var iM, ck, K, iN, eN, cl, eO, cm, eP, iO, af, q, r, eQ, iP, iQ int32
	var eR, eS, eT, bf, iR, eU, cn, bg, s, L, t, iS, iT, eV, iU, co int32
	var eW, cp, eX, cq, eY, bh, cr, eZ, iV, iW, iX, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, iY, cs, iZ, az, fb, fc, i0, i1, i2, fd int32
	var ag, i3, i4, ah, ai, fe, ff, ct, cu, fg, fh, C, N, bi, bj, aA int32
	var fi, fj, fk, fl, fm, fn, fo, fp, bk, fq, fr, fs, ft, i5, i6, aj int32
	var aB, fu, fv, cv, cw, fw, fx, O, D, bl, bm, aC, fy, fz, fA, fB int32
	var fC, fD, fE, i7, cx, cy, cz, fF, bn, bo, bp, bq, fG, fH, aD, u int32
	var aE, fI, br, fJ, fK, fL, bs, fM, fN, fO, fP, i8, P, E, i9, fQ int32
	var ja, jb, jc, jd, je, cA, fR, fS, cB, jf, fT, cC, fU, jg, jh, cD int32
	var fV, g, bt, fW, ji, cE, jj, aF, fX, fY, jk, jl, jm, fZ, Q, f0 int32
	var cF, h, f1, f2, cG, jn, f3, f4, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, bu, jz, bv, cH, f5, l, f6, jA, jB, jC, f7, f8, aG int32
	var f9, ga, jD, jE, bw, gb, gc, gd, ge, gf, gg, gh, bx, jF, ak, jG int32
	var by, gi, gj, gk, gl, gm, gn, bz, gp, gq, gr, gs, gt, gu, al, am int32
	var cI, an, aH, bA, gv, gw, gx, gy, gz, gA, gB, v, cJ, jH, gC, gD int32
	var cK, gE, aI, gF, cL, gG, aJ, gH, aK, gI, gJ, gK, bB, gL, gM, gN int32
	var gO, gP, gQ, ao, bC, bD, jI, jJ, bE, gR, gS, gT, gU, gV, gW, cM int32
	var aL, gX, bF, gY, gZ, g0, g1, g2, g3, g4, g5, n, o, p, aM, aN int32
	var aO, aP, bG, g6, g7, g8, g9, aQ, ha, hb, hc, hd, he, hf, hg, cN int32
	var cO, cP, cQ, bH, hh, hi, bI, hj, hk, hl, bJ, bK, bL, bM, aR, aS int32
	var aT, aU, aV, hm, hn, R, S, w, T, U, ho, hp, hq, hr, hs, ht int32
	var bN, hu, hv, bO, hw, hx, aW, bP, jK, jL, jM, bQ, hy, hz, bR, hA int32
	var hB, hC, aX, aY int32
	var jN int64
	_, _, _, _ = hJ, jG, jJ, jM
	hD = m.G0
	b = hD - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	jN = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jN
	if l3 == 0 {
		goto ag
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto d
	}
	if aZ == 0 {
		goto ag
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bh
	case 1:
		goto ah
	case 2:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 7441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0 + 21106
	hH = m.G13
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, a0+104387, b)
	a = m.M
e:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bR == 0 {
		goto m
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hA {
		goto m
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hB
	if hB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
m:
	hC = m.G1
	Fn886(m, hC+7425, 1115, hC+2447)
	a = m.M
	aX = 0
	aY = b
f:
	m.G0 = aY + 128
	return aX
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bQ == 0 {
		goto e
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hy {
		goto e
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hz
	if hz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bP + 7441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP + 21106
	jK = m.G13
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, bP+104387, b+32)
	a = m.M
	goto d
bk:
	aW = V + 2
	goto b
bl:
	aW = V + 3
	goto b
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	hR = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[27])))
	hS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if c3 == X {
		goto bm
	}
	hT = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	e = hT
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	c4 = 0
	if e != 0 {
		goto bo
	}
	hf = 1116
bp:
	hg = 0
	cN = c4
	cO = hg
	cP = hg
	cQ = hf
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bH == 0 {
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hh {
		goto n
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hi
	if hi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
n:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bI == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
o:
	hl = m.G1
	Fn886(m, hl+7425, cQ, hl+2447)
	a = m.M
	bJ = cN
	bK = 0
	bL = cO
	bM = cP
aj:
	if e == 0 {
		R = bJ
		S = bK
		w = b
		T = bL
		U = bM
		goto p
	}
	aR = bJ
	aS = bK
	aT = b
	aU = bL
	aV = bM
ak:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hm {
		R = aR
		S = aS
		w = aT
		T = aU
		U = aV
		goto p
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hn
	if hn != 0 {
		R = aR
		S = aS
		w = aT
		T = aU
		U = aV
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = aR
	S = aS
	w = aT
	T = aU
	U = aV
p:
	if U == 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto q
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hp
	if hp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if T == 0 {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hq {
		goto r
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hr
	if hr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	if R == 0 {
		goto s
	}
	hs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hs {
		goto s
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ht
	if ht != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(w)+64))
	if bN == 0 {
		goto t
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hu {
		goto t
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hv
	if hv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
t:
	bO = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if bO == 0 {
		aX = S
		aY = w
		goto f
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hw {
		aX = S
		aY = w
		goto f
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hx
	if hx != 0 {
		aX = S
		aY = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aX = S
	aY = w
	goto f
al:
	cX = (2 - l2) & 3
	if cX == 0 {
		bY = l2
		goto bq
	}
	bW = l2
	bX = b + 64 + l2<<2
	cY = cX
br:
	hM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hM == 0 {
		aW = bW
		goto b
	}
	cZ = bW + 1
	c0 = cY + -1
	if c0 != 0 {
		bW = cZ
		bX = bX + 4
		cY = c0
		goto br
	}
	bY = cZ
bq:
	if uint32(l2+1) < 3 {
		goto g
	}
	V = bY
	W = b + 64 + bY<<2
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(W)))
	if hN == 0 {
		aW = V
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if hO != 0 {
		goto bt
	}
	aW = V + 1
	goto b
bh:
	hK = m.G1
	hL = Fn978(m, l3, cS, b+80, b+64, l2, aZ, hK+7441)
	a = m.M
	if hL < 0 {
		goto d
	}
	goto al
ag:
	if l2 != 2 {
		goto bj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cV {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cV + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cW {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cW + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	goto g
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cU + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	hF = m.G1
	hG = Fn978(m, l3, cS, b+80, b+64, l2, aZ, hF+7441)
	a = m.M
	if hG < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto al
bi:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	goto ah
bt:
	hP = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if hP == 0 {
		goto bk
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if hQ == 0 {
		goto bl
	}
	c1 = V + 4
	if c1 != 2 {
		V = c1
		W = W + 16
		goto bs
	}
	goto g
bm:
	hU = m.Env.PyObject_GetAttr(m, d, c2)
	a = m.M
	e = hU
	goto bn
bo:
	hV = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[11])))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if c6 == 0 {
		goto by
	}
	hX = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	c = hX
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto bA
	}
	hf = 1117
	goto bp
by:
	hY = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	c = hY
	goto bz
bA:
	hZ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[19])))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if c8 == 0 {
		goto bB
	}
	h1 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	F = h1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	if F != 0 {
		goto bD
	}
	hd = c4
	he = 1119
bE:
	cN = hd
	cO = 0
	cP = c
	cQ = he
	goto ai
bB:
	h2 = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	F = h2
	goto bC
bD:
	c9 = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[28])))
	da = Fn1003(m, F, h4)
	a = m.M
	if c9 <= da {
		goto bF
	}
	n = 0
	o = 1119
	p = c9
a:
	aM = n
	aN = 0
	aO = o
	aP = p
h:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG == 0 {
		goto u
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g6 {
		goto u
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g7
	if g7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	g8 = aM
	g9 = aO
	aQ = aP
	ha = aN
bG:
	if aQ == 0 {
		goto v
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hb {
		goto v
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hc
	if hc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
v:
	cN = g8
	cO = ha
	cP = c
	cQ = g9
	goto ai
bF:
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dd
	if da == dd {
		goto bH
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
bI:
	bZ = m.Env.PySequence_List(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bZ
	a1 = 0
	b0 = 1120
	if bZ == a1 {
		goto an
	}
	G = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	if G == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	h5 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h6 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	if x != 0 {
		goto bJ
	}
	n = a1
	o = b0
	p = d
	goto a
an:
	n = a1
	o = b0
	p = d
	goto a
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[30])))
	ia = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, h9, b2, ia)
	a = m.M
	if ar == 0 {
		goto bL
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		Y = ar
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dv + 1
	Y = ar
ao:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ig = m.G22
	if ie == ig {
		goto bM
	}
	H = c
	y = 0
	a2 = b + 84
	a3 = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	as = Fn895(m, H, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if y == 0 {
		goto x
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dC {
		goto x
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dD
	if dD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	if as == b5 {
		g5 = b5
		goto ar
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dK + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dL = 0
	at = m.Env.PyObject_VectorcallMethod(m, ii, b+80, int32(-2147483646), dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto at
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if at != 0 {
		goto bO
	}
	n = 0
	o = 1124
	p = dL
	goto a
bJ:
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = df + 1
bP:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[32])))
	aq = m.Env.PyObject_VectorcallMethod(m, h8, b+80, int32(-2147483645), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto au
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto av
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
av:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dn
	if aq == dn {
		n = a1
		o = b0
		p = dk
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < do {
		goto ax
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dp
	if dp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if !(dr <= 1073741823) {
		aR = 0
		aS = dq
		aT = b
		aU = b1
		aV = c
		goto ak
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aR = 0
	aS = ds
	aT = b
	aU = b1
	aV = c
	goto ak
ar:
	n = 0
	o = 1123
	p = g5
	goto a
ay:
	g5 = 0
	goto ar
bL:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bQ
	}
	ib = m.G17
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_GivenExceptionMatches(m, dw, ic)
	a = m.M
	if id == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dx = Fn899(m, b2)
	a = m.M
	if dx == 0 {
		goto ay
	}
	Y = dx
	goto ao
bM:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy + 1
bR:
	dz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dz {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	b3 = 2
	b4 = b + 80
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		H = aa
		y = Z
		a2 = b4
		a3 = b3
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		H = aa
		y = Z
		a2 = b4
		a3 = b3
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = aa
	y = Z
	a2 = b4
	a3 = b3
	goto w
bO:
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto az
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dP
	if dP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	dQ = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[3])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[33])))
	ik = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ij, b7, ik)
	a = m.M
	if au == b6 {
		goto bT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dR {
		j = au
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dR + 1
	j = au
aA:
	io = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[34])))
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dV == 0 {
		goto bU
	}
	iq = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, d, dU)
	a = m.M
	a4 = iq
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	if a4 != 0 {
		goto bW
	}
	n = 0
	o = 1126
	p = j
	goto a
aB:
	g4 = 0
	n = g4
	o = 1126
	p = g4
	goto a
bT:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto bX
	}
	il = m.G17
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dS, im)
	a = m.M
	if in == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dT = Fn899(m, b7)
	a = m.M
	if dT == 0 {
		goto aB
	}
	j = dT
	goto aA
bU:
	ir = m.Env.PyObject_GetAttr(m, d, dU)
	a = m.M
	a4 = ir
	goto bV
bW:
	is = *(*int32)(unsafe.Add(a, uint32(j)+4))
	it = m.G22
	if is == it {
		goto bY
	}
	d0 = b + 84
	d1 = 0
	d2 = -2147483646
	av = j
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d1
	iu = Fn895(m, av, d0, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iu
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d3 {
		goto y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d4
	if d4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d5 {
		goto aC
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = d6
	if d6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d7 {
		goto aD
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d8
	if d8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k != 0 {
		goto b0
	}
	hd = 0
	he = 1126
	goto bE
bY:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dW + 1
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dX + 1
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		goto aE
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	d0 = b + 80
	d1 = a5
	d2 = 3
	av = b8
	goto bZ
b0:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iv = m.G37
	if d9 == iv {
		goto b3
	}
	iw = m.G32
	if d9 != iw {
		goto b4
	}
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if ea <= 1073741823 {
		goto b5
	}
	f = k
	bb = 0
	aw = 0
z:
	cb = b + 84
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cc
	z = cc
	A = cc
	I = bb
b6:
	if aw != 0 {
		goto b7
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iA = m.G37
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if iz != iA {
		goto b8
	}
	if eh <= I {
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(iB+I<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cd)))
	if ei < 1073741824 {
		ek = ei
		cf = cd
		goto aF
	}
	bc = cd
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	er = I + 1
	i = bc
b9:
	if A == 0 {
		goto A
	}
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto A
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	ew = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[3])))
	ch = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[35])))
	iG = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iF, ch, iG)
	a = m.M
	if ax == 0 {
		goto cb
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ex {
		ab = ax
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ex + 1
	ab = ax
aH:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iL = m.G22
	if iK == iL {
		goto cc
	}
	B = 0
	J = c
	bd = -2147483647
	be = cb
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ay = Fn895(m, J, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	if B == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eG {
		goto aI
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eH
	if eH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	eI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eI {
		goto aJ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ
	if eJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eK
	if ay == eK {
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	ck = iM
cd:
	K = *(*int32)(unsafe.Add(a, uint32(ck)))
	if K == 0 {
		goto ce
	}
	iN = m.G5
	if K != iN {
		goto cf
	}
ce:
	eN = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if eN != 0 {
		ck = eN
		goto cd
	}
	cl = 0
	af = cl
	q = cl
	r = cl
cg:
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iP = m.G37
	if eQ == iP {
		goto ch
	}
	iQ = m.G32
	if eQ != iQ {
		goto ci
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	eR = 0
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eS {
		cn = eR
		bg = eR
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eS + 1
	eT = 0
	cn = eT
	bg = eT
aL:
	s = z
	L = cn
cj:
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg != 0 {
		goto ck
	}
	iS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iT = m.G37
	eV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if iS != iT {
		goto cl
	}
	if eV <= L {
		goto j
	}
	iU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	co = *(*int32)(unsafe.Add(a, uint32(iU+L<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(co)))
	if eW < 1073741824 {
		cq = co
		eY = eW
		goto aM
	}
	bh = co
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	bk = bh
	fq = L + 1
cm:
	if s == 0 {
		goto E
	}
	fr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fr {
		goto E
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fs
	if fs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ft + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i6 = m.G22
	if i5 == i6 {
		goto co
	}
	O = e
	D = 0
	bl = -2147483647
	bm = cb
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aC = Fn895(m, O, bm, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if D == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		goto aO
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fC
	if aC == fC {
		goto cp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fD {
		goto aP
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fE
	if fE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	s = bk
	L = fq
	goto cj
aQ:
	if 1073741823 < ca {
		f = a8
		bb = a9
		aw = ba
		goto z
	}
	eg = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		f = a8
		bb = a9
		aw = ba
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = a8
	bb = a9
	aw = ba
	goto z
b4:
	ed = 0
	ee = 1126
	a7 = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if a7 != 0 {
		goto cq
	}
	n = ed
	o = ee
	p = 0
	goto a
b5:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = eb
	ec = 0
	ca = eb
	a8 = k
	a9 = ec
	ba = ec
	goto aQ
cq:
	ix = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ix)+112))
	if ef == 0 {
		n = ed
		o = ee
		p = a7
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	ca = iy
	a8 = a7
	a9 = -1
	ba = ef
	goto aQ
D:
	aM = z
	aN = i
	aO = 1127
	aP = f
	goto h
c:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fI
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if br == fI {
		goto H
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fL
	bs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bs == fL {
		goto I
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fM {
		goto I
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fN
	if fN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
I:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	i8 = m.G53
	if fP == fO {
		aL = u
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	E = *(*int32)(unsafe.Add(a, uint32(i8)))
	if P == E {
		goto J
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if fQ&67108864 == 0 {
		goto cr
	}
	ja = Fn900(m, P, E)
	a = m.M
	cD = ja
aR:
	if cD == 0 {
		aL = u
		goto k
	}
J:
	fV = m.G1
	Fn886(m, fV+7425, u, fV+2447)
	a = m.M
	Fn887(m, ae, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt + 1
	if bt == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bt + 2
aS:
	fW = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[3])))
	cE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[36])))
	jj = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cE, jj)
	a = m.M
	if aF == 0 {
		goto cs
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fX {
		Q = aF
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fX + 1
	Q = aF
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f0
	cF = 1132
	h = Fn895(m, Q, b+84, -2147483647)
	a = m.M
	if h == f0 {
		gs = Q
		goto aU
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f1 {
		goto aV
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f2
	if f2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aV:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jn = m.G25
	if cG != jn {
		goto ct
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if f3 <= 1073741823 {
		goto cu
	}
	l = h
K:
	f6 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	jC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f7 = 25
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = Fn1025(m, b+80, 3, jC+f7, f8<<(uint(f7)%32)>>31+int32(uint32(f8)>>2)&7)
	a = m.M
	if aG == 0 {
		gs = l
		goto aU
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f9 {
		goto aW
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ga
	if ga != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bw = m.Env.PyObject_VectorcallMethod(m, jE, b+72, int32(-2147483646), int32(0))
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gd {
		goto aY
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ge
	if ge != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aY:
	if bw != 0 {
		goto cv
	}
	gp = 0
	gq = cF
cw:
	gr = 0
	al = gp
	am = gr
	cI = gq
	an = gr
aZ:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if an == bA {
		goto L
	}
	gv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gv {
		goto L
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gw
	if gw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
L:
	if am == 0 {
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gx {
		goto M
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gy
	if gy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	if al == 0 {
		goto N
	}
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gz {
		goto N
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gA
	if gA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
N:
	gB = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	v = *(*int32)(unsafe.Add(a, uint32(gB)))
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(gB))) = cJ
	if v == cJ {
		goto cx
	}
	jH = m.G5
	if v != jH {
		goto cy
	}
cx:
	if v == 0 {
		goto O
	}
	gC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gC {
		goto O
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gD
	if gD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	gG = 0
	aJ = gG
	gH = cJ
	aK = gG
cz:
	Fn887(m, aH, b+112, b+108, b+104)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gI {
		goto a0
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gJ
	if gJ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	gK = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gH
	if bB == 0 {
		goto P
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		goto P
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
P:
	if aK == 0 {
		goto Q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gN {
		goto Q
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gO
	if gO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
Q:
	if aJ == 0 {
		goto R
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gP {
		goto R
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gQ
	if gQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto a1
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	if jI == ao {
		goto a1
	}
	jJ = m.Env.PyException_SetTraceback(m, bD, ao)
	a = m.M
a1:
	bE = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bD
	if bE == 0 {
		goto S
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gR {
		goto S
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gS
	if gS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
S:
	if bC == 0 {
		goto T
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gT {
		goto T
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gU
	if gU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
T:
	if ao == 0 {
		goto U
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto U
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gW
	if gW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	aL = cI
k:
	gX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bF = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = af
	if bF == 0 {
		goto V
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gY {
		goto V
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gZ
	if gZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
V:
	if q == 0 {
		goto W
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g0 {
		goto W
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		goto X
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	aM = aD
	aN = i
	aO = aL
	aP = f
	goto h
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fG {
		aD = bn
		u = bp
		aE = bq
		goto c
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fH
	if fH != 0 {
		aD = bn
		u = bp
		aE = bq
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aD = bn
	u = bp
	aE = bq
	goto c
cA:
	bn = z
	bo = bf
	bp = 1129
	bq = ae + 92
	goto a2
cB:
	aD = z
	u = 1129
	aE = ae + 92
	goto c
a3:
	fF = ae + 92
	if cy != 0 {
		bn = cx
		bo = cy
		bp = cz
		bq = fF
		goto a2
	}
	aD = cx
	u = cz
	aE = fF
	goto c
cp:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cx = bk
	cy = i7
	cz = 1130
	goto a3
i:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto a4
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	eo = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		bJ = z
		bK = eo
		bL = A
		bM = c
		goto aj
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	bJ = z
	bK = eq
	bL = A
	bM = c
	goto aj
b7:
	cg = m.T0[aw].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	if cg != 0 {
		er = I
		i = cg
		goto b9
	}
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto i
	}
	iC = m.G27
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = Fn924(m, el, iD)
	a = m.M
	if iE != 0 {
		goto cC
	}
	aM = z
	aN = A
	aO = 1126
	aP = f
	goto h
aF:
	*(*int32)(unsafe.Add(a, uint32(cf))) = ek + 1
	bc = cf
	goto aG
b8:
	if eh <= I {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f+16+I<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ej {
		bc = ce
		goto aG
	}
	ek = ej
	cf = ce
	goto aF
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
cb:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cD
	}
	iH = m.G17
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_GivenExceptionMatches(m, ey, iI)
	a = m.M
	if iJ == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ez = Fn899(m, ch)
	a = m.M
	if ez == 0 {
		goto D
	}
	ab = ez
	goto aH
cc:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eA + 1
cE:
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eB {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eB + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	ci = 2
	cj = b + 80
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		B = ac
		J = ad
		bd = ci
		be = cj
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		B = ac
		J = ad
		bd = ci
		be = cj
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = ac
	J = ad
	bd = ci
	be = cj
	goto B
cf:
	eO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eO {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eO + 1
cG:
	cm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eP {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eP + 1
cH:
	iO = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	af = K
	q = cm
	r = iO
	goto cg
ci:
	bf = m.Env.PyObject_GetIter(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	if bf == 0 {
		goto cB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iR)+112))
	if eU == 0 {
		goto cA
	}
	cn = -1
	bg = eU
	goto aL
j:
	e0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e0 {
		goto a5
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e1
	if e1 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a5:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e2
	if q == e2 {
		goto Y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto Y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	if af == 0 {
		goto Z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e6
	if e6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	if r == 0 {
		goto aa
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e7 {
		goto aa
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e8
	if e8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fa = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[3])))
	cs = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[40])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cs, iZ)
	a = m.M
	if az == 0 {
		goto cJ
	}
	fb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fb {
		ag = az
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fb + 1
	ag = az
a6:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = m.G22
	if i3 == i4 {
		goto cK
	}
	C = 0
	N = c
	bi = -2147483647
	bj = cb
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aA = Fn895(m, N, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	if C == 0 {
		goto ac
	}
	fi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fi {
		goto ac
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fj
	if fj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto a7
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto a8
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if aA != 0 {
		goto cL
	}
	g8 = s
	g9 = 1134
	aQ = f
	ha = i
	goto bG
ck:
	cr = m.T0[bg].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	if cr != 0 {
		bk = cr
		fq = L
		goto cm
	}
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto j
	}
	iV = m.G27
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = Fn924(m, eZ, iW)
	a = m.M
	if iX != 0 {
		goto cM
	}
	cx = s
	cy = t
	cz = 1129
	goto a3
aM:
	*(*int32)(unsafe.Add(a, uint32(cq))) = eY + 1
	bh = cq
	goto aN
cl:
	if eV <= L {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(t+L<<2+16)))
	eX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eX {
		bh = cp
		goto aN
	}
	cq = cp
	eY = eX
	goto aM
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a9:
	aM = s
	aN = i
	aO = 1134
	aP = f
	goto h
cJ:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cN
	}
	i0 = m.G17
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, fc, i1)
	a = m.M
	if i2 == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fd = Fn899(m, cs)
	a = m.M
	if fd == 0 {
		goto a9
	}
	ag = fd
	goto a6
cK:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe + 1
cO:
	ff = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ff {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ff + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	ct = 2
	cu = b + 80
	fg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fg {
		C = ah
		N = ai
		bi = ct
		bj = cu
		goto ab
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fh
	if fh != 0 {
		C = ah
		N = ai
		bi = ct
		bj = cu
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = ah
	N = ai
	bi = ct
	bj = cu
	goto ab
cL:
	fo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fo {
		goto ba
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fp
	if fp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	z = s
	A = i
	I = er
	goto b6
co:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fu {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu + 1
cQ:
	fv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fv {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fv + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	cv = 2
	cw = b + 80
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		O = aj
		D = aB
		bl = cv
		bm = cw
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		O = aj
		D = aB
		bl = cv
		bm = cw
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	O = aj
	D = aB
	bl = cv
	bm = cw
	goto F
cr:
	jb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+84))
	if -1 < jc {
		goto l
	}
	if -1 < fQ {
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if jd&1073741824 == 0 {
		goto l
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if je&64 == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if cA == 0 {
		goto cS
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if fR < 1 {
		aL = u
		goto k
	}
	fS = fR
	cB = cA + 16
cT:
	jf = *(*int32)(unsafe.Add(a, uint32(cB)))
	if jf == E {
		goto J
	}
	fT = fS + -1
	if fT == 0 {
		aL = u
		goto k
	}
	fS = fT
	cB = cB + 4
	goto cT
l:
	jh = m.Env.PyErr_GivenExceptionMatches(m, P, E)
	a = m.M
	cD = jh
	goto aR
cS:
	cC = P
cU:
	if cC == 0 {
		goto cV
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if fU != E {
		cC = fU
		goto cU
	}
	goto J
cV:
	jg = m.G19
	cD = base.B2i32(E == jg)
	goto aR
bb:
	al = gt
	am = 0
	cI = gu
	an = g
	goto aZ
bc:
	gt = 0
	gu = 1132
	goto bb
cs:
	fY = m.Env.PyErr_Occurred(m)
	a = m.M
	if fY == 0 {
		goto cW
	}
	jk = m.G17
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, fY, jl)
	a = m.M
	if jm == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fZ = Fn899(m, cE)
	a = m.M
	if fZ == 0 {
		goto bc
	}
	Q = fZ
	goto aT
aU:
	al = 0
	am = gs
	cI = cF
	an = g
	goto aZ
bd:
	if 1073741823 < cH {
		l = bv
		goto K
	}
	f5 = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		l = bv
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = bv
	goto K
ct:
	jo = m.G24
	if cG != jo {
		goto cX
	}
	jp = m.G24
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bu = jr
be:
	if bu == 0 {
		gt = h
		gu = cF
		goto bb
	}
	jz = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = bu
	cH = jz
	goto bd
cu:
	f4 = f3 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = f4
	bv = h
	cH = f4
	goto bd
cX:
	js = m.G23
	if cG == js {
		jt = m.G23
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bu = jv
		goto be
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[41])))
	jy = m.Env.PyObject_Format(m, h, jx)
	a = m.M
	bu = jy
	goto be
cv:
	gf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gf {
		goto bf
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gg
	if gg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bf:
	gh = m.Env.PyThreadState_Get(m)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jF == ak {
		goto cY
	}
	jG = m.Env.PyException_SetTraceback(m, g, ak)
	a = m.M
cY:
	by = *(*int32)(unsafe.Add(a, uint32(gh)+88))
	*(*int32)(unsafe.Add(a, uint32(gh)+88)) = g
	if by == 0 {
		goto ad
	}
	gi = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gi {
		goto ad
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gj
	if gj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ad:
	if bx == 0 {
		goto ae
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gk {
		goto ae
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gl
	if gl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	if ak == 0 {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
af:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	gp = bz
	gq = 1133
	goto cw
cy:
	cK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gE {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gE + 1
cZ:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aI != 0 {
		goto c0
	}
	cL = 0
bg:
	aJ = cL
	gH = v
	aK = cK
	goto cz
c0:
	gF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gF {
		cL = aI
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF + 1
	cL = aI
	goto bg
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hG, b, cP, hH, a4, cQ, bT, cR, bU, cS, hI, hJ, bV, cT, bW, cU int32
	var a5, hK, hL, hM, hN, hO, cV, bX, bY, cW, hP, cX, cY, bZ, aa, ab int32
	var hQ, hR, hS, hT, cZ, h, d, ac, hU, c0, hV, c1, hW, hX, f, c2 int32
	var hY, c3, hZ, c4, h0, h1, c, h2, c5, h3, c6, h4, h5, K, c7, c8 int32
	var h6, h7, c9, da, db, dc, dd, b0, de, b1, L, h8, h9, z, df, ia int32
	var ib, aA, dg, dh, di, dj, dk, dl, dm, dn, a6, do, dp, b2, dq, dr int32
	var ds, dt, du, ic, b3, id, aB, dv, dw, ie, ig, ih, dx, ad, ii, ij int32
	var ae, af, dy, dz, b4, b5, dA, dB, N, A, a7, a8, aC, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, b6, a9, ik, b7, O, il, dL, b8, dM, b9 int32
	var dN, im, ag, l, n, dO, in, io, dP, dQ, dR, ba, ip, dS, ca, P int32
	var bb, iq, e, o, aD, ir, is, dT, it, cb, dU, cc, dV, cd, dW, ce int32
	var dX, dY, dZ, iu, iv, iw, cf, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var aE, ix, iy, ah, cg, iz, d9, iA, ea, iB, iC, Q, eb, ec, ed, ee int32
	var ef, eg, eh, ei, iD, ch, iE, aF, ej, ek, iF, iG, iH, el, p, em int32
	var iI, en, iJ, eo, iK, iL, j, bc, ep, eq, iM, iN, B, er, es, et int32
	var eu, iO, iP, iQ, iR, C, ev, ew, ex, ey, ez, ci, aG, eA, eB, eC int32
	var eD, eE, iS, iT, ai, eF, eG, eH, eI, eJ, aH, eK, eL, eM, eN, eO int32
	var eP, eQ, iU, iV, aj, ak, eR, eS, cj, ck, eT, eU, aI, R, bd, be int32
	var aJ, eV, eW, eX, eY, cl, eZ, e0, e1, e2, e3, e4, e5, iW, cm, iX int32
	var aK, e6, e7, iY, iZ, i0, e8, cn, e9, fa, fb, i1, i2, al, aL, fc int32
	var fd, co, cp, fe, ff, S, bf, bg, bh, i3, bi, fg, fh, cq, fi, fj int32
	var fk, fl, bj, fm, fn, fo, i4, i5, fp, aM, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, am, bk, fz, fA, fB, i6, i7, aN, aO, fC, fD, cr, cs int32
	var fE, fF, T, D, bl, bm, bn, fG, fH, fI, fJ, ct, fK, fL, fM, an int32
	var ao, bo, fN, fO, E, q, fP, bp, fQ, fR, cu, fS, i8, U, F, i9 int32
	var fT, ja, jb, jc, jd, je, cv, fU, fV, cw, jf, fW, cx, fX, jg, jh int32
	var cy, fY, g, bq, fZ, ji, cz, jj, aP, f0, f1, jk, jl, jm, f2, V int32
	var f3, cA, i, f4, f5, cB, jn, f6, f7, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, br, jz, bs, cC, f8, k, f9, jA, jB, jC, ga, gb int32
	var aQ, gc, gd, jD, jE, bt, ge, gf, gg, gh, gi, gj, gk, bu, jF, ap int32
	var jG, bv, gl, gm, gn, gp, gq, gr, bw, gs, gt, gu, gv, gw, gx, aq int32
	var ar, cD, as, aR, bx, gy, gz, gA, gB, gC, gD, gE, r, cE, jH, gF int32
	var gG, cF, gH, aS, gI, cG, gJ, aT, aU, gK, gL, gM, gN, by, gO, gP int32
	var gQ, gR, gS, gT, at, bz, bA, jI, jJ, bB, gU, gV, gW, gX, gY, gZ int32
	var cH, G, g0, bC, g1, g2, g3, g4, aV, g5, g6, H, I, J, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, aW, cI, cJ, cK, cL, cM, cN, cO, g7, W int32
	var au, s, t, av, u, v, aw, w, x, bL, g8, g9, ha, hb, bM, hc int32
	var hd, bN, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, ax int32
	var ay, az, aX, aY, aZ, a0, hr, hs, X, y, Y, Z, ht, hu, hv, hw int32
	var bO, hx, hy, bP, hz, hA, a1, bQ, jK, jL, jM, bR, hB, hC, bS, hD int32
	var hE, hF, a2, a3 int32
	var jN int64
	_, _, _, _ = hM, jG, jJ, jM
	hG = m.G0
	b = hG - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cP = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hH
	jN = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jN
	if l3 == 0 {
		goto ah
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 < 0 {
		goto e
	}
	if a4 == 0 {
		goto ah
	}
	cQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto bh
	case 1:
		goto ai
	case 2:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5 + 7344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 21106
	hK = m.G13
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, a5+104387, b)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bS == 0 {
		goto n
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
n:
	hF = m.G1
	Fn886(m, hF+7328, 1137, hF+2447)
	a = m.M
	a2 = b
	a3 = 0
g:
	m.G0 = a2 + 128
	return a3
e:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bR == 0 {
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hB {
		goto f
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hC
	if hC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 7344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ + 21106
	jK = m.G13
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, bQ+104387, b+32)
	a = m.M
	goto e
bk:
	a1 = aa + 2
	goto b
bl:
	a1 = aa + 3
	goto b
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	hU = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[27])))
	hV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if c1 == ac {
		goto bm
	}
	hW = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	f = hW
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	c2 = 0
	if f != 0 {
		goto bo
	}
	g7 = 1138
bp:
	W = 0
	au = W
	s = W
	t = c2
	av = g7
	u = W
	v = W
	aw = W
	w = W
	x = W
c:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bL == 0 {
		goto o
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g8 {
		goto o
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g9
	if g9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	ha = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ha {
		goto p
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hb
	if hb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bM == 0 {
		goto q
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hc {
		goto q
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hd
	if hd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
q:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bN == 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < he {
		goto r
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hf
	if hf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hg {
		goto s
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hh
	if hh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if u == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	hk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hk {
		goto u
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hl
	if hl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		goto w
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	hq = m.G1
	Fn886(m, hq+7328, av, hq+2447)
	a = m.M
	ax = au
	ay = 0
	az = aw
i:
	if f == 0 {
		X = ax
		y = b
		Y = ay
		Z = az
		goto x
	}
	aX = ax
	aY = b
	aZ = ay
	a0 = az
aj:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hr {
		X = aX
		y = aY
		Y = aZ
		Z = a0
		goto x
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hs
	if hs != 0 {
		X = aX
		y = aY
		Y = aZ
		Z = a0
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = aX
	y = aY
	Y = aZ
	Z = a0
x:
	if Z == 0 {
		goto y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ht {
		goto y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hu
	if hu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hv {
		goto z
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hw
	if hw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if bO == 0 {
		goto A
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hx {
		goto A
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hy
	if hy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
A:
	bP = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if bP == 0 {
		a2 = y
		a3 = Y
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hz {
		a2 = y
		a3 = Y
		goto g
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hA
	if hA != 0 {
		a2 = y
		a3 = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a2 = y
	a3 = Y
	goto g
ak:
	cV = (2 - l2) & 3
	if cV == 0 {
		bZ = l2
		goto bq
	}
	bX = l2
	bY = b + 64 + l2<<2
	cW = cV
br:
	hP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if hP == 0 {
		a1 = bX
		goto b
	}
	cX = bX + 1
	cY = cW + -1
	if cY != 0 {
		bX = cX
		bY = bY + 4
		cW = cY
		goto br
	}
	bZ = cX
bq:
	if uint32(l2+1) < 3 {
		goto h
	}
	aa = bZ
	ab = b + 64 + bZ<<2
bs:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if hQ == 0 {
		a1 = aa
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if hR != 0 {
		goto bt
	}
	a1 = aa + 1
	goto b
bh:
	hN = m.G1
	hO = Fn978(m, l3, cQ, b+80, b+64, l2, a4, hN+7344)
	a = m.M
	if hO < 0 {
		goto e
	}
	goto ak
ah:
	if l2 != 2 {
		goto bj
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cT {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cT + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cU {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cU + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	goto h
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cS {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cS + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	hI = m.G1
	hJ = Fn978(m, l3, cQ, b+80, b+64, l2, a4, hI+7344)
	a = m.M
	if hJ < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto ak
bi:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cR {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cR + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	goto ai
bt:
	hS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if hS == 0 {
		goto bk
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if hT == 0 {
		goto bl
	}
	cZ = aa + 4
	if cZ != 2 {
		aa = cZ
		ab = ab + 16
		goto bs
	}
	goto h
bm:
	hX = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	f = hX
	goto bn
bo:
	hY = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[11])))
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if c4 == 0 {
		goto by
	}
	h0 = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, c3)
	a = m.M
	c = h0
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if c != 0 {
		goto bA
	}
	g7 = 1139
	goto bp
by:
	h1 = m.Env.PyObject_GetAttr(m, d, c3)
	a = m.M
	c = h1
	goto bz
bA:
	h2 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[19])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if c6 == 0 {
		goto bB
	}
	h4 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, d, c5)
	a = m.M
	K = h4
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	c7 = 1141
	if K == 0 {
		bJ = c2
		bK = c7
		goto j
	}
	c8 = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[28])))
	c9 = Fn1003(m, K, h7)
	a = m.M
	if c9 < c8 {
		bJ = c8
		bK = c7
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dc
	if c9 == dc {
		goto bD
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dd + 1
bE:
	b0 = m.Env.PySequence_List(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	de = 1142
	b1 = 0
	if b0 == b1 {
		goto am
	}
	L = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	if L == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	h8 = m.G48
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	if z != 0 {
		goto bF
	}
	dn = d
bG:
	a6 = 0
	cI = dn
	cJ = b1
	cK = de
	cL = a6
	cM = a6
	cN = a6
	cO = a6
an:
	au = 0
	s = cI
	t = cJ
	av = cK
	u = cL
	v = cM
	aw = c
	w = cN
	x = cO
	goto c
bB:
	h5 = m.Env.PyObject_GetAttr(m, d, c5)
	a = m.M
	K = h5
	goto bC
j:
	aW = 0
	cI = aW
	cJ = bJ
	cK = bK
	cL = aW
	cM = aW
	cN = aW
	cO = aW
	goto an
am:
	bI = 0
	cI = d
	cJ = b1
	cK = de
	cL = bI
	cM = bI
	cN = bI
	cO = bI
	goto an
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	du = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[35])))
	id = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ic, b3, id)
	a = m.M
	if aB == 0 {
		goto bI
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dv {
		ad = aB
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dv + 1
	ad = aB
ao:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = m.G22
	if ii == ij {
		goto bJ
	}
	N = c
	A = 0
	a7 = b + 84
	a8 = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aC = Fn895(m, N, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if A == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dC {
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dD
	if dD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aq:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dI
	if aC != 0 {
		goto bK
	}
	bJ = dI
	bK = 1145
	goto j
bL:
	do = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		aX = b2
		aY = b
		aZ = dq
		a0 = c
		goto aj
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aX = b2
	aY = b
	aZ = ds
	a0 = c
	goto aj
bF:
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = df + 1
bM:
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[32])))
	aA = m.Env.PyObject_VectorcallMethod(m, ib, b+80, int32(-2147483645), z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aA
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto as
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if aA != 0 {
		goto bL
	}
	dn = dk
	goto bG
av:
	bJ = 0
	bK = 1145
	goto j
bI:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bN
	}
	ie = m.G17
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_GivenExceptionMatches(m, dw, ig)
	a = m.M
	if ih == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dx = Fn899(m, b3)
	a = m.M
	if dx == 0 {
		goto av
	}
	ad = dx
	goto ao
bJ:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dy {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dy + 1
bO:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dz {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dz + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	b4 = 2
	b5 = b + 80
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		N = af
		A = ae
		a7 = b5
		a8 = b4
		goto B
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		N = af
		A = ae
		a7 = b5
		a8 = b4
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = af
	A = ae
	a7 = b5
	a8 = b4
	goto B
bK:
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dJ {
		goto aw
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dK
	if dK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	b6 = b + 84
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	b7 = ik
bQ:
	O = *(*int32)(unsafe.Add(a, uint32(b7)))
	if O == 0 {
		goto bR
	}
	il = m.G5
	if O != il {
		goto bS
	}
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if dL != 0 {
		b7 = dL
		goto bQ
	}
	b8 = 0
	ag = b8
	l = b8
	n = b8
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	in = m.G37
	if dO == in {
		goto bU
	}
	io = m.G32
	if dO != io {
		goto bV
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		ca = dP
		P = h
		bb = dP
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dQ + 1
	dR = 0
	ca = dR
	P = h
	bb = dR
ax:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	e = 0
	o = ca
	aD = iq
D:
	if bb != 0 {
		goto bW
	}
	ir = *(*int32)(unsafe.Add(a, uint32(P)+4))
	is = m.G37
	dT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if ir != is {
		goto bX
	}
	if dT <= o {
		goto ay
	}
	it = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(it+o<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dU < 1073741824 {
		cd = cb
		dW = dU
		goto az
	}
	ce = cb
aA:
	am = ce
	bk = o + 1
bY:
	if e == 0 {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto E
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	if fA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fB {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fB + 1
bZ:
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i7 = m.G22
	if i6 == i7 {
		goto b0
	}
	T = f
	D = 0
	bl = -2147483647
	bm = b6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	bn = Fn895(m, T, bm, bl)
	a = m.M
	if D == 0 {
		goto G
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fG {
		goto G
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fH
	if fH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	fI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aB:
	if bn == 0 {
		goto b1
	}
	ct = 0
	fK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fK {
		e = am
		o = bk
		aD = ct
		goto D
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fL
	if fL != 0 {
		e = am
		o = bk
		aD = ct
		goto D
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	e = am
	o = bk
	aD = ct
	goto D
bS:
	dM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dM {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dM + 1
b2:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dN {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dN + 1
b3:
	im = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	ag = O
	l = b9
	n = im
	goto bT
k:
	bH = 0
	au = bD
	s = bH
	t = bE
	av = bF
	u = bH
	v = bG
	aw = c
	w = bH
	x = bH
	goto c
a:
	bD = H
	bE = I
	bF = J
	bG = 0
	goto k
d:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fP
	bp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bp == fP {
		goto H
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto H
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
H:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	fS = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	i8 = m.G53
	if fS == cu {
		G = q
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	F = *(*int32)(unsafe.Add(a, uint32(i8)))
	if U == F {
		goto I
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(i9)+84))
	if fT&67108864 == 0 {
		goto b4
	}
	ja = Fn900(m, U, F)
	a = m.M
	cy = ja
aC:
	if cy == 0 {
		G = q
		goto l
	}
I:
	fY = m.G1
	Fn886(m, fY+7328, q, fY+2447)
	a = m.M
	Fn887(m, a9, b+124, b+116, b+120)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 1
	if bq == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bq + 2
aD:
	fZ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[3])))
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[36])))
	jj = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cz, jj)
	a = m.M
	if aP == 0 {
		goto b5
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f0 {
		V = aP
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = f0 + 1
	V = aP
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f3
	cA = 1150
	i = Fn895(m, V, b+84, -2147483647)
	a = m.M
	if i == f3 {
		gv = V
		goto aF
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f4 {
		goto aG
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f5
	if f5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aG:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jn = m.G25
	if cB != jn {
		goto b6
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if f6 <= 1073741823 {
		goto b7
	}
	k = i
J:
	f9 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	jC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ga = 25
	gb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aQ = Fn1025(m, b+80, 3, jC+ga, gb<<(uint(ga)%32)>>31+int32(uint32(gb)>>2)&7)
	a = m.M
	if aQ == 0 {
		gv = k
		goto aF
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		goto aH
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bt = m.Env.PyObject_VectorcallMethod(m, jE, b+72, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ge {
		goto aI
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gf
	if gf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aJ:
	if bt != 0 {
		goto b8
	}
	gs = 0
	gt = cA
b9:
	gu = 0
	aq = gs
	ar = gu
	cD = gt
	as = gu
aK:
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	if as == bx {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gy {
		goto K
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gz
	if gz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
K:
	if ar == 0 {
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if aq == 0 {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gC {
		goto M
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gD
	if gD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	gE = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	r = *(*int32)(unsafe.Add(a, uint32(gE)))
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(gE))) = cE
	if r == cE {
		goto ca
	}
	jH = m.G5
	if r != jH {
		goto cb
	}
ca:
	if r == 0 {
		goto N
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gF {
		goto N
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gG
	if gG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	gJ = 0
	aT = gJ
	aU = gJ
	gK = cE
cc:
	Fn887(m, aR, b+112, b+108, b+104)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		goto aL
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	if gM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aL:
	gN = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	by = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gK
	if by == 0 {
		goto O
	}
	gO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gO {
		goto O
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gP
	if gP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
O:
	if aU == 0 {
		goto P
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gQ {
		goto P
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gR
	if gR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	if aT == 0 {
		goto Q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gS {
		goto Q
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gT
	if gT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA == 0 {
		goto aM
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if jI == at {
		goto aM
	}
	jJ = m.Env.PyException_SetTraceback(m, bA, at)
	a = m.M
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	*(*int32)(unsafe.Add(a, uint32(aR)+88)) = bA
	if bB == 0 {
		goto R
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gU {
		goto R
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gV
	if gV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
R:
	if bz == 0 {
		goto S
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gW {
		goto S
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gX
	if gX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
S:
	if at == 0 {
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gY {
		goto T
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gZ
	if gZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	G = cD
l:
	g0 = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = ag
	if bC == 0 {
		goto U
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g1 {
		goto U
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g2
	if g2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
U:
	if l == 0 {
		goto V
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto V
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	aV = 0
	if n == aV {
		H = E
		I = aV
		J = G
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g5 {
		H = E
		I = aV
		J = G
		goto a
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g6
	if g6 != 0 {
		H = E
		I = aV
		J = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	H = E
	I = aV
	J = G
	goto a
W:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bo == 0 {
		E = an
		q = ao
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fN {
		E = an
		q = ao
		goto d
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fO
	if fO != 0 {
		E = an
		q = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	E = an
	q = ao
	goto d
bV:
	ba = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	if ba == 0 {
		E = 0
		q = 1147
		goto d
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ip)+112))
	if dS != 0 {
		ca = -1
		P = ba
		bb = dS
		goto ax
	}
	an = 0
	ao = 1147
	goto W
b1:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fM
	an = am
	ao = 1148
	goto W
X:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d0 {
		goto aN
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = d1
	if d1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aN:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d2
	if l == d2 {
		goto Y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto Y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d4
	if d4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if ag == 0 {
		goto Z
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	if n == 0 {
		goto aa
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[42])))
	ah = Fn895(m, iy, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	cg = 1153
	if ah == aE {
		H = e
		I = aE
		J = cg
		goto a
	}
	iz = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[18])))
	iA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if ea == 0 {
		goto cd
	}
	iB = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	Q = iB
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	if Q == 0 {
		H = e
		I = aE
		J = cg
		goto a
	}
	eb = 0
	ec = m.Env.PySequence_Contains(m, Q, ah)
	a = m.M
	if ec < eb {
		H = e
		I = eb
		J = cg
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ed {
		goto aO
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ee
	if ee != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aO:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ef {
		goto aP
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eg
	if eg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ec != 1 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eh {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eh + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	ei = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[3])))
	ch = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[43])))
	iE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ch, iE)
	a = m.M
	if aF == 0 {
		goto ch
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ej {
		p = aF
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ej + 1
	p = aF
aQ:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
ci:
	iI = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[18])))
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eo == 0 {
		goto cj
	}
	iK = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	j = iK
ck:
	bc = 1157
	if j != 0 {
		goto cl
	}
	ep = 0
	eA = ep
	eB = ep
cm:
	eC = 0
	au = e
	s = p
	t = eA
	av = bc
	u = eC
	v = eB
	aw = c
	w = eC
	x = d
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto X
bW:
	dX = m.T0[bb].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if dX != 0 {
		am = dX
		bk = o
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == dY {
		goto X
	}
	iu = m.G27
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = Fn924(m, dZ, iv)
	a = m.M
	if iw != 0 {
		goto cn
	}
	an = e
	ao = 1147
	goto W
az:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dW + 1
	ce = cd
	goto aA
bX:
	if dT <= o {
		goto ay
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P+16+o<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dV {
		ce = cc
		goto aA
	}
	cd = cc
	dW = dV
	goto az
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
cd:
	iC = m.Env.PyObject_GetAttr(m, d, d9)
	a = m.M
	Q = iC
	goto ce
aR:
	fy = 0
	bD = e
	bE = fy
	bF = fx
	bG = fy
	goto k
aS:
	fx = 1157
	goto aR
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e4 + 1
co:
	e5 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[3])))
	cm = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[44])))
	iX = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iW, cm, iX)
	a = m.M
	if aK == 0 {
		goto cp
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e6 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = e6 + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	fb = aK
cr:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = m.G22
	if i1 == i2 {
		goto cs
	}
	S = c
	bf = 0
	bg = -2147483647
	bh = b6
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	i3 = Fn895(m, S, bh, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i3
	bi = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bi == 0 {
		goto ac
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fg {
		goto ac
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fh
	if fh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fi = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fi {
		goto aT
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fj
	if fj != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fk {
		goto aU
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fl
	if fl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aU:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj != 0 {
		goto ct
	}
	fx = 1160
	goto aR
ch:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto cu
	}
	iF = m.G17
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, ek, iG)
	a = m.M
	if iH == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	el = Fn899(m, ch)
	a = m.M
	if el == 0 {
		goto aS
	}
	p = el
	goto aQ
cj:
	iL = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	j = iL
	goto ck
cv:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto aV
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	ai = m.Env.PyObject_VectorcallMethod(m, iT, b+80, int32(-2147483646), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto aW
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	eH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eH {
		goto aX
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eI
	if eI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	if ai != 0 {
		goto cw
	}
	eJ = 0
	eK = eJ
	eL = eJ
cx:
	eM = 0
	au = e
	s = p
	t = 0
	av = bc
	u = eM
	v = eK
	aw = c
	w = eL
	x = eM
	goto c
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eq
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[42])))
	B = Fn895(m, iN, b+84, -2147483647)
	a = m.M
	if B != 0 {
		goto cy
	}
	ev = 0
cz:
	au = e
	s = p
	t = eq
	av = bc
	u = j
	v = ev
	aw = c
	w = 0
	x = d
	goto c
cA:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto aY
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto aZ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	ci = 0
	aG = Fn896(m, C, ci, ci)
	a = m.M
	if aG != 0 {
		goto cv
	}
	eA = C
	eB = ci
	goto cm
cy:
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+52))
	et = *(*int32)(unsafe.Add(a, uint32(er)+56))
	if et == 0 {
		goto a0
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto a0
	}
	iO = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, j, B)
	a = m.M
	C = iO
a1:
	if C != 0 {
		goto cA
	}
	ev = B
	goto cz
a0:
	if es == 0 {
		goto cB
	}
	iP = *(*int32)(unsafe.Add(a, uint32(es)+12))
	if iP != 0 {
		iQ = Fn1023(m, j, B)
		a = m.M
		C = iQ
		goto a1
	}
cB:
	iR = Fn1024(m, j, B)
	a = m.M
	C = iR
	goto a1
cC:
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		goto a2
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eO
	if eO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	eP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eP {
		goto a3
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eQ
	if eQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a3:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iV = m.G22
	if iU == iV {
		goto cD
	}
	aI = 0
	R = c
	bd = -2147483647
	be = b6
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aJ = Fn895(m, R, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	Fn871(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eV {
		goto a4
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a4:
	eX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eX {
		goto a5
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eY
	if eY != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a5:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	if aJ == cl {
		H = e
		I = cl
		J = bc
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eZ {
		goto a6
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e0
	if e0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e1 = m.G5
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < e2 {
		ax = e
		ay = e1
		az = c
		goto i
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = e2 + 1
	ax = e
	ay = e3
	az = c
	goto i
cw:
	aH = Fn997(m, p, ai, 0)
	a = m.M
	if aH != 0 {
		goto cC
	}
	eK = 0
	eL = ai
	goto cx
cD:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eR + 1
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eS + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	cj = 2
	ck = b + 80
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		aI = aj
		R = ak
		bd = cj
		be = ck
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	if eU != 0 {
		aI = aj
		R = ak
		bd = cj
		be = ck
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = aj
	R = ak
	bd = cj
	be = ck
	goto ad
cp:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto a7
	}
	iY = m.G17
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, e7, iZ)
	a = m.M
	if i0 != 0 {
		goto cG
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e8
	e9 = e8
	fa = 1160
cH:
	bD = e
	bE = e9
	bF = fa
	bG = c
	goto k
a7:
	cn = Fn899(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	if cn != 0 {
		fb = cn
		goto cr
	}
	e9 = 0
	fa = 1160
	goto cH
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cs:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fc {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fc + 1
cI:
	fd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fd {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd + 1
cJ:
	co = 2
	cp = b + 80
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		S = aL
		bf = al
		bg = co
		bh = cp
		goto ab
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		S = aL
		bf = al
		bg = co
		bh = cp
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aL
	bf = al
	bg = co
	bh = cp
	goto ab
ct:
	fm = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fm {
		goto a8
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fn
	if fn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a8:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	fp = 0
	aM = m.Env.PyObject_VectorcallMethod(m, i5, b+80, int32(-2147483646), fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fq {
		goto a9
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fr
	if fr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a9:
	if aM == 0 {
		bD = e
		bE = fp
		bF = 1161
		bG = 0
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fs {
		goto ba
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ft
	if ft != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fu = m.G5
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < fv {
		ax = e
		ay = fu
		az = c
		goto i
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = fv + 1
	ax = e
	ay = fw
	az = c
	goto i
b0:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fC {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fC + 1
cL:
	fD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fD {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fD + 1
cM:
	cr = 2
	cs = b + 80
	fE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fE {
		T = aN
		D = aO
		bl = cr
		bm = cs
		goto F
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fF
	if fF != 0 {
		T = aN
		D = aO
		bl = cr
		bm = cs
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	T = aN
	D = aO
	bl = cr
	bm = cs
	goto F
b4:
	jb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+84))
	if -1 < jc {
		goto m
	}
	if -1 < fT {
		goto m
	}
	jd = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if jd&1073741824 == 0 {
		goto m
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if je&64 == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(U)+172))
	if cv == 0 {
		goto cN
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if fU < 1 {
		G = q
		goto l
	}
	fV = fU
	cw = cv + 16
cO:
	jf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if jf == F {
		goto I
	}
	fW = fV + -1
	if fW == 0 {
		G = q
		goto l
	}
	fV = fW
	cw = cw + 4
	goto cO
m:
	jh = m.Env.PyErr_GivenExceptionMatches(m, U, F)
	a = m.M
	cy = jh
	goto aC
cN:
	cx = U
cP:
	if cx == 0 {
		goto cQ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if fX != F {
		cx = fX
		goto cP
	}
	goto I
cQ:
	jg = m.G19
	cy = base.B2i32(F == jg)
	goto aC
bb:
	aq = gw
	ar = 0
	cD = gx
	as = g
	goto aK
bc:
	gw = 0
	gx = 1150
	goto bb
b5:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto cR
	}
	jk = m.G17
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, f1, jl)
	a = m.M
	if jm == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	f2 = Fn899(m, cz)
	a = m.M
	if f2 == 0 {
		goto bc
	}
	V = f2
	goto aE
aF:
	aq = 0
	ar = gv
	cD = cA
	as = g
	goto aK
bd:
	if 1073741823 < cC {
		k = bs
		goto J
	}
	f8 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f8
	if f8 != 0 {
		k = bs
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = bs
	goto J
b6:
	jo = m.G24
	if cB != jo {
		goto cS
	}
	jp = m.G24
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	br = jr
be:
	if br == 0 {
		gw = i
		gx = cA
		goto bb
	}
	jz = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = br
	cC = jz
	goto bd
b7:
	f7 = f6 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	bs = i
	cC = f7
	goto bd
cS:
	js = m.G23
	if cB == js {
		jt = m.G23
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		br = jv
		goto be
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[41])))
	jy = m.Env.PyObject_Format(m, i, jx)
	a = m.M
	br = jy
	goto be
b8:
	gi = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gi {
		goto bf
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gj
	if gj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bf:
	gk = m.Env.PyThreadState_Get(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if jF == ap {
		goto cT
	}
	jG = m.Env.PyException_SetTraceback(m, g, ap)
	a = m.M
cT:
	bv = *(*int32)(unsafe.Add(a, uint32(gk)+88))
	*(*int32)(unsafe.Add(a, uint32(gk)+88)) = g
	if bv == 0 {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ae:
	if bu == 0 {
		goto af
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gn {
		goto af
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gp
	if gp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
af:
	if ap == 0 {
		goto ag
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gq {
		goto ag
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gr
	if gr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	gs = bw
	gt = 1151
	goto b9
cb:
	cF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gH {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gH + 1
cU:
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aS != 0 {
		goto cV
	}
	cG = 0
bg:
	aT = cG
	aU = cF
	gK = r
	goto cc
cV:
	gI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gI {
		cG = aS
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gI + 1
	cG = aS
	goto bg
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, g8, b, bP, bQ, bR, cN, bS, cO, bT, cP, bU, cQ, bV, cR, g9 int32
	var ha, cS, hb, cT, hc, cU, ag, hd, bW, he, bX, hf, bY, hg, a4, cV int32
	var bZ, b0, cW, b1, cX, b2, cY, b3, cZ, hh, c0, hi, c1, au, hj, c2 int32
	var c3, hk, hl, hm, Q, c4, hn, ho, c, f, hp, b4, hq, av, c5, c6 int32
	var hr, hs, ht, c7, b5, c8, A, hu, hv, a5, b6, c9, da, db, dc, aw int32
	var dd, ah, de, hw, hx, h, df, dg, dh, di, dj, hy, b7, hz, ax, dk int32
	var dl, hA, hB, hC, dm, r, hD, hE, b8, b9, dn, do, dp, dq, ay, ai int32
	var dr, ds, hF, hG, hH, dt, du, dv, dw, j, az, hI, dx, hJ, dy, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, dz, hW, aA, dA, hX int32
	var hY, dB, hZ, ca, cb, aB, h0, d, cc, dC, s, aC, h1, h2, dD, h3 int32
	var h4, h5, h6, cd, h7, h8, dE, h9, t, ia, ib, ic, id, ie, a6, dF int32
	var dG, ig, dH, ih, dI, ii, ij, a7, ce, dJ, dK, dL, dM, aD, a8, cf int32
	var ik, il, im, dN, in, cg, io, ip, dO, iq, u, ir, is, it, iu, iv int32
	var a9, dP, dQ, iw, dR, ix, iy, iz, iA, iB, iC, dS, iD, dT, iE, iF int32
	var iG, iH, iI, dU, iJ, dV, iK, iL, iM, iN, iO, v, iP, iQ, iR, iS int32
	var iT, ba, dW, dX, ch, ci, B, dY, iU, iV, iW, C, iX, aE, aj, ak int32
	var dZ, iY, aF, iZ, i0, cj, i1, i2, i3, d0, w, i4, i5, i6, i7, i8 int32
	var ck, d1, d2, d3, i9, aG, d4, d5, d6, ja, jb, jc, cl, bb, d7, jd int32
	var je, d8, d9, ea, jf, jg, jh, ji, jj, jk, eb, ec, ed, ee, jl, k int32
	var ef, jm, jn, eg, jo, aH, cm, eh, ei, ej, jp, jq, jr, js, jt, ju int32
	var jv, jw, al, R, ek, el, em, en, jx, aI, jy, jz, cn, jA, jB, jC int32
	var jD, eo, x, jE, jF, jG, jH, jI, co, ep, eq, er, es, et, jJ, cp int32
	var jK, aJ, eu, ev, jL, jM, jN, ew, S, am, ex, ey, ez, eA, jO, cq int32
	var jP, aK, eB, eC, jQ, jR, jS, eD, T, bc, eE, eF, eG, eH, eI, eJ int32
	var jT, jU, bd, eK, eL, cr, g, eM, jV, cs, jW, aL, eN, eO, jX, jY int32
	var jZ, ct, cu, eP, D, j0, j1, be, cv, eQ, eR, eS, eT, eU, aM, an int32
	var eV, e, eW, eX, eY, eZ, bf, aN, e0, j2, j3, e1, e2, aO, e3, j4 int32
	var cw, bg, e4, j5, e5, cx, e6, e7, aP, j6, j7, j8, j9, cy, e8, e9 int32
	var ka, kb, kc, aQ, fa, bh, fb, cz, fc, cA, fd, fe, ff, aR, aS, aT int32
	var fg, fh, i, fi, fj, kd, bi, aU, ke, fk, kf, ao, kg, aV, fl, kh int32
	var ki, fm, fn, fo, fp, fq, fr, fs, E, F, G, ft, fu, kj, cB, kk int32
	var aW, fv, fw, kl, km, kn, fx, o, fy, ko, cC, kp, aX, fz, fA, kq int32
	var kr, ks, fB, y, kt, ku, cD, cE, fC, fD, fE, fF, aY, ap, fG, fH int32
	var kv, fI, fJ, fK, fL, fM, kw, kx, cF, cG, fN, fO, fP, fQ, fR, aq int32
	var aZ, fS, fT, fU, fV, cH, fW, fX, fY, fZ, f0, f1, f2, cI, cJ, bj int32
	var f3, f4, ky, kz, kA, kB, kC, n, f5, U, V, W, cK, f6, f7, f8 int32
	var H, I, bk, ar, f9, ga, gb, gc, gd, ge, gf, gg, gh, bl, X, bm int32
	var bn, bo, as, bp, bq, br, bs, gi, gj, gk, gl, gm, gn, Y, p, J int32
	var K, z, L, N, O, P, q, Z, bt, gp, gq, gr, gs, gt, gu, gv int32
	var cL, bu, bv, bw, bx, by, bz, bA, bB, gw, gx, aa, ab, l, ac, ad int32
	var ae, af, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bC, gI, gJ, bD int32
	var gK, gL, bE, gM, gN, bF, gO, gP, bG, gQ, gR, bH, bI, kD, kE, kF int32
	var bJ, gS, gT, bK, gU, gV, bL, gW, gX, bM, gY, gZ, bN, g0, g1, g2 int32
	var a0, a1 int32
	var g3, kG, kH, kI, kJ, kK, g4, g5, g6, g7 int64
	var kL, kM, kN, kO, kP, at, cM, kQ, kR, a2, a3, kS float64
	_, _, _, _, _, _ = hj, hm, j9, kc, kC, kF
	bO = 0
	g3 = 0
	g8 = m.G0
	b = g8 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g3
	bP = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == bO {
		goto ad
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto w
	}
	if bQ == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 39849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 21106
	hj = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto a7
	}
	c2 = au + 4536
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	if l2 < 4 {
		goto a9
	}
	c3 = 5
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	hk = m.G13
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, au+104387, b)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bK == 0 {
		goto x
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gU {
		goto x
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gV
	if gV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
x:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bL == 0 {
		goto y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gW {
		goto y
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gX
	if gX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
y:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bM == 0 {
		goto z
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		goto z
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gZ
	if gZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bN == 0 {
		goto A
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g0 {
		goto A
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g1
	if g1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	g2 = m.G1
	Fn4675(m, g2+39806, 412, g2+1805)
	a = m.M
	a0 = 0
	a1 = b
l:
	m.G0 = a1 + 176
	return a0
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bJ == 0 {
		goto k
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gS {
		goto k
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gT
	if gT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI + 39849
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI + 21106
	kD = m.G13
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, bI+104387, b+80)
	a = m.M
	goto w
d:
	c4 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+152))
	c = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hp = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[49])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[50])))
	hq = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hp, b4, hq)
	a = m.M
	if av == 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c5 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c5 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	A = av
bd:
	hu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hv = m.G22
	if hu == hv {
		goto be
	}
	aw = A
	dd = b + 116
	ah = 0
	de = -2147483646
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hx
	h = Fn4668(m, aw, dd, de)
	a = m.M
	if ah == 0 {
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < df {
		goto B
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg
	if dg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if h != 0 {
		goto bg
	}
	gm = 0
	gn = 425
bh:
	Y = 0
	p = Y
	J = Y
	K = Y
	z = b
	L = Y
	N = Y
	O = Y
	P = Y
	q = gm
	Z = gn
f:
	bt = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if bt == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gp {
		goto C
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gq
	if gq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gr {
		goto D
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gs
	if gs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if q == 0 {
		goto E
	}
	gt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gt {
		goto E
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gu
	if gu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	gv = m.G1
	Fn4675(m, gv+39806, Z, gv+1805)
	a = m.M
	cL = 0
	if J == cL {
		aa = cL
		ab = K
		l = z
		ac = L
		ad = N
		ae = O
		af = P
		goto F
	}
	bu = cL
	bv = J
	bw = K
	bx = z
	by = L
	bz = N
	bA = O
	bB = P
bi:
	gw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gw {
		aa = bu
		ab = bw
		l = bx
		ac = by
		ad = bz
		ae = bA
		af = bB
		goto F
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gx
	if gx != 0 {
		aa = bu
		ab = bw
		l = bx
		ac = by
		ad = bz
		ae = bA
		af = bB
		goto F
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aa = bu
	ab = bw
	l = bx
	ac = by
	ad = bz
	ae = bA
	af = bB
F:
	if af == 0 {
		goto G
	}
	gy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gy {
		goto G
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gz
	if gz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	if ab == 0 {
		goto H
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gA {
		goto H
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gB
	if gB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	if ad == 0 {
		goto I
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gC {
		goto I
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gD
	if gD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	if ae == 0 {
		goto J
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto J
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if ac == 0 {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto K
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+144))
	if bC == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
L:
	bD = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if bD == 0 {
		goto M
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gK {
		goto M
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gL
	if gL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if bE == 0 {
		goto N
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gM {
		goto N
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gN
	if gN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if bF == 0 {
		goto O
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gO {
		goto O
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gP
	if gP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
O:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if bG == 0 {
		a0 = aa
		a1 = l
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gQ {
		a0 = aa
		a1 = l
		goto l
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gR
	if gR != 0 {
		a0 = aa
		a1 = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	a0 = aa
	a1 = l
	goto l
ad:
	switch l2 + -4 {
	case 0:
		bZ = bO
		goto ak
	case 1:
		goto bj
	default:
		goto a6
	}
ae:
	g9 = m.G1
	ha = Fn4803(m, l3, l1+l2<<2, b+112, b+144, l2, bQ, g9+39849)
	a = m.M
	if ha < 0 {
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cS != 0 {
		ag = cS
		goto bk
	}
	hb = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < cT {
		goto bl
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = cT + 1
bl:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	ag = cU
bk:
	if 3 < uint32(l2) {
		Q = ag
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if hd != 0 {
		goto bm
	}
	bH = l2
	goto m
af:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cR + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bV
	goto ae
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cQ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cQ + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	goto af
ah:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cP {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cP + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	goto ag
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cO {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cO + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bS
	goto ah
a5:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	goto ai
bm:
	bW = l2 + 1
	if bW == 4 {
		Q = ag
		goto d
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+144+bW<<2)))
	if he == 0 {
		bH = bW
		goto m
	}
	bX = l2 + 2
	if bX == 4 {
		Q = ag
		goto d
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+144+bX<<2)))
	if hf == 0 {
		bH = bX
		goto m
	}
	bY = l2 + 3
	if bY == 4 {
		Q = ag
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b+144+bY<<2)))
	if hg == 0 {
		bH = bY
		goto m
	}
	Q = ag
	goto d
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cW + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < cY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = cY + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cZ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cZ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b3
	if bZ != 0 {
		Q = bZ
		goto d
	}
	hh = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < c0 {
		goto bw
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = c0 + 1
bw:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	Q = c1
	goto d
bj:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cV + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	bZ = a4
	goto ak
a7:
	c2 = au + 5039
	goto a8
a9:
	c3 = 4
	goto ba
bb:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto al
	}
	hr = m.G17
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, c6, hs)
	a = m.M
	if ht != 0 {
		goto by
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c7
	c8 = c7
bz:
	gm = c8
	gn = 425
	goto bh
al:
	b5 = Fn4680(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	if b5 != 0 {
		A = b5
		goto bd
	}
	c8 = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
be:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < c9 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = c9 + 1
bA:
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < da {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = da + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a5
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < db {
		goto am
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dc
	if dc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	aw = a5
	dd = b + 112
	ah = b6
	de = 3
	goto bf
bg:
	dj = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[49])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[50])))
	hz = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hy, b7, hz)
	a = m.M
	if ax == 0 {
		goto bC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		r = ax
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk + 1
	r = ax
an:
	hD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hE = m.G22
	if hD == hE {
		goto bD
	}
	ay = r
	ai = 0
	dr = b + 116
	ds = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hG
	hH = Fn4668(m, ay, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hH
	if ai == 0 {
		goto P
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ao:
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G23
	if az != hI {
		goto bF
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		d = f
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dx + 1
	d = f
R:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		s = cc
		goto bG
	}
	dC = cc + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	s = dC
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h1 = m.G23
	if aC != h1 {
		goto bH
	}
	h2 = m.G5
	dD = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	h3 = m.G23
	if dD != h3 {
		goto bI
	}
	h4 = m.G5
	kQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	kR = *(*float64)(unsafe.Add(a, uint32(h4)+8))
	if base.F64_ne(kQ, kR) != 0 {
		goto a
	}
	aE = s
n:
	aj = aE
	ak = c
o:
	if 1073741823 < aj {
		goto ap
	}
	dZ = aj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
bJ:
	ja = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jb = m.G24
	jc = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[52])))
	if ja != jb {
		goto bK
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bb&1 == 0 {
		goto bL
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		d8 = cl
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d7 + 1
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[52])))
	d8 = je
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	aH = d
	cm = bb
	eh = d8
bN:
	if cm&-8 != 8 {
		goto bO
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if cm&3 != 0 {
		goto bP
	}
	ej = ei
bQ:
	jp = m.Env.PyFloat_FromDouble(m, base.F64_div(base.F64_convert_i32_s(ej), float64(360)))
	a = m.M
	al = aH
	R = jp
S:
	if R == 0 {
		goto aq
	}
	ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		g = R
		goto g
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en == 0 {
		cr = R
		goto T
	}
	g = R
g:
	eM = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[49])))
	cs = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[53])))
	jW = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jV, cs, jW)
	a = m.M
	if aL == 0 {
		goto bR
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eN + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	D = aL
bT:
	j0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j1 = m.G22
	if j0 == j1 {
		goto bU
	}
	eU = b + 112 | 4
	aM = D
	an = 0
	eV = -2147483645
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = an
	e = Fn4668(m, aM, eU, eV)
	a = m.M
	if an == 0 {
		goto U
	}
	eW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eW {
		goto U
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eX
	if eX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
U:
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		goto as
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
as:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bf
	aN = 436
	if e != 0 {
		goto bW
	}
	U = 0
	V = bf
	W = aN
h:
	cK = 0
	p = U
	J = h
	K = g
	z = b
	L = cK
	N = cK
	O = cK
	P = j
	q = V
	Z = W
	goto f
p:
	gi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gi {
		goto at
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gj
	if gj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
at:
	if X == 0 {
		goto V
	}
	gk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gk {
		goto V
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gl
	if gl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	p = 0
	J = br
	K = bl
	z = b
	L = bs
	N = bm
	O = bp
	P = bn
	q = bq
	Z = bo
	goto f
au:
	gh = 0
	bl = f9
	X = gh
	bm = ga
	bn = gb
	bo = gc
	as = gd
	bp = ge
	bq = gh
	br = gf
	bs = gg
	goto p
Q:
	ar = 0
	f9 = ar
	ga = ar
	gb = ar
	gc = 425
	gd = h
	ge = ar
	gf = ar
	gg = ar
	goto au
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bX
	}
	hA = m.G17
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dl, hB)
	a = m.M
	if hC == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dm = Fn4680(m, b7)
	a = m.M
	if dm == 0 {
		goto Q
	}
	r = dm
	goto an
bD:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dn + 1
bY:
	do = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < do {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = do + 1
bZ:
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto av
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	ay = b8
	ai = b9
	dr = b + 112
	ds = 3
	goto bE
bF:
	hJ = m.G24
	if az != hJ {
		goto b0
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(dy) {
		goto b1
	}
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cM = base.F64_convert_i32_s(hK * (1 - dy&3))
aw:
	hW = m.Env.PyFloat_FromDouble(m, cM)
	a = m.M
	aA = hW
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aA
	dA = 427
	if aA != 0 {
		goto b3
	}
	ca = 0
	cb = dA
ax:
	aB = 0
	p = aB
	J = h
	K = aB
	z = b
	L = aB
	N = aB
	O = aB
	P = j
	q = ca
	Z = cb
	goto f
b4:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d = h0
	goto R
j:
	if base.F64_ne(at, float64(-1)) != 0 {
		cM = at
		goto aw
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		cM = float64(-1)
		goto aw
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	ca = dz
	cb = 427
	goto ax
b1:
	kP = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	at = kP
	goto j
b0:
	hL = m.G25
	if az != hL {
		goto b5
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if hM&64 == 0 {
		goto b6
	}
	hN = m.Env.PyUnicode_AsUTF8AndSize(m, f, b+112)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kL = Fn4855(m, f, hN, hO)
	a = m.M
	at = kL
	goto j
b5:
	hP = m.G39
	if az != hP {
		goto b7
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	kN = Fn4855(m, f, f+16, hQ)
	a = m.M
	at = kN
	goto j
b6:
	kM = Fn4856(m, f)
	a = m.M
	at = kM
	goto j
b7:
	hR = m.G40
	if az == hR {
		hS = *(*int32)(unsafe.Add(a, uint32(f)+20))
		hT = *(*int32)(unsafe.Add(a, uint32(f)+8))
		kO = Fn4855(m, f, hS, hT)
		a = m.M
		at = kO
		goto j
	}
	hU = m.Env.PyNumber_Float(m, f)
	a = m.M
	aA = hU
	goto b2
b3:
	hX = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hY = m.G23
	if hX == hY {
		d = aA
		goto R
	}
	dB = 0
	hZ = Fn4861(m, b+172)
	a = m.M
	if dB <= hZ {
		goto b4
	}
	ca = dB
	cb = dA
	goto ax
b:
	bk = 0
	p = bk
	J = h
	K = d
	z = b
	L = bk
	N = bk
	O = bk
	P = j
	q = H
	Z = I
	goto f
W:
	H = 0
	I = 428
	goto b
ay:
	H = 0
	I = f8
	goto b
aq:
	H = 0
	I = 429
	goto b
q:
	H = 0
	I = 431
	goto b
az:
	f7 = 0
	f9 = d
	ga = ex
	gb = j
	gc = 431
	gd = f6
	ge = f7
	gf = h
	gg = f7
	goto au
T:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = cr
	goto g
b8:
	jx = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[54])))
	jy = m.G5
	if aI != jy {
		goto b9
	}
	jz = m.G5
	if c != jz {
		goto r
	}
X:
	et = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[49])))
	cp = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[55])))
	jK = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cp, jK)
	a = m.M
	if aJ == 0 {
		goto ca
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eu {
		S = aJ
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eu + 1
	S = aJ
aA:
	am = m.Env.PyNumber_Remainder(m, d, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = am
	ex = 0
	if am == ex {
		f6 = S
		goto az
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aB
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	eA = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[49])))
	cq = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[55])))
	jP = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cq, jP)
	a = m.M
	if aK == 0 {
		goto cb
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eB {
		T = aK
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB + 1
	T = aK
aC:
	bc = m.Env.PyNumber_TrueDivide(m, am, T)
	a = m.M
	if bc == 0 {
		f6 = T
		goto az
	}
	eE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		g = bc
		goto g
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ == 0 {
		cr = bc
		goto T
	}
	g = bc
	goto g
a:
	iY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[56])))
	iZ = m.G5
	if aF != iZ {
		goto cc
	}
	i0 = m.G5
	if c != i0 {
		goto s
	}
	aG = 1
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto aF
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	if d5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	if aG == d6 {
		goto b8
	}
	goto bJ
c:
	if C == 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = iX
	goto n
cd:
	iU = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	C = base.B2i32(iV-iW == 0)
	goto c
e:
	dY = 0
	if dY <= B {
		C = B
		goto c
	}
	H = dY
	I = 428
	goto b
Y:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	B = ci
	goto e
i:
	iO = m.G5
	v = m.Env.PyObject_RichCompare(m, c, iO, int32(2))
	a = m.M
	if v == 0 {
		goto W
	}
	iP = m.G12
	if v == iP {
		goto aG
	}
	iQ = m.G11
	if v == iQ {
		goto aG
	}
	iR = m.G5
	if v != iR {
		goto ce
	}
aG:
	iS = m.G12
	ba = base.B2i32(v == iS)
cf:
	dW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dW {
		B = ba
		goto e
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	if dX != 0 {
		B = ba
		goto e
	}
	ch = v
	ci = ba
	goto Y
bH:
	ig = m.G24
	if aC != ig {
		goto cg
	}
	dH = m.G5
	if c == dH {
		aj = s
		ak = dH
		goto o
	}
	ih = m.G5
	dI = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ii = m.G24
	if dI != ii {
		goto ch
	}
	ij = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	if a7 != ce {
		goto ci
	}
	aD = int32(uint32(a7) >> 3)
cj:
	if aD == 0 {
		aE = s
		goto n
	}
	if aD == 1 {
		goto cd
	}
	a8 = aD<<2 + 8
	cf = aD
ck:
	ik = m.G5
	il = *(*int32)(unsafe.Add(a, uint32(c+a8)))
	im = *(*int32)(unsafe.Add(a, uint32(ik+a8)))
	dN = il - im
	if uint32(cf) < 2 {
		goto cl
	}
	if dN == 0 {
		a8 = a8 + -4
		cf = cf + -1
		goto ck
	}
cl:
	C = base.B2i32(dN == 0)
	goto c
bI:
	h5 = m.G24
	if dD != h5 {
		goto i
	}
	h6 = m.G5
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(h6)+8))
	if 15 < uint32(cd) {
		goto cm
	}
	h7 = m.G5
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	if base.F64_ne(a2, base.F64_convert_i32_s(h8*(1-cd&3))) != 0 {
		goto a
	}
	aE = s
	goto n
cm:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a2)<<1) {
		goto a
	}
	dE = cd & 3
	if base.F64_ge(a2, float64(0)) == 0 {
		goto cn
	}
	if 1 < uint32(dE) {
		goto a
	}
	if base.F64_lt(a2, float64(1.073741824e+09)) != 0 {
		goto a
	}
co:
	h9 = m.G5
	t = m.Env.PyObject_RichCompare(m, c, h9, int32(2))
	a = m.M
	if t == 0 {
		goto W
	}
	ia = m.G12
	if t == ia {
		goto aH
	}
	ib = m.G11
	if t == ib {
		goto aH
	}
	ic = m.G5
	if t != ic {
		goto cp
	}
aH:
	id = m.G12
	a6 = base.B2i32(t == id)
cq:
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		B = a6
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG == 0 {
		ch = t
		ci = a6
		goto Y
	}
	B = a6
	goto e
cn:
	if dE == 0 {
		goto a
	}
	if base.F64_gt(a2, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto co
cp:
	ie = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a6 = ie
	goto cq
cg:
	iw = m.G25
	if aC != iw {
		goto cr
	}
	dR = m.G5
	if c == dR {
		aj = s
		ak = dR
		goto o
	}
	ix = m.G5
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	iz = m.G25
	if iy != iz {
		goto i
	}
	iA = m.G5
	iB = m.Env.PyUnicode_Equal(m, c, iA)
	a = m.M
	C = base.B2i32(iB != 0)
	goto c
ch:
	in = m.G23
	if dI != in {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	io = m.G5
	a3 = *(*float64)(unsafe.Add(a, uint32(io)+8))
	if 15 < uint32(cg) {
		goto cs
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(a3, base.F64_convert_i32_s(ip*(1-cg&3))) != 0 {
		aE = s
		goto n
	}
	goto a
ci:
	dJ = 3
	dK = a7 & dJ
	if dK != ce&dJ {
		goto a
	}
	dL = 3
	dM = int32(uint32(a7) >> (uint(dL) % 32))
	if base.B2i32(dM-int32(uint32(ce)>>(uint(dL)%32)) != 0)&base.B2i32(dK != 1) != 0 {
		goto a
	}
	aD = dM
	goto cj
cs:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(a3)<<1) {
		goto a
	}
	dO = cg & 3
	if base.F64_ge(a3, float64(0)) == 0 {
		goto ct
	}
	if 1 < uint32(dO) {
		goto a
	}
	if base.F64_lt(a3, float64(1.073741824e+09)) != 0 {
		goto a
	}
cu:
	iq = m.G5
	u = m.Env.PyObject_RichCompare(m, c, iq, int32(2))
	a = m.M
	if u == 0 {
		goto W
	}
	ir = m.G12
	if u == ir {
		goto aI
	}
	is = m.G11
	if u == is {
		goto aI
	}
	it = m.G5
	if u != it {
		goto cv
	}
aI:
	iu = m.G12
	a9 = base.B2i32(u == iu)
cw:
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		B = a9
		goto e
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ == 0 {
		ch = u
		ci = a9
		goto Y
	}
	B = a9
	goto e
ct:
	if dO == 0 {
		goto a
	}
	if base.F64_gt(a3, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto cu
cv:
	iv = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	a9 = iv
	goto cw
cr:
	iC = m.G39
	if aC != iC {
		goto cx
	}
	dS = m.G5
	if c == dS {
		aj = s
		ak = dS
		goto o
	}
	iD = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	iE = m.G39
	if dT != iE {
		goto cy
	}
	iF = Fn4862(m, c)
	a = m.M
	C = iF
	goto c
cx:
	iI = m.G40
	if aC != iI {
		goto i
	}
	dU = m.G5
	if c == dU {
		aj = s
		ak = dU
		goto o
	}
	iJ = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	iK = m.G40
	if dV != iK {
		goto cz
	}
	iL = Fn4864(m, c)
	a = m.M
	C = iL
	goto c
cy:
	iG = m.G40
	if dT != iG {
		goto i
	}
	iH = Fn4863(m, c)
	a = m.M
	C = iH
	goto c
cz:
	iM = m.G39
	if dV != iM {
		goto i
	}
	iN = Fn4865(m, c)
	a = m.M
	C = iN
	goto c
ce:
	iT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ba = iT
	goto cf
cA:
	i9 = m.Env.PyUnicode_Equal(m, c, aF)
	a = m.M
	aG = base.B2i32(i9 != 0)
	goto t
s:
	d0 = 428
	w = m.Env.PyObject_RichCompare(m, c, aF, int32(2))
	a = m.M
	if w == 0 {
		f8 = d0
		goto ay
	}
	i4 = m.G12
	if w == i4 {
		goto aJ
	}
	i5 = m.G11
	if w == i5 {
		goto aJ
	}
	i6 = m.G5
	if w != i6 {
		goto cB
	}
aJ:
	i7 = m.G12
	ck = base.B2i32(w == i7)
cC:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d1 {
		goto aK
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d2
	if d2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	d3 = 0
	if d3 <= ck {
		aG = ck
		goto t
	}
	H = d3
	I = d0
	goto b
cc:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = m.G23
	if cj == i1 {
		goto s
	}
	i2 = m.G24
	if cj != i2 {
		goto cD
	}
	if c != aF {
		goto s
	}
	aG = 1
	goto t
cD:
	i3 = m.G25
	if cj != i3 {
		goto s
	}
	if c != aF {
		goto cA
	}
	aG = 1
	goto t
cB:
	i8 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ck = i8
	goto cC
cE:
	ju = m.G23
	if ef != ju {
		goto cF
	}
	kS = *(*float64)(unsafe.Add(a, uint32(k)+8))
	jv = m.Env.PyFloat_FromDouble(m, base.F64_div(kS, float64(360)))
	a = m.M
	al = k
	R = jv
	goto S
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	if k == 0 {
		goto aq
	}
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jm = m.G24
	jn = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[52])))
	if ef != jm {
		goto cE
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = k
	cm = jo
	eh = eg
	goto bN
cG:
	eb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if d9 != 0 {
		goto cH
	}
	ec = eb
cI:
	ed = 360
	ee = base.I32_rem_s(ec, ed)
	jl = m.Env.PyLong_FromLong(m, ee>>31&ed+ee)
	a = m.M
	k = jl
	goto u
bK:
	jk = m.Env.PyNumber_Remainder(m, d, cl)
	a = m.M
	k = jk
	goto u
bL:
	d9 = bb & 2
	ea = int32(uint32(bb) >> 3)
	if ea == 1 {
		goto cG
	}
	if ea != 2 {
		goto cJ
	}
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	kK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	g4 = kJ<<30 | kK
	if d9 != 0 {
		goto cK
	}
	g5 = g4
cL:
	g6 = 360
	g7 = base.I64_rem_s(g5, g6)
	jf = m.Env.PyLong_FromLongLong(m, g7>>63&g6+g7)
	a = m.M
	k = jf
	goto u
cJ:
	jg = m.G24
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+48))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	jj = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, d, cl)
	a = m.M
	k = jj
	goto u
cK:
	g5 = 0 - g4
	goto cL
cH:
	ec = 0 - eb
	goto cI
bO:
	jq = m.G24
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+48))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+120))
	jt = m.T0[js].(func(*base.Module, int32, int32) int32)(m, aH, eh)
	a = m.M
	al = aH
	R = jt
	goto S
bP:
	ej = 0 - ei
	goto bQ
cF:
	jw = m.Env.PyNumber_TrueDivide(m, k, eg)
	a = m.M
	al = k
	R = jw
	goto S
cM:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[57])))
	bd = Fn4866(m, d, jU, 1)
	a = m.M
	if bd != 0 {
		goto cN
	}
	H = 0
	I = 434
	goto b
aL:
	if es == 0 {
		goto cM
	}
	goto X
r:
	eo = 430
	x = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	if x == 0 {
		f8 = eo
		goto ay
	}
	jE = m.G12
	if x == jE {
		goto aM
	}
	jF = m.G11
	if x == jF {
		goto aM
	}
	jG = m.G5
	if x != jG {
		goto cO
	}
aM:
	jH = m.G12
	co = base.B2i32(x == jH)
cP:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto aN
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aN:
	er = 0
	if co < er {
		H = er
		I = eo
		goto b
	}
	es = co
	goto aL
b9:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jA = m.G23
	if cn == jA {
		goto r
	}
	jB = m.G24
	if cn != jB {
		goto cQ
	}
	if c == aI {
		goto X
	}
	goto r
cQ:
	jC = m.G25
	if cn != jC {
		goto r
	}
	if c == aI {
		goto X
	}
	jD = m.Env.PyUnicode_Equal(m, c, aI)
	a = m.M
	es = base.B2i32(jD != 0)
	goto aL
cO:
	jI = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	co = jI
	goto cP
ca:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cR
	}
	jL = m.G17
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, ev, jM)
	a = m.M
	if jN == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	ew = Fn4680(m, cp)
	a = m.M
	if ew == 0 {
		goto q
	}
	S = ew
	goto aA
cb:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto cS
	}
	jQ = m.G17
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, eC, jR)
	a = m.M
	if jS == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	eD = Fn4680(m, cq)
	a = m.M
	if eD == 0 {
		goto q
	}
	T = eD
	goto aC
cN:
	eK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eK {
		g = bd
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eL
	if eL != 0 {
		g = bd
		goto g
	}
	cr = bd
	goto T
bR:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto aO
	}
	jX = m.G17
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, eO, jY)
	a = m.M
	if jZ != 0 {
		goto cT
	}
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ct
	U = ct
	V = ct
	W = 436
	goto h
aO:
	cu = Fn4680(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	if cu != 0 {
		D = cu
		goto bT
	}
	eP = 0
	U = eP
	V = eP
	W = 436
	goto h
cT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bU:
	be = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eQ {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = eQ + 1
cU:
	eR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eR {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eR + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto aP
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aP:
	eU = b + 112
	aM = be
	an = cv
	eV = 4
	goto bV
bW:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j2 = m.G32
	if e0 == j2 {
		goto cW
	}
	j3 = m.G37
	if e0 != j3 {
		goto cX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e1 != 3 {
		aP = e1
		goto aQ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e3 {
		cw = e2
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = e3 + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = j4
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	bg = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e4 {
		e5 = cw
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = e4 + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e5 = j5
cZ:
	cx = *(*int32)(unsafe.Add(a, uint32(e5)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if e6 <= 1073741823 {
		cA = cx
		fd = e6
		fe = bg
		ff = aO
		goto aR
	}
	aR = cx
	aS = bg
	aT = aO
aS:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		E = aR
		F = aS
		G = aT
		goto v
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh == 0 {
		fp = e
		fq = aR
		fr = aS
		fs = aT
		goto aT
	}
	E = aR
	F = aS
	G = aT
v:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ft
	fu = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[49])))
	cB = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[58])))
	kk = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kj, cB, kk)
	a = m.M
	if aW == ft {
		goto c0
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fv {
		o = aW
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fv + 1
	o = aW
aU:
	fy = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[49])))
	cC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[59])))
	kp = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ko, cC, kp)
	a = m.M
	if aX == 0 {
		goto c1
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fz {
		y = aX
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fz + 1
	y = aX
aV:
	kt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ku = m.G22
	if kt == ku {
		goto c2
	}
	aY = y
	ap = 0
	fG = b + 116
	fH = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	kv = Fn4668(m, aY, fG, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kv
	if ap == 0 {
		goto Z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fI {
		goto Z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fJ
	if fJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	fK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fK {
		goto aW
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fL
	if fL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aW:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM == 0 {
		goto aa
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	kx = m.G22
	if kw == kx {
		goto c4
	}
	fR = b + 112 | 4
	aq = 0
	aZ = o
	fS = -2147483644
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	fT = Fn4668(m, aZ, fR, fS)
	a = m.M
	if aq == 0 {
		goto ab
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fW = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fW {
		goto aX
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fX
	if fX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aX:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fZ {
		goto aY
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f0
	if f0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aY:
	if fT == 0 {
		f2 = fY
		goto aZ
	}
	bu = fT
	bv = h
	bw = g
	bx = b
	by = E
	bz = G
	bA = F
	bB = j
	goto bi
ac:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f3 {
		goto a0
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f4
	if f4 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a0:
	ky = Fn4685(m)
	a = m.M
	if ky != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	kz = m.G1
	kA = m.G26
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, kz+41674, b+64)
	a = m.M
c6:
	n = 0
	f5 = 436
	if bj == n {
		p = n
		J = h
		K = g
		z = b
		L = n
		N = n
		O = n
		P = j
		q = n
		Z = f5
		goto f
	}
	bl = g
	X = n
	bm = n
	bn = j
	bo = f5
	as = bj
	bp = n
	bq = n
	br = h
	bs = n
	goto p
aT:
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	E = fq
	F = fr
	G = fs
	goto v
cX:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		U = e
		V = bf
		W = aN
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto a1
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fj
	if fj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	kd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(kd)+112))
	aU = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	ke = m.G1
	if aU != 0 {
		goto c7
	}
	fk = 0
	cI = ke + 21106
	cJ = fk
	bj = fk
	goto ac
aR:
	*(*int32)(unsafe.Add(a, uint32(cA))) = fd + 1
	aR = cA
	aS = fe
	aT = ff
	goto aS
c8:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fa + 1
c9:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fb {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fb + 1
da:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+24))
	fc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741824 <= fc {
		aR = cz
		aS = bh
		aT = aQ
		goto aS
	}
	cA = cz
	fd = fc
	fe = bh
	ff = aQ
	goto aR
aQ:
	if aP < 4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	j6 = m.G1
	j7 = m.G26
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, j6+104471, b+32)
	a = m.M
	U = e
	V = bf
	W = aN
	goto h
cW:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e7 == 3 {
		goto c8
	}
	aP = e7
	goto aQ
db:
	cy = 0
	if aP < cy {
		U = e
		V = cy
		W = aN
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	e8 = m.G1
	if aP == 1 {
		goto dc
	}
	e9 = 21106
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e8 + e9
	ka = m.G26
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, e8+41674, b+48)
	a = m.M
	U = e
	V = cy
	W = aN
	goto h
dc:
	e9 = 104795
	goto dd
c7:
	kf = m.G1
	ao = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ao == 0 {
		cI = kf + 104795
		cJ = 1
		bj = 0
		goto ac
	}
	kg = m.G1
	aV = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aV == 0 {
		cI = kg + 21106
		cJ = 2
		bj = ao
		goto ac
	}
	fl = 0
	kh = m.T0[bi].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ki = Fn4827(m, kh, 3)
	a = m.M
	if !(fl <= ki) {
		fm = 0
		bl = g
		X = aV
		bm = fl
		bn = j
		bo = 436
		as = ao
		bp = fm
		bq = i
		br = h
		bs = fm
		goto p
	}
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fn {
		E = aV
		F = ao
		G = aU
		goto v
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fo
	if fo != 0 {
		E = aV
		F = ao
		G = aU
		goto v
	}
	fp = i
	fq = aV
	fr = ao
	fs = aU
	goto aT
aZ:
	p = 0
	J = h
	K = g
	z = b
	L = E
	N = G
	O = F
	P = j
	q = f2
	Z = 437
	goto f
a2:
	f2 = 0
	goto aZ
c0:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto de
	}
	kl = m.G17
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, fw, km)
	a = m.M
	if kn == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fx = Fn4680(m, cB)
	a = m.M
	if fx == 0 {
		goto a2
	}
	o = fx
	goto aU
aa:
	f1 = 0
	bl = g
	X = f1
	bm = G
	bn = j
	bo = 437
	as = o
	bp = F
	bq = f1
	br = h
	bs = E
	goto p
c1:
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA == 0 {
		goto df
	}
	kq = m.G17
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, fA, kr)
	a = m.M
	if ks == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fB = Fn4680(m, cC)
	a = m.M
	if fB == 0 {
		goto aa
	}
	y = fB
	goto aV
c2:
	cD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fC + 1
dg:
	fD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fD {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fD + 1
dh:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto a3
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fF
	if fF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	aY = cD
	ap = cE
	fG = b + 112
	fH = 2
	goto c3
c4:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fN {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fN + 1
di:
	fO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fO {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fO + 1
dj:
	fP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fP {
		goto a4
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fQ
	if fQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a4:
	fR = b + 112
	aq = cG
	aZ = cF
	fS = 5
	goto c5
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hw, b, c0, hx, bg, c1, b0, c2, b1, c3, hy, hz, b2, c4, b3, c5 int32
	var bh, hA, hB, hC, hD, hE, c6, b4, b5, c7, hF, c8, c9, b6, aq, ar int32
	var hG, hH, hI, hJ, da, o, D, S, bi, hK, hL, hM, hN, as, db, bj int32
	var bk, dc, hO, hP, dd, aI, aJ, hQ, E, bl, hR, de, df, dg, b7, dh int32
	var di, dj, hS, b8, b9, ca, dk, dl, c, d, dm, dn, hT, do, hU, dp int32
	var hV, hW, F, hX, dq, hY, dr, hZ, h0, e, ds, dt, h1, du, h2, dv int32
	var h3, h4, p, h5, aK, h6, h7, cb, h8, h9, ia, dw, G, ib, ic, id int32
	var ie, ig, cc, dx, dy, dz, ih, aL, dA, dB, bm, dC, ii, ij, dD, dE int32
	var ik, il, dF, dG, im, cd, in, aM, dH, dI, io, ip, iq, dJ, g, dK int32
	var T, dL, ir, dM, is, it, iu, iv, dN, iw, ix, dO, iy, dP, dQ, dR int32
	var dS, Z, dT, dU, iz, iA, ce, cf, dV, dW, iB, bn, bo, aN, cg, ch int32
	var bp, bq, br, bs, ci, dX, dY, at, au, av, aw, H, dZ, d0, d1, bt int32
	var bu, bv, t, u, iC, f, d2, d3, d4, U, d5, d6, cj, d7, bw, iD int32
	var aO, iE, iF, ck, iG, iH, iI, iJ, d8, d9, ea, eb, ec, ed, iK, iL int32
	var cl, cm, ee, ef, eg, eh, ax, aP, ei, ej, iM, iN, iO, iP, ek, el int32
	var cn, em, en, eo, ep, eq, er, es, et, I, iQ, iR, iS, iT, iU, co int32
	var eu, ev, ew, iV, iW, aQ, iX, iY, cp, iZ, i0, i1, J, i2, i3, i4 int32
	var i5, i6, cq, ex, ey, i7, aR, ez, eA, eB, i8, i9, cr, cs, bx, eC int32
	var eD, eE, aS, eF, eG, aT, ct, eH, K, aU, ja, cu, aa, jb, eI, cv int32
	var eJ, cw, eK, jc, cx, L, N, eL, eM, jd, je, aV, aW, eN, eO, cy int32
	var cz, eP, eQ, by, V, ab, bz, jf, jg, eR, eS, eT, eU, cA, O, jh int32
	var ji, jj, jk, eV, eW, eX, eY, eZ, e0, e1, jl, cB, jm, aX, e2, e3 int32
	var jn, jo, jp, e4, cC, cD, e5, jq, e6, jr, js, aY, aZ, e7, e8, cE int32
	var cF, e9, fa, v, q, bA, bB, jt, ju, a0, fb, jv, fc, fd, cG, fe int32
	var ff, cH, fg, fh, fi, fj, cI, fk, r, fl, jw, fm, jx, fn, jy, jz int32
	var ac, fo, jA, W, fp, jB, jC, ay, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, cJ, fz, bC, fA, fB, fC, fD, fE, cK, cL, fF, fG, w, x, y int32
	var bD, fH, fI, fJ, fK, B, C, z, fL, bE, fM, fN, fO, bF, fP, fQ int32
	var fR, fS, fT, bG, fU, fV, fW, fX, fY, fZ, jD, ad, X, jE, f0, jF int32
	var jG, jH, jI, jJ, cM, f1, cN, f2, jK, f3, cO, f4, jL, jM, cP, f5 int32
	var az, f6, f7, jN, cQ, jO, a1, f8, f9, jP, jQ, jR, ga, cR, ae, jS int32
	var gb, jT, gc, jU, jV, A, gd, ge, cS, jW, gf, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, j7, a2, a3, j8, j9, a4, gg, gh, gi, ka, kb int32
	var a5, a6, gj, gk, cT, cU, gl, gm, Y, af, bH, bI, a7, gn, gp, gq int32
	var gr, gs, gt, a8, gu, gv, gw, s, a9, bJ, gx, gy, bK, gz, gA, gB int32
	var P, bL, kc, gC, gD, cV, gE, ba, gF, cW, gG, bb, gH, bc, gI, gJ int32
	var gK, bM, gL, gM, gN, gO, gP, gQ, aA, bN, bO, kd, ke, bP, gR, gS int32
	var gT, gU, gV, gW, cX, aB, gX, bQ, gY, gZ, g0, g1, cY, g2, g3, aC int32
	var aD, aE, aF, aG, h, i, j, k, l, n, bR, g4, g5, g6, g7, Q int32
	var ag, ah, ai, aH, bS, g8, g9, ha, hb, bT, hc, hd, bU, he, hf, hg int32
	var cZ, aj, ak, al, am, hh, hi, an, R, ao, ap, hj, hk, hl, hm, bV int32
	var hn, ho, bW, hp, hq, bd, bX, kf, kg, kh, bY, hr, hs, bZ, ht, hu int32
	var hv, be, bf int32
	var ki int64
	_, _, _, _ = hC, iu, ke, kh
	hw = m.G0
	b = hw - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c0 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hx
	ki = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ki
	if l3 == 0 {
		goto ao
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg < 0 {
		goto i
	}
	if bg == 0 {
		goto ao
	}
	c1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto bg
	case 1:
		goto ap
	case 2:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh + 6600
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh + 21106
	hA = m.G13
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, bh+104387, b+16)
	a = m.M
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bZ == 0 {
		goto w
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ht {
		goto w
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hu
	if hu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	hv = m.G1
	Fn5516(m, hv+6560, 2540, hv+2659)
	a = m.M
	be = b
	bf = 0
k:
	m.G0 = be + 128
	return bf
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bY == 0 {
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hr {
		goto j
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hs
	if hs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX + 6600
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX + 21106
	kf = m.G13
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bX+104387, b+48)
	a = m.M
	goto i
bj:
	bd = aq + 2
	goto e
bk:
	bd = aq + 3
	goto e
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	bi = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[64])))
	hN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65])))
	as = Fn5501(m, hM, b+80, 2, hN, 1)
	a = m.M
	if as != 0 {
		goto bl
	}
	db = 0
	at = db
	au = S
	av = db
	aw = 2551
f:
	aC = 0
	aD = at
	aE = au
	aF = av
	aG = aw
g:
	h = 0
	i = aC
	j = aD
	k = aE
	l = aF
	n = aG
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bR == 0 {
		goto x
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < g4 {
		goto x
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = g5
	if g5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
x:
	if i == 0 {
		Q = h
		ag = j
		ah = k
		ai = l
		aH = n
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g6 {
		Q = h
		ag = j
		ah = k
		ai = l
		aH = n
		goto h
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g7
	if g7 != 0 {
		Q = h
		ag = j
		ah = k
		ai = l
		aH = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Q = h
	ag = j
	ah = k
	ai = l
	aH = n
h:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bS == 0 {
		goto y
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g8 {
		goto y
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g9
	if g9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	ha = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ha {
		goto z
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hb
	if hb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bT == 0 {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
A:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bU == 0 {
		goto B
	}
	he = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < he {
		goto B
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hf
	if hf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	hg = m.G1
	Fn5516(m, hg+6560, aH, hg+2659)
	a = m.M
	cZ = 0
	if ah == cZ {
		an = ag
		R = b
		ao = cZ
		ap = ai
		goto C
	}
	aj = ag
	ak = cZ
	al = ah
	am = ai
m:
	hh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hh {
		an = aj
		R = b
		ao = ak
		ap = am
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hi
	if hi != 0 {
		an = aj
		R = b
		ao = ak
		ap = am
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = aj
	R = b
	ao = ak
	ap = am
C:
	if ap == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	bV = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if bV == 0 {
		goto F
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hn {
		goto F
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ho
	if ho != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	bW = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if bW == 0 {
		be = R
		bf = ao
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hp {
		be = R
		bf = ao
		goto k
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hq
	if hq != 0 {
		be = R
		bf = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	be = R
	bf = ao
	goto k
aq:
	c6 = (2 - l2) & 3
	if c6 == 0 {
		b6 = l2
		goto bm
	}
	b4 = l2
	b5 = b + 72 + l2<<2
	c7 = c6
bn:
	hF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if hF == 0 {
		bd = b4
		goto e
	}
	c8 = b4 + 1
	c9 = c7 + -1
	if c9 != 0 {
		b4 = c8
		b5 = b5 + 4
		c7 = c9
		goto bn
	}
	b6 = c8
bm:
	if uint32(l2+1) < 3 {
		goto l
	}
	aq = b6
	ar = b + 72 + b6<<2
bo:
	hG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if hG == 0 {
		bd = aq
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if hH != 0 {
		goto bp
	}
	bd = aq + 1
	goto e
bg:
	hD = m.G1
	hE = Fn5653(m, l3, c1, b+80, b+72, l2, bg, hD+6600)
	a = m.M
	if hE < 0 {
		goto i
	}
	goto aq
ao:
	if l2 != 2 {
		goto bi
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c4 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c4 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c5 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c5 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	goto l
ap:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c3 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	hy = m.G1
	hz = Fn5653(m, l3, c1, b+80, b+72, l2, bg, hy+6600)
	a = m.M
	if hz < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto aq
bh:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b0
	goto ap
bp:
	hI = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if hI == 0 {
		goto bj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if hJ == 0 {
		goto bk
	}
	da = aq + 4
	if da != 2 {
		aq = da
		ar = ar + 16
		goto bo
	}
	goto l
ar:
	h = bm
	i = 0
	j = e
	k = c
	l = d
	n = 2557
	goto a
G:
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cu = ja
bu:
	aa = *(*int32)(unsafe.Add(a, uint32(cu)))
	if aa == 0 {
		goto bv
	}
	jb = m.G5
	if aa != jb {
		goto bw
	}
bv:
	eI = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if eI != 0 {
		cu = eI
		goto bu
	}
	cv = 0
	cx = cv
	L = cv
	N = cv
bx:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
by:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
bz:
	jd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	je = m.G22
	if jd == je {
		goto bA
	}
	by = -2147483647
	V = 0
	ab = d
	bz = bj
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	jf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jf
	jg = Fn5509(m, ab, bz, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jg
	if V == 0 {
		goto I
	}
	eR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eR {
		goto I
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	if eS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	eT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
as:
	cA = 2564
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O != 0 {
		goto bB
	}
	B = c
	C = 0
	z = cA
d:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == fL {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fM {
		goto J
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN
	if fN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
J:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == fO {
		goto K
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fP {
		goto K
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fQ
	if fQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
K:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fR
	if C == fR {
		goto L
	}
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fS {
		goto L
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fT
	if fT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto M
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fU {
		goto M
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fV
	if fV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fW
	if B == fW {
		goto N
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fX {
		goto N
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fY
	if fY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	fZ = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	jD = m.G17
	if fZ == 0 {
		aB = z
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	X = *(*int32)(unsafe.Add(a, uint32(jD)))
	if ad == X {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if f0&67108864 == 0 {
		goto bC
	}
	jF = Fn5692(m, ad, X)
	a = m.M
	cP = jF
at:
	if cP == 0 {
		aB = z
		goto n
	}
O:
	f5 = m.G1
	Fn5516(m, f5+6560, z, f5+2659)
	a = m.M
	Fn5668(m, aU, b+120, b+116, b+112)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f6 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = f6 + 1
bD:
	f7 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[66])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[67])))
	jO = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cQ, jO)
	a = m.M
	if a1 == 0 {
		goto bE
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f8 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f8 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	ae = a1
bG:
	jS = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[68])))
	jT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if gc == 0 {
		goto bH
	}
	jU = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, ae, gb)
	a = m.M
	A = jU
bI:
	if A != 0 {
		goto bJ
	}
	s = 0
b:
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	if s == bJ {
		goto P
	}
	gx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gx {
		goto P
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gy
	if gy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bK == 0 {
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gz {
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA
	if gA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Q:
	gB = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	P = *(*int32)(unsafe.Add(a, uint32(gB)))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(gB))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if P == bL {
		goto bK
	}
	kc = m.G5
	if P != kc {
		goto bL
	}
bK:
	if P == 0 {
		goto R
	}
	gC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gC {
		goto R
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gD
	if gD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	gG = 0
	bb = gG
	gH = bL
	bc = gG
bM:
	Fn5668(m, a9, b+104, b+100, b+96)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gI {
		goto au
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gJ
	if gJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
au:
	gK = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gH
	if bM == 0 {
		goto S
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gL {
		goto S
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gM
	if gM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
S:
	if bc == 0 {
		goto T
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto T
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gO
	if gO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
T:
	if bb == 0 {
		goto U
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gP {
		goto U
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gQ
	if gQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bO == 0 {
		goto av
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if kd == aA {
		goto av
	}
	ke = m.Env.PyException_SetTraceback(m, bO, aA)
	a = m.M
av:
	bP = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = bO
	if bP == 0 {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gR {
		goto V
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gS
	if gS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
V:
	if bN == 0 {
		goto W
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gT {
		goto W
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gU
	if gU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
W:
	if aA == 0 {
		goto X
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gV {
		goto X
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gW
	if gW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cX
	aB = 2568
n:
	gX = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = cx
	if bQ == 0 {
		goto Y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gY {
		goto Y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gZ
	if gZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
Y:
	if L == 0 {
		goto Z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g0 {
		goto Z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g1
	if g1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	cY = 0
	if N == cY {
		goto aa
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g2 {
		goto aa
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g3
	if g3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aC = cY
	aD = K
	aE = c
	aF = d
	aG = aB
	goto g
aw:
	d1 = 0
	bt = d1
	bu = b + 112
	bv = d1
ab:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	t = bv
	u = bt
ax:
	iC = Fn5673(m, H, dZ, b+124, b+112, b+108, d0)
	a = m.M
	switch iC + 1 {
	case 0:
		cr = t
		cs = u
		goto ay
	case 1:
		goto bN
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto ac
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d4
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == d4 {
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d5 {
		goto ad
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d6
	if d6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		bw = cj
		goto bO
	}
	d7 = cj + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	bw = d7
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	iD = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[69])))
	iE = m.G5
	if aO != iE {
		goto bP
	}
	iF = m.G5
	if f != iF {
		goto o
	}
	aT = bw
ae:
	ct = b + 108
	if 1073741823 < aT {
		bt = f
		bu = ct
		bv = U
		goto ab
	}
	eH = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eH
	if eH != 0 {
		bt = f
		bu = ct
		bv = U
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bt = f
	bu = ct
	bv = U
	goto ab
az:
	H = Z
	dZ = 0
	d0 = dS
	goto aw
bl:
	bj = b + 84
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	dc = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hP
	dd = bk
	aI = bk
	aJ = bk
bQ:
	hQ = *(*int32)(unsafe.Add(a, uint32(b+80+dd<<2)))
	E = Fn5502(m, as, hQ)
	a = m.M
	if E == 0 {
		goto bR
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	switch hR {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
		b7 = bl
		dh = aI
		di = aJ
	}
bU:
	if 1073741823 < b7 {
		goto aA
	}
	dj = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dj
	if dj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b8 = hS
	b9 = dh
	ca = di
bV:
	dk = 1
	dl = b8 + dk
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dl
	if b8 < dk {
		dd = dl
		aI = b9
		aJ = ca
		goto bQ
	}
	c = b9
	d = ca
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dm {
		goto aB
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	if dn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aB:
	hT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[70])))
	hU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dp == 0 {
		goto bX
	}
	hV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, D, do)
	a = m.M
	F = hV
bY:
	if F != 0 {
		goto bZ
	}
	at = 0
	au = c
	av = d
	aw = 2553
	goto f
aC:
	ci = 0
	dX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dX {
		at = ci
		au = bq
		av = br
		aw = bs
		goto f
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dY
	if dY != 0 {
		at = ci
		au = bq
		av = br
		aw = bs
		goto f
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	at = ci
	au = bq
	av = br
	aw = bs
	goto f
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 2
	c = aI
	d = E
	goto bW
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bp = as
	bq = aI
	br = aJ
	bs = 2551
	goto aC
aD:
	dg = bl + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = dg
	b7 = dg
	dh = de
	di = df
	goto bU
bT:
	if 1073741824 <= bl {
		goto b0
	}
	de = aI
	df = E
	goto aD
bS:
	if bl < 1073741824 {
		de = E
		df = aJ
		goto aD
	}
	b8 = 0
	b9 = E
	ca = aJ
	goto bV
bX:
	hW = m.Env.PyObject_GetAttr(m, D, do)
	a = m.M
	F = hW
	goto bY
bZ:
	hX = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[71])))
	hY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if dr == 0 {
		goto b1
	}
	hZ = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, F, dq)
	a = m.M
	e = hZ
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	if e != 0 {
		goto b3
	}
	bp = F
	bq = c
	br = d
	bs = 2553
	goto aC
b1:
	h0 = m.Env.PyObject_GetAttr(m, F, dq)
	a = m.M
	e = h0
	goto b2
b3:
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ds {
		goto aE
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dt
	if dt != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	h1 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[72])))
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dv == 0 {
		goto b4
	}
	h3 = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, D, du)
	a = m.M
	p = h3
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	if p != 0 {
		goto b6
	}
	Q = 0
	ag = e
	ah = c
	ai = d
	aH = 2554
	goto h
b4:
	h4 = m.Env.PyObject_GetAttr(m, D, du)
	a = m.M
	p = h4
	goto b5
b6:
	h5 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[73])))
	h6 = m.G5
	if aK != h6 {
		goto b7
	}
	h7 = m.G5
	if p != h7 {
		goto p
	}
	aL = 1
q:
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto aF
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bm
	if aL != 0 {
		goto b8
	}
	K = e
	goto G
b9:
	ih = m.Env.PyUnicode_Equal(m, p, aK)
	a = m.M
	aL = base.B2i32(ih != 0)
	goto q
p:
	dw = 2554
	G = m.Env.PyObject_RichCompare(m, p, aK, int32(2))
	a = m.M
	if G == 0 {
		at = e
		au = c
		av = d
		aw = dw
		goto f
	}
	ib = m.G12
	if G == ib {
		goto aG
	}
	ic = m.G11
	if G == ic {
		goto aG
	}
	id = m.G5
	if G != id {
		goto ca
	}
aG:
	ie = m.G12
	cc = base.B2i32(G == ie)
cb:
	dx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dx {
		goto aH
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dy
	if dy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aH:
	dz = 0
	if dz <= cc {
		aL = cc
		goto q
	}
	aC = dz
	aD = e
	aE = c
	aF = d
	aG = dw
	goto g
b7:
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h8 = m.G23
	if cb == h8 {
		goto p
	}
	h9 = m.G24
	if cb != h9 {
		goto cc
	}
	if p != aK {
		goto p
	}
	aL = 1
	goto q
cc:
	ia = m.G25
	if cb != ia {
		goto p
	}
	if p != aK {
		goto b9
	}
	aL = 1
	goto q
ca:
	ig = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cc = ig
	goto cb
b8:
	dC = 2554
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[69])))
	dD = m.Env.PySequence_Contains(m, e, ij)
	a = m.M
	if !(0 <= dD) {
		h = bm
		i = 0
		j = e
		k = c
		l = d
		n = dC
		goto a
	}
	if dD == 1 {
		goto cd
	}
	dE = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[74])))
	dF = m.Env.PySequence_Contains(m, e, il)
	a = m.M
	if dF < dE {
		aC = dE
		aD = e
		aE = c
		aF = d
		aG = dC
		goto g
	}
	if dF != 1 {
		K = e
		goto G
	}
cd:
	dG = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[66])))
	cd = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[75])))
	in = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, im, cd, in)
	a = m.M
	if aM == 0 {
		goto ce
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dH {
		g = aM
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dH + 1
	g = aM
aI:
	dK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dK
	T = 2559
	if dK == 0 {
		h = bm
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dL
	ir = m.G5
	if e != ir {
		goto cf
	}
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM + 14935
	is = m.G4
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, dM+104551, b)
	a = m.M
	iv = m.G5
	h = dL
	i = g
	j = iv
	k = c
	l = d
	n = T
	goto a
ce:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto cg
	}
	io = m.G17
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dI, ip)
	a = m.M
	if iq == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	dJ = Fn5519(m, cd)
	a = m.M
	if dJ == 0 {
		goto ar
	}
	g = dJ
	goto aI
cf:
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iw = m.G10
	ix = m.G1
	if dN == iw {
		goto ch
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[76])))
	iy = m.G38
	if dN != iy {
		goto ci
	}
ch:
	dP = m.Env.PyDict_Size(m, e)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dQ <= 1073741823 {
		goto cj
	}
	aN = e
	cg = dP
	ch = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aN
	if aN == 0 {
		aC = g
		aD = e
		aE = c
		aF = d
		aG = T
		goto g
	}
	H = aN
	dZ = cg
	d0 = ch
	goto aw
ci:
	if dO == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	dS = 0
	Z = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483647), dS)
	a = m.M
	if Z != 0 {
		goto cl
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dT
	h = dT
	i = g
	j = e
	k = c
	l = d
	n = T
	goto a
cj:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ + dR
	aN = e
	cg = dP
	ch = dR
	goto aJ
r:
	aN = bn
	cg = bo
	ch = 0
	goto aJ
ck:
	iB = m.Env.PyObject_GetIter(m, e)
	a = m.M
	bn = iB
	bo = 0
	goto r
cl:
	dU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iz = m.G32
	if dU == iz {
		goto az
	}
	iA = m.G37
	if dU == iA {
		goto az
	}
	ce = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	cf = 0
	dV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dV {
		bn = ce
		bo = cf
		goto r
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dW
	if dW != 0 {
		bn = ce
		bo = cf
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bn = ce
	bo = cf
	goto r
aK:
	if aS == 0 {
		h = H
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eF {
		h = H
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eG
	if eG != 0 {
		h = H
		i = g
		j = e
		k = c
		l = d
		n = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	h = H
	i = g
	j = e
	k = c
	l = d
	n = T
	goto a
aL:
	eD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eD {
		goto aM
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eE
	if eE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aM:
	aS = eC
	goto aK
ay:
	if cs == 0 {
		aS = cr
		goto aK
	}
	bx = cs
	eC = cr
	goto aL
s:
	cr = U
	cs = f
	goto ay
aN:
	if ew != 0 {
		goto cm
	}
	iV = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = iV
	goto ae
o:
	I = m.Env.PyObject_RichCompare(m, f, aO, int32(3))
	a = m.M
	if I == 0 {
		goto s
	}
	iQ = m.G12
	if I == iQ {
		goto aO
	}
	iR = m.G11
	if I == iR {
		goto aO
	}
	iS = m.G5
	if I != iS {
		goto cn
	}
aO:
	iT = m.G12
	co = base.B2i32(I == iT)
co:
	eu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eu {
		goto aP
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ev
	if ev != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	if co < 0 {
		goto s
	}
	ew = co
	goto aN
bN:
	d8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d8 {
		goto aQ
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d9
	if d9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	if u == 0 {
		goto af
	}
	ea = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	if t == 0 {
		goto ag
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto ag
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	iK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iL = m.G22
	if iK == iL {
		goto cp
	}
	ax = 0
	aP = g
	ei = -2147483646
	ej = bj
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	iM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iM
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	iP = Fn5509(m, aP, ej, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iP
	if ax == 0 {
		goto ah
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ek {
		goto ah
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = el
	if el != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	em = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < em {
		goto aR
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = en
	if en != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aR:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ep {
		goto aS
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq
	if eq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aS:
	er = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if er != 0 {
		goto cr
	}
	Q = eo
	ag = e
	ah = c
	ai = d
	aH = 2557
	goto h
bP:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iG = m.G23
	if ck == iG {
		goto o
	}
	iH = m.G24
	if ck != iH {
		goto cs
	}
	if f == aO {
		aT = bw
		goto ae
	}
	goto o
cs:
	iI = m.G25
	if ck != iI {
		goto o
	}
	if f == aO {
		aT = bw
		goto ae
	}
	iJ = m.Env.PyUnicode_Equal(m, f, aO)
	a = m.M
	ew = base.B2i32(iJ == 0)
	goto aN
cp:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ee {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ee + 1
ct:
	ef = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ef {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ef + 1
cu:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto aT
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eh
	if eh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aT:
	ax = cm
	aP = cl
	ei = 3
	ej = b + 80
	goto cq
cr:
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	K = er
	goto G
cn:
	iU = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	co = iU
	goto co
cm:
	iW = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[74])))
	iX = m.G5
	if aQ != iX {
		goto cv
	}
	iY = m.G5
	if f != iY {
		goto t
	}
	aR = 0
u:
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto aV
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eA
	if eA != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	if aR == eB {
		t = U
		u = f
		goto ax
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i9 = m.Env.PyDict_SetItem(m, i8, f, U)
	a = m.M
	if i9 == 0 {
		t = U
		u = f
		goto ax
	}
	bx = f
	eC = U
	goto aL
cw:
	i7 = m.Env.PyUnicode_Equal(m, f, aQ)
	a = m.M
	aR = base.B2i32(i7 == 0)
	goto u
t:
	J = m.Env.PyObject_RichCompare(m, f, aQ, int32(3))
	a = m.M
	if J == 0 {
		goto s
	}
	i2 = m.G12
	if J == i2 {
		goto aW
	}
	i3 = m.G11
	if J == i3 {
		goto aW
	}
	i4 = m.G5
	if J != i4 {
		goto cx
	}
aW:
	i5 = m.G12
	cq = base.B2i32(J == i5)
cy:
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ex {
		goto aX
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ey
	if ey != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aX:
	if cq < 0 {
		goto s
	}
	aR = cq
	goto u
cv:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = m.G23
	if cp == iZ {
		goto t
	}
	i0 = m.G24
	if cp != i0 {
		goto cz
	}
	if f != aQ {
		goto t
	}
	aR = 0
	goto u
cz:
	i1 = m.G25
	if cp != i1 {
		goto t
	}
	if f != aQ {
		goto cw
	}
	aR = 0
	goto u
cx:
	i6 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cq = i6
	goto cy
bw:
	eJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eJ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eJ + 1
cA:
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < eK {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = eK + 1
cB:
	jc = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	cx = aa
	L = cw
	N = jc
	goto bx
bA:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eN + 1
cC:
	eO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO + 1
cD:
	cy = 2
	cz = b + 80
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		by = cy
		V = aW
		ab = aV
		bz = cz
		goto H
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		by = cy
		V = aW
		ab = aV
		bz = cz
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	by = cy
	V = aW
	ab = aV
	bz = cz
	goto H
bB:
	jh = m.G12
	if O == jh {
		goto aY
	}
	ji = m.G11
	if O == ji {
		goto aY
	}
	jj = m.G5
	if O != jj {
		goto cE
	}
aY:
	jk = m.G12
	eX = base.B2i32(O == jk)
cF:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aZ
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e0
	if eX == e0 {
		goto cG
	}
	e1 = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[66])))
	cB = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[78])))
	jm = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cB, jm)
	a = m.M
	if aX == 0 {
		goto cH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		cC = aX
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2 + 1
	cC = aX
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
cI:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = m.G22
	if jr == js {
		goto cJ
	}
	v = c
	q = 0
	bA = -2147483647
	bB = bj
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	jt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jt
	ju = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	if a0 == 0 {
		goto cK
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fb {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fb + 1
cL:
	jv = m.Env.PyObject_Vectorcall(m, v, bB, bA, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jv
	if q == 0 {
		goto aj
	}
	fc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fc {
		goto aj
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fd
	if fd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fe = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fe {
		goto a1
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = ff
	if ff != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fg = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fg {
		goto a2
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fh
	if fh != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto a3
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	cI = 2564
	fk = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if r != 0 {
		goto cM
	}
	w = fk
	x = 0
	y = cI
c:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bD == 0 {
		B = w
		C = x
		z = y
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fH {
		B = w
		C = x
		z = y
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fI
	if fI != 0 {
		B = w
		C = x
		z = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	B = w
	C = x
	z = y
	goto d
a4:
	B = c
	C = 0
	z = cA
	goto d
cN:
	fJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if fJ <= 1073741823 {
		goto cO
	}
	aj = K
	ak = ay
	al = c
	am = d
	goto m
cE:
	eV = 0
	eW = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if eV <= eW {
		eX = eW
		goto cF
	}
	w = c
	x = eV
	y = 2564
	goto c
cG:
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < e5 {
		e6 = cD
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = e5 + 1
	jq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e6 = jq
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e6
	goto cI
cH:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cQ
	}
	jn = m.G17
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, e3, jo)
	a = m.M
	if jp == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	e4 = Fn5519(m, cB)
	a = m.M
	if e4 == 0 {
		goto a4
	}
	cC = e4
	goto a0
cJ:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7 + 1
cR:
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e8 + 1
cS:
	cE = 2
	cF = b + 80
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		v = aY
		q = aZ
		bA = cE
		bB = cF
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		v = aY
		q = aZ
		bA = cE
		bB = cF
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = aY
	q = aZ
	bA = cE
	bB = cF
	goto ai
cK:
	if q != 0 {
		goto cT
	}
	B = v
	C = 0
	z = cA
	goto d
cM:
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fl + 1
cU:
	jw = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[80])))
	jx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if fn == 0 {
		goto cV
	}
	jy = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, D, fm)
	a = m.M
	ac = jy
cW:
	if ac != 0 {
		goto cX
	}
	w = fk
	x = r
	y = 2565
	goto c
cV:
	jz = m.Env.PyObject_GetAttr(m, D, fm)
	a = m.M
	ac = jz
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	fo = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jA
	W = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	if W == 0 {
		w = ac
		x = r
		y = cI
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fp + 1
cY:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[83])))
	ay = m.Env.PyObject_VectorcallMethod(m, jC, b+80, int32(-2147483646), W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	fq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fq {
		goto a5
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fr
	if fr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	fs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fs {
		goto a6
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ft
	if ft != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fu {
		goto a7
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fv
	if fv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a7:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto a8
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	if ay == cJ {
		w = fw
		x = cJ
		y = cI
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = cx
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fA
	if bC == fA {
		goto ak
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fB {
		goto ak
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fC
	if fC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ak:
	if L == 0 {
		goto al
	}
	fD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fD {
		goto al
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fE
	if fE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if N != 0 {
		goto cN
	}
	aj = K
	ak = ay
	al = c
	am = d
	goto m
cT:
	cK = 2564
	cL = 0
	fF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fF {
		w = v
		x = cL
		y = cK
		goto c
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fG
	if fG != 0 {
		w = v
		x = cL
		y = cK
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = v
	x = cL
	y = cK
	goto c
cO:
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fK
	if fK != 0 {
		aj = K
		ak = ay
		al = c
		am = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aj = K
	ak = ay
	al = c
	am = d
	goto m
bC:
	jG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+84))
	if -1 < jH {
		goto v
	}
	if -1 < f0 {
		goto v
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jI&1073741824 == 0 {
		goto v
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if jJ&64 == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cM == 0 {
		goto cZ
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if f1 < 1 {
		aB = z
		goto n
	}
	cN = cM + 16
	f2 = f1
c0:
	jK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if jK == X {
		goto O
	}
	f3 = f2 + -1
	if f3 == 0 {
		aB = z
		goto n
	}
	cN = cN + 4
	f2 = f3
	goto c0
v:
	jM = m.Env.PyErr_GivenExceptionMatches(m, ad, X)
	a = m.M
	cP = jM
	goto at
cZ:
	cO = ad
c1:
	if cO == 0 {
		goto c2
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	if f4 != X {
		cO = f4
		goto c1
	}
	goto O
c2:
	jL = m.G19
	cP = base.B2i32(X == jL)
	goto at
bE:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto a9
	}
	jP = m.G17
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, f9, jQ)
	a = m.M
	if jR != 0 {
		goto c3
	}
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ga
	s = ga
	goto b
a9:
	cR = Fn5519(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR
	if cR != 0 {
		ae = cR
		goto bG
	}
	s = 0
	goto b
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
bH:
	jV = m.Env.PyObject_GetAttr(m, ae, gb)
	a = m.M
	A = jV
	goto bI
bJ:
	gd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gd {
		goto ba
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge
	if ge != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ba:
	cS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jW = m.G25
	if cS != jW {
		goto c4
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gf {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gf + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	a3 = o
c6:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[84])))
	a4 = m.Env.PyUnicode_Concat(m, j9, a3)
	a = m.M
	if a4 == 0 {
		s = A
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gg {
		goto bb
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gh
	if gh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bb:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gi
	ka = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kb = m.G22
	if ka == kb {
		goto c7
	}
	Y = gi
	af = A
	bH = -2147483647
	bI = bj
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	a7 = Fn5509(m, af, bI, bH)
	a = m.M
	if Y == 0 {
		goto an
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gn {
		goto an
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gp
	if gp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
an:
	gq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gq {
		goto bc
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gr
	if gr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bc:
	gs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gs {
		goto bd
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gt
	if gt != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	a8 = 0
	if a7 == a8 {
		s = a8
		goto b
	}
	gu = 0
	Fn5551(m, a7, gu, gu, az)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gv {
		s = a8
		goto b
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gw
	if gw != 0 {
		s = a8
		goto b
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	s = a8
	goto b
c4:
	jX = m.G24
	if cS != jX {
		goto c8
	}
	jY = m.G24
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
	j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a2 = j0
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	if a2 == 0 {
		s = A
		goto b
	}
	a3 = a2
	goto c6
c8:
	j1 = m.G23
	if cS == j1 {
		j2 = m.G23
		j3 = *(*int32)(unsafe.Add(a, uint32(j2)+44))
		j4 = m.T0[j3].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		a2 = j4
		goto be
	}
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[85])))
	j7 = m.Env.PyObject_Format(m, o, j6)
	a = m.M
	a2 = j7
	goto be
c7:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj + 1
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gk {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gk + 1
da:
	cT = 2
	cU = b + 80
	gl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gl {
		Y = a6
		af = a5
		bH = cT
		bI = cU
		goto am
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gm
	if gm != 0 {
		Y = a6
		af = a5
		bH = cT
		bI = cU
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	Y = a6
	af = a5
	bH = cT
	bI = cU
	goto am
bL:
	cV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gE {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gE + 1
db:
	ba = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if ba != 0 {
		goto dc
	}
	cW = 0
bf:
	bb = cW
	gH = P
	bc = cV
	goto bM
dc:
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		cW = ba
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gF + 1
	cW = ba
	goto bf
aa:
	aC = cY
	aD = K
	aE = c
	aF = d
	aG = aB
	goto g
}
func Fn6229(m *base.Module, l0 int32) int32 {
	a := m.M
	var gR, b, gS, ca, gT, gU, gV, cb, cc, a8, bw, cd, ce, cf, cg, ch int32
	var ci, bx, gW, gX, gY, gZ, by, cj, bz, ck, g0, cl, bA, g1, cm, g2 int32
	var cn, co, cp, cq, cr, cs, ct, bB, v, aC, cu, cv, bC, g3, g4, ag int32
	var a9, Z, g5, g6, cw, cx, g7, cy, cz, bD, aD, g8, g9, bE, ba, bF int32
	var bG, bb, bc, bH, bI, bd, bJ, ha, hb, cA, cB, be, hc, bf, cC, cD int32
	var hd, cE, cF, bK, bg, cG, he, cH, cI, bL, bM, cJ, cK, cL, cM, cN int32
	var bN, hf, hg, hh, cO, hi, cP, aE, cQ, cR, cS, cT, hj, hk, cU, hl int32
	var hm, hn, bO, ho, cV, hp, hq, hr, bP, hs, ht, hu, hv, bQ, hw, hx int32
	var cW, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, P, hJ, hK, bh int32
	var ah, cX, cY, hL, hM, hN, cZ, c0, bR, hO, hP, bS, hQ, E, c1, c2 int32
	var bi, c3, ai, c4, hR, hS, hT, c5, c6, aj, c7, hU, hV, hW, c8, c9 int32
	var da, db, aF, hX, hY, hZ, h0, bT, h1, q, bj, dc, dd, de, Q, df int32
	var ak, dg, h2, h3, h4, dh, di, al, dj, h5, h6, h7, dk, dl, am, dm int32
	var h8, h9, ia, dn, do, an, dp, ib, ic, id, dq, dr, ds, dt, bk, ie int32
	var ig, bU, ih, r, bl, du, dv, dw, R, dx, ao, dy, ii, ij, ik, dz int32
	var dA, ap, dB, il, im, in, dC, dD, aq, dE, io, ip, iq, dF, dG, ar int32
	var dH, ir, is, it, dI, dJ, dK, dL, dM, iu, bV, iv, aa, dN, iw, dO int32
	var as, dP, ix, iy, iz, dQ, dR, dS, dT, iA, iB, F, iC, iD, iE, iF int32
	var dU, dV, dW, dX, dY, aG, iG, iH, iI, iJ, s, bm, dZ, d0, d1, S int32
	var d2, at, d3, iK, iL, iM, d4, d5, au, d6, iN, iO, iP, d7, d8, av int32
	var d9, iQ, iR, iS, ea, eb, aw, ec, iT, iU, iV, ed, ee, ef, eg, eh int32
	var iW, iX, aH, iY, iZ, ax, ei, ej, ek, el, i0, i1, i2, em, en, eo int32
	var i3, i4, aI, i5, i6, ay, ep, eq, bW, er, i7, i8, i9, es, et, ja int32
	var jb, az, jc, jd, aA, eu, ev, bX, ew, je, jf, jg, ex, ey, jh, ji int32
	var T, jj, ez, jk, eA, jl, jm, w, eB, eC, eD, jn, jo, jp, eE, eF int32
	var eG, eH, jq, bn, bY, eI, U, eJ, eK, jr, js, jt, eL, eM, f, eN int32
	var G, eO, ju, jv, jw, eP, eQ, jx, jy, jz, eR, eS, jA, jB, jC, eT int32
	var eU, jD, jE, jF, eV, eW, jG, jH, jI, eX, eY, jJ, jK, jL, eZ, e0 int32
	var jM, jN, jO, e1, e2, jP, jQ, jR, e3, e4, jS, jT, jU, e5, aJ, jV int32
	var jW, jX, jY, I, e6, jZ, j0, bZ, e7, aK, e8, e9, j1, j2, j3, fa int32
	var fb, b0, j4, j5, j6, c, j7, j8, fc, fd, fe, j9, ka, ff, b1, z int32
	var g, fg, fh, kb, kc, kd, fi, fj, ke, kf, kg, fk, fl, kh, ki, kj int32
	var fm, fn, kk, kl, km, fo, fp, kn, ko, kp, fq, fr, kq, kr, ks, fs int32
	var ft, kt, ku, kv, fu, fv, kw, kx, ky, fw, fx, kz, kA, kB, b2, aL int32
	var kC, kD, kE, kF, H, kG, kH, b3, fy, aM, kI, kJ, kK, fz, kL, kM int32
	var fA, fB, fC, fD, aN, J, fE, fF, kN, kO, kP, b4, aO, kQ, kR, kS int32
	var kT, ab, kU, aP, fG, kV, kW, ac, fH, fI, kX, kY, kZ, fJ, k0, k1 int32
	var fK, fL, fM, fN, aQ, D, fO, fP, k2, k3, k4, fQ, fR, k5, k6, k7 int32
	var b5, aR, k8, k9, la, lb, K, lc, aS, ld, le, lf, fS, lg, lh, fT int32
	var fU, fV, fW, fX, fY, li, lj, ad, lk, fZ, f0, ll, lm, ln, f1, f2 int32
	var f3, f4, x, f5, bo, f6, lo, lp, lq, f7, f8, lr, ls, lt, f9, ga int32
	var lu, lv, lw, gb, aT, lx, ly, lz, lA, V, lB, aU, gc, lC, lD, lE int32
	var gd, ge, y, bp, gf, lF, lG, lH, gg, lI, lJ, lK, gh, lL, lM, lN int32
	var aV, lO, gi, lP, lQ, lR, W, lS, aW, gj, gk, lT, lU, lV, gl, gm int32
	var aB, gn, gp, lW, lX, lY, gq, gr, aX, aY, aZ, gs, A, B, C, gt int32
	var t, u, gu, h, i, j, k, gv, L, N, O, l, n, o, p, gw int32
	var a0, bq, br, bs, bt, bu, gx, gy, a1, a2, a3, a4, a5, gz, gA, a6 int32
	var a7, ae, af, gB, gC, gD, gE, X, Y, gF, gG, gH, lZ, l1, l2, b6 int32
	var b7, gI, gJ, gK, gL, d, e, l3, gM, l4, l5, b8, gN, bv, l6, gO int32
	var gP, l7, l8, l9, ma, mb, mc, gQ, b9 int32
	var md, me int64
	_, _, _, _, _, _, _, _ = g0, jZ, kG, kU, lc, lk, lB, lS
	gR = m.G0
	b = gR - 256
	m.G0 = b
	gS = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[86])))
	if ca == 0 {
		goto au
	}
	if ca != l0 {
		goto av
	}
	b9 = 0
w:
	m.G0 = b + 256
	return b9
au:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
aw:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[86]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[87]))) = a8
	bw = 0
	if a8 != 0 {
		goto ax
	}
	d = bw
	e = 1
a:
	l3 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[86])))
	if gM == 0 {
		goto ay
	}
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[87])))
	if d^1|base.B2i32(l5 == 0) != 0 {
		bv = gM
		goto az
	}
	b8 = m.G1
	Fn6248(m, b8+31926, e, b8+1761)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[86])))
	if gN == 0 {
		goto h
	}
	bv = gN
az:
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[86]))) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gO {
		goto h
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gP
	if gP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
h:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[86])))
	if mc != 0 {
		goto aA
	}
	gQ = -1
aB:
	b9 = gQ
	goto w
av:
	gT = m.G1
	gU = m.G6
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	m.Env.PyErr_SetString(m, gV, gT+101901)
	a = m.M
	b9 = -1
	goto w
ax:
	cd = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cd {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cd + 1
aC:
	ce = m.G1
	cf = m.Env.PyImport_AddModuleRef(m, ce+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[88]))) = cf
	if cf == 0 {
		d = bw
		e = 1
		goto a
	}
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[89]))) = ch
	if ch == 0 {
		d = bw
		e = 1
		goto a
	}
	ci = 0
	bx = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[86])))
	gX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[88])))
	gY = m.Env.PyObject_SetAttrString(m, gW, bx+79008, gX)
	a = m.M
	if !(ci <= gY) {
		d = ci
		e = 1
		goto a
	}
	gZ = m.G7
	by = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if by&-65536 == 51314688 {
		goto aD
	}
	cj = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(by) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(by)>>(uint(cj)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz + 31931
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz + 43003
	ck = b + 48
	g0 = m.Env.PyOS_snprintf(m, ck, int32(200), bz+57353, b+cj)
	a = m.M
	cl = 1
	bA = 0
	g1 = m.Env.PyErr_WarnEx(m, bA, ck, cl)
	a = m.M
	if g1 < bA {
		d = bA
		e = cl
		goto a
	}
aD:
	cm = 0
	g2 = m.G1
	cn = m.Env.PyTuple_New(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[90]))) = cn
	if cn == 0 {
		d = cm
		e = 1
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+104795, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[91]))) = cq
	if cq == 0 {
		d = co
		e = 1
		goto a
	}
	cr = 0
	cs = m.G1
	ct = m.Env.PyUnicode_FromStringAndSize(m, cs+104795, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[92]))) = ct
	if ct == 0 {
		d = cr
		e = 1
		goto a
	}
	bB = 0
	v = m.Env.PyBytes_FromStringAndSize(m, bB, int32(2516))
	a = m.M
	if v == bB {
		d = bB
		e = 1
		goto a
	}
	aC = v + 16
	cu = 0
	cv = cu
	bC = cu
aE:
	g3 = m.G1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3+489024+bC))))
	ag = cv
	a9 = g4 | 65280
	Z = bC + 1
aF:
	if a9&1 == 0 {
		goto aG
	}
	g5 = m.G1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g5+489024+Z))))
	*(*uint8)(unsafe.Add(a, uint32(aC+ag))) = uint8(g6)
	cw = 1
	bb = ag + cw
	bc = Z + cw
aH:
	if 2516 <= uint32(bb) {
		goto aI
	}
	if a9&512 == 0 {
		cv = bb
		bC = bc
		goto aE
	}
	ag = bb
	a9 = int32(uint32(a9) >> 1)
	Z = bc
	goto aF
aI:
	if bc != 1651 {
		goto aJ
	}
	bH = 0
	bI = bH
	bd = bH
	bJ = bH
aK:
	ha = m.G1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+488368+bd))))
	cA = hb & 63
	cB = 0
	be = m.Env.PyUnicode_DecodeUTF8(m, aC+bI, cA, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	if be == cB {
		bf = be
		goto x
	}
	if uint32(bJ) < 23 {
		bf = be
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = hc
x:
	if bf != 0 {
		goto aL
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	d = 0
	e = 1
	goto a
aG:
	cx = Z + 2
	g7 = m.G1
	cy = g7 + 489024 + Z
	cz = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	bD = cz & 255
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(cy+1))))
	if cz <= -1 {
		goto aM
	}
	bE = cx
	ba = aD
	bF = bD
y:
	bG = ba + 3
	if bG == 0 {
		goto aN
	}
	base.MemoryCopy(m, aC+ag, aC+(ag-(bF+ba))+-3, bG)
aN:
	bb = bG + ag
	bc = bE
	goto aH
aM:
	if !(base.I32_extend8_s(aD) < 0) {
		bE = cx
		ba = aD & 31
		bF = aD<<2&384 + bD
		goto y
	}
	g8 = m.G1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8+489024+Z+2))))
	bE = Z + 3
	ba = g9
	bF = aD<<7&16256 + bD
	goto y
z:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = gK
	e = gL
	goto a
aJ:
	lZ = m.G1
	l1 = m.G6
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.Env.PyErr_SetString(m, l2, lZ+56996)
	a = m.M
	b6 = 1
	b7 = 0
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		d = b7
		e = b6
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		d = b7
		e = b6
		goto a
	}
	gK = b7
	gL = b6
	goto z
aO:
	bK = cE
	bg = -40
aP:
	cG = m.G1
	he = int32(*(*uint16)(unsafe.Add(a, uint32(cG+488976+bg+40))))
	cH = he & 511
	cI = m.Env.PyBytes_FromStringAndSize(m, aC+bK, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG+848724+bg+824))) = cI
	if cI != 0 {
		goto aQ
	}
	bL = 1
	bM = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cJ {
		d = bM
		e = bL
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cK
	if cK == 0 {
		gK = bM
		gL = bL
		goto z
	}
	d = bM
	e = bL
	goto a
aL:
	hd = m.G1
	*(*int32)(unsafe.Add(a, uint32(hd+848724+bd+188))) = bf
	cE = bI + cA
	cF = bJ + 1
	if cF != 149 {
		bI = cE
		bd = bd + 4
		bJ = cF
		goto aK
	}
	goto aO
aR:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto A
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	bN = 188
aS:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf+848724+bN)))
	hh = m.Env.PyObject_Hash(m, hg)
	a = m.M
	if hh == -1 {
		goto l
	}
	cO = bN + 4
	if cO != 824 {
		bN = cO
		goto aS
	}
	hi = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hi
	cP = 1
	aE = m.Env.PyTuple_Pack(m, cP, b)
	a = m.M
	if aE == 0 {
		goto aT
	}
	cQ = m.G1
	cR = Fn6230(m, 0, cQ+733024, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[93]))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		cU = cR
		goto aU
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cT
	if cT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aV:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[93])))
	cU = hk
aU:
	if cU != 0 {
		goto B
	}
aT:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto B
	}
	d = cP
	e = 1
	goto a
aQ:
	cL = bg + 4
	if cL != 0 {
		bK = bK + cH
		bg = cL
		goto aP
	}
	goto aR
B:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm != 0 {
		goto c
	}
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn != 0 {
		goto c
	}
	bO = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[93])))
	cV = Fn6230(m, ho, bO+733112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94]))) = cV
	if cV != 0 {
		goto aW
	}
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp != 0 {
		goto c
	}
aW:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[95])))
	if hr == 0 {
		goto aX
	}
	bP = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[86])))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	hu = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	hv = m.Env.PyObject_SetAttr(m, hs, ht, hu)
	a = m.M
	if hv < 0 {
		goto c
	}
aX:
	bQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bQ == 0 {
		goto c
	}
	hw = m.G1
	hx = m.Env.PyDict_GetItemString(m, bQ, hw+31931)
	a = m.M
	if hx != 0 {
		goto aY
	}
	cW = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[86])))
	hz = m.Env.PyDict_SetItemString(m, bQ, cW+31931, hy)
	a = m.M
	if hz < 0 {
		goto c
	}
aY:
	hA = Fn6231(m)
	a = m.M
	if hA < 0 {
		goto c
	}
	hB = Fn6232(m)
	a = m.M
	if hB < 0 {
		goto c
	}
	hC = Fn6233(m)
	a = m.M
	if hC < 0 {
		goto c
	}
	hD = Fn6234(m)
	a = m.M
	if hD < 0 {
		goto c
	}
	hE = Fn6235(m)
	a = m.M
	if hE < 0 {
		goto c
	}
	hF = Fn6236(m)
	a = m.M
	if hF < 0 {
		goto c
	}
	hG = Fn6237(m)
	a = m.M
	if hG < 0 {
		goto c
	}
	hH = Fn6238(m)
	a = m.M
	if hH < 0 {
		goto c
	}
	hI = Fn6239(m)
	a = m.M
	if hI < 0 {
		goto c
	}
	P = 1
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[98])))
	bh = 0
	ah = Fn6240(m, hK, bh, bh, bh, bh)
	a = m.M
	if ah != 0 {
		goto aZ
	}
	d = P
	e = 5
	goto a
c:
	gH = 1
	d = gH
	e = gH
	goto a
aZ:
	cX = 0
	cY = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	hM = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[98])))
	hN = m.Env.PyDict_SetItem(m, hL, hM, ah)
	a = m.M
	if cX <= hN {
		goto a0
	}
	l = ah
	n = 5
	o = cX
	p = 0
d:
	gw = 0
	a0 = l
	bq = n
	br = gw
	bs = o
	bt = gw
	bu = p
C:
	gx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gx {
		goto D
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gy
	if gy != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	if br == 0 {
		a6 = bq
		a7 = bs
		ae = bt
		af = bu
		goto m
	}
	a1 = bq
	a2 = br
	a3 = bs
	a4 = bt
	a5 = bu
E:
	gz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gz {
		a6 = a1
		a7 = a3
		ae = a4
		af = a5
		goto m
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA
	if gA != 0 {
		a6 = a1
		a7 = a3
		ae = a4
		af = a5
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	a6 = a1
	a7 = a3
	ae = a4
	af = a5
m:
	if ae == 0 {
		goto n
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gB {
		goto n
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gC
	if gC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	if af == 0 {
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gD {
		goto o
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gE
	if gE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	if a7 == 0 {
		d = P
		e = a6
		goto a
	}
	X = a6
	Y = a7
i:
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		d = P
		e = X
		goto a
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		d = P
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = P
	e = X
	goto a
a0:
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cZ {
		goto F
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c0
	if c0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	bR = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	bS = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[101])))
	E = Fn6240(m, hQ, b+48, 2, bS, bS)
	a = m.M
	if E == 0 {
		d = P
		e = 6
		goto a
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[100])))
	bi = 6
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[99])))
	ai = Fn6241(m, E, c3)
	a = m.M
	if ai == 0 {
		L = E
		N = bi
		O = bS
		goto g
	}
	c4 = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[87])))
	hT = m.Env.PyDict_SetItem(m, hS, c3, ai)
	a = m.M
	if hT < c4 {
		h = E
		i = bi
		j = ai
		k = c4
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c6
	if c6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	aj = Fn6241(m, E, c2)
	a = m.M
	if aj == 0 {
		t = E
		u = bi
		goto e
	}
	c7 = 0
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[87])))
	hW = m.Env.PyDict_SetItem(m, hV, c2, aj)
	a = m.M
	if hW < c7 {
		h = E
		i = bi
		j = aj
		k = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c8 {
		goto H
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c9
	if c9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
H:
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	aF = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h0
	bT = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[106])))
	q = Fn6240(m, h1, b+48, 4, bT, bT)
	a = m.M
	if q != 0 {
		goto a1
	}
	d = P
	e = 7
	goto a
g:
	l = L
	n = N
	o = O
	p = 0
	goto d
b:
	gv = 0
	a0 = h
	bq = i
	br = j
	bs = k
	bt = gv
	bu = gv
	goto C
e:
	gu = 0
	l = t
	n = u
	o = gu
	p = gu
	goto d
a1:
	bj = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[105])))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[104])))
	de = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[103])))
	Q = 7
	df = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[102])))
	ak = Fn6241(m, q, df)
	a = m.M
	if ak == 0 {
		L = q
		N = Q
		O = bT
		goto g
	}
	dg = 0
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[87])))
	h4 = m.Env.PyDict_SetItem(m, h3, df, ak)
	a = m.M
	if h4 < dg {
		h = q
		i = Q
		j = ak
		k = dg
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	al = Fn6241(m, q, de)
	a = m.M
	if al == 0 {
		t = q
		u = Q
		goto e
	}
	dj = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[87])))
	h7 = m.Env.PyDict_SetItem(m, h6, de, al)
	a = m.M
	if h7 < dj {
		h = q
		i = Q
		j = al
		k = dj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	am = Fn6241(m, q, dd)
	a = m.M
	if am == 0 {
		t = q
		u = Q
		goto e
	}
	dm = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[87])))
	ia = m.Env.PyDict_SetItem(m, h9, dd, am)
	a = m.M
	if ia < dm {
		h = q
		i = Q
		j = am
		k = dm
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dn {
		goto L
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	an = Fn6241(m, q, dc)
	a = m.M
	if an == 0 {
		t = q
		u = Q
		goto e
	}
	dp = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[87])))
	id = m.Env.PyDict_SetItem(m, ic, dc, an)
	a = m.M
	if id < dp {
		h = q
		i = Q
		j = an
		k = dp
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto N
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bk = m.G1
	md = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = md
	ie = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ig
	bU = 0
	ih = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[110])))
	r = Fn6240(m, ih, b+48, 4, bU, bU)
	a = m.M
	if r == 0 {
		d = P
		e = 9
		goto a
	}
	bl = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[109])))
	dv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[108])))
	dw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[111])))
	R = 9
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[107])))
	ao = Fn6241(m, r, dx)
	a = m.M
	if ao == 0 {
		L = r
		N = R
		O = bU
		goto g
	}
	dy = 0
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[87])))
	ik = m.Env.PyDict_SetItem(m, ij, dx, ao)
	a = m.M
	if ik < dy {
		h = r
		i = R
		j = ao
		k = dy
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
O:
	ap = Fn6241(m, r, dw)
	a = m.M
	if ap == 0 {
		t = r
		u = R
		goto e
	}
	dB = 0
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[87])))
	in = m.Env.PyDict_SetItem(m, im, dw, ap)
	a = m.M
	if in < dB {
		h = r
		i = R
		j = ap
		k = dB
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
P:
	aq = Fn6241(m, r, dv)
	a = m.M
	if aq == 0 {
		t = r
		u = R
		goto e
	}
	dE = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[87])))
	iq = m.Env.PyDict_SetItem(m, ip, dv, aq)
	a = m.M
	if iq < dE {
		h = r
		i = R
		j = aq
		k = dE
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	ar = Fn6241(m, r, du)
	a = m.M
	if ar == 0 {
		t = r
		u = R
		goto e
	}
	dH = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[87])))
	it = m.Env.PyDict_SetItem(m, is, du, ar)
	a = m.M
	if it < dH {
		h = r
		i = R
		j = ar
		k = dH
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	dM = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iu
	bV = 0
	iv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[113])))
	aa = Fn6240(m, iv, b+48, 1, bV, bV)
	a = m.M
	if aa == 0 {
		d = 1
		e = 10
		goto a
	}
	dN = 10
	iw = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[112])))
	as = Fn6241(m, aa, dO)
	a = m.M
	if as == 0 {
		L = aa
		N = dN
		O = bV
		goto g
	}
	dP = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[87])))
	iz = m.Env.PyDict_SetItem(m, iy, dO, as)
	a = m.M
	if iz < dP {
		h = aa
		i = dN
		j = as
		k = dP
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	dS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dS {
		goto U
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dT
	if dT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[102])))
	F = Fn6242(m, iB)
	a = m.M
	if F == 0 {
		d = 1
		e = 12
		goto a
	}
	iC = m.G12
	if F == iC {
		goto V
	}
	iD = m.G11
	if F == iD {
		goto V
	}
	iE = m.G5
	if F != iE {
		goto a2
	}
V:
	iF = m.G12
	dW = base.B2i32(F == iF)
a3:
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto W
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	if dW == 0 {
		goto k
	}
	aG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iH
	me = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = me
	iI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[118])))
	s = Fn6240(m, iI, b+48, 4, iJ, 1)
	a = m.M
	if s != 0 {
		goto a4
	}
	d = 1
	e = 13
	goto a
a2:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dU <= dV {
		dW = dV
		goto a3
	}
	l = F
	n = 12
	o = dU
	p = 0
	goto d
k:
	eh = 16
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[112])))
	aH = Fn6242(m, iX)
	a = m.M
	if aH != 0 {
		goto a5
	}
	d = 1
	e = eh
	goto a
a4:
	bm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[119])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[116])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[115])))
	S = 13
	d2 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[114])))
	at = Fn6241(m, s, d2)
	a = m.M
	if at == 0 {
		t = s
		u = S
		goto e
	}
	d3 = 0
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[87])))
	iM = m.Env.PyDict_SetItem(m, iL, d2, at)
	a = m.M
	if iM < d3 {
		h = s
		i = S
		j = at
		k = d3
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		goto X
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d5
	if d5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	au = Fn6241(m, s, d1)
	a = m.M
	if au == 0 {
		t = s
		u = S
		goto e
	}
	d6 = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[87])))
	iP = m.Env.PyDict_SetItem(m, iO, d1, au)
	a = m.M
	if iP < d6 {
		h = s
		i = S
		j = au
		k = d6
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d7 {
		goto Y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	av = Fn6241(m, s, d0)
	a = m.M
	if av == 0 {
		t = s
		u = S
		goto e
	}
	d9 = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[87])))
	iS = m.Env.PyDict_SetItem(m, iR, d0, av)
	a = m.M
	if iS < d9 {
		h = s
		i = S
		j = av
		k = d9
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ea {
		goto Z
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eb
	if eb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	aw = Fn6241(m, s, dZ)
	a = m.M
	if aw == 0 {
		t = s
		u = S
		goto e
	}
	ec = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[87])))
	iV = m.Env.PyDict_SetItem(m, iU, dZ, aw)
	a = m.M
	if iV < ec {
		h = s
		i = S
		j = aw
		k = ec
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ed {
		goto aa
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ee
	if ee != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto k
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iZ
	ax = Fn6243(m, aH, b+52, -2147483647)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ei {
		goto ab
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ej
	if ej != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ab:
	if ax == 0 {
		d = 1
		e = eh
		goto a
	}
	ek = 0
	el = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[87])))
	i1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[120])))
	i2 = m.Env.PyDict_SetItem(m, i0, i1, ax)
	a = m.M
	if !(ek <= i2) {
		l = ax
		n = 16
		o = ek
		p = 0
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < em {
		goto ac
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = en
	if en != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	eo = 17
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[105])))
	aI = Fn6242(m, i4)
	a = m.M
	if aI == 0 {
		d = 1
		e = eo
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i6
	ay = Fn6243(m, aI, b+52, -2147483647)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ep {
		goto ad
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eq
	if eq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ad:
	if ay == 0 {
		d = 1
		e = eo
		goto a
	}
	bW = 0
	er = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[87])))
	i8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[121])))
	i9 = m.Env.PyDict_SetItem(m, i7, i8, ay)
	a = m.M
	if !(bW <= i9) {
		l = ay
		n = 17
		o = bW
		p = 0
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < es {
		goto ae
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = et
	if et != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[104])))
	az = Fn6242(m, jb)
	a = m.M
	if az == 0 {
		d = 1
		e = 18
		goto a
	}
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[122])))
	aA = Fn6244(m, az, jd)
	a = m.M
	if aA == 0 {
		l = az
		n = 18
		o = bW
		p = 0
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eu {
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ev
	if ev != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	bX = 0
	ew = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[87])))
	jf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[123])))
	jg = m.Env.PyDict_SetItem(m, je, jf, aA)
	a = m.M
	if bX <= jg {
		goto a6
	}
	A = 18
	B = aA
	C = bX
f:
	gt = 0
	a1 = A
	a2 = B
	a3 = gt
	a4 = C
	a5 = gt
	goto E
a6:
	ex = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[123])))
	T = Fn6242(m, ji)
	a = m.M
	if T == 0 {
		d = 1
		e = 19
		goto a
	}
	jj = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[124])))
	jk = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if eA == 0 {
		goto a7
	}
	jl = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, T, ez)
	a = m.M
	w = jl
a8:
	eB = 19
	if w == 0 {
		A = eB
		B = T
		C = bX
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	jn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jo = m.G37
	if jn != jo {
		goto ai
	}
	jp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, w)
	a = m.M
	if jp == 0 {
		goto ai
	}
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if eE <= 1073741823 {
		goto a9
	}
	U = w
p:
	eJ = 0
	eK = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[87])))
	js = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[125])))
	jt = m.Env.PyDict_SetItem(m, jr, js, U)
	a = m.M
	if jt < eJ {
		A = eB
		B = U
		C = eJ
		goto f
	}
	eL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eL {
		goto aj
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eM
	if eM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	f = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if f != 0 {
		goto ba
	}
	d = 1
	e = 22
	goto a
a7:
	jm = m.Env.PyObject_GetAttr(m, T, ez)
	a = m.M
	w = jm
	goto a8
ak:
	if 1073741823 < bY {
		U = bn
		goto p
	}
	eI = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		U = bn
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	U = bn
	goto p
ai:
	eG = m.Env.PySequence_List(m, w)
	a = m.M
	if eG != 0 {
		goto bb
	}
	eH = 0
	l = w
	n = 19
	o = eH
	p = eH
	goto d
a9:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = eF
	bn = w
	bY = eF
	goto ak
bb:
	jq = *(*int32)(unsafe.Add(a, uint32(w)))
	bn = eG
	bY = jq
	goto ak
ba:
	eN = 0
	G = 22
	eO = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[126])))
	jv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[111])))
	jw = m.Env.PyDict_SetItem(m, f, ju, jv)
	a = m.M
	if jw < eN {
		A = G
		B = f
		C = eN
		goto f
	}
	eP = 0
	eQ = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[127])))
	jy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[103])))
	jz = m.Env.PyDict_SetItem(m, f, jx, jy)
	a = m.M
	if jz < eP {
		A = G
		B = f
		C = eP
		goto f
	}
	eR = 0
	eS = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[128])))
	jB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[129])))
	jC = m.Env.PyDict_SetItem(m, f, jA, jB)
	a = m.M
	if jC < eR {
		A = G
		B = f
		C = eR
		goto f
	}
	eT = 0
	eU = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[130])))
	jE = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[129])))
	jF = m.Env.PyDict_SetItem(m, f, jD, jE)
	a = m.M
	if jF < eT {
		A = G
		B = f
		C = eT
		goto f
	}
	eV = 0
	eW = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[131])))
	jH = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[116])))
	jI = m.Env.PyDict_SetItem(m, f, jG, jH)
	a = m.M
	if jI < eV {
		A = G
		B = f
		C = eV
		goto f
	}
	eX = 0
	eY = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[132])))
	jK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[133])))
	jL = m.Env.PyDict_SetItem(m, f, jJ, jK)
	a = m.M
	if jL < eX {
		A = G
		B = f
		C = eX
		goto f
	}
	eZ = 0
	e0 = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[134])))
	jN = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[135])))
	jO = m.Env.PyDict_SetItem(m, f, jM, jN)
	a = m.M
	if jO < eZ {
		A = G
		B = f
		C = eZ
		goto f
	}
	e1 = 0
	e2 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[136])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[137])))
	jR = m.Env.PyDict_SetItem(m, f, jP, jQ)
	a = m.M
	if jR < e1 {
		A = G
		B = f
		C = e1
		goto f
	}
	e3 = 0
	e4 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[138])))
	jT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[139])))
	jU = m.Env.PyDict_SetItem(m, f, jS, jT)
	a = m.M
	if jU < e3 {
		A = G
		B = f
		C = e3
		goto f
	}
	e5 = 0
	aJ = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	jW = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[141])))
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[87])))
	jY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[142])))
	I = Fn6245(m, aJ+732928, jV, e5, jW, jX, jY)
	a = m.M
	if I == 0 {
		e6 = 0
		a1 = G
		a2 = f
		a3 = e5
		a4 = e6
		a5 = e6
		goto E
	}
	jZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	j0 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = bZ
	e7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < e7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK + 1
	if aK == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	e8 = 0
	e9 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[87])))
	j2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[140])))
	j3 = m.Env.PyDict_SetItem(m, j1, j2, I)
	a = m.M
	if !(e8 <= j3) {
		l = I
		n = 22
		o = e8
		p = 0
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto al
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	b0 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[144])))
	j5 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[141])))
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[145])))
	c = Fn6246(m, j4, j5, j6)
	a = m.M
	if c == 0 {
		d = 1
		e = 56
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j8 = m.G10
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[146])))
	fe = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[147])))
	if j7 != j8 {
		goto bd
	}
	j9 = m.Env.PyDict_SetItem(m, c, fe, fd)
	a = m.M
	ff = j9
be:
	b1 = 0
	if b1 <= ff {
		goto bf
	}
	l = c
	n = 59
	o = b1
	p = 0
	goto d
bd:
	ka = m.Env.PyObject_SetItem(m, c, fe, fd)
	a = m.M
	ff = ka
	goto be
bf:
	z = 61
	g = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if g == 0 {
		L = c
		N = z
		O = b1
		goto g
	}
	fg = 0
	fh = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[126])))
	kc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[111])))
	kd = m.Env.PyDict_SetItem(m, g, kb, kc)
	a = m.M
	if kd < fg {
		h = c
		i = z
		j = g
		k = fg
		goto b
	}
	fi = 0
	fj = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[127])))
	kf = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[103])))
	kg = m.Env.PyDict_SetItem(m, g, ke, kf)
	a = m.M
	if kg < fi {
		h = c
		i = z
		j = g
		k = fi
		goto b
	}
	fk = 0
	fl = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[148])))
	ki = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[119])))
	kj = m.Env.PyDict_SetItem(m, g, kh, ki)
	a = m.M
	if kj < fk {
		h = c
		i = z
		j = g
		k = fk
		goto b
	}
	fm = 0
	fn = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[131])))
	kl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[116])))
	km = m.Env.PyDict_SetItem(m, g, kk, kl)
	a = m.M
	if km < fm {
		h = c
		i = z
		j = g
		k = fm
		goto b
	}
	fo = 0
	fp = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[132])))
	ko = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[133])))
	kp = m.Env.PyDict_SetItem(m, g, kn, ko)
	a = m.M
	if kp < fo {
		h = c
		i = z
		j = g
		k = fo
		goto b
	}
	fq = 0
	fr = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[149])))
	kr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[150])))
	ks = m.Env.PyDict_SetItem(m, g, kq, kr)
	a = m.M
	if ks < fq {
		h = c
		i = z
		j = g
		k = fq
		goto b
	}
	fs = 0
	ft = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[134])))
	ku = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[151])))
	kv = m.Env.PyDict_SetItem(m, g, kt, ku)
	a = m.M
	if kv < fs {
		h = c
		i = z
		j = g
		k = fs
		goto b
	}
	fu = 0
	fv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[136])))
	kx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[137])))
	ky = m.Env.PyDict_SetItem(m, g, kw, kx)
	a = m.M
	if ky < fu {
		h = c
		i = z
		j = g
		k = fu
		goto b
	}
	fw = 0
	fx = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[138])))
	kA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[152])))
	kB = m.Env.PyDict_SetItem(m, g, kz, kA)
	a = m.M
	if kB < fw {
		h = c
		i = z
		j = g
		k = fw
		goto b
	}
	b2 = 0
	aL = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[153])))
	kD = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[141])))
	kE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[87])))
	kF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[154])))
	H = Fn6245(m, aL+732944, kC, b2, kD, kE, kF)
	a = m.M
	if H == b2 {
		h = c
		i = z
		j = g
		k = b2
		goto b
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kH = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = b3
	fy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
	if aM == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kJ = m.G10
	kK = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[156])))
	if kI != kJ {
		goto bh
	}
	kL = m.Env.PyDict_SetItem(m, c, fz, H)
	a = m.M
	fA = kL
bi:
	fB = 0
	if fA < fB {
		aX = z
		aY = fB
		aZ = H
		goto j
	}
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	aN = 96
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		t = c
		u = aN
		goto e
	}
	fE = 0
	fF = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[138])))
	kO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[108])))
	kP = m.Env.PyDict_SetItem(m, J, kN, kO)
	a = m.M
	if kP < fE {
		l = c
		n = aN
		o = fE
		p = J
		goto d
	}
	b4 = 0
	aO = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[157])))
	kR = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[141])))
	kS = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[87])))
	kT = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[158])))
	ab = Fn6245(m, aO+732960, kQ, b4, kR, kS, kT)
	a = m.M
	if ab == b4 {
		l = c
		n = aN
		o = b4
		p = J
		goto d
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = J
	aP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = Fn6243(m, kW, b+52, -2147483647)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fH {
		goto an
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fI
	if fI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ac == 0 {
		L = c
		N = aN
		O = fG
		goto g
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = m.G10
	kZ = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[160])))
	if kX != kY {
		goto bj
	}
	k0 = m.Env.PyDict_SetItem(m, c, fJ, ac)
	a = m.M
	fK = k0
bk:
	fL = 0
	if fK < fL {
		aX = aN
		aY = fL
		aZ = ac
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto ao
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fN
	if fN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	aQ = 104
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		t = c
		u = aQ
		goto e
	}
	fO = 0
	fP = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[161])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[129])))
	k4 = m.Env.PyDict_SetItem(m, D, k2, k3)
	a = m.M
	if k4 < fO {
		aX = aQ
		aY = fO
		aZ = D
		goto j
	}
	fQ = 0
	fR = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[138])))
	k6 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[103])))
	k7 = m.Env.PyDict_SetItem(m, D, k5, k6)
	a = m.M
	if k7 < fQ {
		aX = aQ
		aY = fQ
		aZ = D
		goto j
	}
	b5 = 0
	aR = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[162])))
	k9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[141])))
	la = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[87])))
	lb = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[163])))
	K = Fn6245(m, aR+732976, k8, b5, k9, la, lb)
	a = m.M
	if K == b5 {
		aX = aQ
		aY = b5
		aZ = D
		goto j
	}
	lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = D
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS + 1
	if aS == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	le = m.G10
	lf = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[164])))
	if ld != le {
		goto bl
	}
	lg = m.Env.PyDict_SetItem(m, c, fS, K)
	a = m.M
	fT = lg
bm:
	fU = 0
	if fU <= fT {
		goto bn
	}
	l = c
	n = aQ
	o = K
	p = fU
	goto d
bh:
	kM = m.Env.PyObject_SetItem(m, c, fz, H)
	a = m.M
	fA = kM
	goto bi
j:
	gs = 0
	a0 = c
	bq = aX
	br = gs
	bs = aY
	bt = aZ
	bu = gs
	goto C
bj:
	k1 = m.Env.PyObject_SetItem(m, c, fJ, ac)
	a = m.M
	fK = k1
	goto bk
bl:
	lh = m.Env.PyObject_SetItem(m, c, fS, K)
	a = m.M
	fT = lh
	goto bm
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto ap
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	fX = 56
	fY = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[144])))
	lj = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[90])))
	ad = Fn6247(m, li, lj, c)
	a = m.M
	if ad == 0 {
		t = c
		u = fX
		goto e
	}
	lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	fZ = 0
	f0 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[87])))
	lm = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[144])))
	ln = m.Env.PyDict_SetItem(m, ll, lm, ad)
	a = m.M
	if ln < fZ {
		l = c
		n = fX
		o = ad
		p = fZ
		goto d
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f1 {
		goto aq
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	if f2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aq:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		goto ar
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	if f4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		d = 1
		e = 108
		goto a
	}
	f5 = 0
	bo = 108
	f6 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[165])))
	lp = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[166])))
	lq = m.Env.PyDict_SetItem(m, x, lo, lp)
	a = m.M
	if lq < f5 {
		L = x
		N = bo
		O = f5
		goto g
	}
	f7 = 0
	f8 = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[167])))
	ls = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[168])))
	lt = m.Env.PyDict_SetItem(m, x, lr, ls)
	a = m.M
	if lt < f7 {
		L = x
		N = bo
		O = f7
		goto g
	}
	f9 = 0
	ga = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[138])))
	lv = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[166])))
	lw = m.Env.PyDict_SetItem(m, x, lu, lv)
	a = m.M
	if lw < f9 {
		L = x
		N = bo
		O = f9
		goto g
	}
	gb = 0
	aT = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[169])))
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[141])))
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[87])))
	lA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[170])))
	V = Fn6245(m, aT+732992, lx, gb, ly, lz, lA)
	a = m.M
	if V == 0 {
		l = x
		n = bo
		o = 0
		p = gb
		goto d
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = x
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	if aU == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	gc = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[87])))
	lD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[169])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, V)
	a = m.M
	if !(0 <= lE) {
		X = 108
		Y = V
		goto i
	}
	gd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		d = 1
		e = 140
		goto a
	}
	bp = 140
	gf = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[171])))
	lG = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[114])))
	lH = m.Env.PyDict_SetItem(m, y, lF, lG)
	a = m.M
	if lH < 0 {
		X = bp
		Y = y
		goto i
	}
	gg = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[172])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[129])))
	lK = m.Env.PyDict_SetItem(m, y, lI, lJ)
	a = m.M
	if lK < 0 {
		X = bp
		Y = y
		goto i
	}
	gh = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[138])))
	lM = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[137])))
	lN = m.Env.PyDict_SetItem(m, y, lL, lM)
	a = m.M
	if lN < 0 {
		X = bp
		Y = y
		goto i
	}
	aV = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[173])))
	gi = 0
	lP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[141])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
	lR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[174])))
	W = Fn6245(m, aV+733008, lO, gi, lP, lQ, lR)
	a = m.M
	if W == gi {
		X = bp
		Y = y
		goto i
	}
	lS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW + 1
	if aW == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	gj = 0
	gk = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[87])))
	lU = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[173])))
	lV = m.Env.PyDict_SetItem(m, lT, lU, W)
	a = m.M
	if !(gj <= lV) {
		l = W
		n = 140
		o = gj
		p = 0
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gl {
		goto at
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gm
	if gm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		goto c
	}
	gn = 0
	gp = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[87])))
	lX = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[175])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, aB)
	a = m.M
	if !(gn <= lY) {
		l = aB
		n = 1
		o = gn
		p = 0
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gq {
		goto h
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gr
	if gr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
ay:
	l7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l7 != 0 {
		goto h
	}
	l8 = m.G1
	l9 = m.G3
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	m.Env.PyErr_SetString(m, ma, l8+31926)
	a = m.M
	goto h
aA:
	gQ = 0
	goto aB
}
func Fn8451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hm, b, bL, hn, a3, cB, bM, cC, bN, cD, bO, cE, bP, cF, bQ, ho int32
	var hp, bR, cG, bS, cH, bT, cI, bU, cJ, a4, hq, hr, hs, bV, ht, hu int32
	var cK, cL, bW, cM, bX, hv, cN, cO, bY, ac, ad, hw, hx, hy, hz, cP int32
	var cQ, ae, c, cR, a5, cS, cT, hA, hB, a6, e, cU, cV, hC, cW, hD int32
	var cX, hE, bZ, hF, at, cY, cZ, hG, hH, hI, hJ, hK, c0, C, hL, hM int32
	var b0, b1, c1, c2, c3, c4, af, c5, au, c6, c7, ag, c8, c9, da, db int32
	var hN, dc, hO, b2, hP, av, dd, de, hQ, hR, hS, hT, hU, df, ah, dg int32
	var dh, di, dj, hV, hW, d, dk, hX, b3, hY, aw, dl, dm, hZ, h0, h1 int32
	var h2, h3, dn, D, h4, h5, b4, b5, do, dp, dq, dr, ai, ds, ax, dt int32
	var du, I, dv, dw, dx, dy, h6, dz, dA, dB, h7, h8, h9, ia, ib, dC int32
	var ic, id, ie, ay, ig, t, dD, dE, dF, dG, ih, ii, dH, dI, dJ, ij int32
	var a7, ik, dK, il, im, b6, a8, a9, ba, dL, bb, q, az, E, s, in int32
	var io, dM, ip, b7, dN, b8, dO, b9, dP, ca, dQ, dR, iq, ir, is, dS int32
	var dT, dU, dV, dW, it, dX, iu, iv, bc, iw, ix, dY, iy, iz, iA, dZ int32
	var aj, iB, iC, iD, aA, d0, d1, d2, iE, iF, aB, d3, d4, iG, d5, cb int32
	var d6, iH, d7, d8, d9, iI, N, ea, eb, ec, iJ, ed, J, ee, ef, iK int32
	var eg, iL, eh, iM, ei, ej, iN, cc, iO, aC, ek, el, iP, iQ, iR, em int32
	var F, iS, en, iT, eo, iU, iV, G, ep, eq, iW, iX, aD, aE, er, es int32
	var cd, ce, et, eu, O, K, bd, be, ev, l, ew, ex, ey, ez, eA, eB int32
	var eC, iY, iZ, bf, eD, eE, eF, eG, i0, eH, i1, eI, i2, i3, r, eJ int32
	var i4, cf, i5, aF, eK, eL, i6, i7, i8, eM, P, cg, eN, eO, eP, i9 int32
	var ja, ak, eQ, eR, eS, eT, eU, jb, eV, bg, jc, jd, je, eW, al, jf int32
	var jg, aG, eX, eY, eZ, jh, ji, aH, e0, e1, e2, ch, e3, e4, e5, e6 int32
	var e7, e8, jj, ci, jk, aI, e9, fa, fb, jl, jm, jn, cj, jo, ck, aJ int32
	var fc, jp, jq, aK, fd, fe, jr, ff, js, fg, jt, ju, fh, jv, jw, jx int32
	var jy, jz, jA, fi, fj, fk, w, bh, fl, fm, fn, jB, cl, jC, aL, fo int32
	var fp, jD, jE, jF, fq, Q, fr, fs, ft, jG, cm, fu, jH, jI, p, n int32
	var fv, jJ, cn, jK, aM, fw, fx, jL, jM, jN, fy, R, fz, fA, fB, jO int32
	var jP, fC, bi, jQ, jR, jS, fD, am, jT, jU, aN, fE, fF, fG, jV, jW int32
	var aO, fH, fI, fJ, co, fK, fL, fM, fN, jX, fO, jY, fP, jZ, fQ, j0 int32
	var j1, bj, fR, fS, fT, fU, j2, fV, j3, cp, j4, aP, fW, fX, j5, j6 int32
	var j7, j8, j9, fY, u, ka, kb, kc, kd, ke, kf, kg, kh, fZ, cq, ki int32
	var f0, kj, bk, bl, bm, bn, bo, aQ, kk, kl, cr, cs, f1, f2, f3, f4 int32
	var f5, aR, an, f6, bp, f7, f8, f9, ga, gb, gc, km, kn, gd, ge, gf int32
	var gg, gh, o, ko, gi, kp, gj, kq, kr, ao, gk, gl, gm, ks, gn, gp int32
	var gq, kt, gr, ku, gs, kv, kw, ct, L, gt, gu, gv, gw, kx, ky, bq int32
	var gx, gy, gz, gA, br, gB, gC, S, T, U, V, W, gD, gE, gF, gG int32
	var gH, gI, gJ, bs, bt, gK, cu, kz, gL, kA, kB, cv, gM, gN, cw, x int32
	var y, v, z, A, B, gO, gP, X, Y, Z, aa, ab, gQ, gR, ap, aq int32
	var ar, as, cx, cy, gS, cz, cA, aS, aT, aU, aV, gT, gU, bu, bv, bw int32
	var bx, by, bz, bA, f, g, h, i, j, k, gV, aW, H, aX, aY, bB int32
	var aZ, gW, gX, gY, gZ, g0, g1, g2, g3, bC, g4, g5, bD, g6, g7, bE int32
	var g8, g9, bF, ha, hb, a0, bG, kC, kD, kE, bH, hc, hd, bI, he, hf int32
	var bJ, hg, hh, bK, hi, hj, hk, a1, a2 int32
	var hl, kF, kG int64
	_, _, _, _ = hs, ib, jz, kE
	hm = m.G0
	b = hm - 144
	m.G0 = b
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hl
	bL = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hn
	kF = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kG
	if l3 == 0 {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto i
	}
	if a3 == 0 {
		goto O
	}
	cB = l1 + l2<<2
	switch l2 {
	case 0:
		goto a7
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto a8
	default:
	}
a9:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 36344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 21106
	hq = m.G13
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, a4+104387, b+32)
	a = m.M
j:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bI == 0 {
		goto r
	}
	he = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < he {
		goto r
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hf
	if hf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bJ == 0 {
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hg {
		goto s
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hh
	if hh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bK == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
t:
	hk = m.G1
	Fn8287(m, hk+36314, 439, hk+1665)
	a = m.M
	a1 = b
	a2 = 0
k:
	m.G0 = a1 + 144
	return a2
i:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH == 0 {
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hc {
		goto j
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hd
	if hd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG + 36344
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG + 21106
	kC = m.G13
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, bG+104387, b+64)
	a = m.M
	goto i
ba:
	a0 = ad + 2
	goto e
bb:
	a0 = ad + 3
	goto e
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
bc:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS + 1
bd:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	a6 = 0
	e = m.Env.PyObject_VectorcallMethod(m, hB, b+96, int32(-2147483646), a6)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		goto S
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if e != 0 {
		goto be
	}
	f = 0
	g = b
	h = a6
	i = c
	j = e
	k = 455
a:
	gV = m.G1
	Fn8287(m, gV+36314, k, gV+1665)
	a = m.M
	aW = f
	H = g
	aX = 0
	aY = h
	bB = i
	aZ = j
bf:
	if aZ == 0 {
		goto u
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto u
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	if aW == 0 {
		goto v
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gY {
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gZ
	if gZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	if aY == 0 {
		goto w
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g0 {
		goto w
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g1
	if g1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g2 {
		goto T
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g3
	if g3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
T:
	bC = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if bC == 0 {
		goto x
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g4 {
		goto x
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g5
	if g5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(H)+132))
	if bD == 0 {
		goto y
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g6 {
		goto y
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = g7
	if g7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
y:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+136))
	if bE == 0 {
		goto z
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g8 {
		goto z
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g9
	if g9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
z:
	bF = *(*int32)(unsafe.Add(a, uint32(H)+140))
	if bF == 0 {
		a1 = H
		a2 = aX
		goto k
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ha {
		a1 = H
		a2 = aX
		goto k
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hb
	if hb != 0 {
		a1 = H
		a2 = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	a1 = H
	a2 = aX
	goto k
U:
	cK = 0
	cL = (cK - l2) & 3
	if cL == cK {
		bY = l2
		goto bg
	}
	bW = b + 128 + l2<<2
	cM = cL
	bX = l2
bh:
	hv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hv == 0 {
		a0 = bX
		goto e
	}
	cN = bX + 1
	cO = cM + -1
	if cO != 0 {
		bW = bW + 4
		cM = cO
		bX = cN
		goto bh
	}
	bY = cN
bg:
	if uint32(l2+-1) < 3 {
		goto l
	}
	ac = b + 128 + bY<<2
	ad = bY
bi:
	hw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hw == 0 {
		a0 = ad
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hx != 0 {
		goto bj
	}
	a0 = ad + 1
	goto e
a7:
	bV = 0
	ht = m.G1
	hu = Fn8405(m, l3, cB, b+96, bV, b+128, l2, a3, ht+36344, bV)
	a = m.M
	if hu < bV {
		goto i
	}
	goto U
O:
	if l2 != 4 {
		goto a9
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cH {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cH + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cI + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cJ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	goto l
P:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cF {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cF + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bP
	bQ = 0
	ho = m.G1
	hp = Fn8405(m, l3, cB, b+96, bQ, b+128, l2, a3, ho+36344, bQ)
	a = m.M
	if hp < bQ {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto U
Q:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cE {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cE + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	goto P
R:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cD {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cD + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	goto Q
a8:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	goto R
bj:
	hy = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hy == 0 {
		goto ba
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hz == 0 {
		goto bb
	}
	cP = 4
	cQ = ad + cP
	if cQ != cP {
		ac = ac + 16
		ad = cQ
		goto bi
	}
	goto l
be:
	hC = m.G5
	cW = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < cW {
		goto bs
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = cW + 1
bs:
	cX = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[180])))
	bZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[181])))
	hF = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bZ, hF)
	a = m.M
	if at == 0 {
		goto bt
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		C = at
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cY + 1
	C = at
V:
	hL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hM = m.G22
	if hL == hM {
		goto bu
	}
	af = 0
	c5 = b + 100
	au = C
	c6 = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	c7 = 0
	ag = Fn8274(m, au, c5, c6, c7)
	a = m.M
	if af == c7 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c8 {
		goto A
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c9
	if c9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
W:
	hN = m.G5
	if ag != 0 {
		goto bw
	}
	f = hN
	g = b
	h = 0
	i = c
	j = e
	k = 458
	goto a
bt:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto X
	}
	hG = m.G17
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.G5
	hJ = m.Env.PyErr_GivenExceptionMatches(m, cZ, hH)
	a = m.M
	if hJ != 0 {
		goto bx
	}
	f = hI
	g = b
	h = a6
	i = c
	j = e
	k = 458
	goto a
X:
	hK = m.G5
	c0 = Fn8290(m, bZ)
	a = m.M
	if c0 != 0 {
		C = c0
		goto V
	}
	f = hK
	g = b
	h = a6
	i = c
	j = e
	k = 458
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bu:
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c1 + 1
by:
	c2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c2 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c2 + 1
bz:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	af = b1
	c5 = b + 96
	au = b0
	c6 = 2
	goto bv
bw:
	dc = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[180])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[182])))
	hP = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hO, b2, hP)
	a = m.M
	if av == 0 {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		ah = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dd + 1
	ah = av
Z:
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	di = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < di {
		goto ab
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dj
	if dj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	hV = m.G5
	if ag != ah {
		p = hV
		n = 0
		goto c
	}
	hW = m.G5
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto bB
	}
	f = hW
	g = b
	h = 0
	i = c
	j = e
	k = 459
	goto a
m:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	f = bx
	g = b
	h = bz
	i = c
	j = e
	k = bA
	goto a
n:
	f = bu
	g = b
	h = bv
	i = c
	j = e
	k = bw
	goto a
B:
	gT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gT {
		bu = aS
		bv = aT
		bw = aV
		goto n
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gU
	if gU == 0 {
		bx = aS
		by = aU
		bz = aT
		bA = aV
		goto m
	}
	bu = aS
	bv = aT
	bw = aV
	goto n
ac:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	if cz == 0 {
		bu = cx
		bv = cy
		bw = cA
		goto n
	}
	aS = cx
	aT = cy
	aU = cz
	aV = cA
	goto B
f:
	if ar != 0 {
		aS = ap
		aT = aq
		aU = ar
		aV = as
		goto B
	}
	bu = ap
	bv = aq
	bw = as
	goto n
g:
	gQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gQ {
		ap = X
		aq = Y
		ar = Z
		as = ab
		goto f
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gR
	if gR == 0 {
		cx = X
		cy = Y
		gS = aa
		cz = Z
		cA = ab
		goto ac
	}
	ap = X
	aq = Y
	ar = Z
	as = ab
	goto f
b:
	gO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gO {
		goto ad
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gP
	if gP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if A == 0 {
		ap = x
		aq = y
		ar = z
		as = B
		goto f
	}
	X = x
	Y = y
	Z = z
	aa = A
	ab = B
	goto g
ae:
	cw = 0
	x = gN
	y = cw
	v = ag
	z = cw
	A = cw
	B = 458
	goto b
bA:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bC
	}
	hQ = m.G17
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.G5
	hT = m.Env.PyErr_GivenExceptionMatches(m, de, hR)
	a = m.M
	if hT == 0 {
		gN = hS
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	hU = m.G5
	df = Fn8290(m, b2)
	a = m.M
	if df == 0 {
		gN = hU
		goto ae
	}
	ah = df
	goto Z
C:
	gM = 0
	X = cv
	Y = gM
	Z = gM
	aa = d
	ab = 459
	goto g
af:
	gK = *(*int32)(unsafe.Add(a, uint32(bt)))
	cu = 0
	kz = m.G5
	if 1073741823 < gK {
		x = kz
		y = cu
		v = q
		z = bs
		A = d
		B = ay
		goto b
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gL
	kA = m.G5
	if gL != 0 {
		x = kA
		y = cu
		v = q
		z = bs
		A = d
		B = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	kB = m.G5
	x = kB
	y = cu
	v = q
	z = bs
	A = d
	B = ay
	goto b
ag:
	bs = gJ
	bt = w
	goto af
D:
	gJ = 0
	goto ag
ah:
	aS = gF
	aT = gH
	aU = gG
	aV = gI
	goto B
h:
	gD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gD {
		ap = S
		aq = V
		ar = U
		as = W
		goto f
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gE
	if gE != 0 {
		ap = S
		aq = V
		ar = U
		as = W
		goto f
	}
	cx = S
	cy = V
	gS = T
	cz = U
	cA = W
	goto ac
d:
	ko = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[183])))
	kp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if gj == 0 {
		goto bD
	}
	kq = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, o, gi)
	a = m.M
	ao = kq
bE:
	gk = 479
	if ao == 0 {
		f = o
		g = b
		h = n
		i = c
		j = e
		k = gk
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gl {
		goto ai
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gm
	if gm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ai:
	ks = m.G5
	if ao == ks {
		goto bF
	}
	gn = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < gp {
		L = gn
		goto aj
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = gp + 1
	L = gq
aj:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto ak
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gu
	if gu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	gv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gv {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gv + 1
bG:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gw
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	bq = m.Env.PyObject_VectorcallMethod(m, ky, b+96, int32(-2147483647), gw)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gx {
		goto al
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gy
	if gy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if bq != 0 {
		goto bH
	}
	f = o
	g = b
	h = n
	i = L
	j = e
	k = 480
	goto a
am:
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	o = gg
	goto d
an:
	kk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kl = m.G22
	if kk == kl {
		goto bI
	}
	f5 = b + 100
	aR = u
	an = 0
	f6 = -2147483647
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	bp = m.Env.PyObject_VectorcallDict(m, aR, f5, f6, aQ)
	a = m.M
	if an == 0 {
		goto E
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f7 {
		goto E
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f8
	if f8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	f9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ap:
	km = m.G5
	if bp != 0 {
		goto bK
	}
	f = km
	g = b
	h = n
	i = c
	j = e
	k = 478
	goto a
o:
	x = bk
	y = bn
	v = bl
	z = bm
	A = 0
	B = bo
	goto b
c:
	fv = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[180])))
	cn = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[185])))
	jK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cn, jK)
	a = m.M
	if aM == 0 {
		goto bL
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fw {
		R = aM
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fw + 1
	R = aM
aq:
	fz = m.Env.PyObject_IsInstance(m, c, R)
	a = m.M
	if fz != -1 {
		goto bM
	}
	S = p
	T = R
	U = 0
	V = n
	W = 472
	goto h
bB:
	dk = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[180])))
	b3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[186])))
	hY = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hX, b3, hY)
	a = m.M
	if aw == 0 {
		goto bN
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		D = aw
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dl + 1
	D = aw
ar:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h5 = m.G22
	if h4 == h5 {
		goto bO
	}
	ai = 0
	ds = b + 100
	ax = D
	dt = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	du = 0
	I = Fn8274(m, ax, ds, dt, du)
	a = m.M
	if ai == du {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dv {
		goto F
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		goto as
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
as:
	h6 = m.G5
	if I == 0 {
		cv = h6
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if dA == 0 {
		goto bQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if dB != 0 {
		goto bR
	}
bQ:
	h7 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h7
	h8 = m.G1
	h9 = m.G13
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, h8+52717, b)
	a = m.M
	dC = 0
	ic = m.G5
	x = ic
	y = dC
	v = I
	z = dC
	A = d
	B = 459
	goto b
bN:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto bS
	}
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.G5
	h2 = m.Env.PyErr_GivenExceptionMatches(m, dm, h0)
	a = m.M
	if h2 == 0 {
		cv = h1
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	h3 = m.G5
	dn = Fn8290(m, b3)
	a = m.M
	if dn == 0 {
		cv = h3
		goto C
	}
	D = dn
	goto ar
bO:
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	do = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < do {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = do + 1
bT:
	dp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < dp {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = dp + 1
bU:
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto at
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ai = b5
	ds = b + 96
	ax = b4
	dt = 2
	goto bP
bR:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[187])))
	ay = 459
	ig = m.G5
	t = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, I, ie)
	a = m.M
	if t == 0 {
		dD = 0
		x = ig
		y = dD
		v = I
		z = dD
		A = d
		B = ay
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dE {
		goto au
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dF
	if dF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	dG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ih = m.G37
	if dG == ih {
		goto bV
	}
	ii = m.G32
	if dG != ii {
		goto bW
	}
bV:
	dH = *(*int32)(unsafe.Add(a, uint32(t)))
	if dH <= 1073741823 {
		goto bX
	}
	bb = 0
	q = t
	az = 0
G:
	E = bb
	s = 0
H:
	if az != 0 {
		goto bY
	}
	in = *(*int32)(unsafe.Add(a, uint32(q)+4))
	io = m.G37
	dM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if in != io {
		goto bZ
	}
	if dM <= E {
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(ip+E<<2)))
	dN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dN < 1073741824 {
		b9 = b7
		dP = dN
		goto av
	}
	ca = b7
aw:
	w = ca
	bh = E + 1
b0:
	if s == 0 {
		goto I
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fl {
		goto I
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fm
	if fm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	fn = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[180])))
	cl = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[185])))
	jC = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, jB, cl, jC)
	a = m.M
	if aL == 0 {
		goto b1
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fo {
		Q = aL
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fo + 1
	Q = aL
ax:
	fr = m.Env.PyObject_IsInstance(m, w, Q)
	a = m.M
	if fr == -1 {
		gJ = Q
		goto ag
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		goto ay
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	if fr == 0 {
		E = bh
		s = w
		goto H
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jG <= cm {
		goto b2
	}
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fu + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm + 1
	jH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jH+cm<<2))) = w
	E = bh
	s = w
	goto H
az:
	if 1073741823 < b6 {
		bb = a8
		q = a9
		az = ba
		goto G
	}
	dL = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dL
	if dL != 0 {
		bb = a8
		q = a9
		az = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bb = a8
	q = a9
	az = ba
	goto G
bW:
	ij = m.G5
	a7 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if a7 != 0 {
		goto b4
	}
	X = ij
	Y = 0
	Z = t
	aa = d
	ab = 459
	goto g
bX:
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dI
	dJ = 0
	b6 = dI
	a8 = dJ
	a9 = t
	ba = dJ
	goto az
b4:
	ik = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ik)+112))
	il = m.G5
	if dK == 0 {
		x = il
		y = 0
		v = a7
		z = t
		A = d
		B = 459
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = im
	a8 = -1
	a9 = a7
	ba = dK
	goto az
b5:
	if dW < 2 {
		goto b6
	}
	iv = m.G1
	bc = m.Env.PyObject_Repr(m, a5)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[188])))
	ix = m.G5
	dY = 461
	if bc == 0 {
		f = ix
		g = b
		h = d
		i = c
		j = e
		k = dY
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	iz = m.G25
	if iy == iz {
		aj = bc
		goto b7
	}
	iA = m.G5
	dZ = Fn8452(m, bc, iw)
	a = m.M
	if dZ == 0 {
		f = iA
		g = b
		h = d
		i = c
		j = e
		k = dY
		goto a
	}
	aj = dZ
b7:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[189])))
	iD = m.G5
	aA = m.Env.PyUnicode_Concat(m, iC, aj)
	a = m.M
	if aA != 0 {
		goto b8
	}
	gF = iD
	gG = aj
	gH = d
	gI = 461
	goto ah
b9:
	dX = 0
	iu = m.G5
	if s != 0 {
		bs = dX
		bt = s
		goto af
	}
	x = iu
	y = 0
	v = q
	z = dX
	A = d
	B = ay
	goto b
p:
	dS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dS {
		goto aA
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dT
	if dT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if s == 0 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dU {
		goto J
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	it = m.G5
	if dW != -1 {
		goto b5
	}
	f = it
	g = b
	h = d
	i = c
	j = e
	k = 460
	goto a
bY:
	dQ = m.T0[az].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dQ != 0 {
		w = dQ
		bh = E
		goto b0
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR == 0 {
		goto p
	}
	iq = m.G27
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn8311(m, dR, ir)
	a = m.M
	if is == 0 {
		goto b9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
av:
	*(*int32)(unsafe.Add(a, uint32(b9))) = dP + 1
	ca = b9
	goto aw
bZ:
	if dM <= E {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q+16+E<<2)))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		ca = b8
		goto aw
	}
	b9 = b8
	dP = dO
	goto av
b6:
	iI = m.G5
	N = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if N != 0 {
		goto ca
	}
	f = iI
	g = b
	h = d
	i = c
	j = e
	k = 462
	goto a
b8:
	d0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	iE = m.G26
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	aB = Fn8274(m, iF, b+100, -2147483647, d2)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d3 {
		goto aC
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4
	if d4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aC:
	iG = m.G5
	d5 = 461
	if aB == 0 {
		f = iG
		g = b
		h = d
		i = c
		j = e
		k = d5
		goto a
	}
	cb = 0
	Fn8322(m, aB, cb, cb, cb)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	iH = m.G5
	if 1073741823 < d6 {
		f = iH
		g = b
		h = d
		i = c
		j = e
		k = d5
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	d8 = m.G5
	d9 = 461
	if d7 == 0 {
		bx = d8
		by = aB
		bz = d
		bA = d9
		goto m
	}
	f = d8
	g = b
	h = d
	i = c
	j = e
	k = d9
	goto a
ca:
	ea = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+112))
	if eb == 0 {
		goto cb
	}
	ec = m.T0[eb].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if ec != 0 {
		J = ec
		goto aD
	}
	iJ = m.G5
	ed = Fn8453(m)
	a = m.M
	if ed != 0 {
		J = ed
		goto aD
	}
	fi = iJ
	fj = 0
	fk = 462
cc:
	X = fi
	Y = d
	Z = fj
	aa = N
	ab = fk
	goto g
K:
	f = J
	g = b
	h = d
	i = c
	j = e
	k = 464
	goto a
aE:
	S = l
	T = r
	U = 0
	V = d
	W = 466
	goto h
cb:
	jv = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jv
	jw = m.G1
	jx = m.G13
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_Format(m, jy, jw+29486, b+16)
	a = m.M
	jA = m.G5
	fi = jA
	fj = 0
	fk = 462
	goto cc
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto aF
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	iK = m.G5
	eg = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < eg {
		goto aG
	}
	iL = m.G5
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = eh
	if eh != 0 {
		goto aG
	}
	iM = m.G5
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
aG:
	ei = m.G5
	if J == ei {
		p = ei
		n = d
		goto c
	}
	ej = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[180])))
	cc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[190])))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cc, iO)
	a = m.M
	if aC == 0 {
		goto cd
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ek {
		F = aC
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek + 1
	F = aC
aH:
	iS = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[190])))
	iT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eo == 0 {
		goto ce
	}
	iU = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, F, en)
	a = m.M
	G = iU
cf:
	if G != 0 {
		goto cg
	}
	bk = J
	bl = F
	bm = 0
	bn = d
	bo = 464
	goto o
cd:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto ch
	}
	iP = m.G17
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, el, iQ)
	a = m.M
	if iR == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	em = Fn8290(m, cc)
	a = m.M
	if em == 0 {
		goto K
	}
	F = em
	goto aH
ce:
	iV = m.Env.PyObject_GetAttr(m, F, en)
	a = m.M
	G = iV
	goto cf
cg:
	ep = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ep {
		goto aI
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eq
	if eq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	iW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iX = m.G22
	if iW == iX {
		goto ci
	}
	O = G
	K = 0
	bd = -2147483647
	be = b + 100
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ev = 0
	l = Fn8274(m, O, be, bd, ev)
	a = m.M
	if K == ev {
		goto M
	}
	ew = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	ey = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ey {
		goto aJ
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ez
	if ez != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	if l == 0 {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	eC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eC + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	bf = m.Env.PyObject_VectorcallMethod(m, iZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		goto aL
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aL:
	if bf != 0 {
		goto ck
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 465
	goto a
ci:
	aD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	er = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < er {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = er + 1
cl:
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = es + 1
cm:
	cd = 2
	ce = b + 96
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < et {
		O = aD
		K = aE
		bd = cd
		be = ce
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eu
	if eu != 0 {
		O = aD
		K = aE
		bd = cd
		be = ce
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	O = aD
	K = aE
	bd = cd
	be = ce
	goto L
ck:
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto aM
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eG
	if eG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	i0 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[192])))
	i1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if eI == 0 {
		goto cn
	}
	i2 = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, l, eH)
	a = m.M
	r = i2
co:
	if r != 0 {
		goto cp
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 466
	goto a
cn:
	i3 = m.Env.PyObject_GetAttr(m, l, eH)
	a = m.M
	r = i3
	goto co
cp:
	eJ = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[180])))
	cf = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[193])))
	i5 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, i4, cf, i5)
	a = m.M
	if aF == 0 {
		goto cq
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		P = aF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eK + 1
	P = aF
aN:
	cg = 466
	eN = Fn8425(m, r, P)
	a = m.M
	if eN < 0 {
		S = l
		T = r
		U = P
		V = d
		W = cg
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto aO
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	if eN == 0 {
		goto cr
	}
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[194])))
	ak = Fn8273(m, ja)
	a = m.M
	if ak != 0 {
		goto cs
	}
	S = l
	T = r
	U = 0
	V = d
	W = cg
	goto h
cq:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto ct
	}
	i6 = m.G17
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_GivenExceptionMatches(m, eL, i7)
	a = m.M
	if i8 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	eM = Fn8290(m, cf)
	a = m.M
	if eM == 0 {
		goto aE
	}
	P = eM
	goto aN
q:
	e8 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[180])))
	ci = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[193])))
	jk = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jj, ci, jk)
	a = m.M
	if aI == 0 {
		goto cu
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e9 < 1073741824 {
		goto cv
	}
	if c != aI {
		goto N
	}
	p = l
	n = d
	goto c
cr:
	e6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e6 {
		goto q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e7
	if e7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto q
cs:
	eQ = Fn8425(m, r, ak)
	a = m.M
	if eQ < 0 {
		S = l
		T = r
		U = ak
		V = d
		W = cg
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eR {
		goto aP
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eS
	if eS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	if eQ == 0 {
		goto q
	}
	jb = m.G1
	eV = 467
	bg = m.Env.PyObject_Repr(m, a5)
	a = m.M
	if bg == 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = eV
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[188])))
	jd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	je = m.G25
	if jd == je {
		al = bg
		goto cw
	}
	eW = Fn8452(m, bg, jc)
	a = m.M
	if eW == 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = eV
		goto a
	}
	al = eW
cw:
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[195])))
	aG = m.Env.PyUnicode_Concat(m, jg, al)
	a = m.M
	if aG == 0 {
		X = l
		Y = d
		Z = 0
		aa = al
		ab = 467
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eX {
		goto aR
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eY
	if eY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aR:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	jh = m.G26
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	aH = Fn8274(m, ji, b+100, -2147483647, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e0 {
		goto aS
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e1
	if e1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aS:
	e2 = 467
	if aH == 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = e2
		goto a
	}
	ch = 0
	Fn8322(m, aH, ch, ch, ch)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = e2
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	e5 = 467
	if e4 != 0 {
		f = l
		g = b
		h = d
		i = c
		j = e
		k = e5
		goto a
	}
	bx = l
	by = aH
	bz = d
	bA = e5
	goto m
N:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[194])))
	aK = Fn8273(m, jq)
	a = m.M
	if aK != 0 {
		goto cx
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 468
	goto a
aT:
	if 1073741823 < ck {
		goto aU
	}
	fc = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fc
	if fc != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	if c == aJ {
		p = l
		n = d
		goto c
	}
	goto N
cu:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aV
	}
	jl = m.G17
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_GivenExceptionMatches(m, fb, jm)
	a = m.M
	if jn != 0 {
		goto cy
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 468
	goto a
cv:
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fa
	ck = fa
	aJ = aI
	goto aT
aV:
	cj = Fn8290(m, ci)
	a = m.M
	if cj != 0 {
		goto cz
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 468
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cz:
	jo = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = jo
	aJ = cj
	goto aT
aU:
	if c == aJ {
		p = l
		n = d
		goto c
	}
	goto N
cx:
	fd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aW:
	if c == aK {
		p = l
		n = d
		goto c
	}
	jr = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[192])))
	js = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(js)+76))
	if fg == 0 {
		goto cA
	}
	jt = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, l, ff, c)
	a = m.M
	fh = jt
cB:
	if 0 <= fh {
		p = l
		n = d
		goto c
	}
	f = l
	g = b
	h = d
	i = c
	j = e
	k = 470
	goto a
cA:
	ju = m.Env.PyObject_SetAttr(m, l, ff, c)
	a = m.M
	fh = ju
	goto cB
b1:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cC
	}
	jD = m.G17
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = m.Env.PyErr_GivenExceptionMatches(m, fp, jE)
	a = m.M
	if jF == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	fq = Fn8290(m, cl)
	a = m.M
	if fq == 0 {
		goto D
	}
	Q = fq
	goto ax
b2:
	jI = m.Env.PyList_Append(m, d, w)
	a = m.M
	if jI == 0 {
		E = bh
		s = w
		goto H
	}
	goto D
bL:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto aX
	}
	jL = m.G17
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, fx, jM)
	a = m.M
	if jN != 0 {
		goto cD
	}
	f = p
	g = b
	h = n
	i = c
	j = e
	k = 472
	goto a
aX:
	fy = Fn8290(m, cn)
	a = m.M
	if fy != 0 {
		R = fy
		goto aq
	}
	f = p
	g = b
	h = n
	i = c
	j = e
	k = 472
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bM:
	fA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fA {
		goto aY
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fB
	if fB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	if fz == 0 {
		goto cE
	}
	jO = m.G5
	if p == jO {
		goto cF
	}
	jP = m.G1
	fC = 474
	bi = m.Env.PyObject_Repr(m, a5)
	a = m.M
	if bi == 0 {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fC
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[188])))
	jR = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	jS = m.G25
	if jR == jS {
		am = bi
		goto cG
	}
	fD = Fn8452(m, bi, jQ)
	a = m.M
	if fD == 0 {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fC
		goto a
	}
	am = fD
cG:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[196])))
	aN = m.Env.PyUnicode_Concat(m, jU, am)
	a = m.M
	if aN != 0 {
		goto cH
	}
	gF = p
	gG = am
	gH = n
	gI = 474
	goto ah
cE:
	j2 = m.G5
	if p != j2 {
		o = p
		goto d
	}
	fV = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[180])))
	cp = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[185])))
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, j3, cp, j4)
	a = m.M
	if aP == 0 {
		goto cI
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fW {
		u = aP
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fW + 1
	u = aP
aZ:
	ka = m.G5
	if e != ka {
		goto cJ
	}
	kb = m.G1
	kc = m.G13
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	m.Env.PyErr_SetString(m, kd, kb+49899)
	a = m.M
	ke = m.G5
	bk = ke
	bl = u
	bm = 0
	bn = n
	bo = 478
	goto o
cF:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
cK:
	jX = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < fO {
		goto a0
	}
	jY = m.G5
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = fP
	if fP != 0 {
		goto a0
	}
	jZ = m.G5
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
a0:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fQ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fQ + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bj = m.Env.PyObject_VectorcallMethod(m, j1, b+96, int32(-2147483646), int32(0))
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fR {
		goto a1
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fS
	if fS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if bj != 0 {
		goto cM
	}
	f = c
	g = b
	h = n
	i = c
	j = e
	k = 476
	goto a
cH:
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fE {
		goto a2
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fF
	if fF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	jV = m.G26
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	aO = Fn8274(m, jW, b+100, -2147483647, fG)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fH {
		goto a3
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fI
	if fI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a3:
	fJ = 474
	if aO == 0 {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fJ
		goto a
	}
	co = 0
	Fn8322(m, aO, co, co, co)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fK {
		f = p
		g = b
		h = n
		i = c
		j = e
		k = fJ
		goto a
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fL
	fM = 474
	if fL == 0 {
		bx = p
		by = aO
		bz = n
		bA = fM
		goto m
	}
	f = p
	g = b
	h = n
	i = c
	j = e
	k = fM
	goto a
cM:
	fT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fT {
		o = c
		goto d
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fU
	if fU == 0 {
		gg = c
		gh = bj
		goto am
	}
	o = c
	goto d
cI:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto a4
	}
	j5 = m.G17
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.G5
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fX, j6)
	a = m.M
	if j8 != 0 {
		goto cN
	}
	f = j7
	g = b
	h = n
	i = c
	j = e
	k = 478
	goto a
a4:
	j9 = m.G5
	fY = Fn8290(m, cp)
	a = m.M
	if fY != 0 {
		u = fY
		goto aZ
	}
	f = j9
	g = b
	h = n
	i = c
	j = e
	k = 478
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cJ:
	kf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kg = m.G10
	if kf != kg {
		goto cO
	}
	kh = m.G5
	fZ = m.Env.PyDict_Copy(m, e)
	a = m.M
	if fZ != 0 {
		aQ = fZ
		goto an
	}
	bk = kh
	bl = u
	bm = 0
	bn = n
	bo = 478
	goto o
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cq
	ki = m.G10
	f0 = Fn8274(m, ki, b+100, -2147483647, cq)
	a = m.M
	kj = m.G5
	if f0 != 0 {
		aQ = f0
		goto an
	}
	bk = kj
	bl = u
	bm = cq
	bn = n
	bo = 478
	goto o
bI:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < f1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = f1 + 1
cP:
	f2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = f2 + 1
cQ:
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f3 {
		goto a5
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f4
	if f4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a5:
	f5 = b + 96
	aR = cr
	an = cs
	f6 = 2
	goto bJ
bK:
	kn = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < gd {
		o = bp
		goto d
	}
	ge = m.G5
	gf = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = gf
	if gf != 0 {
		o = bp
		goto d
	}
	gg = bp
	gh = ge
	goto am
bD:
	kr = m.Env.PyObject_GetAttr(m, o, gi)
	a = m.M
	ao = kr
	goto bE
bF:
	kt = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[192])))
	ku = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if gs == 0 {
		goto cR
	}
	kv = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, o, gr)
	a = m.M
	ct = kv
cS:
	if ct == 0 {
		f = o
		g = b
		h = n
		i = c
		j = e
		k = gk
		goto a
	}
	L = ct
	goto aj
cR:
	kw = m.Env.PyObject_GetAttr(m, o, gr)
	a = m.M
	ct = kw
	goto cS
bH:
	gz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gz {
		goto a6
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gA
	if gA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	br = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if br == 0 {
		f = o
		g = b
		h = n
		i = L
		j = e
		k = 481
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gB {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gB + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = o
	gC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gC {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = gC + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = L
	aW = o
	H = b
	aX = br
	aY = n
	bB = L
	aZ = e
	goto bf
}
