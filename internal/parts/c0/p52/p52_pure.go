//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p51"
	"unsafe"
)

func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, ge, b, bf, aY, bY, bg, bZ, bh, b0, bi, b1, bj, b2, bk, b3 int32
	var bl, gf, gg, bm, b4, bn, b5, bo, b6, bp, b7, bq, b8, aZ, gh, gi int32
	var gj, br, gk, gl, b9, bs, ca, bt, gm, cb, cc, bu, ab, ac, gn, gp int32
	var gq, gr, cd, ce, a0, d, ad, bv, c, gs, cf, gt, cg, ch, am, gu int32
	var gv, ci, gw, cj, gx, ck, cl, cm, e, cn, co, cp, gy, bw, gz, an int32
	var cq, cr, gA, gB, gC, cs, x, gD, gE, bx, by, ct, cu, cv, cw, ae int32
	var ao, cx, cy, af, cz, cA, cB, cC, cD, gF, gG, cE, gH, gI, gJ, f int32
	var ap, gK, gL, gM, gN, cF, cG, cH, cI, gO, gP, gQ, gR, cJ, cK, cL int32
	var cM, V, cN, bz, cO, cP, cQ, cR, aq, bA, gS, gT, cS, gU, gV, bB int32
	var gW, gX, cT, gY, cU, gZ, g0, g1, g2, o, cV, cW, ar, cX, a1, cY int32
	var g3, cZ, c0, W, g4, g5, c1, c2, c3, c4, C, c5, c6, g6, as, g7 int32
	var g8, g9, ha, hb, at, c7, c8, c9, da, hc, hd, db, dc, dd, de, df int32
	var dg, au, a2, dh, di, dj, dk, dl, bC, dm, dn, av, he, hf, hg, hh int32
	var do, dp, dq, dr, hi, hj, ds, hk, hl, hm, p, hn, ho, hp, hq, dt int32
	var du, dv, dw, dx, dy, hr, hs, dz, ht, hu, hv, X, dA, hw, dB, dC int32
	var dD, bD, dE, dF, hx, dG, dH, hy, hz, hA, dI, hB, dJ, bE, dK, hC int32
	var hD, dL, hE, hF, hG, D, hH, dM, dN, dO, dP, dQ, dR, n, dS, aw int32
	var hI, dT, hJ, dU, hK, dV, hL, dW, dX, hM, hN, hO, bF, dY, hP, hQ int32
	var hR, dZ, hS, hT, d0, hU, hV, hW, Y, E, d1, d2, d3, d4, d5, hX int32
	var ag, d6, hY, hZ, d7, y, d8, d9, ea, h0, h1, eb, h2, h3, h4, h5 int32
	var h6, ec, ed, ee, ef, bG, eg, eh, g, ei, h7, h8, ej, h9, ia, ib int32
	var h, ic, ek, bH, id, ie, ig, ih, ax, bI, el, em, ii, en, ij, ik int32
	var il, im, in, eo, io, ep, ip, ay, eq, iq, er, az, es, et, ir, is int32
	var it, eu, bJ, ev, ew, ex, iu, iv, ey, iw, ix, iy, q, iz, iA, iB int32
	var iC, ez, eA, eB, eC, eD, eE, iD, iE, eF, iF, iG, iH, z, Z, eG int32
	var bK, eH, eI, eJ, ah, bL, bM, bN, eK, F, eL, eM, eN, eO, eP, eQ int32
	var eR, ai, eS, a3, eT, eU, eV, eW, iI, bO, eX, iJ, iK, A, eY, iL int32
	var bP, iM, aA, eZ, e0, iN, iO, iP, e1, B, iQ, iR, bQ, bR, e2, e3 int32
	var e4, e5, aj, aB, e6, e7, aC, e8, e9, fa, fb, fc, fd, fe, iS, bS int32
	var iT, aD, ff, fg, iU, iV, iW, fh, w, fi, iX, aE, iY, iZ, bT, bU int32
	var fj, fk, fl, fm, fn, ak, aF, fo, fp, fq, fr, fs, ft, fu, fv, G int32
	var H, I, J, K, fw, fx, aG, aH, aI, aJ, bV, aK, aL, fy, L, N int32
	var O, P, Q, R, fz, fA, aM, aN, aO, aP, aQ, r, s, t, u, v int32
	var fB, fC, fD, aR, fE, i, j, k, l, fF, aS, aT, aU, aV, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, S, T, U, fO, fP, al, aa, fQ, fR, a4 int32
	var fS, fT, a5, fU, fV, a6, fW, fX, a7, fY, fZ, a8, f0, f1, aW, a9 int32
	var i0, i1, i2, ba, f2, f3, bb, f4, f5, bc, f6, f7, bd, f8, f9, be int32
	var ga, gb, gc, aX int32
	var gd, i3, i4, i5, bW int64
	var i6 float64
	_, _, _, _, _ = gj, gu, g4, h5, i2
	bX = 0
	ge = m.G0
	b = ge - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gd
	bf = m.G1
	i3 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i5
	if l3 == bX {
		goto O
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aY < 0 {
		goto k
	}
	if aY == 0 {
		goto O
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 36007
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 24710
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aZ+98279, b+16)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bb == 0 {
		goto u
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f4 {
		goto u
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f5
	if f5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto v
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < f6 {
		goto v
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f7
	if f7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bd == 0 {
		goto w
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f8 {
		goto w
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f9
	if f9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
w:
	be = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if be == 0 {
		goto x
	}
	ga = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ga {
		goto x
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gb
	if gb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
x:
	gc = m.G1
	Fn393(m, gc+35996, 6441, gc+1936)
	a = m.M
	aX = 0
m:
	m.G0 = b + 144
	return aX
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba == 0 {
		goto l
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f2 {
		goto l
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f3
	if f3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 36007
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 24710
	i0 = m.G10
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a9+98279, b+48)
	a = m.M
	goto k
aS:
	aW = ac + 2
	goto d
aT:
	aW = ac + 3
	goto d
n:
	ce = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[3])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	if cf < 1 {
		goto T
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if gt != 12 {
		goto T
	}
	cg = m.G1
	ch = cf + -1
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[4]))) = ch
	am = *(*int32)(unsafe.Add(a, uint32(cg+772388+ch<<2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	gu = m.Env.PyObject_Init(m, am, a0)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	e = am
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bv
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aV:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
aW:
	cp = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[6])))
	bw = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[7])))
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bw, gz)
	a = m.M
	if an == 0 {
		goto aX
	}
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cq {
		x = an
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cq + 1
	x = an
U:
	gD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gE = m.G43
	if gD == gE {
		goto aY
	}
	ae = 0
	ao = x
	cx = b + 84
	cy = -2147483646
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	af = Fn404(m, ao, cx, cy)
	a = m.M
	if ae == 0 {
		goto y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
V:
	if af == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G9
	gG = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[8])))
	if cD == gF {
		goto a0
	}
	gH = m.G28
	if cD != gH {
		goto a1
	}
a0:
	gI = Fn787(m, d, cE)
	a = m.M
	f = gI
a2:
	if f != 0 {
		goto a3
	}
	aR = 6461
o:
	fE = 0
	i = c
	j = fE
	k = fE
	l = aR
a:
	fF = m.G1
	Fn393(m, fF+35996, l, fF+1936)
	a = m.M
	aS = i
	aT = j
	aU = 0
	aV = k
a4:
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	if f == 0 {
		goto A
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fI {
		goto A
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fJ
	if fJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if aT == 0 {
		goto B
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fK {
		goto B
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fL
	if fL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if aV == 0 {
		S = e
		T = aS
		U = aU
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fM {
		S = e
		T = aS
		U = aU
		goto e
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN
	if fN != 0 {
		S = e
		T = aS
		U = aU
		goto e
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	S = e
	T = aS
	U = aU
e:
	fO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fO {
		al = S
		aa = U
		goto C
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fP
	if fP != 0 {
		al = S
		aa = U
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	al = S
	aa = U
C:
	fQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fQ {
		goto X
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fR
	if fR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 == 0 {
		goto D
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fS {
		goto D
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fT
	if fT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a5 == 0 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fU {
		goto E
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fV
	if fV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a6 == 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fW {
		goto F
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fX
	if fX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a7 == 0 {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a8 == 0 {
		aX = aa
		goto m
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f0 {
		aX = aa
		goto m
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f1
	if f1 != 0 {
		aX = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aX = aa
	goto m
Y:
	b9 = (1 - l2) & 3
	if b9 == 0 {
		bu = l2
		goto a5
	}
	bs = b + 112 + l2<<2
	ca = b9
	bt = l2
a6:
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if gm == 0 {
		aW = bt
		goto d
	}
	cb = bt + 1
	cc = ca + -1
	if cc != 0 {
		bs = bs + 4
		ca = cc
		bt = cb
		goto a6
	}
	bu = cb
a5:
	if uint32(l2+-2) < 3 {
		goto n
	}
	ab = b + 112 + bu<<2
	ac = bu
a7:
	gn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gn == 0 {
		aW = ac
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gp != 0 {
		goto a8
	}
	aW = ac + 1
	goto d
aP:
	br = 0
	gk = m.G1
	gl = Fn529(m, l3, bY, b+80, br, b+112, l2, aY, gk+36007, br)
	a = m.M
	if gl < br {
		goto k
	}
	goto Y
O:
	if l2 != 5 {
		goto aR
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b6 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b6 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b8 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b8 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	goto n
P:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b3 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	bl = 0
	gf = m.G1
	gg = Fn529(m, l3, bY, b+80, bl, b+112, l2, aY, gf+36007, bl)
	a = m.M
	if gg < bl {
		goto k
	}
	if 4 < uint32(l2) {
		goto n
	}
	goto Y
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bj
	goto P
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b1 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	goto Q
S:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b0 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	goto R
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bZ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bZ + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bg
	goto S
a8:
	gq = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gq == 0 {
		goto aS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gr == 0 {
		goto aT
	}
	cd = ac + 4
	if cd != 5 {
		ab = ab + 16
		ac = cd
		goto a7
	}
	goto n
T:
	gv = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	ci = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, a0, 0)
	a = m.M
	if ci != 0 {
		e = ci
		goto aU
	}
	gw = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < cj {
		goto bj
	}
	gx = m.G5
	*(*int32)(unsafe.Add(a, uint32(gx))) = cj + 1
bj:
	ck = m.G1
	Fn393(m, ck+35996, 6441, ck+1936)
	a = m.M
	cl = 0
	cm = m.G5
	if c != 0 {
		S = cm
		T = c
		U = cl
		goto e
	}
	al = cm
	aa = cl
	goto C
Z:
	i = c
	j = fD
	k = 0
	l = 6462
	goto a
aa:
	if cI == 0 {
		goto f
	}
	gO = m.G31
	if f == gO {
		goto ab
	}
	gP = m.G30
	if f == gP {
		goto ab
	}
	gQ = m.G5
	if f != gQ {
		goto bk
	}
ab:
	gR = m.G31
	cL = base.B2i32(f == gR)
bl:
	if cL == 0 {
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cM + 1
bm:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cN + 1
bn:
	bz = 6464
	cO = m.Env.PyObject_Size(m, V)
	a = m.M
	if cO != -1 {
		goto bo
	}
	cP = 0
	L = V
	N = c
	O = cP
	P = f
	Q = cP
	R = bz
g:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		aM = L
		aN = N
		aO = O
		aP = Q
		aQ = R
		goto H
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		aM = L
		aN = N
		aO = O
		aP = Q
		aQ = R
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aM = L
	aN = N
	aO = O
	aP = Q
	aQ = R
H:
	if aM == 0 {
		i = aN
		j = aO
		k = aP
		l = aQ
		goto a
	}
	r = aM
	s = aN
	t = aO
	u = aP
	v = aQ
b:
	fB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fB {
		i = s
		j = t
		k = u
		l = v
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		i = s
		j = t
		k = u
		l = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = s
	j = t
	k = u
	l = v
	goto a
z:
	cH = m.G1
	Fn393(m, cH+35996, 6459, cH+1936)
	a = m.M
	S = e
	T = c
	U = 0
	goto e
aX:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bp
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, cr, gB)
	a = m.M
	if gC == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cs = Fn415(m, bw)
	a = m.M
	if cs == 0 {
		goto z
	}
	x = cs
	goto U
aY:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+8))
	by = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ct {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ct + 1
bq:
	cu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cu + 1
br:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	ae = by
	ao = bx
	cx = b + 80
	cy = 3
	goto aZ
a1:
	gJ = m.Env.PyObject_GetItem(m, d, cE)
	a = m.M
	f = gJ
	goto a2
a3:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gK = m.G31
	if ap == gK {
		goto ad
	}
	gL = m.G30
	if ap == gL {
		goto ad
	}
	gM = m.G5
	if ap != gM {
		goto bs
	}
ad:
	gN = m.G31
	cI = base.B2i32(ap == gN)
	goto aa
bs:
	cF = 0
	cG = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if cF <= cG {
		cI = cG
		goto aa
	}
	fD = cF
	goto Z
h:
	fy = 0
	L = fy
	N = c
	O = aK
	P = f
	Q = fy
	R = aL
	goto g
f:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	he = m.G31
	if av == he {
		goto ae
	}
	hf = m.G30
	if av == hf {
		goto ae
	}
	hg = m.G5
	if av != hg {
		goto bt
	}
ae:
	hh = m.G31
	dq = base.B2i32(av == hh)
bu:
	if dq != 0 {
		goto af
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hi = m.G9
	hj = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[9])))
	if dr == hi {
		goto bv
	}
	hk = m.G28
	if dr != hk {
		goto bw
	}
bv:
	hl = Fn787(m, d, ds)
	a = m.M
	p = hl
bx:
	if p != 0 {
		goto by
	}
	aR = 6466
	goto o
bk:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if cK < cJ {
		fD = cJ
		goto Z
	}
	cL = cK
	goto bl
bo:
	cQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	aq = m.Env.PyLong_FromSsize_t(m, cO)
	a = m.M
	if aq == 0 {
		aK = 0
		aL = bz
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bA = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	cS = b + 80 | 4
	gU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[12])))
	gV = m.G53
	bB = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	if gU != bB {
		goto bz
	}
	cT = 24
bA:
	gY = m.G53
	cU = *(*int32)(unsafe.Add(a, uint32(gY+cT)))
	if cU == 0 {
		goto ah
	}
	gZ = m.G53
	g0 = m.T0[cU].(func(*base.Module, int32, int32, int32, int32) int32)(m, gZ, cS, -2147483645, 0)
	a = m.M
	o = g0
bB:
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ar = 0
	if o == ar {
		aK = ar
		aL = bz
		goto h
	}
	cX = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[13])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[14])))
	if cY < 1 {
		goto aj
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if g3 != 28 {
		goto aj
	}
	cZ = m.G1
	c0 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[14]))) = c0
	W = *(*int32)(unsafe.Add(a, uint32(cZ+772388+c0<<2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = 0
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(W))) = bW
	g4 = m.Env.PyObject_Init(m, W, a1)
	a = m.M
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	C = W
bC:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c5 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c5 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c6 + 1
bE:
	g6 = m.G2
	as = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	g8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[17])))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[18])))
	ha = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[19])))
	hb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	at = Fn798(m, g7, g6+88, g8, C, g9, ha, hb)
	a = m.M
	if at == 0 {
		au = C
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto ak
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto al
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	db = m.Env.PyObject_VectorcallMethod(m, hd, b+80, int32(-2147483646), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
an:
	if db != 0 {
		goto bF
	}
	dg = 0
	i = c
	j = dg
	k = dg
	l = 6463
	goto a
ah:
	g1 = m.G53
	g2 = m.Env.PyObject_VectorcallDict(m, g1, cS, int32(-2147483645), int32(0))
	a = m.M
	o = g2
	goto bB
bz:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+85)))
	if gW&8 == 0 {
		goto ah
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	cT = gX
	goto bA
bF:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = db
	dm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dm {
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = dn
	if dn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto f
I:
	a2 = 6463
	dh = m.G1
	Fn393(m, dh+28269, a2, dh+1936)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	dk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dk {
		aK = ar
		aL = a2
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dl
	if dl != 0 {
		aK = ar
		aL = a2
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aK = ar
	aL = a2
	goto h
aj:
	g5 = *(*int32)(unsafe.Add(a, uint32(a1)+152))
	c1 = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, a1, 0)
	a = m.M
	if c1 != 0 {
		C = c1
		goto bC
	}
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < c3 {
		au = c2
		goto I
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3 + 1
	au = c4
	goto I
bt:
	do = 0
	dp = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if do <= dp {
		dq = dp
		goto bu
	}
	i = c
	j = do
	k = 0
	l = 6466
	goto a
p:
	bV = 0
	if aI == bV {
		aM = aG
		aN = c
		aO = aH
		aP = bV
		aQ = aJ
		goto H
	}
	L = aG
	N = c
	O = aH
	P = aI
	Q = bV
	R = aJ
	goto g
c:
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fw {
		aG = G
		aH = I
		aI = J
		aJ = K
		goto p
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fx
	if fx != 0 {
		aG = G
		aH = I
		aI = J
		aJ = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aG = G
	aH = I
	aI = J
	aJ = K
	goto p
i:
	eY = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[6])))
	bP = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[22])))
	iM = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bP, iM)
	a = m.M
	if aA == 0 {
		goto bG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eZ {
		B = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ + 1
	B = aA
ap:
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	iR = m.G43
	if iQ == iR {
		goto bH
	}
	aj = 0
	aB = B
	e6 = -2147483645
	e7 = b + 80 | 4
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	aC = Fn404(m, aB, e7, e6)
	a = m.M
	if aj == 0 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	fa = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	if aC == 0 {
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fe = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[6])))
	bS = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[23])))
	iT = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bS, iT)
	a = m.M
	if aD == 0 {
		goto bJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ff {
		w = aD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ff + 1
	w = aD
as:
	fi = 0
	iX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = Fn595(m, aC, iX, fi)
	a = m.M
	if aE != 0 {
		goto bK
	}
	L = fi
	N = aC
	O = g
	P = w
	Q = A
	R = 6481
	goto g
bL:
	iI = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[10])))
	eX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eX {
		A = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eX + 1
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[10])))
	A = iK
	goto i
bM:
	F = Fn631(m, z, ah, 0)
	a = m.M
	if F != 0 {
		goto bN
	}
	G = 0
	H = z
	I = g
	J = ah
	K = bK
	goto c
L:
	eK = 0
	G = eK
	H = bL
	I = bM
	J = eK
	K = bN
	goto c
q:
	hx = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[10])))
	if ad == dG {
		goto bO
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hy = m.G36
	if dH != hy {
		goto bP
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bE = (hz ^ -1) & 1
at:
	if bE != 0 {
		goto au
	}
bO:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = m.G9
	hD = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[24])))
	if dK == hC {
		goto bQ
	}
	hE = m.G28
	if dK != hE {
		goto bR
	}
bQ:
	hF = Fn787(m, d, dL)
	a = m.M
	D = hF
bS:
	if D != 0 {
		goto bT
	}
	aR = 6469
	goto o
af:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hr = m.G9
	hs = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[25])))
	if dy == hr {
		goto bU
	}
	ht = m.G28
	if dy != ht {
		goto bV
	}
bU:
	hu = Fn787(m, d, dz)
	a = m.M
	X = hu
bW:
	if X != 0 {
		goto bX
	}
	aR = 6467
	goto o
bw:
	hm = m.Env.PyObject_GetItem(m, d, ds)
	a = m.M
	p = hm
	goto bx
by:
	hn = m.G31
	if p == hn {
		goto av
	}
	ho = m.G30
	if p == ho {
		goto av
	}
	hp = m.G5
	if p != hp {
		goto bY
	}
av:
	hq = m.G31
	dv = base.B2i32(p == hq)
bZ:
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aw:
	if dv == 0 {
		goto q
	}
	goto af
bY:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dt <= du {
		dv = du
		goto bZ
	}
	bL = p
	bM = dt
	bN = 6466
	goto L
bV:
	hv = m.Env.PyObject_GetItem(m, d, dz)
	a = m.M
	X = hv
	goto bW
bX:
	dA = 0
	hw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dB = Fn595(m, X, hw, dA)
	a = m.M
	if dB == 0 {
		bL = X
		bM = dA
		bN = 6467
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ax
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dB
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto q
j:
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ay:
	if az == 0 {
		goto r
	}
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(e)+8))
	it = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[26])))
	eu = m.Env.PyNumber_InPlaceAdd(m, is, it)
	a = m.M
	if eu != 0 {
		goto b0
	}
	i = c
	j = g
	k = 0
	l = 6473
	goto a
az:
	az = 1
	goto j
b1:
	r = D
	s = c
	t = 0
	u = dN
	v = 6469
	goto b
s:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h7 = m.G9
	h8 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[24])))
	if ei == h7 {
		goto b2
	}
	h9 = m.G28
	if ei != h9 {
		goto b3
	}
b2:
	ia = Fn787(m, d, ej)
	a = m.M
	h = ia
b4:
	if h != 0 {
		goto b5
	}
	i = c
	j = g
	k = 0
	l = 6472
	goto a
au:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto b6
	}
	aR = 6470
	goto o
bP:
	hA = m.G35
	if dH == hA {
		i6 = *(*float64)(unsafe.Add(a, uint32(ad)+8))
		bE = base.F64_ne(i6, float64(0))
		goto at
	}
	dI = 0
	hB = m.Env.PyObject_RichCompare(m, ad, dG, int32(3))
	a = m.M
	dJ = Fn428(m, hB)
	a = m.M
	if dI <= dJ {
		bE = dJ
		goto at
	}
	i = c
	j = dI
	k = 0
	l = 6469
	goto a
bR:
	hG = m.Env.PyObject_GetItem(m, d, dL)
	a = m.M
	D = hG
	goto bS
bT:
	hH = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[27])))
	if D != dM {
		goto b7
	}
	dP = 0
b8:
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	if dP != 0 {
		g = 0
		goto s
	}
	goto au
b7:
	dN = 0
	dO = m.Env.PyUnicode_Contains(m, dM, D)
	a = m.M
	if dO < dN {
		goto b1
	}
	dP = base.B2i32(dO != 1)
	goto b8
b6:
	dS = 0
	aw = 6470
	hI = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[28])))
	hJ = m.Env.PyDict_SetItem(m, n, dT, dT)
	a = m.M
	if !(dS <= hJ) {
		r = n
		s = c
		t = 0
		u = dS
		v = aw
		goto b
	}
	dU = 0
	hK = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[29])))
	hL = m.Env.PyDict_SetItem(m, n, dV, dV)
	a = m.M
	if !(dU <= hL) {
		r = n
		s = c
		t = 0
		u = dU
		v = aw
		goto b
	}
	dW = 0
	dX = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[30])))
	hN = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[28])))
	hO = m.Env.PyDict_SetItem(m, n, hM, hN)
	a = m.M
	if !(dW <= hO) {
		r = n
		s = c
		t = 0
		u = dW
		v = aw
		goto b
	}
	bF = 0
	dY = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[31])))
	hQ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[29])))
	hR = m.Env.PyDict_SetItem(m, n, hP, hQ)
	a = m.M
	if !(bF <= hR) {
		r = n
		s = c
		t = 0
		u = bF
		v = aw
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = m.G9
	hT = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	if dZ == hS {
		goto b9
	}
	hU = m.G28
	if dZ != hU {
		goto ca
	}
b9:
	hV = Fn787(m, d, d0)
	a = m.M
	Y = hV
cb:
	if Y != 0 {
		goto cc
	}
	r = n
	s = c
	t = 0
	u = bF
	v = aw
	goto b
ca:
	hW = m.Env.PyObject_GetItem(m, d, d0)
	a = m.M
	Y = hW
	goto cb
cc:
	E = Fn787(m, n, Y)
	a = m.M
	if E == 0 {
		d1 = 0
		G = n
		H = Y
		I = d1
		J = d1
		K = 6470
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto aC
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	hX = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[32])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d6 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = d6 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	d7 = 0
	y = m.Env.PyObject_VectorcallMethod(m, hZ, b+80, int32(-2147483645), d7)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d8 {
		goto aD
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d9
	if d9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	if y == 0 {
		i = c
		j = E
		k = d7
		l = 6471
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h0 = m.G17
	if ea == h0 {
		goto ce
	}
	h1 = m.G5
	if y != h1 {
		eb = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(ea)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = eb + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, eb+24481, b)
		a = m.M
		aG = 0
		aH = E
		aI = y
		aJ = 6471
		goto p
	}
ce:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ec = m.Env.PyNumber_InPlaceAdd(m, h6, y)
	a = m.M
	if ec == 0 {
		ed = 0
		L = ed
		N = c
		O = E
		P = y
		Q = ed
		R = 6471
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec
	eg = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eg {
		g = E
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eh
	if eh != 0 {
		g = E
		goto s
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	g = E
	goto s
b3:
	ib = m.Env.PyObject_GetItem(m, d, ej)
	a = m.M
	h = ib
	goto b4
b5:
	ic = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[26])))
	if h == ek {
		goto az
	}
	bH = 0
	id = m.G5
	if h == id {
		az = bH
		goto j
	}
	ie = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ig = m.G17
	if ie != ig {
		goto cf
	}
	ih = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ih != 1 {
		az = bH
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bI = ax & 32
	el = int32(uint32(ax)>>2) & 7
	if el == 1 {
		goto cg
	}
	if el != 2 {
		goto ch
	}
	if bI == 0 {
		goto ci
	}
	if ax&64 != 0 {
		goto cj
	}
	em = 28
ck:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(h+em))))
	ay = ii
t:
	if ay == 37 {
		goto az
	}
	az = bH
	goto j
cf:
	eq = 0
	iq = m.Env.PyObject_RichCompare(m, h, ek, int32(2))
	a = m.M
	er = Fn428(m, iq)
	a = m.M
	if eq <= er {
		az = er
		goto j
	}
	G = 0
	H = h
	I = g
	J = eq
	K = 6472
	goto c
ch:
	if bI == 0 {
		goto cl
	}
	if ax&64 != 0 {
		goto cm
	}
	eo = 28
cn:
	ep = h + eo
co:
	ip = *(*int32)(unsafe.Add(a, uint32(ep)))
	ay = ip
	goto t
ci:
	im = *(*int32)(unsafe.Add(a, uint32(h)+28))
	in = int32(*(*uint16)(unsafe.Add(a, uint32(im))))
	ay = in
	goto t
cg:
	if bI == 0 {
		goto cp
	}
	if ax&64 != 0 {
		goto cq
	}
	en = 28
cr:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(h+en))))
	ay = ij
	goto t
cj:
	em = 20
	goto ck
cp:
	ik = *(*int32)(unsafe.Add(a, uint32(h)+28))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	ay = il
	goto t
cq:
	en = 20
	goto cr
cl:
	io = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ep = io
	goto co
cm:
	eo = 20
	goto cn
r:
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G9
	iv = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[34])))
	if ex == iu {
		goto cs
	}
	iw = m.G28
	if ex != iw {
		goto ct
	}
cs:
	ix = Fn787(m, d, ey)
	a = m.M
	q = ix
cu:
	if q != 0 {
		goto cv
	}
	i = c
	j = g
	k = 0
	l = 6475
	goto a
b0:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto r
ct:
	iy = m.Env.PyObject_GetItem(m, d, ey)
	a = m.M
	q = iy
	goto cu
cv:
	iz = m.G31
	if q == iz {
		goto aF
	}
	iA = m.G30
	if q == iA {
		goto aF
	}
	iB = m.G5
	if q != iB {
		goto cw
	}
aF:
	iC = m.G31
	eB = base.B2i32(q == iC)
cx:
	eC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eC {
		goto aG
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eD
	if eD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aG:
	if eB == 0 {
		goto bL
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iD = m.G9
	iE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[35])))
	if eE == iD {
		goto cy
	}
	iF = m.G28
	if eE != iF {
		goto cz
	}
cy:
	iG = Fn787(m, d, eF)
	a = m.M
	z = iG
cA:
	if z != 0 {
		goto cB
	}
	i = c
	j = g
	k = 0
	l = 6476
	goto a
cw:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if ez <= eA {
		eB = eA
		goto cx
	}
	G = 0
	H = q
	I = g
	J = ez
	K = 6475
	goto c
cz:
	iH = m.Env.PyObject_GetItem(m, d, eF)
	a = m.M
	z = iH
	goto cA
cB:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eG + 1
cC:
	bK = 6476
	eH = m.Env.PyObject_Size(m, Z)
	a = m.M
	if eH == -1 {
		G = 0
		H = z
		I = g
		J = Z
		K = bK
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	ah = m.Env.PyLong_FromSsize_t(m, eH)
	a = m.M
	if ah != 0 {
		goto bM
	}
	bL = z
	bM = g
	bN = bK
	goto L
bN:
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eL {
		goto aI
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eM
	if eM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	eN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aJ:
	eP = 0
	eQ = 6476
	eR = m.Env.PyObject_Size(m, af)
	a = m.M
	if eR == -1 {
		r = F
		s = c
		t = g
		u = eP
		v = eQ
		goto b
	}
	ai = m.Env.PyLong_FromSsize_t(m, eR)
	a = m.M
	if ai == 0 {
		r = F
		s = c
		t = g
		u = eP
		v = eQ
		goto b
	}
	eS = 0
	a3 = Fn631(m, F, ai, eS)
	a = m.M
	if a3 == 0 {
		L = F
		N = c
		O = g
		P = ai
		Q = eS
		R = 6476
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eT {
		goto aK
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eU
	if eU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	eV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eV {
		A = a3
		goto i
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eW
	if eW != 0 {
		A = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	A = a3
	goto i
K:
	i = c
	j = g
	k = A
	l = 6479
	goto a
bG:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cD
	}
	iN = m.G11
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, e0, iO)
	a = m.M
	if iP == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	e1 = Fn415(m, bP)
	a = m.M
	if e1 == 0 {
		goto K
	}
	B = e1
	goto ap
bH:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e2 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = e2 + 1
cE:
	e3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < e3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e3 + 1
cF:
	e4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e4 {
		goto aL
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e5
	if e5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	aj = bR
	aB = bQ
	e6 = 4
	e7 = b + 80
	goto bI
M:
	i = aC
	j = g
	k = A
	l = 6481
	goto a
bJ:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto cG
	}
	iU = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, fg, iV)
	a = m.M
	if iW == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	fh = Fn415(m, bS)
	a = m.M
	if fh == 0 {
		goto M
	}
	w = fh
	goto as
bK:
	iY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iZ = m.G43
	if iY == iZ {
		goto cH
	}
	fn = b + 80 | 4
	ak = 0
	aF = w
	fo = -2147483645
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	fp = Fn404(m, aF, fn, fo)
	a = m.M
	if ak == 0 {
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fq {
		goto N
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fr
	if fr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	fs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fs {
		goto aM
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ft
	if ft != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		goto aN
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fv
	if fv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if fp == 0 {
		goto M
	}
	aS = aC
	aT = g
	aU = fp
	aV = A
	goto a4
cH:
	bT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
cJ:
	fk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fk {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fk + 1
cK:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto aO
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	fn = b + 80
	ak = bU
	aF = bT
	fo = 4
	goto cI
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, gK, b, cp, bt, bu, cq, bv, cr, bw, gL, gM, cs, gN, ct, gO int32
	var cu, aZ, gP, bx, gQ, by, cv, bz, cw, gR, cx, gS, cy, a0, gT, gU int32
	var gV, L, r, cz, a1, cA, P, gW, bA, Q, gX, cB, bB, cC, bC, cD int32
	var gY, N, A, B, gZ, cE, g0, cF, g1, g2, am, cG, a2, cH, cI, g3 int32
	var g4, cJ, g5, cK, g6, g7, an, cL, cM, g8, g9, cN, ha, cO, a3, cP int32
	var cQ, cR, cS, hb, cT, hc, cU, cV, hd, cW, he, cX, hf, hg, t, cY int32
	var cZ, hh, hi, c0, bD, hj, c1, c2, hk, hl, hm, hn, ho, hp, hq, hr int32
	var c3, c4, hs, d, c5, c6, c7, ht, c8, hu, c9, hv, hw, u, da, db int32
	var hx, hy, dc, bE, hz, dd, de, hA, hB, hC, hD, hE, hF, hG, hH, df int32
	var dg, hI, e, dh, di, dj, hJ, dk, hK, dl, hL, hM, f, hN, dm, hO int32
	var dn, hP, hQ, g, bF, bG, bH, do, dp, dq, dr, ds, dt, du, dv, hR int32
	var bI, hS, ay, dw, dx, hT, hU, hV, dy, C, dz, hW, hX, ao, bJ, dA int32
	var dB, dC, hY, hZ, h0, h1, h2, h3, h4, h5, dD, dE, h6, ap, dF, O int32
	var h7, h8, a4, R, dG, dH, dI, dJ, h9, dK, bK, ia, dL, dM, S, dN int32
	var az, aA, dO, c, dP, dQ, dR, dS, dT, dU, dV, dW, aq, dX, dY, dZ int32
	var d0, d1, ib, ic, id, ie, z, d2, d3, bL, ig, ih, J, d4, bM, d5 int32
	var d6, d7, d8, bN, ii, bO, d9, ij, aB, ik, F, ea, eb, ec, ed, ee int32
	var a5, il, im, ef, eg, bP, eh, ei, ej, ek, in, io, ip, iq, el, em int32
	var en, eo, ep, ir, is, it, iu, iv, bQ, eq, er, es, et, eu, ev, ew int32
	var iw, bR, ix, aC, ex, ey, iy, iz, iA, ez, v, eA, eB, eC, eD, iB int32
	var iC, iD, iE, w, a6, eE, bS, iF, iG, ar, eF, bT, eG, eH, eI, eJ int32
	var eK, D, eL, eM, eN, eO, bU, iH, iI, aD, eP, bV, eQ, eR, eS, eT int32
	var iJ, iK, aE, aF, eU, eV, bW, bX, eW, eX, T, a7, aG, a8, eY, eZ int32
	var e0, e1, e2, iL, bY, e3, iM, iN, s, e4, e5, e6, e7, iO, iP, iQ int32
	var iR, x, e8, e9, bZ, iS, iT, as, fa, b0, fb, fc, fd, E, fe, ff int32
	var fg, b1, iU, iV, U, fh, b2, fi, fj, fk, a9, aH, K, ba, fl, b3 int32
	var fm, G, fn, b4, iW, iX, at, fo, b5, fp, fq, fr, fs, H, ft, fu int32
	var fv, b6, iY, iZ, aI, fw, b7, fx, fy, fz, i0, i1, fA, V, bb, y int32
	var bc, fB, fC, fD, fE, fF, i2, i3, bd, fG, fH, fI, fJ, i4, i5, i6 int32
	var fK, fL, au, av, aw, fM, fN, fO, W, X, be, bf, bg, bh, b8, Y int32
	var Z, ax, aa, ab, ac, ad, fP, fQ, fR, fS, aJ, fT, fU, b9, fV, fW int32
	var aK, aL, aM, fX, ca, cb, fY, fZ, f0, f1, bi, bj, cc, cd, ce, bk int32
	var i7, i8, i9, bl, f2, f3, f4, ja, f5, jb, jc, aN, aO, h, i, j int32
	var k, l, n, o, p, q, f6, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, f7, f8, ae, af, ag, ah, ai int32
	var aj, ak, al, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, I, bm, gq, gr, bn, gs, gt, bo, gu, gv, gw, bp, jd int32
	var je, jf, bq, gx, gy, br, gz, gA, bs, gB, gC, gD, aY int32
	var jg, jh, ji, jj, gE, gF, jk, jl, gG, gH, jm, jn, gI, gJ int64
	var jo, jp, jq float64
	_, _, _ = gV, iv, jf
	co = 0
	gK = m.G0
	b = gK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	cp = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jh
	if l3 == co {
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bt < 0 {
		goto o
	}
	if bt == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0 + 11291
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0 + 24710
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, a0+98279, b+16)
	a = m.M
h:
	br = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if br == 0 {
		goto p
	}
	gz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gz {
		goto p
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gA
	if gA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bs == 0 {
		goto q
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gB {
		goto q
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gC
	if gC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
q:
	gD = m.G1
	Fn1639(m, gD+11287, 385, gD+787)
	a = m.M
	aY = 0
i:
	m.G0 = b + 128
	return aY
o:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto h
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gx {
		goto h
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gy
	if gy != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp + 11291
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp + 24710
	jd = m.G10
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bp+98279, b+48)
	a = m.M
	goto o
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	cA = b + 84
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(P)+92))
	bA = gW
aQ:
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Q == 0 {
		goto aR
	}
	gX = m.G5
	if Q != gX {
		goto aS
	}
aR:
	cB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cB != 0 {
		bA = cB
		goto aQ
	}
	bB = 0
	N = bB
	A = bB
	B = bB
aT:
	gZ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[38])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cF == 0 {
		goto aU
	}
	g1 = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, r, cE)
	a = m.M
	am = g1
aV:
	cG = 395
	a2 = 0
	if am == a2 {
		ca = cG
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	g3 = m.G5
	if am == g3 {
		goto aW
	}
	g4 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[39])))
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cK == 0 {
		goto aX
	}
	g6 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, r, cJ)
	a = m.M
	an = g6
aY:
	if an == 0 {
		ca = cG
		goto r
	}
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cL {
		goto aa
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cM
	if cM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aa:
	g8 = m.G5
	if an != g8 {
		goto aZ
	}
aW:
	g9 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < cN {
		goto a0
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(ha))) = cN + 1
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(P)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = N
	if a3 == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	hb = m.G5
	if A == 0 {
		I = hb
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	hc = m.G5
	if 1073741823 < cT {
		I = hc
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cU
	cV = m.G5
	if cU == 0 {
		gn = cV
		gp = A
		goto ab
	}
	I = cV
c:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		goto u
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gq {
		goto u
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gr
	if gr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bn == 0 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gs {
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gt
	if gt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo == 0 {
		aY = I
		goto i
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gu {
		aY = I
		goto i
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gv
	if gv != 0 {
		aY = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aY = I
	goto i
V:
	if l2 != 2 {
		goto aP
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cv {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cv + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cw + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	gR = m.G30
	cx = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < cx {
		goto a3
	}
	gS = m.G30
	*(*int32)(unsafe.Add(a, uint32(gS))) = cx + 1
a3:
	cy = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cy
	L = cy
	goto j
W:
	bw = 0
	gL = m.G1
	gM = Fn1757(m, l3, l1+l2<<2, b+80, bw, b+96, l2, bt, gL+11291, bw)
	a = m.M
	if gM < bw {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cs != 0 {
		aZ = cs
		goto a4
	}
	gN = m.G30
	ct = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < ct {
		goto a5
	}
	gO = m.G30
	*(*int32)(unsafe.Add(a, uint32(gO))) = ct + 1
a5:
	cu = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cu
	aZ = cu
a4:
	if 1 < uint32(l2) {
		L = aZ
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if gP == 0 {
		gw = l2
		goto Y
	}
	bx = l2 + 1
	if bx == 2 {
		L = aZ
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b+96+bx<<2)))
	if gQ == 0 {
		gw = bx
		goto Y
	}
	L = aZ
	goto j
X:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cr + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	goto W
aO:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	goto X
aS:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cC + 1
a8:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cD {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cD + 1
a9:
	gY = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	N = Q
	A = gY
	B = bC
	goto aT
aU:
	g2 = m.Env.PyObject_GetAttr(m, r, cE)
	a = m.M
	am = g2
	goto aV
ab:
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	I = gn
	goto c
k:
	if af == 0 {
		goto w
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f9 {
		goto w
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ga
	if ga != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gb {
		goto x
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gc
	if gc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto z
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	if al == 0 {
		goto A
	}
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		goto A
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gi
	if gi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	if aj == 0 {
		goto B
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gj {
		goto B
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gk
	if gk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if ah == 0 {
		I = ag
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		I = ag
		goto c
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		I = ag
		goto c
	}
	gn = ag
	gp = ah
	goto ab
C:
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		goto k
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	ae = aP
	af = aQ
	ag = aR
	ah = aS
	ai = aT
	aj = aU
	ak = aV
	al = aW
	goto k
ac:
	if cn == 0 {
		ae = cf
		af = cg
		ag = ch
		ah = ci
		ai = cj
		aj = ck
		ak = cl
		al = cm
		goto k
	}
	aP = cf
	aQ = cg
	aR = ch
	aS = ci
	aT = cj
	aU = ck
	aV = cl
	aW = cm
	aX = cn
	goto C
a:
	f6 = m.G1
	Fn1639(m, f6+11287, n, f6+787)
	a = m.M
	cf = h
	cg = i
	ch = 0
	ci = j
	cj = k
	ck = l
	cl = o
	cm = p
	cn = q
	goto ac
D:
	Fn1613(m, cd)
	a = m.M
	Fn1613(m, ce)
	a = m.M
	i7 = m.G4
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn1791(m, P, i8)
	a = m.M
	if i9 == 0 {
		goto ba
	}
	bl = *(*int32)(unsafe.Add(a, uint32(P)+88))
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(P)+88)) = f2
	if bl == f2 {
		goto E
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f3 {
		goto E
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f4
	if f4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
E:
	ja = m.G5
	f5 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < f5 {
		goto bb
	}
	jb = m.G5
	*(*int32)(unsafe.Add(a, uint32(jb))) = f5 + 1
bb:
	Fn1793(m, P, B, N, A)
	a = m.M
	jc = m.G5
	aN = 0
	cf = aN
	cg = bi
	ch = jc
	ci = aN
	cj = bj
	ck = aN
	cl = aN
	cm = aN
	cn = bk
	goto ac
ad:
	bi = fY
	bj = a2
	cc = fZ
	cd = f0
	ce = f1
	bk = 0
	goto D
r:
	cb = 0
	fY = cb
	fZ = ca
	f0 = cb
	f1 = cb
	goto ad
aZ:
	hd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[40])))
	he = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if cX == 0 {
		goto bc
	}
	hf = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, r, cW)
	a = m.M
	t = hf
bd:
	cY = 397
	if t == 0 {
		ca = cY
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hh = m.G36
	hi = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[41])))
	if cZ != hh {
		goto be
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bD&1 == 0 {
		goto bf
	}
	hj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = hj
d:
	if d != 0 {
		goto bg
	}
	c5 = 0
	fY = c5
	fZ = cY
	f0 = t
	f1 = c5
	goto ad
aX:
	g7 = m.Env.PyObject_GetAttr(m, r, cJ)
	a = m.M
	an = g7
	goto aY
bc:
	hg = m.Env.PyObject_GetAttr(m, r, cW)
	a = m.M
	t = hg
	goto bd
bh:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if c1 != 0 {
		goto bi
	}
	c4 = c3
bj:
	hs = m.Env.PyLong_FromLong(m, c4+-1)
	a = m.M
	d = hs
	goto d
be:
	hp = m.G35
	if cZ != hp {
		goto bk
	}
	jo = *(*float64)(unsafe.Add(a, uint32(t)+8))
	hq = m.Env.PyFloat_FromDouble(m, base.F64_add(jo, float64(-1)))
	a = m.M
	d = hq
	goto d
bf:
	c1 = bD & 2
	c2 = int32(uint32(bD) >> 3)
	if c2 == 1 {
		goto bh
	}
	if c2 != 2 {
		goto bl
	}
	ji = int64(*(*uint32)(unsafe.Add(a, uint32(t)+16)))
	jj = int64(*(*uint32)(unsafe.Add(a, uint32(t)+12)))
	gE = ji<<30 | jj
	if c1 != 0 {
		goto bm
	}
	gF = gE
bn:
	hk = m.Env.PyLong_FromLongLong(m, gF+-1)
	a = m.M
	d = hk
	goto d
bl:
	hl = m.G36
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	ho = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, t, c0)
	a = m.M
	d = ho
	goto d
bm:
	gF = 0 - gE
	goto bn
bk:
	hr = m.Env.PyNumber_Subtract(m, t, c0)
	a = m.M
	d = hr
	goto d
bi:
	c4 = 0 - c3
	goto bj
bg:
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	ht = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[38])))
	hu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if c9 == 0 {
		goto bo
	}
	hv = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, r, c8)
	a = m.M
	u = hv
bp:
	da = 398
	if u != 0 {
		goto bq
	}
	bF = 0
	bG = a2
	bH = da
af:
	do = 0
	bi = bF
	bj = bG
	cc = bH
	cd = do
	ce = do
	bk = d
	goto D
bo:
	hw = m.Env.PyObject_GetAttr(m, r, c8)
	a = m.M
	u = hw
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if B == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if N == 0 {
		goto G
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto G
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ds
	if ds != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if A == 0 {
		goto H
	}
	dt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	dv = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[42])))
	bI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[43])))
	hS = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bI, hS)
	a = m.M
	if ay == 0 {
		goto bs
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		C = ay
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw + 1
	C = ay
ag:
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hW = m.G36
	hX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[41])))
	if dz != hW {
		goto bt
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bJ&1 == 0 {
		goto bu
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dA {
		O = ao
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dA + 1
	O = ao
ah:
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	h8 = m.G43
	if h7 != h8 {
		goto bv
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dG + 1
bw:
	dH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dH {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dH + 1
bx:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto ai
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	h9 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[44])))
	if dK == 0 {
		goto by
	}
	dM = 2
	S = dK
	dN = b + 80
	az = R
	aA = a4
bz:
	dO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dO {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dO + 1
bA:
	c = m.Env.PyObject_Vectorcall(m, aA, dN, dM, S)
	a = m.M
	if az == 0 {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
I:
	dR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	dT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	dV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dV {
		goto al
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dW
	if dW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
al:
	if c == 0 {
		goto J
	}
	aq = 0
	dX = Fn1772(m, e, d)
	a = m.M
	if aq <= dX {
		goto bB
	}
	b9 = 405
am:
	fV = 0
	h = c
	i = e
	j = fV
	k = f
	l = aq
	n = b9
	o = g
	p = fV
	q = d
	goto a
bq:
	db = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hx = m.G36
	hy = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[41])))
	if db != hx {
		goto bC
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bE&1 == 0 {
		goto bD
	}
	hz = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = hz
e:
	if e != 0 {
		goto bE
	}
	dh = 0
	bi = dh
	bj = a2
	cc = da
	cd = dh
	ce = u
	bk = d
	goto D
bF:
	df = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dd != 0 {
		goto bG
	}
	dg = df
bH:
	hI = m.Env.PyLong_FromLong(m, dg+-1)
	a = m.M
	e = hI
	goto e
bC:
	hF = m.G35
	if db != hF {
		goto bI
	}
	jp = *(*float64)(unsafe.Add(a, uint32(u)+8))
	hG = m.Env.PyFloat_FromDouble(m, base.F64_add(jp, float64(-1)))
	a = m.M
	e = hG
	goto e
bD:
	dd = bE & 2
	de = int32(uint32(bE) >> 3)
	if de == 1 {
		goto bF
	}
	if de != 2 {
		goto bJ
	}
	jk = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	jl = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	gG = jk<<30 | jl
	if dd != 0 {
		goto bK
	}
	gH = gG
bL:
	hA = m.Env.PyLong_FromLongLong(m, gH+-1)
	a = m.M
	e = hA
	goto e
bJ:
	hB = m.G36
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+48))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hE = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, u, dc)
	a = m.M
	e = hE
	goto e
bK:
	gH = 0 - gG
	goto bL
bI:
	hH = m.Env.PyNumber_Subtract(m, u, dc)
	a = m.M
	e = hH
	goto e
bG:
	dg = 0 - df
	goto bH
bE:
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		goto an
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	hJ = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[45])))
	hK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dl == 0 {
		goto bM
	}
	hL = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, r, dk)
	a = m.M
	f = hL
bN:
	if f != 0 {
		goto bO
	}
	bF = e
	bG = 0
	bH = 399
	goto af
bM:
	hM = m.Env.PyObject_GetAttr(m, r, dk)
	a = m.M
	f = hM
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	hN = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[39])))
	hO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if dn == 0 {
		goto bP
	}
	hP = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, r, dm)
	a = m.M
	g = hP
bQ:
	if g != 0 {
		goto br
	}
	bF = e
	bG = f
	bH = 400
	goto af
bP:
	hQ = m.Env.PyObject_GetAttr(m, r, dm)
	a = m.M
	g = hQ
	goto bQ
f:
	fX = 0
	h = aK
	i = e
	j = fX
	k = f
	l = fX
	n = aL
	o = g
	p = aM
	q = d
	goto a
J:
	fW = 0
	aK = fW
	aL = 404
	aM = fW
	goto f
bs:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto bR
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dx, hU)
	a = m.M
	if hV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dy = Fn1646(m, bI)
	a = m.M
	if dy == 0 {
		goto J
	}
	C = dy
	goto ag
ao:
	b9 = 409
	goto am
l:
	fP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fP {
		goto ap
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fQ
	if fQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ap:
	if Z == 0 {
		goto K
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fR {
		goto K
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fS
	if fS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	aJ = 0
	if aa == aJ {
		h = Y
		i = e
		j = aJ
		k = f
		l = ab
		n = ac
		o = g
		p = ad
		q = d
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fT {
		h = Y
		i = e
		j = aJ
		k = f
		l = ab
		n = ac
		o = g
		p = ad
		q = d
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fU
	if fU != 0 {
		h = Y
		i = e
		j = aJ
		k = f
		l = ab
		n = ac
		o = g
		p = ad
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	h = Y
	i = e
	j = aJ
	k = f
	l = ab
	n = ac
	o = g
	p = ad
	q = d
	goto a
m:
	b8 = 0
	Y = be
	Z = b8
	ax = bf
	aa = b8
	ab = b8
	ac = bg
	ad = bh
	goto l
g:
	if ap != 0 {
		O = ap
		goto ah
	}
	dF = 0
	be = dF
	bf = C
	bg = 404
	bh = dF
	goto m
bS:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dB != 0 {
		goto bT
	}
	dE = dD
bU:
	h6 = m.Env.PyLong_FromLong(m, dE+1)
	a = m.M
	ap = h6
	goto g
bt:
	h3 = m.G35
	if dz != h3 {
		goto bV
	}
	jq = *(*float64)(unsafe.Add(a, uint32(e)+8))
	h4 = m.Env.PyFloat_FromDouble(m, base.F64_add(jq, float64(1)))
	a = m.M
	ap = h4
	goto g
bu:
	dB = bJ & 2
	dC = int32(uint32(bJ) >> 3)
	if dC == 1 {
		goto bS
	}
	if dC != 2 {
		goto bW
	}
	jm = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	gI = jm<<30 | jn
	if dB != 0 {
		goto bX
	}
	gJ = gI
bY:
	hY = m.Env.PyLong_FromLongLong(m, gJ+1)
	a = m.M
	ap = hY
	goto g
bW:
	hZ = m.G36
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+48))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.T0[h1].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	ap = h2
	goto g
bX:
	gJ = 0 - gI
	goto bY
bV:
	h5 = m.Env.PyNumber_Add(m, e, ao)
	a = m.M
	ap = h5
	goto g
bT:
	dE = 0 - dD
	goto bU
b:
	h = W
	i = e
	j = aI
	k = f
	l = K
	n = X
	o = g
	p = s
	q = d
	goto a
bZ:
	if 1073741823 < bc {
		W = c
		X = bb
		goto b
	}
	fO = bc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fO
	if fO != 0 {
		W = c
		X = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	W = c
	X = bb
	goto b
n:
	fM = *(*int32)(unsafe.Add(a, uint32(au)))
	if fM <= 1073741823 {
		goto b0
	}
	h = c
	i = e
	j = 0
	k = f
	l = aq
	n = av
	o = g
	p = aw
	q = d
	goto a
aq:
	if ev == 0 {
		goto b1
	}
	ew = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[42])))
	bR = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[46])))
	ix = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, iw, bR, ix)
	a = m.M
	if aC == 0 {
		goto b2
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		v = aC
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex + 1
	v = aC
ar:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+52))
	eC = *(*int32)(unsafe.Add(a, uint32(eA)+56))
	if eC == 0 {
		goto as
	}
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	if eD == 0 {
		goto as
	}
	iB = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	w = iB
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	a6 = 409
	if w != 0 {
		goto b3
	}
	be = c
	bf = v
	bg = a6
	bh = 0
	goto m
au:
	Y = eq
	Z = O
	ax = er
	aa = 0
	ab = es
	ac = et
	ad = eu
	goto l
b4:
	bQ = 0
	eq = bQ
	er = C
	es = bQ
	et = 404
	eu = bQ
	goto au
av:
	ir = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	is = m.G1
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, is+67404, b)
	a = m.M
	au = J
	av = 406
	aw = 0
	goto n
by:
	en = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	ep = 0
	eq = 0
	er = a4
	es = ep
	et = 404
	eu = ep
	goto au
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cz
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	ia = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[44])))
	if dL == bK {
		goto b4
	}
	dM = -2147483647
	S = dL
	dN = cA
	az = bK
	aA = C
	goto bz
bB:
	if dX == 0 {
		goto b5
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+52))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if d0 == 0 {
		goto ax
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if d1 == 0 {
		goto ax
	}
	ib = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = ib
ay:
	d2 = 406
	if z == 0 {
		b9 = d2
		goto am
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
b6:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	J = m.Env.PyObject_VectorcallMethod(m, ih, b+80, int32(-2147483647), bL)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto L
	}
	bM = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		d6 = bM
		goto b7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d5 {
		goto L
	}
	d6 = d5
b7:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if J == 0 {
		aK = c
		aL = d2
		aM = bL
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if bN == 0 {
		goto av
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if ii == 0 {
		goto av
	}
	bO = 0
	d9 = 406
	ij = m.G5
	aB = m.Env.PySlice_New(m, f, g, ij)
	a = m.M
	if aB == bO {
		au = J
		av = d9
		aw = bO
		goto n
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	F = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, J, aB)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ea {
		goto az
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eb
	if eb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	if F == 0 {
		au = J
		av = d9
		aw = bO
		goto n
	}
	ec = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ec {
		goto aA
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ed
	if ed != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	ee = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ee + 1
b8:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	ef = m.Env.PyObject_VectorcallMethod(m, im, b+80, int32(-2147483647), a5)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eg {
		goto M
	}
	bP = eg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		ei = bP
		goto b9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto M
	}
	ei = eh
b9:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ej
	if ej != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if ef == 0 {
		goto ca
	}
	ek = 0
	aP = c
	aQ = e
	aR = ef
	aS = ek
	aT = f
	aU = ek
	aV = g
	aW = a5
	aX = d
	goto C
b5:
	in = m.G31
	if L == in {
		goto aB
	}
	io = m.G30
	if L == io {
		goto aB
	}
	ip = m.G5
	if L != ip {
		goto cb
	}
aB:
	iq = m.G31
	ev = base.B2i32(L == iq)
	goto aq
ax:
	if dZ == 0 {
		goto cc
	}
	ic = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	if ic != 0 {
		id = Fn1815(m, c, d)
		a = m.M
		z = id
		goto ay
	}
cc:
	ie = Fn1816(m, c, d)
	a = m.M
	z = ie
	goto ay
ca:
	aK = c
	aL = 406
	aM = a5
	goto f
cb:
	el = 0
	em = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if el <= em {
		ev = em
		goto aq
	}
	aK = c
	aL = 408
	aM = el
	goto f
N:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+52))
	e6 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	if e6 == 0 {
		goto aC
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	if e7 == 0 {
		goto aC
	}
	iO = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	x = iO
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	e8 = 413
	if x != 0 {
		goto cd
	}
	h = c
	i = e
	j = 0
	k = f
	l = aq
	n = e8
	o = g
	p = s
	q = d
	goto a
b1:
	iL = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[49])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e3 {
		s = bY
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e3 + 1
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[49])))
	s = iN
	goto N
b2:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ce
	}
	iy = m.G11
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, ey, iz)
	a = m.M
	if iA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ez = Fn1646(m, bR)
	a = m.M
	if ez == 0 {
		goto ao
	}
	v = ez
	goto ar
as:
	if eB == 0 {
		goto cf
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	if iC != 0 {
		iD = Fn1815(m, c, d)
		a = m.M
		w = iD
		goto at
	}
cf:
	iE = Fn1816(m, c, d)
	a = m.M
	w = iE
	goto at
b3:
	eE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eE {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eE + 1
cg:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	ar = m.Env.PyObject_VectorcallMethod(m, iG, b+80, int32(-2147483647), bS)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto O
	}
	bT = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		eH = bT
		goto ch
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto O
	}
	eH = eG
ch:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	if ar == eJ {
		be = c
		bf = v
		bg = a6
		bh = bS
		goto m
	}
	eK = 0
	D = Fn1817(m, ar, eK, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	if D == 0 {
		eL = 0
		Y = c
		Z = eL
		ax = v
		aa = ar
		ab = eL
		ac = a6
		ad = eK
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eO + 1
ci:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	aD = m.Env.PyObject_VectorcallMethod(m, iI, b+80, int32(-2147483647), bU)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto P
	}
	bV = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		eR = bV
		goto cj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto P
	}
	eR = eQ
cj:
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eS
	if eS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eT
	if aD == eT {
		be = c
		bf = v
		bg = a6
		bh = bU
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iK = m.G43
	if iJ == iK {
		goto ck
	}
	T = v
	a7 = cA
	aG = 0
	a8 = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	eY = Fn1637(m, T, a7, a8, 0)
	a = m.M
	Fn1613(m, aG)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	if eY != 0 {
		s = eY
		goto N
	}
	aK = c
	aL = 409
	aM = 0
	goto f
ck:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eU {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eU + 1
cl:
	eV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eV {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eV + 1
cm:
	bW = 2
	bX = b + 80
	eW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eW {
		T = aE
		a7 = bX
		aG = aF
		a8 = bW
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eX
	if eX != 0 {
		T = aE
		a7 = bX
		aG = aF
		a8 = bW
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	T = aE
	a7 = bX
	aG = aF
	a8 = bW
	goto Q
aC:
	if e5 == 0 {
		goto cn
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	if iP != 0 {
		iQ = Fn1815(m, c, d)
		a = m.M
		x = iQ
		goto aD
	}
cn:
	iR = Fn1816(m, c, d)
	a = m.M
	x = iR
	goto aD
cd:
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e9 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e9 + 1
co:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	as = m.Env.PyObject_VectorcallMethod(m, iT, b+80, int32(-2147483647), bZ)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fa {
		goto R
	}
	b0 = fa + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		fc = b0
		goto cp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto R
	}
	fc = fb
cp:
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fd
	if fd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if as == 0 {
		h = c
		i = e
		j = bZ
		k = f
		l = 0
		n = e8
		o = g
		p = s
		q = d
		goto a
	}
	E = Fn1817(m, as, b+120, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	if E == 0 {
		au = as
		av = 413
		aw = s
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fe {
		goto aH
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ff
	if ff != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aH:
	fg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fg {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fg + 1
cq:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	U = m.Env.PyObject_VectorcallMethod(m, iV, b+80, int32(-2147483647), b1)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fh {
		goto S
	}
	b2 = fh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		fj = b2
		goto cr
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fi {
		goto S
	}
	fj = fi
cr:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fk
	if fk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	a9 = 413
	if U == 0 {
		h = c
		i = e
		j = 0
		k = f
		l = b1
		n = a9
		o = g
		p = s
		q = d
		goto a
	}
	aH = 0
	K = Fn1773(m, s, U, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if K == aH {
		goto cs
	}
	if 1073741823 < ba {
		goto aI
	}
	fl = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fl
	if fl != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	fm = 414
	G = Fn1818(m, c, e)
	a = m.M
	if G == b3 {
		h = c
		i = e
		j = b3
		k = f
		l = K
		n = fm
		o = g
		p = s
		q = d
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fn + 1
ct:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	at = m.Env.PyObject_VectorcallMethod(m, iX, b+80, int32(-2147483647), b4)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fo {
		goto T
	}
	b5 = fo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		fq = b5
		goto cu
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fp {
		goto T
	}
	fq = fp
cu:
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fr
	if fr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	if at == 0 {
		h = c
		i = e
		j = b4
		k = f
		l = K
		n = fm
		o = g
		p = s
		q = d
		goto a
	}
	fs = 0
	H = Fn1817(m, at, fs, b+116)
	a = m.M
	if H != 0 {
		goto cv
	}
	Y = c
	Z = 0
	ax = at
	aa = fs
	ab = K
	ac = 414
	ad = s
	goto l
cs:
	if ba <= 1073741823 {
		goto cw
	}
	h = c
	i = e
	j = aH
	k = f
	l = 0
	n = a9
	o = g
	p = s
	q = d
	goto a
cv:
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto aJ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	fv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fv {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fv + 1
cx:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aI = m.Env.PyObject_VectorcallMethod(m, iZ, b+80, int32(-2147483647), b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	fw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fw {
		goto U
	}
	b7 = fw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b7
	if b7 != 0 {
		fy = b7
		goto cy
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fx {
		goto U
	}
	fy = fx
cy:
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fz
	if fz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
U:
	if aI == 0 {
		h = c
		i = e
		j = b6
		k = f
		l = K
		n = 414
		o = g
		p = s
		q = d
		goto a
	}
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[41])))
	fA = 0
	V = Fn1797(m, d, i1, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	bb = 415
	if V == fA {
		W = c
		X = bb
		goto b
	}
	y = Fn1817(m, c, b+112, b+124)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if y == 0 {
		goto bZ
	}
	if 1073741823 < bc {
		goto aK
	}
	fB = bc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fC {
		goto aL
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fD
	if fD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	fE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fE + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	fF = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	bd = m.Env.PyObject_VectorcallMethod(m, i3, b+80, int32(-2147483645), int32(0))
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if bd == 0 {
		W = y
		X = 417
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aN:
	i4 = Fn1819(m, y, aI)
	a = m.M
	if i4 == -1 {
		W = y
		X = 418
		goto b
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[49])))
	fK = m.Env.PyUnicode_Join(m, i6, y)
	a = m.M
	if fK != 0 {
		aP = y
		aQ = e
		aR = fK
		aS = aI
		aT = f
		aU = K
		aV = g
		aW = s
		aX = d
		goto C
	}
	W = y
	X = 419
	goto b
cw:
	fL = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fL
	if fL != 0 {
		h = c
		i = e
		j = aH
		k = f
		l = 0
		n = a9
		o = g
		p = s
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	h = c
	i = e
	j = aH
	k = f
	l = 0
	n = a9
	o = g
	p = s
	q = d
	goto a
b0:
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fN
	if fN != 0 {
		h = c
		i = e
		j = 0
		k = f
		l = aq
		n = av
		o = g
		p = aw
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	h = c
	i = e
	j = 0
	k = f
	l = aq
	n = av
	o = g
	p = aw
	q = d
	goto a
ba:
	Fn1793(m, P, B, N, A)
	a = m.M
	aO = 0
	h = aO
	i = bi
	j = aO
	k = bj
	l = aO
	n = cc
	o = aO
	p = aO
	q = bk
	goto a
}
func Fn5620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, fX, b, c, fY, fZ, bm, bY, f0, f1, f2, f3, f4, bZ, f5, f6 int32
	var f7, al, f8, f9, am, ga, gb, gc, gd, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, ge, aO, gf, gg, gh, gi, L, aP, N, b8, b9, gj, aQ, gk, gl int32
	var gm, gn, O, aR, P, ca, cb, gp, gq, aS, gr, gs, gt, gu, Q, aT int32
	var R, cc, cd, gv, gw, aU, gx, gy, gz, gA, S, aV, T, ce, cf, gB int32
	var gC, an, gD, aW, gE, gF, gG, gH, U, aX, V, cg, ch, ci, gI, bn int32
	var gJ, ao, cj, ck, gK, gL, gM, cl, bo, gN, W, gO, gP, gQ, gR, X int32
	var cm, aY, cn, co, cp, gS, cq, gT, cr, gU, gV, x, bp, bq, cs, gW int32
	var br, gX, ap, ct, cu, gY, gZ, g0, bs, cv, y, g1, cw, g2, cx, g3 int32
	var g4, z, cy, cz, bt, cA, cB, cC, cD, cE, g5, cF, bu, g6, cG, g7 int32
	var g8, A, cH, g9, bv, ha, aq, cI, cJ, hb, hc, hd, cK, bw, cL, B int32
	var he, cM, hf, cN, hg, hh, C, cO, cP, cQ, aZ, cR, cS, cT, cU, cV int32
	var cW, cX, hi, hj, ar, hk, hl, hm, bx, Y, cY, hn, ho, hp, cZ, as int32
	var c0, c1, c2, c3, at, hq, hr, au, c4, c5, av, hs, ht, Z, c6, c7 int32
	var a0, aa, c8, c9, aw, a1, da, D, hu, db, hv, dc, hw, hx, q, dd int32
	var de, hy, hz, by, bz, df, dg, dh, di, ax, ab, dj, dk, hA, dl, hB int32
	var dm, dn, do, dp, dq, bA, dr, ds, dt, du, hC, bB, hD, ay, dv, dw int32
	var hE, hF, hG, dx, r, hH, dy, hI, dz, hJ, hK, p, v, dA, dB, dC int32
	var hL, bC, hM, az, dD, dE, hN, hO, hP, dF, s, hQ, dG, hR, dH, hS int32
	var hT, t, dI, dJ, dK, hU, bD, hV, aA, dL, dM, hW, hX, hY, dN, u int32
	var hZ, dO, h0, dP, h1, h2, E, dQ, dR, h3, h4, a2, bE, dS, dT, dU int32
	var dV, ac, aB, dW, dX, h5, h6, dY, bF, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, bG, bH, d8, d9, h7, bI, F, h8, ea, bJ, eb, bK, ec, h9 int32
	var ad, ae, af, G, ed, ia, ib, ic, aC, ee, ef, eg, eh, H, ei, id int32
	var ie, ig, ih, ag, ej, ek, el, em, en, eo, ep, bL, eq, er, aD, aE int32
	var aF, es, et, eu, ev, ew, ex, a3, ey, ez, a4, I, a5, J, a6, eA int32
	var eB, eC, ah, eD, eE, ii, ij, a7, eF, eG, eH, eI, eJ, ai, a8, a9 int32
	var ik, il, ba, eK, eL, eM, eN, eO, eP, bM, aG, eQ, bb, eR, eS, eT int32
	var eU, aH, eV, eW, K, eX, im, in, io, ip, iq, ir, is, w, eY, it int32
	var iu, aj, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, bc, e9, fa, fb int32
	var g, fc, iv, iw, fd, fe, aI, ff, ix, fg, bN, fh, fi, aJ, iy, iz int32
	var iA, iB, bO, fj, fk, fl, iC, iD, iE, aK, fm, bP, fn, bQ, fo, fp int32
	var aL, aM, fq, fr, l, bd, fs, ft, bR, iF, bS, be, bT, fu, fv, fw int32
	var bU, iG, fx, fy, iH, iI, iJ, fz, iK, iL, fA, fB, bf, bg, fC, aN int32
	var bV, fD, iM, fE, bW, fF, iN, fG, bX, bh, fH, fI, fJ, h, j, n int32
	var o, d, e, f, bi, fK, fL, fM, fN, i, k, bj, fO, fP, fQ, fR int32
	var bk, fS, fT, iO, fU, bl, iP, fV, fW int32
	_, _, _, _ = il, iB, iE, iJ
	ak = 0
	fX = m.G0
	b = fX - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fY {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	default:
		fV = b
		fW = ak
	}
aN:
	m.G0 = fV + 96
	return fW
i:
	iP = *(*int32)(unsafe.Add(a, uint32(bl)+92))
	fV = bl
	fW = iP
	goto aN
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5467(m, l0)
	a = m.M
	bl = b
	goto i
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto k
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fO {
		goto k
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fP
	if fP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fQ {
		goto l
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fR
	if fR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bk == 0 {
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fS {
		goto m
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fT
	if fT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
m:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if iO == 0 {
		goto j
	}
	fU = m.G1
	Fn5612(m)
	a = m.M
	Fn5456(m, fU+41835, k, fU+939)
	a = m.M
	goto j
a:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	if d == 0 {
		i = e
		k = f
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fM {
		i = e
		k = f
		goto c
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fN
	if fN != 0 {
		i = e
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	k = f
	goto c
d:
	d = 0
	e = n
	f = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	i = h
	k = j
	goto c
D:
	d = 0
	e = fJ
	f = 249
	goto a
E:
	fJ = 0
	goto D
F:
	fI = 0
	d = fI
	e = fI
	f = 250
	goto a
f:
	fH = 0
	d = fH
	e = fH
	f = bh
	goto a
o:
	d = 0
	e = bX
	f = 267
	goto a
p:
	fc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iv = m.G21
	if fc == iv {
		goto aO
	}
	iw = m.G20
	if fc != iw {
		goto aP
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fd != 2 {
		aJ = fd
		goto G
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ff {
		fg = fe
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ff + 1
	ix = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fg = ix
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(bN)))
	if fh <= 1073741823 {
		bQ = bN
		fo = aI
		fp = fh
		goto H
	}
	aL = bN
	aM = aI
I:
	fq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fq {
		bf = aL
		bg = aM
		goto q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fr
	if fr != 0 {
		bf = aL
		bg = aM
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = aL
	bg = aM
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fC
	aN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	if aN != 0 {
		goto aR
	}
	d = 0
	e = fC
	f = 271
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	im = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = im
	in = *(*int32)(unsafe.Add(a, uint32(c)+16))
	io = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ip
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	ir = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ir
	is = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w == 0 {
		e4 = K
		goto aT
	}
	eY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eY + 1
aU:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[53])))
	aj = m.Env.PyObject_VectorcallMethod(m, iu, b+48, int32(-2147483643), w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	e1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e3
	if aj != 0 {
		goto aV
	}
	e4 = e3
aT:
	d = 0
	e = e4
	f = 267
	goto a
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a6 == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eA {
		goto r
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eB
	if eB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	eC = m.G1
	Fn5456(m, eC+41792, a4, eC+939)
	a = m.M
	Fn5593(m, l1, b+88, b+84, b+80)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD + 1
aW:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	a7 = m.Env.PyObject_VectorcallMethod(m, ij, b+48, int32(-2147483647), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto L
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	if a7 != 0 {
		goto aX
	}
	aG = 255
aY:
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = a5
	if bb == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	aH = 0
	if J == aH {
		n = aH
		o = aG
		goto d
	}
	eV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eV {
		n = aH
		o = aG
		goto d
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eW
	if eW != 0 {
		n = aH
		o = aG
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = 0
	e = aH
	f = aG
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto u
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ez
	if ez != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bl = b
	goto i
M:
	if aD == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
v:
	if aE == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	if aF == 0 {
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b6 == 0 {
		goto a0
	}
	ge = m.G5
	if b7 != ge {
		goto O
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gg
	gh = m.G25
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	L = Fn5445(m, gi, b+52, -2147483647, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	aP = 232
	if L == aO {
		i = aO
		k = aP
		goto c
	}
	N = 0
	Fn5446(m, L, N, N, N)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		h = N
		j = aP
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		h = N
		j = aP
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	j = aP
	goto b
aM:
	if l2 != 0 {
		goto a1
	}
	bX = 0
	goto o
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	if l2 != 0 {
		aD = b3
		aE = b2
		aF = b4
		goto M
	}
	a4 = 253
	I = b3
	a5 = b2
	J = b4
	goto g
aK:
	fZ = m.G5
	if l2 == fZ {
		goto a2
	}
	bm = 0
	bY = 223
	if l2 == bm {
		n = bm
		o = bY
		goto d
	}
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+64609)
	a = m.M
	n = bm
	o = bY
	goto d
a2:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[56])))
	if f4 == 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f5 = m.G5
	if bZ == f5 {
		goto P
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+87)))
	if f7&16 == 0 {
		al = 0
		f8 = m.G23
		f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
		Fn5446(m, f9, al, al, al)
		a = m.M
		d = al
		e = al
		f = 229
		goto a
	}
P:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ga = m.G31
	if am == ga {
		goto Q
	}
	gb = m.G30
	if am == gb {
		goto Q
	}
	gc = m.G5
	if am != gc {
		goto a3
	}
Q:
	gd = m.G31
	b6 = base.B2i32(am == gd)
	goto N
a3:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if b0 <= b1 {
		b6 = b1
		goto N
	}
	d = 0
	e = b0
	f = 230
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < b5 {
		g = l2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b5 + 1
	g = l2
	goto p
O:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if gB == gC {
		goto a4
	}
	gD = m.G5
	if an == gD {
		goto a5
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	gG = m.G25
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	U = Fn5445(m, gH, b+52, -2147483647, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	aX = 246
	if U == aW {
		i = aW
		k = aX
		goto c
	}
	V = 0
	Fn5446(m, U, V, V, V)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		h = V
		j = aX
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		h = V
		j = aX
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	h = V
	j = aX
	goto b
a0:
	gj = m.G5
	if b7 == gj {
		goto a6
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	gm = m.G25
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	O = Fn5445(m, gn, b+52, -2147483647, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	aR = 236
	if O == aQ {
		i = aQ
		k = aR
		goto c
	}
	P = 0
	Fn5446(m, O, P, P, P)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		h = P
		j = aR
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		h = P
		j = aR
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = P
	j = aR
	goto b
a6:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gq = m.G5
	if gp == gq {
		goto a7
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gs
	gt = m.G25
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	Q = Fn5445(m, gu, b+52, -2147483647, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	aT = 238
	if Q == aS {
		i = aS
		k = aT
		goto c
	}
	R = 0
	Fn5446(m, Q, R, R, R)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		h = R
		j = aT
		goto b
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		h = R
		j = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = R
	j = aT
	goto b
a7:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gw = m.G5
	if gv == gw {
		goto O
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gy
	gz = m.G25
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	S = Fn5445(m, gA, b+52, -2147483647, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	aV = 241
	if S == aU {
		i = aU
		k = aV
		goto c
	}
	T = 0
	Fn5446(m, S, T, T, T)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		h = T
		j = aV
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		h = T
		j = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = T
	j = aV
	goto b
R:
	hu = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[61])))
	hv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dc == 0 {
		goto a8
	}
	hw = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, D, db)
	a = m.M
	q = hw
a9:
	if q == 0 {
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		goto S
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hz = m.G43
	if hy == hz {
		goto ba
	}
	ax = q
	ab = 0
	dj = b + 52
	dk = -2147483647
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	hA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hA
	dl = 0
	hB = Fn5445(m, ax, dj, dk, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hB
	if ab == dl {
		goto x
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		goto x
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dn
	if dn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	do = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < do {
		goto T
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dp
	if dp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dq != 0 {
		goto bc
	}
	i = 0
	k = 249
	goto c
a4:
	gN = m.G5
	if an != gN {
		goto bd
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	gQ = m.G25
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	X = Fn5445(m, gR, b+52, -2147483647, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Fn5428(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	cm = 260
	if X == W {
		n = W
		o = cm
		goto d
	}
	aY = 0
	Fn5446(m, X, aY, aY, aY)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	d = cp
	e = aY
	f = cm
	goto a
a5:
	ci = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[63])))
	bn = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[64])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bn, gJ)
	a = m.M
	if ao == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cj + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	D = ao
	goto R
be:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto V
	}
	gK = m.G11
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, ck, gL)
	a = m.M
	if gM != 0 {
		goto bg
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	fJ = cl
	goto D
V:
	bo = Fn5459(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if bo != 0 {
		D = bo
		goto R
	}
	goto E
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
bd:
	gS = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[65])))
	gT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cr == 0 {
		goto bh
	}
	gU = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, an, cq)
	a = m.M
	x = gU
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	bp = 0
	bq = 261
	if x == bp {
		n = bp
		o = bq
		goto d
	}
	cs = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[63])))
	br = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[66])))
	gX = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gW, br, gX)
	a = m.M
	if ap == 0 {
		goto bj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ct {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ct + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	y = ap
bl:
	g1 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[67])))
	g2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if cx == 0 {
		goto bm
	}
	g3 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, y, cw)
	a = m.M
	z = g3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z != 0 {
		goto bo
	}
	i = 0
	k = 261
	goto c
bh:
	gV = m.Env.PyObject_GetAttr(m, an, cq)
	a = m.M
	x = gV
	goto bi
W:
	d = 0
	e = da
	f = 264
	goto a
X:
	da = 0
	goto W
h:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	d = 0
	e = aw
	f = a1
	goto a
bj:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto Y
	}
	gY = m.G11
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, cu, gZ)
	a = m.M
	if g0 != 0 {
		goto bp
	}
	aw = 0
	a1 = bq
	goto h
Y:
	bs = Fn5459(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	cv = 0
	if bs == cv {
		d = cv
		e = bp
		f = bq
		goto a
	}
	y = bs
	goto bl
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bm:
	g4 = m.Env.PyObject_GetAttr(m, y, cw)
	a = m.M
	z = g4
	goto bn
bo:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	cA = Fn5621(m, x, z)
	a = m.M
	if !(bt <= cA) {
		d = 0
		e = bt
		f = 261
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cD {
		goto ab
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cE
	if cE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	if cA != 0 {
		goto ac
	}
	g5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[68])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cG == 0 {
		goto bq
	}
	g7 = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, bu, cF)
	a = m.M
	A = g7
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	if A != 0 {
		goto bs
	}
	i = 0
	k = 262
	goto c
ad:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[69])))
	au = m.Env.PyUnicode_Concat(m, hr, at)
	a = m.M
	if au == 0 {
		goto X
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	hs = m.G25
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	Z = Fn5445(m, ht, b+52, -2147483647, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	c6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	a0 = 263
	if Z == 0 {
		n = av
		o = a0
		goto d
	}
	aa = 0
	Fn5446(m, Z, aa, aa, aa)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c8 {
		aw = aa
		a1 = a0
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c9
	if c9 != 0 {
		aw = aa
		a1 = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aw = aa
	a1 = a0
	goto h
bt:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cY + 1
bu:
	hn = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	cZ = 0
	as = m.Env.PyObject_VectorcallMethod(m, hp, b+48, int32(-2147483646), cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto ag
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if as != 0 {
		goto bv
	}
	d = 0
	e = cZ
	f = 265
	goto a
ac:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = m.Env.PyObject_Repr(m, hj)
	a = m.M
	if ar != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	da = cX
	goto W
bq:
	g8 = m.Env.PyObject_GetAttr(m, bu, cF)
	a = m.M
	A = g8
	goto br
bs:
	cH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[63])))
	bv = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[66])))
	ha = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bv, ha)
	a = m.M
	if aq == 0 {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	B = aq
bz:
	he = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[71])))
	hf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if cN == 0 {
		goto bA
	}
	hg = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, B, cM)
	a = m.M
	C = hg
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	cO = 262
	if C == 0 {
		bh = cO
		goto f
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	cR = Fn5621(m, A, C)
	a = m.M
	if cR < aZ {
		d = aZ
		e = aZ
		f = cO
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	if cR == cW {
		goto bt
	}
	goto ac
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto ak
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cJ, hc)
	a = m.M
	if hd != 0 {
		goto bC
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cK
	cL = cK
bD:
	d = 0
	e = cL
	f = 262
	goto a
ak:
	bw = Fn5459(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	if bw != 0 {
		B = bw
		goto bz
	}
	cL = 0
	goto bD
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bA:
	hh = m.Env.PyObject_GetAttr(m, B, cM)
	a = m.M
	C = hh
	goto bB
bw:
	hk = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[72])))
	hl = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hm = m.G17
	if hl == hm {
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
		at = ar
		goto ad
	}
	bx = Fn5588(m, ar, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	if bx != 0 {
		at = bx
		goto ad
	}
	goto X
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto e
a8:
	hx = m.Env.PyObject_GetAttr(m, D, db)
	a = m.M
	q = hx
	goto a9
ba:
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < df {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = df + 1
bE:
	dg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dg {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dg + 1
bF:
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ax = by
	ab = bz
	dj = b + 48
	dk = 2
	goto bb
bc:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dr {
		goto an
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ds
	if ds != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dt
	du = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[63])))
	bB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[66])))
	hD = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bB, hD)
	a = m.M
	if ay == dt {
		goto bG
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		r = ay
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dv + 1
	r = ay
ao:
	hH = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[66])))
	hI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dz == 0 {
		goto bH
	}
	hJ = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, r, dy)
	a = m.M
	p = hJ
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	v = 250
	if p != 0 {
		goto bJ
	}
	d = r
	e = 0
	f = v
	goto a
bG:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bK
	}
	hE = m.G11
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, dw, hF)
	a = m.M
	if hG == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dx = Fn5459(m, bB)
	a = m.M
	if dx == 0 {
		goto F
	}
	r = dx
	goto ao
bH:
	hK = m.Env.PyObject_GetAttr(m, r, dy)
	a = m.M
	p = hK
	goto bI
bJ:
	dA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dA {
		goto ap
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ap:
	dC = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[63])))
	bC = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[66])))
	hM = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hL, bC, hM)
	a = m.M
	if az == 0 {
		goto bL
	}
	dD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dD {
		s = az
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dD + 1
	s = az
aq:
	hQ = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[67])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if dH == 0 {
		goto bM
	}
	hS = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, s, dG)
	a = m.M
	t = hS
bN:
	if t != 0 {
		goto bO
	}
	d = s
	e = 0
	f = v
	goto a
bL:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bP
	}
	hN = m.G11
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, dE, hO)
	a = m.M
	if hP == 0 {
		bh = v
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dF = Fn5459(m, bC)
	a = m.M
	if dF == 0 {
		bh = v
		goto f
	}
	s = dF
	goto aq
bM:
	hT = m.Env.PyObject_GetAttr(m, s, dG)
	a = m.M
	t = hT
	goto bN
bO:
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	dK = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[63])))
	bD = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[66])))
	hV = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hU, bD, hV)
	a = m.M
	if aA == 0 {
		goto bQ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		u = aA
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dL + 1
	u = aA
as:
	hZ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[71])))
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dP == 0 {
		goto bR
	}
	h1 = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, u, dO)
	a = m.M
	E = h1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if E == 0 {
		d = u
		e = t
		f = v
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	h3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h4 = m.G43
	if h3 == h4 {
		goto bT
	}
	ac = 0
	aB = p
	dW = b + 48 | 4
	dX = -2147483645
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h6
	dY = 0
	bF = Fn5445(m, aB, dW, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	if ac == dY {
		goto y
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto au
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	if bF == bG {
		d = bG
		e = d5
		f = v
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bF
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ax:
	h7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bI = h7
bV:
	F = *(*int32)(unsafe.Add(a, uint32(bI)))
	if F == 0 {
		goto bW
	}
	h8 = m.G5
	if F != h8 {
		goto bX
	}
bW:
	ea = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if ea != 0 {
		bI = ea
		goto bV
	}
	bJ = 0
	ad = bJ
	ae = bJ
	af = bJ
bY:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ed + 1
bZ:
	ia = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ia
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	aC = m.Env.PyObject_VectorcallMethod(m, ic, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	if aC != 0 {
		goto b0
	}
	a4 = 252
	I = ad
	a5 = ae
	J = af
	goto g
bQ:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b1
	}
	hW = m.G11
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dM, hX)
	a = m.M
	if hY == 0 {
		n = t
		o = v
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	dN = Fn5459(m, bD)
	a = m.M
	if dN == 0 {
		n = t
		o = v
		goto d
	}
	u = dN
	goto as
bR:
	h2 = m.Env.PyObject_GetAttr(m, u, dO)
	a = m.M
	E = h2
	goto bS
bT:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dT {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dT + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto az
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	ac = bE
	aB = a2
	dW = b + 48
	dX = 4
	goto bU
bX:
	eb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eb + 1
b4:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ec {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ec + 1
b5:
	h9 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	ad = bK
	ae = F
	af = h9
	goto bY
b0:
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	ei = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ei + 1
b6:
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ie
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	ag = m.Env.PyObject_VectorcallMethod(m, ih, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ej = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	em = 253
	if ag == el {
		a4 = em
		I = ad
		a5 = ae
		J = af
		goto g
	}
	en = Fn5611(m, l0, ag, b+92)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eo {
		goto aC
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep
	if ep != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if en == 1 {
		goto aZ
	}
	if en != 0 {
		a4 = em
		I = ad
		a5 = ae
		J = af
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eq {
		goto aD
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = er
	if er != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aD = ad
	aE = ae
	aF = af
	goto M
aX:
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto aE
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	eJ = m.Env.PyThreadState_Get(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 == 0 {
		goto aF
	}
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	if ik == ai {
		goto aF
	}
	il = m.Env.PyException_SetTraceback(m, a9, ai)
	a = m.M
aF:
	ba = *(*int32)(unsafe.Add(a, uint32(eJ)+88))
	*(*int32)(unsafe.Add(a, uint32(eJ)+88)) = a9
	if ba == 0 {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		goto A
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eN
	if eN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	aG = 256
	goto aY
aV:
	e5 = Fn5611(m, l0, aj, b+92)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e8
	if e5 == 1 {
		goto b7
	}
	if e5 != 0 {
		bX = e8
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = fb
	goto p
b7:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e9 {
		goto C
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fa
	if fa != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bl = b
	goto i
aP:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bd = 267
	if l == 0 {
		bh = bd
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fs {
		goto aH
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ft
	if ft != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	iF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(iF)+112))
	be = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	if be == bR {
		fu = bR
		goto b8
	}
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if bT != 0 {
		goto b9
	}
	fu = 1
b8:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aI
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aI:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	iG = Fn5614(m)
	a = m.M
	if iG != 0 {
		n = bU
		o = bd
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	fx = m.G1
	if be != 0 {
		goto ca
	}
	fy = 24710
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx + fy
	iH = m.G25
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, fx+49421, b+32)
	a = m.M
	d = 0
	e = bU
	f = bd
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fp + 1
	aL = bQ
	aM = fo
	goto I
cc:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fm + 1
cd:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741824 <= fn {
		aL = bP
		aM = aK
		goto I
	}
	bQ = bP
	fo = aK
	fp = fn
	goto H
G:
	if aJ < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iy = m.G1
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, iy+98363, b)
	a = m.M
	bX = 0
	goto o
aO:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fi == 2 {
		goto cc
	}
	aJ = fi
	goto G
ce:
	bO = 0
	fj = 267
	if aJ < bO {
		n = bO
		o = fj
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	fk = m.G1
	if aJ == 1 {
		goto cf
	}
	fl = 24710
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fk + fl
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, fk+49421, b+16)
	a = m.M
	d = 0
	e = bO
	f = fj
	goto a
cf:
	fl = 98896
	goto cg
b9:
	fz = 0
	iK = m.T0[bS].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	iL = Fn5617(m, iK)
	a = m.M
	if iL < fz {
		d = fz
		e = bT
		f = bd
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		goto aJ
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bf = bT
	bg = be
	goto q
ca:
	fy = 98896
	goto cb
aR:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fD {
		fE = bV
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fD + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fE = iM
ch:
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = fE
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fF {
		fG = bW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fF + 1
	iN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fG = iN
ci:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto j
}
func Fn6170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, f9, b, bQ, bR, ba, bb, bS, bc, bT, bd, bU, be, ga, gb, bV int32
	var aI, bW, aJ, gc, bf, gd, aK, bX, bg, bh, bY, bi, bZ, aL, b0, ad int32
	var ge, b1, b2, gf, gg, gh, z, f, b3, d, b4, gi, bj, gj, ae, b5 int32
	var b6, gk, gl, gm, b7, s, gn, b8, gp, b9, gq, gr, D, ca, cb, cc int32
	var cd, ce, cf, gs, bk, gt, af, cg, ch, gu, gv, gw, ci, t, gx, cj int32
	var gy, ck, gz, gA, E, cl, cm, cn, co, cp, cq, gB, cr, gC, cs, gD int32
	var gE, F, aM, ct, cu, cv, cw, cx, gF, bl, gG, ag, cy, cz, gH, gI int32
	var gJ, cA, u, gK, cB, gL, cC, gM, gN, G, cD, cE, cF, cG, cH, cI int32
	var gO, cJ, gP, cK, gQ, gR, H, cL, gS, gT, cM, cN, cO, cP, cQ, gU int32
	var bm, gV, ah, cR, cS, gW, gX, gY, cT, v, gZ, cU, g0, cV, g1, g2 int32
	var U, cW, cX, g3, g4, q, cY, cZ, c0, c1, g5, g6, g7, g8, c2, c3 int32
	var c4, c5, c6, g9, c7, ha, c8, hb, hc, I, aN, c9, da, db, dc, hd int32
	var V, dd, he, hf, de, A, df, dg, bn, dh, hg, hh, di, hi, hj, hk int32
	var hl, bo, hm, hn, ai, dj, dk, dl, dm, dn, bp, do, e, ho, dp, hp int32
	var dq, hq, hr, J, dr, ds, dt, du, dv, bq, hs, ht, aO, dw, dx, dy int32
	var dz, hu, dA, hv, dB, hw, hx, g, dC, hy, aP, hz, hA, hB, dD, hC int32
	var dE, dF, hD, hE, hF, hG, dG, dH, hH, dI, dJ, hI, dK, hJ, dL, hK int32
	var dM, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, br, hV, dN, dO, hW int32
	var dP, dQ, hX, hY, hZ, dR, h0, dS, dT, h1, h2, dU, h3, h4, h5, dV int32
	var dW, h6, dX, h7, dY, h8, dZ, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, r, bs, K, d0, d1, d2, d3, d4, d5, aj, o, c, ik, w, il int32
	var d6, im, bt, in, d7, x, io, ip, iq, ir, is, aQ, d8, d9, it, ak int32
	var bu, ea, bv, eb, ec, ed, ee, al, ef, eg, bw, bx, by, iu, iv, bz int32
	var eh, iw, ix, am, iy, iz, an, ei, ej, aR, ek, el, em, iA, bA, iB int32
	var ao, en, eo, iC, iD, iE, ep, y, iF, eq, iG, er, iH, iI, p, es int32
	var et, eu, ev, ew, ex, ey, iJ, ez, eA, aS, bB, eB, L, eC, eD, iK int32
	var iL, n, eE, eF, eG, eH, eI, eJ, iM, iN, iO, iP, eK, eL, eM, eN int32
	var l, eO, iQ, iR, eP, iS, eQ, eR, iT, iU, iV, iW, eS, eT, iX, iY int32
	var eU, iZ, eV, i0, eW, i1, i2, eX, i3, i4, eY, eZ, i5, e0, e1, i6 int32
	var i7, i8, e2, i9, e3, e4, ja, jb, e5, e6, jc, e7, jd, e8, je, e9 int32
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, N, bC, O, fa, fb, fc int32
	var fd, aT, bD, jp, fe, jq, ff, jr, js, bE, fg, fh, ap, aq, ar, as int32
	var at, au, av, aw, fi, fj, fk, aU, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var fl, fm, fn, fo, fp, fq, fr, aV, aW, aX, aY, aZ, a0, a1, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, W, X, Y, B, Z, aa, ab, fC int32
	var fD, ax, ay, az, aA, aB, aC, fE, fF, P, Q, R, S, T, fG, fH int32
	var fI, fJ, fK, fL, fM, h, i, j, k, fN, aD, aE, aF, C, fO, fP int32
	var fQ, fR, a2, fS, fT, a3, fU, fV, a4, fW, fX, fY, a5, jt, ju, jv int32
	var a6, fZ, f0, a7, f1, f2, a8, f3, f4, f5, aG, aH int32
	var jw, jx int64
	var jy, jz, f6, bN, jA, f7, bO, jB, ac, f8, bP, jC float64
	_, _, _, _, _, _, _ = ge, gh, hl, hT, ii, jn, jv
	a9 = 0
	f9 = m.G0
	b = f9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	bQ = m.G1
	jw = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jx
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == a9 {
		goto Q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto w
	}
	if ba == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto aX
	default:
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 48990
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 24710
	ge = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aZ
	}
	b1 = ad + 5792
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	if l2 < 2 {
		goto a1
	}
	b2 = 3
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ad+98279, b)
	a = m.M
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a7 == 0 {
		goto x
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f1 {
		goto x
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f2
	if f2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a8 == 0 {
		goto y
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f3 {
		goto y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f4
	if f4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
y:
	f5 = m.G1
	Fn6097(m, f5+48944, 130, f5+1329)
	a = m.M
	aG = 0
	aH = b
j:
	m.G0 = aH + 160
	return aG
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a6 == 0 {
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fZ {
		goto i
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f0
	if f0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5 + 48990
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5 + 24710
	jt = m.G10
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_Format(m, ju, a5+98279, b+96)
	a = m.M
	goto w
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+148))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
a3:
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b4 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[77])))
	bj = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[78])))
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bj, gj)
	a = m.M
	if ae == 0 {
		goto a4
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b5 {
		s = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5 + 1
	s = ae
V:
	gn = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[79])))
	gp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if b9 == 0 {
		goto a5
	}
	gq = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, b8)
	a = m.M
	D = gq
a6:
	if D != 0 {
		goto a7
	}
	bF = s
	bG = 132
W:
	bH = 0
	bI = bF
	bJ = bG
X:
	bK = bH
	bL = bI
	bM = bJ
Y:
	fl = 0
	fm = bK
	fn = bL
	fo = fl
	fp = fl
	fq = bM
	fr = f
a8:
	aV = 0
	aW = fm
	aX = fn
	aY = fo
	aZ = fp
	a0 = fq
	a1 = fr
a9:
	fs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fs {
		W = aV
		X = aW
		Y = b
		B = aY
		Z = aZ
		aa = a0
		ab = a1
		goto k
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft
	if ft != 0 {
		W = aV
		X = aW
		Y = b
		B = aY
		Z = aZ
		aa = a0
		ab = a1
		goto k
	}
	fu = aV
	fv = aW
	fw = aX
	fx = b
	fy = aY
	fz = aZ
	fA = a0
	fB = a1
ba:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	W = fu
	X = fv
	Y = fx
	B = fy
	Z = fz
	aa = fA
	ab = fB
k:
	if B == 0 {
		goto z
	}
	fC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fC {
		goto z
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fD
	if fD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if Z == 0 {
		P = W
		Q = X
		R = Y
		S = aa
		T = ab
		goto A
	}
	ax = W
	ay = X
	az = Y
	aA = Z
	aB = aa
	aC = ab
Z:
	fE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fE {
		P = ax
		Q = ay
		R = az
		S = aB
		T = aC
		goto A
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fF
	if fF != 0 {
		P = ax
		Q = ay
		R = az
		S = aB
		T = aC
		goto A
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	P = ax
	Q = ay
	R = az
	S = aB
	T = aC
A:
	if P != 0 {
		goto bb
	}
	h = Q
	i = T
	j = R
	k = S
a:
	fN = m.G1
	Fn6097(m, fN+48944, k, fN+1329)
	a = m.M
	aD = h
	aE = 0
	aF = i
	C = j
bc:
	if aD == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	if aF == 0 {
		goto C
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fQ {
		goto C
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fR
	if fR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if a2 == 0 {
		goto D
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fS {
		goto D
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fT
	if fT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if a3 == 0 {
		goto E
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto E
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV
	if fV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+152))
	if a4 == 0 {
		aG = aE
		aH = C
		goto j
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fW {
		aG = aE
		aH = C
		goto j
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fX
	if fX != 0 {
		aG = aE
		aH = C
		goto j
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aG = aE
	aH = C
	goto j
Q:
	switch l2 + -2 {
	case 0:
		bg = a9
		goto aa
	case 1:
		goto bd
	default:
		goto aY
	}
R:
	be = 0
	ga = m.G1
	gb = Fn6144(m, l3, l1+l2<<2, b+128, be, b+144, l2, ba, ga+48990, be)
	a = m.M
	if gb < be {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bV != 0 {
		aJ = bV
		goto be
	}
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	aJ = aI
be:
	if 1 < uint32(l2) {
		z = aJ
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if gc == 0 {
		fY = l2
		goto U
	}
	bf = l2 + 1
	if bf == 2 {
		z = aJ
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b+144+bf<<2)))
	if gd == 0 {
		fY = bf
		goto U
	}
	z = aJ
	goto e
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bU + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	goto R
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bT {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	goto S
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bb
	goto T
aa:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bY + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bZ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bZ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	if bg != 0 {
		z = bg
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	z = aL
	goto e
bd:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	bg = aK
	goto aa
aZ:
	b1 = ad + 6863
	goto a0
a1:
	b2 = 2
	goto a2
ab:
	h = 0
	i = f
	j = b
	k = 132
	goto a
a4:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bn
	}
	gk = m.G11
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, b6, gl)
	a = m.M
	if gm == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	b7 = Fn6099(m, bj)
	a = m.M
	if b7 == 0 {
		goto ab
	}
	s = b7
	goto V
a5:
	gr = m.Env.PyObject_GetAttr(m, s, b8)
	a = m.M
	D = gr
	goto a6
ac:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	h = fJ
	i = fK
	j = fL
	k = fM
	goto a
a7:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	cc = Fn6171(m, z, D)
	a = m.M
	if 0 <= cc {
		goto bo
	}
	ap = 0
	aq = D
	ar = 132
l:
	as = ap
	at = aq
	au = f
	av = 0
	aw = ar
ae:
	fi = *(*int32)(unsafe.Add(a, uint32(at)))
	if fi <= 1073741823 {
		goto bp
	}
	fj = 0
	W = fj
	X = as
	Y = b
	B = av
	Z = fj
	aa = aw
	ab = au
	goto k
bo:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto af
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	if cc == 0 {
		goto bq
	}
	e = f
f:
	ho = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[80])))
	hp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dq == 0 {
		goto br
	}
	hq = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, d, dp)
	a = m.M
	J = hq
bs:
	if J != 0 {
		goto bt
	}
	fh = 146
bu:
	h = 0
	i = e
	j = b
	k = fh
	goto a
ag:
	h = 0
	i = f
	j = b
	k = 134
	goto a
bq:
	cf = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[77])))
	bk = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[78])))
	gt = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gs, bk, gt)
	a = m.M
	if af == 0 {
		goto bv
	}
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		t = af
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cg + 1
	t = af
ah:
	gx = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[81])))
	gy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if ck == 0 {
		goto bw
	}
	gz = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, t, cj)
	a = m.M
	E = gz
bx:
	if E != 0 {
		goto by
	}
	ap = 0
	aq = t
	ar = 134
	goto l
bv:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bz
	}
	gu = m.G11
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_GivenExceptionMatches(m, ch, gv)
	a = m.M
	if gw == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	ci = Fn6099(m, bk)
	a = m.M
	if ci == 0 {
		goto ag
	}
	t = ci
	goto ah
bw:
	gA = m.Env.PyObject_GetAttr(m, t, cj)
	a = m.M
	E = gA
	goto bx
by:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto ai
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	cn = 0
	co = Fn6171(m, z, E)
	a = m.M
	if !(cn <= co) {
		bK = cn
		bL = E
		bM = 134
		goto Y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aj
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	if co == 0 {
		goto bA
	}
	gB = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[80])))
	gC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cs == 0 {
		goto bB
	}
	gD = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, d, cr)
	a = m.M
	F = gD
bC:
	if F != 0 {
		goto bD
	}
	h = 0
	i = f
	j = b
	k = 135
	goto a
ak:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = do
	goto f
bA:
	cx = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[77])))
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[78])))
	gG = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gF, bl, gG)
	a = m.M
	if ag == 0 {
		goto bE
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		u = ag
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy + 1
	u = ag
al:
	gK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[82])))
	gL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if cC == 0 {
		goto bF
	}
	gM = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	G = gM
bG:
	if G != 0 {
		goto bH
	}
	ap = 0
	aq = u
	ar = 136
	goto l
bB:
	gE = m.Env.PyObject_GetAttr(m, d, cr)
	a = m.M
	F = gE
	goto bC
bD:
	aM = Fn6172(m, F, f)
	a = m.M
	if aM == 0 {
		bF = F
		bG = 135
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ct {
		goto am
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cu
	if cu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		e = aM
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		e = aM
		goto f
	}
	do = aM
	goto ak
an:
	h = 0
	i = f
	j = b
	k = 136
	goto a
bE:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bI
	}
	gH = m.G11
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_GivenExceptionMatches(m, cz, gI)
	a = m.M
	if gJ == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cA = Fn6099(m, bl)
	a = m.M
	if cA == 0 {
		goto an
	}
	u = cA
	goto al
bF:
	gN = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	G = gN
	goto bG
bH:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto ao
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	cF = 0
	cG = Fn6171(m, z, G)
	a = m.M
	if !(cF <= cG) {
		bK = cF
		bL = G
		bM = 136
		goto Y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cH {
		goto ap
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cI
	if cI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	if cG == 0 {
		goto bJ
	}
	gO = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[83])))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cK == 0 {
		goto bK
	}
	gQ = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, d, cJ)
	a = m.M
	H = gQ
bL:
	if H != 0 {
		goto bM
	}
	h = 0
	i = f
	j = b
	k = 138
	goto a
aq:
	ap = 0
	aq = d
	ar = 139
	goto l
bJ:
	hd = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[84])))
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dd + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	de = 0
	A = m.Env.PyObject_VectorcallMethod(m, hf, b+128, int32(-2147483646), de)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < df {
		goto ar
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dg
	if dg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ar:
	bn = 143
	if A == 0 {
		h = de
		i = f
		j = b
		k = bn
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hg = m.G17
	if dh == hg {
		goto as
	}
	hh = m.G5
	if A == hh {
		goto as
	}
	di = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = di + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hi
	hj = m.G10
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, di+24481, b+32)
	a = m.M
	ap = 0
	aq = A
	ar = 143
	goto l
bK:
	gR = m.Env.PyObject_GetAttr(m, d, cJ)
	a = m.M
	H = gR
	goto bL
bM:
	cL = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[86])))
	cM = Fn6162(m, H, gT)
	a = m.M
	if !(cL <= cM) {
		bH = cL
		bI = H
		bJ = 138
		goto X
	}
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cN {
		goto at
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cO
	if cO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	if cM == 0 {
		goto au
	}
bO:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cP {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cP + 1
bP:
	cQ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	bm = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[78])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bm, gV)
	a = m.M
	if ah == 0 {
		goto bQ
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cR {
		v = ah
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR + 1
	v = ah
av:
	gZ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[87])))
	g0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cV == 0 {
		goto bR
	}
	g1 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, v, cU)
	a = m.M
	U = g1
bS:
	if U != 0 {
		goto bT
	}
	as = 0
	at = d
	au = f
	av = v
	aw = 139
	goto ae
au:
	g9 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[83])))
	ha = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if c8 == 0 {
		goto bU
	}
	hb = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, d, c7)
	a = m.M
	I = hb
bV:
	if I != 0 {
		goto bW
	}
	h = 0
	i = f
	j = b
	k = 141
	goto a
bQ:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bX
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cS, gX)
	a = m.M
	if gY == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	cT = Fn6099(m, bm)
	a = m.M
	if cT == 0 {
		goto aq
	}
	v = cT
	goto av
bR:
	g2 = m.Env.PyObject_GetAttr(m, v, cU)
	a = m.M
	U = g2
	goto bS
bT:
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto aw
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	q = m.Env.PyObject_VectorcallMethod(m, g4, b+128, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto ax
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto ay
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ay:
	if q == 0 {
		h = 0
		i = f
		j = b
		k = 139
		goto a
	}
	g5 = m.G31
	if q == g5 {
		goto az
	}
	g6 = m.G30
	if q == g6 {
		goto az
	}
	g7 = m.G5
	if q != g7 {
		goto bY
	}
az:
	g8 = m.G31
	c4 = base.B2i32(q == g8)
bZ:
	c5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c5 {
		goto aA
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c6
	if c6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if c4 != 0 {
		goto bO
	}
	goto au
bY:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if c2 <= c3 {
		c4 = c3
		goto bZ
	}
	bH = c2
	bI = q
	bJ = 139
	goto X
bU:
	hc = m.Env.PyObject_GetAttr(m, d, c7)
	a = m.M
	I = hc
	goto bV
bW:
	aN = Fn6172(m, I, f)
	a = m.M
	if aN == 0 {
		bF = I
		bG = 141
		goto W
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto aB
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aB:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		e = aN
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc == 0 {
		do = aN
		goto ak
	}
	e = aN
	goto f
as:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	hm = m.G25
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ai = Fn6100(m, hn, b+132, -2147483647)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto aC
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	if ai == 0 {
		h = bo
		i = f
		j = b
		k = bn
		goto a
	}
	Fn6145(m, ai)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dl {
		h = bo
		i = f
		j = b
		k = bn
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dm
	dn = 143
	bp = 0
	if dm == bp {
		fI = ai
		fJ = bp
		fK = f
		fL = b
		fM = dn
		goto ac
	}
	h = bp
	i = f
	j = b
	k = dn
	goto a
br:
	hr = m.Env.PyObject_GetAttr(m, d, dp)
	a = m.M
	J = hr
	goto bs
bt:
	dr = 0
	ds = Fn6173(m, e, J)
	a = m.M
	if !(dr <= ds) {
		ax = dr
		ay = 0
		az = b
		aA = J
		aB = 146
		aC = e
		goto Z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dt {
		goto aD
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = du
	if du != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aD:
	if ds == 0 {
		goto b0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dv + 1
b1:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	aO = m.Env.PyObject_VectorcallMethod(m, ht, b+128, int32(-2147483647), bq)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dw {
		goto aE
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dx
	if dx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aE:
	if aO != 0 {
		goto b2
	}
	h = bq
	i = e
	j = b
	k = 147
	goto a
g:
	fg = 0
	ax = fg
	ay = fg
	az = b
	aA = g
	aB = 149
	aC = e
	goto Z
h:
	o = 0
	c = aj
F:
	ik = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[86])))
	il = m.G5
	if w == il {
		goto aF
	}
	if c == w {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = m.G35
	if d6 != im {
		goto b3
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 15 < uint32(bt) {
		goto b4
	}
	in = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if base.F64_gt(ac, base.F64_convert_i32_s(in*(1-bt&3))) == 0 {
		goto b
	}
m:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
b5:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
b6:
	em = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[77])))
	bA = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[78])))
	iB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bA, iB)
	a = m.M
	if ao == 0 {
		goto b7
	}
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		y = ao
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = en + 1
	y = ao
aG:
	iF = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[87])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if er == 0 {
		goto b8
	}
	iH = m.T0[er].(func(*base.Module, int32, int32) int32)(m, y, eq)
	a = m.M
	p = iH
b9:
	if p != 0 {
		goto ca
	}
	ew = 0
	ex = y
cb:
	aV = ew
	aW = o
	aX = c
	aY = ex
	aZ = d
	a0 = 153
	a1 = c
	goto a9
aH:
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	aj = d5
	goto h
b0:
	hu = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[80])))
	hv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dB == 0 {
		goto cc
	}
	hw = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, d, dA)
	a = m.M
	g = hw
cd:
	if g != 0 {
		goto ce
	}
	fh = 149
	goto bu
b2:
	dy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dy {
		aj = e
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	if dz == 0 {
		d4 = aO
		d5 = e
		goto aH
	}
	aj = e
	goto h
cc:
	hx = m.Env.PyObject_GetAttr(m, d, dA)
	a = m.M
	g = hx
	goto cd
ce:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = m.G35
	if dC != hy {
		goto cf
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hz = m.G35
	if aP != hz {
		goto cg
	}
	jy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jz = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hA = m.Env.PyFloat_FromDouble(m, base.F64_sub(jy, jz))
	a = m.M
	r = hA
c:
	if r == 0 {
		goto g
	}
	K = r
n:
	d0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d0 {
		goto aI
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d1
	if d1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d2 <= 1073741823 {
		goto ch
	}
	aj = K
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
	K = e
	goto n
cf:
	hU = m.G36
	if dC != hU {
		goto ci
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hV = m.G36
	if br != hV {
		goto cj
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dN) {
		goto ck
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dO) {
		goto aJ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dP = hW * (1 - dO&3)
	if dP != 0 {
		goto cl
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= dQ {
		K = e
		goto n
	}
	bs = dQ
	goto G
cg:
	hB = m.G36
	if aP != hB {
		goto cm
	}
	dD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dD) {
		goto cn
	}
	hC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = hC * (1 - dD&3)
	if dE != 0 {
		goto co
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if dF < 1073741824 {
		bs = dF
		goto G
	}
	K = e
	goto n
cm:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if hF&1 == 0 {
		goto H
	}
	hG = m.G35
	dG = *(*int32)(unsafe.Add(a, uint32(hG)+48))
	if dG == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dH == 0 {
		goto H
	}
	hH = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	r = hH
	goto c
I:
	jA = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hE = m.Env.PyFloat_FromDouble(m, base.F64_sub(jA, bN))
	a = m.M
	r = hE
	goto c
co:
	bN = base.F64_convert_i32_s(dE)
	goto I
cn:
	f6 = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(f6, float64(-1)) != 0 {
		bN = f6
		goto I
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		bN = float64(-1)
		goto I
	}
	goto g
H:
	dI = *(*int32)(unsafe.Add(a, uint32(aP)+48))
	if dI == 0 {
		goto o
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto o
	}
	hI = m.G41
	dK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if hI != dK {
		r = dK
		goto c
	}
	hJ = m.G41
	dL = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < dL {
		goto o
	}
	hK = m.G41
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = dM
	if dM != 0 {
		goto o
	}
	hL = m.G41
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	hM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hN
	hQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	hR = m.G10
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_Format(m, hS, hQ+98679, b+64)
	a = m.M
	goto g
ci:
	ij = m.Env.PyNumber_InPlaceSubtract(m, e, g)
	a = m.M
	r = ij
	goto c
J:
	dV = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if dV == 0 {
		goto p
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if dW == 0 {
		goto p
	}
	h6 = m.G41
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if h6 != dX {
		r = dX
		goto c
	}
	h7 = m.G41
	dY = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < dY {
		goto p
	}
	h8 = m.G41
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = dZ
	if dZ != 0 {
		goto p
	}
	h9 = m.G41
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	ia = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ib
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	ig = m.G10
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+98679, b+80)
	a = m.M
	goto g
cj:
	h2 = m.G35
	if br != h2 {
		goto J
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dU) {
		goto cp
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = base.F64_convert_i32_s(h3 * (1 - dU&3))
aK:
	jB = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bO, jB))
	a = m.M
	r = h5
	goto c
aJ:
	h0 = m.G36
	dS = *(*int32)(unsafe.Add(a, uint32(h0)+48))
	if dS == 0 {
		goto J
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto J
	}
	h1 = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	r = h1
	goto c
ck:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if hZ&1 == 0 {
		goto aJ
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if dR < 1073741824 {
		bs = dR
		goto G
	}
	K = e
	goto n
cl:
	hX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hY = m.Env.PyLong_FromSsize_t(m, hX*(1-dN&3)-dP)
	a = m.M
	r = hY
	goto c
cp:
	f7 = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(f7, float64(-1)) != 0 {
		bO = f7
		goto aK
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 != 0 {
		goto g
	}
	bO = float64(-1)
	goto aK
ch:
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d3
	if d3 != 0 {
		aj = K
		goto h
	}
	d4 = e
	d5 = K
	goto aH
aL:
	jp = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[80])))
	jq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if ff == 0 {
		goto cq
	}
	jr = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, fe)
	a = m.M
	bE = jr
cr:
	if bE != 0 {
		aD = bD
		aE = bE
		aF = c
		C = b
		goto bc
	}
	h = bD
	i = c
	j = b
	k = 158
	goto a
b:
	bD = o
	goto aL
aM:
	h = o
	i = c
	j = b
	k = 152
	goto a
aN:
	fm = o
	fn = c
	fo = 0
	fp = d
	fq = 153
	fr = c
	goto a8
cs:
	as = n
	at = aT
	au = c
	av = 0
	aw = 156
	goto ae
q:
	if aR == 0 {
		goto b
	}
	goto m
aO:
	aR = base.B2i32(0 < ej)
	goto q
K:
	if an == 0 {
		goto b
	}
	if ak&2 != 0 {
		goto ct
	}
	ei = an
cu:
	ej = ei
	goto aO
cv:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	an = iy - iz
	goto K
r:
	if am < 0 {
		goto aM
	}
	aR = am
	goto q
aF:
	iw = m.Env.PyObject_RichCompare(m, c, w, int32(4))
	a = m.M
	ix = Fn6167(m, iw)
	a = m.M
	am = ix
	goto r
b3:
	it = m.G36
	if d6 != it {
		goto aF
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ak != bu {
		goto cw
	}
	al = int32(uint32(ak) >> 3)
cx:
	if al == 0 {
		goto b
	}
	if al == 1 {
		goto cv
	}
	ef = al << 2
	eg = 8
	bw = w + ef + eg
	bx = al
	by = c + ef + eg
cy:
	iu = *(*int32)(unsafe.Add(a, uint32(by)))
	iv = *(*int32)(unsafe.Add(a, uint32(bw)))
	bz = iu - iv
	if uint32(bx) < 2 {
		an = bz
		goto K
	}
	eh = -4
	if bz == 0 {
		bw = bw + eh
		bx = bx + -1
		by = by + eh
		goto cy
	}
	an = bz
	goto K
b4:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto cz
	}
	if base.F64_gt(ac, float64(0)) == 0 {
		goto b
	}
	goto m
cz:
	d7 = bt & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto cA
	}
	if 1 < uint32(d7) {
		goto m
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto b
	}
cB:
	x = m.Env.PyObject_RichCompare(m, c, w, int32(4))
	a = m.M
	if x == 0 {
		goto aM
	}
	io = m.G31
	if x == io {
		goto aP
	}
	ip = m.G30
	if x == ip {
		goto aP
	}
	iq = m.G5
	if x != iq {
		goto cC
	}
aP:
	ir = m.G31
	aQ = base.B2i32(x == ir)
cD:
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		am = aQ
		goto r
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		am = aQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	am = aQ
	goto r
cA:
	if d7 == 0 {
		goto b
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto m
	}
	goto cB
cC:
	is = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	aQ = is
	goto cD
cw:
	ea = 3
	bv = ak & ea
	eb = bu & ea
	if !(uint32(bv) <= uint32(eb)) {
		aR = 0
		goto q
	}
	if !(uint32(eb) <= uint32(bv)) {
		aR = 1
		goto q
	}
	ec = 3
	ed = int32(uint32(ak) >> (uint(ec) % 32))
	ee = (ed - int32(uint32(bu)>>(uint(ec)%32))) * (1 - bv)
	if ee != 0 {
		ej = ee
		goto aO
	}
	al = ed
	goto cx
ct:
	ei = 0 - an
	goto cu
b7:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto cE
	}
	iC = m.G11
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, eo, iD)
	a = m.M
	if iE == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ep = Fn6099(m, bA)
	a = m.M
	if ep == 0 {
		goto aN
	}
	y = ep
	goto aG
b8:
	iI = m.Env.PyObject_GetAttr(m, y, eq)
	a = m.M
	p = iI
	goto b9
cF:
	if ev == 0 {
		goto cG
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
cH:
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = c
	bB = iJ
cI:
	if 1073741823 < bB {
		L = aS
		goto L
	}
	eB = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		L = aS
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	L = aS
L:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto aQ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	n = m.Env.PyObject_VectorcallMethod(m, iL, b+128, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto aR
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	eG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eG {
		goto aS
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eH
	if eH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	if n != 0 {
		goto cJ
	}
	h = o
	i = c
	j = b
	k = 153
	goto a
ca:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < es {
		goto aT
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = et
	if et != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aT:
	eu = 0
	ev = Fn6173(m, c, p)
	a = m.M
	if eu <= ev {
		goto cF
	}
	ew = p
	ex = eu
	goto cb
cG:
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ez <= 1073741823) {
		L = p
		goto L
	}
	eA = ez + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eA
	aS = p
	bB = eA
	goto cI
cJ:
	if o == 0 {
		goto M
	}
	eI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eI {
		goto M
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eJ
	if eJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	iM = m.G31
	if n == iM {
		goto aU
	}
	iN = m.G30
	if n == iN {
		goto aU
	}
	iO = m.G5
	if n != iO {
		goto cK
	}
aU:
	iP = m.G31
	eL = base.B2i32(n == iP)
cL:
	if eL == 0 {
		bD = n
		goto aL
	}
	eM = 156
	eN = m.Env.PyObject_Size(m, n)
	a = m.M
	if eN == -1 {
		h = n
		i = c
		j = b
		k = eM
		goto a
	}
	l = m.Env.PyLong_FromSsize_t(m, eN)
	a = m.M
	if l == 0 {
		h = n
		i = c
		j = b
		k = eM
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iQ = m.G35
	if eO != iQ {
		goto cM
	}
	iR = m.G5
	if l == iR {
		goto cN
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(eP) {
		goto cO
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eQ = iS * (1 - eP&3)
	if eQ != 0 {
		goto cP
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if eR < 1073741824 {
		bC = eR
		goto N
	}
	O = c
s:
	fa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fa {
		goto aV
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fb
	if fb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		o = n
		c = O
		goto F
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		o = n
		c = O
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = n
	c = O
	goto F
cK:
	eK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= eK {
		eL = eK
		goto cL
	}
	h = n
	i = c
	j = b
	k = 154
	goto a
t:
	goto cs
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
	O = c
	goto s
d:
	if N == 0 {
		aT = l
		goto t
	}
	O = N
	goto s
cM:
	i3 = m.G36
	if eO != i3 {
		goto cQ
	}
	i4 = m.G5
	if l == i4 {
		goto O
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eY) {
		goto cR
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 15 < uint32(eZ) {
		goto aW
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	e0 = i5 * (1 - eZ&3)
	if e0 != 0 {
		goto cS
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= e1 {
		O = c
		goto s
	}
	bC = e1
	goto N
cN:
	iV = m.G5
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(iW)+48))
	if eS == 0 {
		goto u
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eT == 0 {
		goto u
	}
	iX = m.G41
	iY = m.G5
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, iY)
	a = m.M
	if iX != eU {
		N = eU
		goto d
	}
	iZ = m.G41
	eV = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < eV {
		goto u
	}
	i0 = m.G41
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = eW
	if eW != 0 {
		goto u
	}
	i1 = m.G41
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
u:
	i2 = m.G1
	eX = m.G5
	Fn6165(m, c, eX, i2+98234, 1)
	a = m.M
	aT = eX
	goto t
P:
	jC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	iU = m.Env.PyFloat_FromDouble(m, base.F64_sub(jC, bP))
	a = m.M
	N = iU
	goto d
cP:
	bP = base.F64_convert_i32_s(eQ)
	goto P
cO:
	f8 = m.Env.PyLong_AsDouble(m, l)
	a = m.M
	if base.F64_ne(f8, float64(-1)) != 0 {
		bP = f8
		goto P
	}
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		bP = float64(-1)
		goto P
	}
	aT = l
	goto t
cQ:
	jo = m.Env.PyNumber_InPlaceSubtract(m, c, l)
	a = m.M
	N = jo
	goto d
O:
	jb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(jb)+48))
	if e5 == 0 {
		goto v
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 == 0 {
		goto v
	}
	jc = m.G41
	e7 = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	if jc != e7 {
		N = e7
		goto d
	}
	jd = m.G41
	e8 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < e8 {
		goto v
	}
	je = m.G41
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = e9
	if e9 != 0 {
		goto v
	}
	jf = m.G41
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	jg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+12))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jh
	jk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	jl = m.G10
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = m.Env.PyErr_Format(m, jm, jk+98679, b+48)
	a = m.M
	aT = l
	goto t
aW:
	i9 = m.G36
	e3 = *(*int32)(unsafe.Add(a, uint32(i9)+48))
	if e3 == 0 {
		goto O
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if e4 == 0 {
		goto O
	}
	ja = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	N = ja
	goto d
cR:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if i8&1 == 0 {
		goto aW
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e2 < 1073741824 {
		bC = e2
		goto N
	}
	O = c
	goto s
cS:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i7 = m.Env.PyLong_FromSsize_t(m, i6*(1-eY&3)-e0)
	a = m.M
	N = i7
	goto d
cq:
	js = m.Env.PyObject_GetAttr(m, d, fe)
	a = m.M
	bE = js
	goto cr
bp:
	fk = fi + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fk
	aU = 0
	if fk != 0 {
		W = aU
		X = as
		Y = b
		B = av
		Z = aU
		aa = aw
		ab = au
		goto k
	}
	fu = aU
	fv = as
	fw = at
	fx = b
	fy = av
	fz = aU
	fA = aw
	fB = au
	goto ba
bb:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(fG <= 1073741823) {
		h = Q
		i = T
		j = R
		k = S
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		h = Q
		i = T
		j = R
		k = S
		goto a
	}
	fI = P
	fJ = Q
	fK = T
	fL = R
	fM = S
	goto ac
}
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, eC, b, eD, aO, aP, bt, eE, eF, z, aq, eG, eH, eI, ar, bu int32
	var f, U, eJ, aQ, A, eK, bv, aR, as, eL, eM, eN, bw, bx, by, aS int32
	var bz, eO, B, g, h, eP, bA, eQ, bB, eR, eS, c, bC, eT, eU, bD int32
	var bE, at, bF, eV, bG, au, bH, bI, V, eW, eX, eY, eZ, bJ, bK, e0 int32
	var e1, e2, W, bL, X, bM, aT, aU, bN, bO, i, bP, bQ, aV, e3, aW int32
	var p, Y, bR, bS, bT, e4, bU, bV, e5, e6, e7, aX, e8, e9, Z, aa int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, C, D, aY, b6, b7, b8 int32
	var b9, aZ, ca, cb, a0, cc, cd, ce, cf, fa, ab, E, s, fb, cg, fc int32
	var fd, fe, ff, fg, a1, ch, ci, a2, fh, cj, a3, ck, fi, fj, a4, av int32
	var fk, a5, fl, ac, cl, cm, fm, fn, fo, cn, q, fp, co, fq, cp, fr int32
	var fs, n, N, cq, cr, ft, cs, fu, ct, fv, fw, O, fx, fy, a6, a7 int32
	var cu, cv, cw, cx, ad, P, cy, cz, d, cA, cB, cC, cD, cE, cF, a8 int32
	var cG, cH, fz, fA, cI, cJ, aw, cK, fB, cL, a9, cM, cN, ae, fC, fD int32
	var fE, fF, ba, cO, cP, fG, fH, fI, ax, cQ, bb, cR, cS, cT, bc, af int32
	var ag, cU, cV, j, ay, cW, cX, cY, fJ, bd, F, ah, cZ, fK, fL, c0 int32
	var c1, c2, c3, c4, k, o, c5, fM, fN, az, e, c6, c7, be, c8, fO int32
	var fP, c9, da, aA, db, fQ, dc, bf, dd, de, ai, fR, fS, fT, fU, bg int32
	var df, dg, fV, fW, fX, aB, dh, bh, di, bi, dj, dk, aj, ak, dl, dm int32
	var l, aC, dn, do, dp, fY, bj, t, al, dq, fZ, f0, dr, ds, dt, du int32
	var dv, u, v, dw, dx, aD, dy, dz, dA, aE, dB, dC, dD, aF, dE, dF int32
	var dG, aG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, G, r, H, dR int32
	var dS, dT, dU, dV, f1, dW, dX, f2, f3, f4, bk, bl, dY, dZ, d0, d1 int32
	var f5, d2, d3, f6, f7, f8, d4, d5, Q, R, S, T, bm, bn, bo, bp int32
	var bq, d6, am, I, J, an, K, L, aH, d7, aI, d8, d9, ea, eb, ec int32
	var ed, aJ, ee, ef, aK, eg, eh, aL, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, br, ao, w, aM, et, eu, ev, ew, x, y, ex, ey, aN int32
	var ez, eA, eB, ap int32
	var f9 int64
	_, _, _, _, _, _, _, _, _, _, _ = eI, eN, eZ, e2, e7, fF, fI, fU, fX, f4, f8
	bs = 0
	eC = m.G0
	b = eC - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bs
	eD = m.G1
	f9 = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f9
	if l3 == bs {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto a
	}
	if aO == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as + 20766
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as + 98896
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, as+98279, b+144)
	a = m.M
a:
	eB = m.G1
	Fn6668(m, eB+20728, 147, eB+1487)
	a = m.M
	ap = 0
e:
	m.G0 = b + 224
	return ap
Q:
	eP = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[91])))
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bB == 0 {
		goto aA
	}
	eR = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, f, bA)
	a = m.M
	c = eR
aB:
	if c == 0 {
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = m.G21
	if bC == eT {
		goto aC
	}
	eU = m.G20
	if bC != eU {
		goto aD
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD != 2 {
		V = bD
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bF {
		bG = bE
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bF + 1
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = eV
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = at
	au = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bH + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = au
	aT = au
	aU = at
S:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	C = aT
	D = aU
p:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	if g == aY {
		goto q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto r
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b9
	if b9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	aZ = 0
	if h == aZ {
		G = aZ
		r = C
		H = D
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		G = aZ
		r = C
		H = D
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	a0 = 0
	if cb == a0 {
		dO = a0
		dP = C
		dQ = D
		goto U
	}
	G = a0
	r = C
	H = D
b:
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dR + 1
aG:
	ao = G
	w = r
	aM = H
aH:
	et = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
V:
	if w != 0 {
		goto aI
	}
	x = ao
	y = 0
g:
	if x == 0 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto s
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ey
	if ey != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aN == 0 {
		ap = y
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		ap = y
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		ap = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ap = y
	goto e
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = by + 1
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bz + 1
aL:
	eO = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = A
	g = aS
	h = eO
	goto Q
aM:
	if z == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
t:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aQ = eJ
aN:
	A = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if A == 0 {
		goto aO
	}
	eK = m.G5
	if A != eK {
		goto aJ
	}
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if bv != 0 {
		aQ = bv
		goto aN
	}
	aR = 0
	B = aR
	g = aR
	h = aR
	goto Q
O:
	if l2 != 1 {
		goto az
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ar
	f = ar
	goto t
P:
	eE = m.G1
	eF = Fn6714(m, l3, l1+l2<<2, b+200, b+196, l2, aO, eE+20766)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if eF < 0 {
		goto aM
	}
	if l2 != 0 {
		f = z
		goto t
	}
	if z != 0 {
		f = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq + 20766
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aq + 98896
	eG = m.G10
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+98279, b+176)
	a = m.M
	goto a
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aP
	goto P
aA:
	eS = m.Env.PyObject_GetAttr(m, f, bA)
	a = m.M
	c = eS
	goto aB
h:
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = B
	if aI == 0 {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto u
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if h == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aJ == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aK == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aL == 0 {
		goto z
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ei {
		goto z
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ej
	if ej != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	if K == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ek {
		goto A
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = el
	if el != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	if L == 0 {
		goto B
	}
	em = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < em {
		goto B
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = en
	if en != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	if J == 0 {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eo {
		goto C
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ep
	if ep != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if I == 0 {
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eq {
		goto D
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = er
	if er != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	es = m.G1
	Fn6668(m, es+20728, aH, es+1487)
	a = m.M
	br = 0
	if an == br {
		x = am
		y = br
		goto g
	}
	ao = am
	w = br
	aM = an
	goto aH
E:
	d6 = 0
	am = d6
	I = bm
	J = bn
	an = d6
	K = bo
	L = bp
	aH = bq
	goto h
c:
	bm = Q
	bn = R
	bo = 0
	bp = S
	bq = T
	goto E
i:
	d5 = 0
	Q = d5
	R = d5
	S = ab
	T = 150
	goto c
W:
	d4 = 0
	Q = d4
	R = d4
	S = ab
	T = 152
	goto c
X:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto Y
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	f5 = Fn6722(m)
	a = m.M
	if f5 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	d2 = m.G1
	if F != 0 {
		goto aS
	}
	d3 = 24710
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2 + d3
	f6 = m.G25
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, d2+49421, b+80)
	a = m.M
aR:
	Q = F
	R = 0
	S = 0
	T = N
	goto c
F:
	dY = 0
	am = k
	I = bk
	J = bl
	an = o
	K = dY
	L = dY
	aH = be
	goto h
Z:
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto aa
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dU
	if dU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	dV = 0
	f1 = Fn6722(m)
	a = m.M
	if f1 != 0 {
		bk = dV
		bl = t
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	dW = m.G1
	if t != 0 {
		goto aU
	}
	dX = 24710
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dW + dX
	f2 = m.G25
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, dW+49421, b+32)
	a = m.M
	bk = dV
	bl = t
	goto F
U:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	G = dO
	r = dP
	H = dQ
	goto b
d:
	cf = *(*int32)(unsafe.Add(a, uint32(U)+88))
	fa = m.G4
	ab = 0
	if cf == ab {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	s = *(*int32)(unsafe.Add(a, uint32(fa)))
	if E == s {
		goto G
	}
	fb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if cg&67108864 == 0 {
		goto aW
	}
	fc = Fn6746(m, E, s)
	a = m.M
	a4 = fc
ab:
	if a4 == 0 {
		goto i
	}
G:
	av = m.G1
	Fn6668(m, av+20728, 150, av+1487)
	a = m.M
	Fn6744(m, U, b+220, b+212, b+216)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[92])))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[93])))
	fl = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fk, a5, fl)
	a = m.M
	if ac == 0 {
		goto aX
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		q = ac
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl + 1
	q = ac
ac:
	fp = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[94])))
	fq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cp == 0 {
		goto aY
	}
	fr = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, q, co)
	a = m.M
	n = fr
aZ:
	N = 152
	if n != 0 {
		goto a0
	}
	Q = 0
	R = q
	S = ab
	T = N
	goto c
ad:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ce
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto ad
j:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
aD:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto ae
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aV
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(e3)+112))
	p = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if p == aV {
		bR = aV
		goto a1
	}
	Y = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		goto a2
	}
	bR = 1
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	e4 = Fn6722(m)
	a = m.M
	if e4 != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bR
	bU = m.G1
	if p != 0 {
		goto a4
	}
	bV = 24710
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU + bV
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, bU+49421, b+128)
	a = m.M
a3:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aX
	if p != 0 {
		Z = aX
		aa = aX
		goto ag
	}
	goto ad
a6:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bL + 1
a7:
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = X
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		aT = X
		aU = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	aT = X
	aU = W
	goto S
R:
	if V < 3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	eW = m.G1
	eX = m.G25
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, eW+98363, b+96)
	a = m.M
	goto j
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bI == 2 {
		goto a6
	}
	V = bI
	goto R
a8:
	if V < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	bJ = m.G1
	if V == 1 {
		goto a9
	}
	bK = 24710
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ + bK
	e0 = m.G25
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, bJ+49421, b+112)
	a = m.M
	goto j
a9:
	bK = 98896
	goto ba
bb:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		C = Y
		D = p
		goto p
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		C = Y
		D = p
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	C = Y
	D = p
	goto p
ag:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bW {
		goto ah
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bY
	if Z == bY {
		goto H
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b1
	if aa == b1 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b2 {
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b3
	if b3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
a2:
	e8 = m.T0[aW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	e9 = Fn6721(m, e8, 2)
	a = m.M
	if -1 < e9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	Z = Y
	aa = i
	goto ag
a4:
	bV = 98896
	goto a5
aW:
	fd = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if -1 < fe {
		goto k
	}
	if -1 < cg {
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if ff&1073741824 == 0 {
		goto k
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if fg&64 == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a1 == 0 {
		goto bc
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if ch < 1 {
		goto i
	}
	ci = ch
	a2 = a1 + 16
bd:
	fh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fh == s {
		goto G
	}
	cj = ci + -1
	if cj == 0 {
		goto i
	}
	ci = cj
	a2 = a2 + 4
	goto bd
k:
	fj = m.Env.PyErr_GivenExceptionMatches(m, E, s)
	a = m.M
	a4 = fj
	goto ab
bc:
	a3 = E
be:
	if a3 == 0 {
		goto bf
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if ck != s {
		a3 = ck
		goto be
	}
	goto G
bf:
	fi = m.G14
	a4 = base.B2i32(s == fi)
	goto ab
aX:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bg
	}
	fm = m.G11
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, cm, fn)
	a = m.M
	if fo == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cn = Fn6670(m, a5)
	a = m.M
	if cn == 0 {
		goto W
	}
	q = cn
	goto ac
aY:
	fs = m.Env.PyObject_GetAttr(m, q, co)
	a = m.M
	n = fs
	goto aZ
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cq {
		goto ai
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cr
	if cr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	ft = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[95])))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if ct == 0 {
		goto bh
	}
	fv = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, f, cs)
	a = m.M
	O = fv
bi:
	if O != 0 {
		goto bj
	}
	Q = n
	R = 0
	S = ab
	T = N
	goto c
bh:
	fw = m.Env.PyObject_GetAttr(m, f, cs)
	a = m.M
	O = fw
	goto bi
bj:
	fx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fy = m.G43
	if fx == fy {
		goto bk
	}
	ad = n
	P = 0
	cy = b + 204
	cz = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	d = Fn6663(m, ad, cy, cz)
	a = m.M
	if P == 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cA {
		goto I
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cB
	if cB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	cC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto ak
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ak:
	a8 = 0
	if d != 0 {
		goto bm
	}
	cG = 0
	Q = a8
	R = cG
	S = cG
	T = N
	goto c
bk:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cu {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cu + 1
bn:
	cv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cv {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cv + 1
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
al:
	ad = a6
	P = a7
	cy = b + 200
	cz = 2
	goto bl
bm:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = m.G21
	if cH == fz {
		goto bp
	}
	fA = m.G20
	if cH != fA {
		goto bq
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI != 2 {
		ae = cI
		goto am
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cK {
		cL = cJ
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK + 1
	fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = fB
br:
	a9 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cM <= 1073741823 {
		cS = aw
		cT = cM
		bc = a9
		goto an
	}
	af = aw
	ag = a9
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		k = af
		o = ag
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV == 0 {
		c2 = af
		c3 = ag
		c4 = d
		goto ap
	}
	k = af
	o = ag
l:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c5 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c5 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	az = 0
	e = m.Env.PyObject_VectorcallMethod(m, fN, b+200, int32(-2147483646), az)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	be = 153
	if e != 0 {
		goto bt
	}
	bk = az
	bl = 0
	goto F
ap:
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	k = c2
	o = c3
	goto l
bu:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto ar
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	F = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if F != 0 {
		goto bv
	}
	dZ = 0
	goto X
m:
	cW = 0
	bm = ay
	bn = cW
	bo = d
	bp = cW
	bq = N
	goto E
bq:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bu
	}
	ay = a8
	goto m
an:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
	af = cS
	ag = bc
	goto ao
bw:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cQ + 1
bx:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cR {
		af = ax
		ag = bb
		goto ao
	}
	cS = ax
	cT = cR
	bc = bb
	goto an
am:
	if ae < 3 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fC = m.G1
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, fC+98363, b+48)
	a = m.M
	ay = a8
	goto m
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cN == 2 {
		goto bw
	}
	ae = cN
	goto am
by:
	ba = 0
	if ae < ba {
		ay = ba
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cO = m.G1
	if ae == 1 {
		goto bz
	}
	cP = 24710
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO + cP
	fG = m.G25
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, cO+49421, b+64)
	a = m.M
	ay = ba
	goto m
bz:
	cP = 98896
	goto bA
bv:
	ah = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ah == 0 {
		dZ = 1
		goto X
	}
	cZ = 0
	fK = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	fL = Fn6721(m, fK, 2)
	a = m.M
	if !(cZ <= fL) {
		bm = F
		bn = ah
		bo = cZ
		bp = j
		bq = N
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		k = F
		o = ah
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		k = F
		o = ah
		goto l
	}
	c2 = F
	c3 = ah
	c4 = j
	goto ap
bt:
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fO = m.G21
	if c8 == fO {
		goto bB
	}
	fP = m.G20
	if c8 != fP {
		goto bC
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c9 != 2 {
		ai = c9
		goto as
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		dc = da
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = db + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = fQ
bD:
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dd <= 1073741823 {
		bi = bf
		dj = dd
		dk = aA
		goto at
	}
	aj = bf
	ak = aA
au:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		u = aj
		v = ak
		goto n
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm == 0 {
		dt = aj
		du = ak
		dv = e
		goto av
	}
	u = aj
	v = ak
n:
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aD == 0 {
		goto J
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dy {
		goto J
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dz
	if dz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
J:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dA
	aE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aE == dA {
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dB {
		goto K
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dC
	if dC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
K:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	aF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aF == dD {
		goto L
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dF
	if dF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	dG = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = B
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dH
	if aG == dH {
		goto M
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dI {
		goto M
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dJ
	if dJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
M:
	if g == 0 {
		goto N
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto N
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if h == 0 {
		G = k
		r = u
		H = v
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		G = k
		r = u
		H = v
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		G = k
		r = u
		H = v
		goto b
	}
	dO = k
	dP = u
	dQ = v
	goto U
av:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	u = dt
	v = du
	goto n
bE:
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		goto ax
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	fY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(fY)+112))
	t = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if t != 0 {
		goto bF
	}
	dS = 0
	goto Z
o:
	dn = 0
	am = k
	I = aC
	J = dn
	an = o
	K = e
	L = dn
	aH = be
	goto h
bC:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto bE
	}
	aC = az
	goto o
at:
	*(*int32)(unsafe.Add(a, uint32(bi))) = dj + 1
	aj = bi
	ak = dk
	goto au
bG:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dh + 1
bH:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741824 <= di {
		aj = bh
		ak = aB
		goto au
	}
	bi = bh
	dj = di
	dk = aB
	goto at
as:
	if ai < 3 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fR = m.G1
	fS = m.G25
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+98363, b)
	a = m.M
	aC = az
	goto o
bB:
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de == 2 {
		goto bG
	}
	ai = de
	goto as
bI:
	bg = 0
	if ai < bg {
		aC = bg
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	df = m.G1
	if ai == 1 {
		goto bJ
	}
	dg = 24710
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df + dg
	fV = m.G25
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, df+49421, b+16)
	a = m.M
	aC = bg
	goto o
bJ:
	dg = 98896
	goto bK
bF:
	al = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if al == 0 {
		dS = 1
		goto Z
	}
	dq = 0
	fZ = m.T0[bj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	f0 = Fn6721(m, fZ, 2)
	a = m.M
	if f0 < dq {
		am = k
		I = al
		J = t
		an = o
		K = dq
		L = l
		aH = be
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dr {
		u = al
		v = t
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ds
	if ds != 0 {
		u = al
		v = t
		goto n
	}
	dt = al
	du = t
	dv = l
	goto av
aU:
	dX = 98896
	goto aV
aS:
	d3 = 98896
	goto aT
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ev {
		x = ao
		y = w
		goto g
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ew
	if ew != 0 {
		x = ao
		y = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = ao
	y = w
	goto g
}
func Fn6777(m *base.Module) int32 {
	a := m.M
	var b3, b, aA, c, ae, b4, b5, b6, b7, b8, aB, w, b9, ca, cb, cc int32
	var cd, ce, aC, q, cf, cg, ch, ci, cj, ck, cl, cm, aD, F, cn, co int32
	var cp, cq, cr, cs, aE, x, ct, cu, cv, cw, cx, cy, cz, aF, G, cA int32
	var cB, cC, cD, cE, cF, aG, r, cG, cH, cI, cJ, cK, cL, cM, cN, aH int32
	var H, cO, cP, cQ, cR, cS, cT, aI, s, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, aJ, I, c2, c3, c4, c5, c6, c7, aK, af, c8, c9, da, db, dc int32
	var aL, k, dd, de, df, dg, dh, di, dj, dk, dl, aM, J, dm, dn, do int32
	var dp, dq, dr, aN, K, ds, dt, du, dv, dw, dx, aO, ag, dy, dz, dA int32
	var dB, dC, aP, L, dD, dE, dF, dG, dH, dI, aQ, y, dJ, dK, dL, dM int32
	var dN, dO, dP, aR, z, dQ, dR, dS, dT, dU, dV, dW, aS, A, dX, dY int32
	var dZ, d0, d1, d2, d3, aT, i, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, aU, ah, ee, ef, eg, eh, ei, aV, ai, ej, ek, el, em, en, aW int32
	var d, eo, ep, eq, er, es, aX, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var aY, B, eC, eD, eE, eF, eG, eH, eI, aZ, aj, eJ, eK, eL, eM, eN int32
	var a0, N, eO, eP, eQ, eR, eS, eT, a1, ak, eU, eV, eW, eX, eY, a2 int32
	var C, eZ, e0, e1, e2, e3, e4, a3, O, e5, e6, e7, e8, e9, fa, a4 int32
	var P, fb, fc, fd, fe, ff, fg, a5, al, fh, fi, fj, fk, fl, a6, f int32
	var fm, fn, fo, a7, a8, a9, ba, fp, fq, fr, fs, bb, am, ft, fu, fv int32
	var fw, fx, bc, g, fy, fz, fA, bd, be, bf, bg, fB, fC, fD, fE, bh int32
	var l, fF, fG, fH, fI, fJ, fK, fL, fM, fN, bi, an, fO, fP, fQ, fR int32
	var fS, bj, ao, fT, fU, fV, fW, fX, bk, n, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, bl, Q, f7, bm, f8, f9, ga, gb, bn, R, gc, bo, gd int32
	var ge, gf, gg, bp, S, gh, gi, gj, gk, gl, gm, bq, ap, gn, gp, gq int32
	var gr, gs, br, T, gt, gu, gv, gw, gx, gy, bs, U, gz, gA, gB, gC int32
	var gD, gE, bt, V, gF, gG, gH, gI, gJ, gK, bu, aq, gL, gM, gN, gO int32
	var gP, bv, D, gQ, gR, gS, gT, gU, gV, bw, W, gW, gX, gY, gZ, g0 int32
	var g1, bx, ar, g2, g3, g4, g5, g6, by, o, g7, g8, g9, ha, hb, hc int32
	var hd, he, bz, h, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, bA int32
	var t, hq, hr, hs, bB, ht, hu, hv, hw, bC, as, hx, hy, hz, hA, hB int32
	var bD, X, hC, hD, hE, hF, hG, hH, bE, Y, hI, hJ, hK, hL, hM, bF int32
	var j, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, bG, u, hX, bH, hY int32
	var hZ, h0, h1, h2, h3, bI, E, h4, h5, h6, h7, h8, h9, ia, bJ, at int32
	var ib, ic, id, ie, ig, bK, e, ih, ii, ij, ik, il, bL, im, in, io int32
	var ip, iq, ir, is, it, iu, iv, bM, au, iw, ix, iy, iz, iA, bN, v int32
	var iB, iC, iD, bO, iE, iF, iG, iH, bP, Z, iI, iJ, iK, iL, iM, bQ int32
	var p, iN, iO, iP, iQ, iR, iS, iT, iU, iV, bR, aa, iW, iX, iY, iZ int32
	var i0, i1, bS, av, i2, i3, i4, i5, i6, bT, ab, i7, i8, i9, ja, jb int32
	var jc, bU, ac, jd, je, jf, jg, jh, ji, bV, aw, jj, jk, jl, jm, jn int32
	var bW, ad, jo, jp, jq, jr, js, jt, bX, bY, bZ, ay, b0, az, b1, b2 int32
	var ax int32
	var ju, jv, jw, jx, jy, jz, jA int64
	b3 = m.G0
	b = b3 - 352
	m.G0 = b
	aA = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ax = aA
		goto b
	}
	ae = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[99])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[101])))
	aB = Fn6818(m, b+284, b+288, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[102]))) = aB
	if aB == 0 {
		goto a
	}
	w = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b9
	ju = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = ju
	ca = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[107])))
	aC = Fn6818(m, b+280, b+288, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108]))) = aC
	if aC == 0 {
		goto a
	}
	q = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	aD = Fn6818(m, b+276, b+288, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))) = aD
	if aD == 0 {
		goto a
	}
	F = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	cs = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[115])))
	aE = Fn6818(m, b+272, b+288, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119]))) = aE
	if aE == 0 {
		goto a
	}
	x = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[121])))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	aF = Fn6818(m, b+268, b+288, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[123]))) = aF
	if aF == 0 {
		goto a
	}
	G = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[99])))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	aG = Fn6818(m, b+264, b+288, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127]))) = aG
	if aG == 0 {
		goto a
	}
	r = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114])))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[115])))
	aH = Fn6818(m, b+260, b+288, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129]))) = aH
	if aH == 0 {
		goto a
	}
	H = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	aI = Fn6818(m, b+256, b+288, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131]))) = aI
	if aI == 0 {
		goto a
	}
	s = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	aJ = Fn6818(m, b+252, b+288, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133]))) = aJ
	if aJ == 0 {
		goto a
	}
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	c7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	aK = Fn6818(m, b+248, b+288, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135]))) = aK
	if aK == 0 {
		goto a
	}
	af = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[99])))
	db = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[100])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	aL = Fn6818(m, b+244, b+288, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[137]))) = aL
	if aL == 0 {
		goto a
	}
	k = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = de
	df = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	aM = Fn6818(m, b+240, b+288, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141]))) = aM
	if aM == 0 {
		goto a
	}
	J = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[143])))
	dr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	aN = Fn6818(m, b+236, b+288, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145]))) = aN
	if aN == 0 {
		goto a
	}
	K = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[147])))
	aO = Fn6818(m, b+232, b+288, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148]))) = aO
	if aO == 0 {
		goto a
	}
	ag = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[100])))
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[101])))
	aP = Fn6818(m, b+228, b+288, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[150]))) = aP
	if aP == 0 {
		goto a
	}
	L = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	dH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	dI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[101])))
	aQ = Fn6818(m, b+224, b+288, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[153]))) = aQ
	if aQ == 0 {
		goto a
	}
	y = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	aR = Fn6818(m, b+220, b+288, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158]))) = aR
	if aR == 0 {
		goto a
	}
	z = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	aS = Fn6818(m, b+216, b+288, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165]))) = aS
	if aS == 0 {
		goto a
	}
	A = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[167])))
	aT = Fn6818(m, b+212, b+288, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168]))) = aT
	if aT == 0 {
		goto a
	}
	i = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	ec = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	ed = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	aU = Fn6818(m, b+208, b+288, eb, ec, ed, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176]))) = aU
	if aU == 0 {
		goto a
	}
	ah = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[99])))
	eh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[178])))
	ei = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[101])))
	aV = Fn6818(m, b+204, b+288, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[179]))) = aV
	if aV == 0 {
		goto a
	}
	ai = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99])))
	em = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[100])))
	en = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[101])))
	aW = Fn6818(m, b+200, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[181]))) = aW
	if aW == 0 {
		goto a
	}
	d = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = es
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aX
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ev
	jv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jv
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	eB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	aY = Fn6818(m, b+196, b+288, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191]))) = aY
	if aY == 0 {
		goto a
	}
	B = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[99])))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[163])))
	eI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164])))
	aZ = Fn6818(m, b+192, b+288, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[193]))) = aZ
	if aZ == 0 {
		goto a
	}
	aj = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[99])))
	eM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[100])))
	eN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[101])))
	a0 = Fn6818(m, b+188, b+288, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[195]))) = a0
	if a0 == 0 {
		goto a
	}
	N = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[106])))
	eT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	a1 = Fn6818(m, b+184, b+288, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[198]))) = a1
	if a1 == 0 {
		goto a
	}
	ak = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	eX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[200])))
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[201])))
	a2 = Fn6818(m, b+180, b+288, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[202]))) = a2
	if a2 == 0 {
		goto a
	}
	C = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eZ
	jw = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jw
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[99])))
	e3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	a3 = Fn6818(m, b+176, b+288, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206]))) = a3
	if a3 == 0 {
		goto a
	}
	O = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	e9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[209])))
	fa = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[210])))
	a4 = Fn6818(m, b+172, b+288, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[211]))) = a4
	if a4 == 0 {
		goto a
	}
	P = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	ff = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[209])))
	fg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	a5 = Fn6818(m, b+168, b+288, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214]))) = a5
	if a5 == 0 {
		goto a
	}
	al = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[99])))
	fk = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[216])))
	fl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[217])))
	a6 = Fn6818(m, b+164, b+288, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[218]))) = a6
	if a6 == 0 {
		goto a
	}
	f = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fo
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ba
	fp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	bb = Fn6818(m, b+160, b+288, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = bb
	if bb == 0 {
		goto a
	}
	am = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	fw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[216])))
	fx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[205])))
	bc = Fn6818(m, b+156, b+288, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226]))) = bc
	if bc == 0 {
		goto a
	}
	g = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fA
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bg
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	fD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	fE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	bh = Fn6818(m, b+152, b+288, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229]))) = bh
	if bh == 0 {
		goto a
	}
	l = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	fM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	bi = Fn6818(m, b+148, b+288, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234]))) = bi
	if bi == 0 {
		goto a
	}
	an = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	fR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[216])))
	fS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[236])))
	bj = Fn6818(m, b+144, b+288, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[237]))) = bj
	if bj == 0 {
		goto a
	}
	ao = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	fW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[200])))
	fX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[239])))
	bk = Fn6818(m, b+140, b+288, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[240]))) = bk
	if bk == 0 {
		goto a
	}
	n = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	bl = Fn6818(m, b+136, b+288, f4, f5, f6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243]))) = bl
	if bl == 0 {
		goto a
	}
	Q = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f7
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bm
	f8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	ga = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[245])))
	gb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[246])))
	bn = Fn6818(m, b+132, b+288, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[247]))) = bn
	if bn == 0 {
		goto a
	}
	R = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gc
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bo
	gd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[249])))
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[246])))
	bp = Fn6818(m, b+128, b+288, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[250]))) = bp
	if bp == 0 {
		goto a
	}
	S = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	gl = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[232])))
	gm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[253])))
	bq = Fn6818(m, b+124, b+288, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[254]))) = bq
	if bq == 0 {
		goto a
	}
	ap = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[99])))
	gr = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[200])))
	gs = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[256])))
	br = Fn6818(m, b+120, b+288, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[257]))) = br
	if br == 0 {
		goto a
	}
	T = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	gx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[204])))
	gy = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[259])))
	bs = Fn6818(m, b+116, b+288, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[260]))) = bs
	if bs == 0 {
		goto a
	}
	U = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[99])))
	gD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[232])))
	gE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[253])))
	bt = Fn6818(m, b+112, b+288, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[262]))) = bt
	if bt == 0 {
		goto a
	}
	V = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[99])))
	gJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[232])))
	gK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[265])))
	bu = Fn6818(m, b+108, b+288, gI, gJ, gK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[266]))) = bu
	if bu == 0 {
		goto a
	}
	aq = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[99])))
	gO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[200])))
	gP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[268])))
	bv = Fn6818(m, b+104, b+288, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[269]))) = bv
	if bv == 0 {
		goto a
	}
	D = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gR
	jx = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jx
	gS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	gU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	gV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273])))
	bw = Fn6818(m, b+100, b+288, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274]))) = bw
	if bw == 0 {
		goto a
	}
	W = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[99])))
	g0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[232])))
	g1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[277])))
	bx = Fn6818(m, b+96, b+288, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[278]))) = bx
	if bx == 0 {
		goto a
	}
	ar = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[99])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[200])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[107])))
	by = Fn6818(m, b+92, b+288, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[280]))) = by
	if by == 0 {
		goto a
	}
	o = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g8
	jy = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jy
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	hd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	he = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	bz = Fn6818(m, b+88, b+288, hc, hd, he, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[285]))) = bz
	if bz == 0 {
		goto a
	}
	h = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	hn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	ho = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	hp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hp
	bA = Fn6818(m, b+84, b+288, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295]))) = bA
	if bA == 0 {
		goto a
	}
	t = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hs
	bB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bB
	ht = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	hv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[298])))
	hw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	bC = Fn6818(m, b+80, b+288, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[99])))
	hA = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[232])))
	hB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[302])))
	bD = Fn6818(m, b+76, b+288, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[303]))) = bD
	if bD == 0 {
		goto a
	}
	X = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	hG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[306])))
	hH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[307])))
	bE = Fn6818(m, b+72, b+288, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[308]))) = bE
	if bE == 0 {
		goto a
	}
	Y = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hI
	jz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jz
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	hL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[311])))
	hM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[312])))
	bF = Fn6818(m, b+68, b+288, hK, hL, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[313]))) = bF
	if bF == 0 {
		goto a
	}
	j = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	hV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	hW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	bG = Fn6818(m, b+64, b+288, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317]))) = bG
	if bG == 0 {
		goto a
	}
	u = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hX
	bH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bH
	hY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[319])))
	bI = Fn6818(m, b+60, b+288, h2, bH, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[320]))) = bI
	if bI == 0 {
		goto a
	}
	E = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	h9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[322])))
	ia = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[323])))
	bJ = Fn6818(m, b+56, b+288, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[324]))) = bJ
	if bJ == 0 {
		goto a
	}
	at = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[99])))
	ie = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[200])))
	ig = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[326])))
	bK = Fn6818(m, b+52, b+288, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[327]))) = bK
	if bK == 0 {
		goto a
	}
	e = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = il
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bL
	im = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = im
	in = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = in
	io = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	iu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	iv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
	bM = Fn6818(m, b+48, b+288, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330]))) = bM
	if bM == 0 {
		goto a
	}
	au = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	iz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[332])))
	iA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[333])))
	bN = Fn6818(m, b+44, b+288, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[334]))) = bN
	if bN == 0 {
		goto a
	}
	v = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iD
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bO
	iE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	iG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[336])))
	iH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[337])))
	bP = Fn6818(m, b+40, b+288, iF, iG, iH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[338]))) = bP
	if bP == 0 {
		goto a
	}
	Z = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iI
	jA = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = jA
	iJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	iL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[340])))
	iM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[341])))
	bQ = Fn6818(m, b+36, b+288, iK, iL, iM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[342]))) = bQ
	if bQ == 0 {
		goto a
	}
	p = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	iU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[344])))
	iV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[345])))
	bR = Fn6818(m, b+32, b+288, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[346]))) = bR
	if bR == 0 {
		goto a
	}
	aa = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[99])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[349])))
	bS = Fn6818(m, b+28, b+288, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[350]))) = bS
	if bS == 0 {
		goto a
	}
	av = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[99])))
	i5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[200])))
	i6 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[256])))
	bT = Fn6818(m, b+24, b+288, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[352]))) = bT
	if bT == 0 {
		goto a
	}
	ab = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	jb = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	jc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
	bU = Fn6818(m, b+20, b+288, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[354]))) = bU
	if bU == 0 {
		goto a
	}
	ac = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	jh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[232])))
	ji = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[357])))
	bV = Fn6818(m, b+16, b+288, jg, jh, ji, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[358]))) = bV
	if bV == 0 {
		goto a
	}
	aw = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[200])))
	jn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[360])))
	bW = Fn6818(m, b+12, b+288, jl, jm, jn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[361]))) = bW
	if bW == 0 {
		goto a
	}
	ad = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	js = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[204])))
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[363])))
	bX = Fn6818(m, b+8, b+288, jr, js, jt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[364]))) = bX
	if bX == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		ax = 0
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	ay = 0
	if bZ == ay {
		b2 = ay
		goto c
	}
	ax = ay
b:
	m.G0 = b + 352
	return ax
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = b2
	goto b
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		ax = aA
		goto b
	}
	az = -1
	b1 = b0 + az
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		ax = az
		goto b
	}
	b2 = az
	goto c
}
func Fn8938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, fn, b, G, aR, aS, bK, aT, bL, aU, bM, aV, bN, aW, bO, aX int32
	var bP, aY, bQ, aZ, bR, a0, bS, a1, fo, fp, bT, fq, af, bU, ag, bV int32
	var fr, bW, fs, bX, ah, bY, ft, bZ, fu, b0, ai, b1, fv, b2, fw, b3 int32
	var aj, b4, fx, b5, fy, b6, ak, b7, fz, b8, fA, b9, al, ca, fB, cb int32
	var fC, cc, am, fD, a2, fE, a3, cd, a4, ce, a5, cf, a6, cg, a7, ch int32
	var a8, ci, a9, cj, ba, ck, bb, cl, cm, fF, an, cn, bc, co, fG, cp int32
	var fH, cq, bd, cr, fI, cs, fJ, ct, be, cu, fK, cv, fL, cw, bf, cx int32
	var fM, cy, fN, cz, bg, cA, fO, cB, fP, cC, bh, cD, fQ, cE, fR, cF int32
	var H, fS, cG, cH, fT, fU, fV, c, f, I, J, K, L, N, bi, i int32
	var cI, fW, O, fX, fY, bj, fZ, f0, f1, f2, cJ, k, f3, f4, f5, f6 int32
	var f7, bk, cK, cL, cM, cN, f8, f9, cO, ga, gb, P, cP, cQ, cR, gc int32
	var Q, gd, ge, bl, gf, gg, gh, gi, cS, l, gj, gk, gl, gm, gn, bm int32
	var cT, cU, cV, cW, v, cX, gp, R, gq, gr, bn, gs, gt, gu, gv, gw int32
	var S, gx, gy, bo, gz, gA, gB, gC, cY, n, gD, gE, gF, gG, gH, bp int32
	var cZ, c0, c1, c2, bq, c3, gI, T, gJ, gK, br, gL, gM, gN, gO, o int32
	var gP, gQ, gR, gS, gT, bs, c4, c5, U, c6, c7, gU, w, c8, gV, gW int32
	var j, c9, da, db, dc, gX, gY, gZ, g0, V, dd, de, df, dg, dh, di int32
	var dj, dk, g1, bt, dl, g2, g3, ao, dm, dn, g4, g5, bu, do, g6, g7 int32
	var ap, g8, dp, g9, dq, dr, ha, hb, hc, hd, ds, dt, du, p, he, hf int32
	var hg, hh, hi, bv, dv, dw, dx, hj, W, hk, hl, bw, hm, hn, ho, hp int32
	var q, hq, hr, hs, ht, hu, bx, dy, dz, dA, hv, X, hw, hx, by, hy int32
	var hz, hA, hB, r, hC, hD, hE, hF, hG, bz, dB, dC, Y, dD, dE, hH int32
	var x, dF, hI, hJ, u, dG, dH, dI, hK, hL, hM, hN, Z, dJ, dK, dL int32
	var dM, dN, dO, h, dP, dQ, dR, hO, hP, hQ, hR, dS, dT, hS, hT, bA int32
	var dU, hU, hV, dV, hW, hX, dW, dX, bB, aq, dY, bC, g, dZ, hY, bD int32
	var hZ, aa, d0, d1, h0, h1, h2, d2, s, h3, h4, bE, bF, d3, d4, d5 int32
	var d6, ab, y, d7, d8, h5, h6, ar, d9, ea, eb, ec, ed, ee, ef, z int32
	var eg, h7, h8, h9, as, eh, ei, ej, ek, el, em, ia, ib, ic, en, id int32
	var bG, ie, ac, eo, ep, ig, ih, ii, eq, t, ij, ik, bH, bI, er, es int32
	var et, eu, ad, ev, A, ew, at, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var au, av, aw, eG, eH, B, C, D, d, e, eI, E, F, eJ, eK, ax int32
	var eL, eM, ay, eN, eO, az, eP, eQ, aA, eR, eS, aB, eT, eU, aC, eV int32
	var eW, aD, eX, eY, aE, eZ, e0, aF, e1, e2, e3, aG, il, im, in, aH int32
	var e4, e5, aI, e6, e7, aJ, e8, e9, aK, fa, fb, aL, fc, fd, aM, fe int32
	var ff, aN, fg, fh, aO, fi, fj, aP, fk, fl, fm, ae int32
	var aQ, io, ip, iq, ir, is int64
	_, _, _, _, _ = fS, fV, hd, hR, in
	bJ = 0
	fn = m.G0
	b = fn - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aQ
	G = m.G1
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	if l3 == bJ {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto r
	}
	if aR == 0 {
		goto S
	}
	switch l2 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 9:
		goto aV
	default:
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 10658
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 24710
	fS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aX
	}
	cG = H + 5792
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	if l2 < 2 {
		goto aZ
	}
	cH = 9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	fT = m.G10
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_Format(m, fU, H+98279, b)
	a = m.M
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto s
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto s
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ == 0 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e8 {
		goto t
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	if e9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aK == 0 {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fa {
		goto u
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fc {
		goto v
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fd
	if fd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fe {
		goto w
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ff
	if ff != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aN == 0 {
		goto x
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fh
	if fh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aO == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aP == 0 {
		goto z
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fk {
		goto z
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fl
	if fl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	fm = m.G1
	Fn8843(m, fm+10637, 187, fm+1735)
	a = m.M
	ae = 0
h:
	m.G0 = b + 192
	return ae
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aH == 0 {
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG + 10658
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG + 24710
	il = m.G10
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, aG+98279, b+64)
	a = m.M
	goto r
f:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	i = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a1:
	fW = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[371])))
	fX = m.G5
	if O != fX {
		goto a2
	}
	fY = m.G5
	if f != fY {
		goto i
	}
A:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	cO = 191
	ga = m.G25
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	P = Fn8842(m, gb, b+100, -2147483647)
	a = m.M
	if P == cN {
		d = c
		e = cO
		goto a
	}
	Fn8899(m, P, 0)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cP {
		d = c
		e = cO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cQ
	cR = 191
	if cQ == 0 {
		B = c
		C = P
		D = cR
		goto e
	}
	d = c
	e = cR
a:
	eI = m.G1
	Fn8843(m, eI+10637, e, eI+1735)
	a = m.M
	E = d
	F = 0
ad:
	if E == 0 {
		goto B
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		goto B
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ax == 0 {
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eL {
		goto C
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eM
	if eM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ay == 0 {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eN {
		goto D
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eO
	if eO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aA == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB == 0 {
		goto G
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto G
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aC == 0 {
		goto H
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eV {
		goto H
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	if eW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aD == 0 {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aE == 0 {
		goto J
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eZ {
		goto J
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e0
	if e0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aF == 0 {
		ae = F
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e1 {
		ae = F
		goto h
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e2
	if e2 != 0 {
		ae = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	ae = F
	goto h
S:
	switch l2 + -2 {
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
		goto aj
	case 6:
		goto ak
	case 7:
		goto a3
	default:
		goto aW
	}
T:
	a1 = 0
	fo = m.G1
	fp = Fn8889(m, l3, l1+l2<<2, b+96, a1, b+144, l2, aR, fo+10658, a1)
	a = m.M
	if fp < a1 {
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bT != 0 {
		ag = bT
		goto a4
	}
	fq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[370])))
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	ag = af
a4:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV != 0 {
		ah = bV
		goto a6
	}
	fr = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < bW {
		goto a7
	}
	fs = m.G5
	*(*int32)(unsafe.Add(a, uint32(fs))) = bW + 1
a7:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	ah = bX
a6:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bY != 0 {
		ai = bY
		goto a8
	}
	ft = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < bZ {
		goto a9
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = bZ + 1
a9:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	ai = b0
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b1 != 0 {
		aj = b1
		goto ba
	}
	fv = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < b2 {
		goto bb
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = b2 + 1
bb:
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	aj = b3
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 != 0 {
		ak = b4
		goto bc
	}
	fx = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < b5 {
		goto bd
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = b5 + 1
bd:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	ak = b6
bc:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b7 != 0 {
		al = b7
		goto be
	}
	fz = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b8 {
		goto bf
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b8 + 1
bf:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	al = b9
be:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ca != 0 {
		am = ca
		goto bg
	}
	fB = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cb {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cb + 1
bh:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cc
	am = cc
bg:
	if 1 < uint32(l2) {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if fD == 0 {
		e3 = l2
		goto ac
	}
	a2 = l2 + 1
	if a2 == 2 {
		c = ah
		f = ag
		I = ai
		J = aj
		K = ak
		L = al
		N = am
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b+144+a2<<2)))
	if fE == 0 {
		e3 = a2
		goto ac
	}
	c = ah
	f = ag
	I = ai
	J = aj
	K = ak
	L = al
	N = am
	goto f
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	goto T
V:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bR {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bR + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ
	goto U
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bQ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bQ + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	goto V
X:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bP {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	goto W
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bO {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bO + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	goto X
Z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aV
	goto Y
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bM {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bM + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	goto Z
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	goto aa
aV:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bK + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aS
	goto ab
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cl {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cl + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	cm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cm != 0 {
		bc = cm
		goto bt
	}
	fF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[370])))
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cn + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bc = an
bt:
	co = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if co != 0 {
		bd = co
		goto bv
	}
	fG = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < cp {
		goto bw
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = cp + 1
bw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	bd = cq
bv:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr != 0 {
		be = cr
		goto bx
	}
	fI = m.G5
	cs = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < cs {
		goto by
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cs + 1
by:
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	be = ct
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cu != 0 {
		bf = cu
		goto bz
	}
	fK = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cv {
		goto bA
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cv + 1
bA:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	bf = cw
bz:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cx != 0 {
		bg = cx
		goto bB
	}
	fM = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < cy {
		goto bC
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = cy + 1
bC:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	bg = cz
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cA != 0 {
		bh = cA
		goto bD
	}
	fO = m.G5
	cB = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cB {
		goto bE
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cB + 1
bE:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	bh = cC
bD:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cD != 0 {
		c = bd
		f = bc
		I = be
		J = bf
		K = bg
		L = bh
		N = cD
		goto f
	}
	fQ = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cE {
		goto bF
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cE + 1
bF:
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	c = bd
	f = bc
	I = be
	J = bf
	K = bg
	L = bh
	N = cF
	goto f
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a9
	goto ae
ag:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ci {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ci + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	goto af
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ch {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ch + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7
	goto ag
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cg + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	goto ah
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	goto ai
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ce {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ce + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto aj
a3:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	goto ak
aX:
	cG = H + 6863
	goto aY
aZ:
	cH = 2
	goto a0
K:
	d = g
	e = 213
	goto a
L:
	d = g
	e = 216
	goto a
e:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = B
	e = D
	goto a
bN:
	gc = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[370])))
	gd = m.G5
	if Q != gd {
		goto bO
	}
	ge = m.G5
	if f != ge {
		goto j
	}
M:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bP:
	v = 193
	cX = Fn8939(m, c)
	a = m.M
	if cX < 0 {
		h = v
		goto b
	}
	if cX == 0 {
		goto c
	}
	gp = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[373])))
	gq = m.G5
	if R != gq {
		goto bQ
	}
	gr = m.G5
	if c != gr {
		goto k
	}
c:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto N
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	hS = m.G5
	if c != hS {
		goto bR
	}
	hT = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[374])))
	dU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dU {
		dV = bA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dU + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[374])))
	dV = hV
bS:
	hW = m.G5
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	bB = hX
	aq = dV
bT:
	if 1073741823 < bB {
		g = aq
		goto d
	}
	dY = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		g = aq
		goto d
	}
	bC = aq
al:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = bC
d:
	dZ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[375])))
	bD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[376])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bD, hZ)
	a = m.M
	if aa == 0 {
		goto bU
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d0 {
		s = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d0 + 1
	s = aa
am:
	h3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h4 = m.G43
	if h3 == h4 {
		goto bV
	}
	ab = s
	y = 0
	d7 = b + 96 | 4
	d8 = -2147483644
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	ar = Fn8842(m, ab, d7, d8)
	a = m.M
	if y == 0 {
		goto O
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d9 {
		goto O
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ea
	if ea != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto an
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	if ar == 0 {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ef + 1
bX:
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z != 0 {
		goto bY
	}
	au = g
	av = i
	aw = 214
bZ:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		d = au
		e = aw
		goto a
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		d = au
		e = aw
		goto a
	}
	B = au
	C = av
	D = aw
	goto e
ap:
	if cM == 0 {
		goto bN
	}
	goto A
i:
	cJ = 190
	k = m.Env.PyObject_RichCompare(m, f, O, int32(2))
	a = m.M
	if k == 0 {
		d = c
		e = cJ
		goto a
	}
	f3 = m.G31
	if k == f3 {
		goto aq
	}
	f4 = m.G30
	if k == f4 {
		goto aq
	}
	f5 = m.G5
	if k != f5 {
		goto b0
	}
aq:
	f6 = m.G31
	bk = base.B2i32(k == f6)
b1:
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto ar
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if bk < 0 {
		d = c
		e = cJ
		goto a
	}
	cM = bk
	goto ap
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fZ = m.G35
	if bj == fZ {
		goto i
	}
	f0 = m.G36
	if bj != f0 {
		goto b2
	}
	if f == O {
		goto A
	}
	goto i
b2:
	f1 = m.G17
	if bj != f1 {
		goto i
	}
	if f == O {
		goto A
	}
	f2 = m.Env.PyUnicode_Equal(m, f, O)
	a = m.M
	cM = base.B2i32(f2 != 0)
	goto ap
b0:
	f7 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	bk = f7
	goto b1
b3:
	dR = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = m.G10
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, dR+24481, b+32)
	a = m.M
	au = c
	av = u
	aw = 196
	goto bZ
b:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		d = c
		e = h
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if dQ == 0 {
		B = c
		C = c
		D = h
		goto e
	}
	d = c
	e = h
	goto a
as:
	if dx == 0 {
		goto c
	}
	hj = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[374])))
	hk = m.G5
	if W != hk {
		goto b4
	}
	hl = m.G5
	if c == hl {
		goto c
	}
P:
	q = m.Env.PyObject_RichCompare(m, c, W, int32(3))
	a = m.M
	if q == 0 {
		h = v
		goto b
	}
	hq = m.G31
	if q == hq {
		goto at
	}
	hr = m.G30
	if q == hr {
		goto at
	}
	hs = m.G5
	if q != hs {
		goto b5
	}
at:
	ht = m.G31
	bx = base.B2i32(q == ht)
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto au
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	if bx < 0 {
		h = v
		goto b
	}
	dA = bx
b7:
	if dA == 0 {
		goto c
	}
	hv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[378])))
	hw = m.G5
	if X != hw {
		goto b8
	}
	hx = m.G5
	if c != hx {
		goto l
	}
	Y = 0
m:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if Y == 0 {
		goto N
	}
	hH = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[379])))
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dF + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	u = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto aw
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aw:
	if u != 0 {
		goto ca
	}
	d = c
	e = 196
	goto a
k:
	p = m.Env.PyObject_RichCompare(m, c, R, int32(3))
	a = m.M
	if p == 0 {
		h = v
		goto b
	}
	he = m.G31
	if p == he {
		goto ax
	}
	hf = m.G30
	if p == hf {
		goto ax
	}
	hg = m.G5
	if p != hg {
		goto cb
	}
ax:
	hh = m.G31
	bv = base.B2i32(p == hh)
cc:
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		goto ay
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	if bv < 0 {
		h = v
		goto b
	}
	dx = bv
	goto as
cd:
	gw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[381])))
	gx = m.G5
	if S != gx {
		goto ce
	}
	gy = m.G5
	if f != gy {
		goto n
	}
Q:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
cf:
	bq = 204
	c3 = Fn8939(m, c)
	a = m.M
	if c3 < 0 {
		h = bq
		goto b
	}
	if c3 == 0 {
		goto cg
	}
	gI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[373])))
	gJ = m.G5
	if T != gJ {
		goto ch
	}
	gK = m.G5
	if c != gK {
		goto o
	}
	U = 0
p:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto az
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if U == 0 {
		goto q
	}
	gU = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[382])))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c8 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = c8 + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	j = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483646), int32(0))
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c9 {
		goto aA
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = da
	if da != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	db = 207
	if j == 0 {
		d = c
		e = db
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gX = m.G17
	if dc == gX {
		goto cj
	}
	gY = m.G5
	if j != gY {
		goto ck
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	gZ = m.G25
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	V = Fn8842(m, g0, b+100, -2147483647)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto aB
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	df = 206
	if V == 0 {
		d = c
		e = df
		goto a
	}
	Fn8899(m, V, 0)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dg {
		d = c
		e = df
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dh
	di = 206
	if dh == 0 {
		B = c
		C = V
		D = di
		goto e
	}
	d = c
	e = di
	goto a
aC:
	if cV == 0 {
		goto cd
	}
	goto M
j:
	cS = 192
	l = m.Env.PyObject_RichCompare(m, f, Q, int32(2))
	a = m.M
	if l == 0 {
		d = c
		e = cS
		goto a
	}
	gj = m.G31
	if l == gj {
		goto aD
	}
	gk = m.G30
	if l == gk {
		goto aD
	}
	gl = m.G5
	if l != gl {
		goto cl
	}
aD:
	gm = m.G31
	bm = base.B2i32(l == gm)
cm:
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		goto aE
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	if bm < 0 {
		d = c
		e = cS
		goto a
	}
	cV = bm
	goto aC
bO:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gf = m.G35
	if bl == gf {
		goto j
	}
	gg = m.G36
	if bl != gg {
		goto cn
	}
	if f == Q {
		goto M
	}
	goto j
cn:
	gh = m.G17
	if bl != gh {
		goto j
	}
	if f == Q {
		goto M
	}
	gi = m.Env.PyUnicode_Equal(m, f, Q)
	a = m.M
	cV = base.B2i32(gi != 0)
	goto aC
cl:
	gn = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	bm = gn
	goto cm
bQ:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G35
	if bn == gs {
		goto k
	}
	gt = m.G36
	if bn != gt {
		goto co
	}
	if c == R {
		goto c
	}
	goto k
co:
	gu = m.G17
	if bn != gu {
		goto k
	}
	if c == R {
		goto c
	}
	gv = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	dx = base.B2i32(gv == 0)
	goto as
ck:
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dr + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ha
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, dr+24481, b+48)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ds {
		d = c
		e = db
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dt
	du = 207
	if dt == 0 {
		B = c
		C = j
		D = du
		goto e
	}
	d = c
	e = du
	goto a
cp:
	g4 = m.G5
	if c == g4 {
		goto cq
	}
	g = c
	goto d
aF:
	if c1 == 0 {
		goto cp
	}
	goto Q
n:
	cY = 203
	n = m.Env.PyObject_RichCompare(m, f, S, int32(2))
	a = m.M
	if n == 0 {
		d = c
		e = cY
		goto a
	}
	gD = m.G31
	if n == gD {
		goto aG
	}
	gE = m.G30
	if n == gE {
		goto aG
	}
	gF = m.G5
	if n != gF {
		goto cr
	}
aG:
	gG = m.G31
	bp = base.B2i32(n == gG)
cs:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto aH
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aH:
	if bp < 0 {
		d = c
		e = cY
		goto a
	}
	c1 = bp
	goto aF
ce:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gz = m.G35
	if bo == gz {
		goto n
	}
	gA = m.G36
	if bo != gA {
		goto ct
	}
	if f == S {
		goto Q
	}
	goto n
ct:
	gB = m.G17
	if bo != gB {
		goto n
	}
	if f == S {
		goto Q
	}
	gC = m.Env.PyUnicode_Equal(m, f, S)
	a = m.M
	c1 = base.B2i32(gC != 0)
	goto aF
cr:
	gH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bp = gH
	goto cs
q:
	g1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[373])))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		ao = bt
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dl + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[373])))
	ao = g3
cu:
	dm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dm {
		g = ao
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dn
	if dn == 0 {
		bC = ao
		goto al
	}
	g = ao
	goto d
cg:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto q
o:
	o = m.Env.PyObject_RichCompare(m, c, T, int32(3))
	a = m.M
	if o == 0 {
		h = bq
		goto b
	}
	gP = m.G31
	if o == gP {
		goto aI
	}
	gQ = m.G30
	if o == gQ {
		goto aI
	}
	gR = m.G5
	if o != gR {
		goto cv
	}
aI:
	gS = m.G31
	bs = base.B2i32(o == gS)
cw:
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto aJ
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	if bs < 0 {
		h = bq
		goto b
	}
	U = bs
	goto p
ch:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = m.G35
	if br == gL {
		goto o
	}
	gM = m.G36
	if br != gM {
		goto cx
	}
	if c != T {
		goto o
	}
	U = 0
	goto p
cx:
	gN = m.G17
	if br != gN {
		goto o
	}
	if c == T {
		U = 0
		goto p
	}
	gO = m.Env.PyUnicode_Equal(m, c, T)
	a = m.M
	U = base.B2i32(gO == 0)
	goto p
cv:
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bs = gT
	goto cw
cq:
	g5 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[373])))
	do = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < do {
		ap = bu
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = do + 1
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[373])))
	ap = g7
cy:
	g8 = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dp {
		g = ap
		goto d
	}
	g9 = m.G5
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = dq
	if dq != 0 {
		g = ap
		goto d
	}
	bC = ap
	goto al
cb:
	hi = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bv = hi
	goto cc
b4:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hm = m.G35
	if bw == hm {
		goto P
	}
	hn = m.G36
	if bw != hn {
		goto cz
	}
	if c == W {
		goto c
	}
	goto P
cz:
	ho = m.G17
	if bw != ho {
		goto P
	}
	if c == W {
		goto c
	}
	hp = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	dA = base.B2i32(hp == 0)
	goto b7
b5:
	hu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bx = hu
	goto b6
l:
	r = m.Env.PyObject_RichCompare(m, c, X, int32(3))
	a = m.M
	if r == 0 {
		h = v
		goto b
	}
	hC = m.G31
	if r == hC {
		goto aK
	}
	hD = m.G30
	if r == hD {
		goto aK
	}
	hE = m.G5
	if r != hE {
		goto cA
	}
aK:
	hF = m.G31
	bz = base.B2i32(r == hF)
cB:
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	if bz < 0 {
		h = v
		goto b
	}
	Y = bz
	goto m
b8:
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G35
	if by == hy {
		goto l
	}
	hz = m.G36
	if by != hz {
		goto cC
	}
	if c != X {
		goto l
	}
	Y = 0
	goto m
cC:
	hA = m.G17
	if by != hA {
		goto l
	}
	if c == X {
		Y = 0
		goto m
	}
	hB = m.Env.PyUnicode_Equal(m, c, X)
	a = m.M
	Y = base.B2i32(hB == 0)
	goto m
cA:
	hG = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bz = hG
	goto cB
ca:
	dI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hK = m.G17
	if dI == hK {
		goto cD
	}
	hL = m.G5
	if u != hL {
		goto b3
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	hM = m.G25
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	Z = Fn8842(m, hN, b+100, -2147483647)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aM:
	dL = 195
	if Z == 0 {
		d = c
		e = dL
		goto a
	}
	Fn8899(m, Z, 0)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dM {
		d = c
		e = dL
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dN
	dO = 195
	if dN == 0 {
		B = c
		C = Z
		D = dO
		goto e
	}
	d = c
	e = dO
	goto a
bR:
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(dW <= 1073741823) {
		g = c
		goto d
	}
	dX = dW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dX
	bB = dX
	aq = c
	goto bT
bU:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto cE
	}
	h0 = m.G11
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, d1, h1)
	a = m.M
	if h2 == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	d2 = Fn8849(m, bD)
	a = m.M
	if d2 == 0 {
		goto K
	}
	s = d2
	goto am
bV:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d3 + 1
cF:
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d4 + 1
cG:
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto aN
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	ab = bE
	y = bF
	d7 = b + 96
	d8 = 5
	goto bW
bY:
	eg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eg + 1
cH:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	as = m.Env.PyObject_VectorcallMethod(m, h9, b+96, int32(-2147483646), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto aO
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aO:
	ej = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ej {
		goto aP
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aP:
	if as == 0 {
		d = g
		e = 214
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto aQ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[384])))
	ic = m.Env.PyObject_SetItem(m, i, ib, g)
	a = m.M
	if !(0 <= ic) {
		d = g
		e = 215
		goto a
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[375])))
	bG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[385])))
	ie = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, id, bG, ie)
	a = m.M
	if ac == 0 {
		goto cI
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		t = ac
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eo + 1
	t = ac
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ik = m.G43
	if ij == ik {
		goto cJ
	}
	ad = t
	ev = b + 96 | 4
	A = 0
	ew = -2147483643
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	at = Fn8842(m, ad, ev, ew)
	a = m.M
	if A == 0 {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ez {
		goto aS
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eA
	if eA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if at == 0 {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eB {
		goto aT
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eC
	if eC != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aT:
	eD = m.G5
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE <= 1073741823 {
		goto cL
	}
	E = g
	F = eD
	goto ad
cI:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto cM
	}
	ig = m.G11
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, ep, ih)
	a = m.M
	if ii == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	eq = Fn8849(m, bG)
	a = m.M
	if eq == 0 {
		goto L
	}
	t = eq
	goto aR
cJ:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < er {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = er + 1
cN:
	es = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < es {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = es + 1
cO:
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	ad = bH
	ev = b + 96
	A = bI
	ew = 6
	goto cK
cL:
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = eE + 1
	E = g
	F = eF
	goto ad
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fE, b, bc, fF, bd, be, bS, bf, bT, bg, bU, bh, bV, fG, fH, bW int32
	var fI, bX, fJ, bY, az, bZ, fK, aA, b0, aB, fL, bi, fM, bj, aC, b1 int32
	var b2, aD, b3, bk, bl, bm, b4, bn, b5, fN, b6, fO, b7, bo, fP, aE int32
	var b8, Y, fQ, b9, ca, fR, fS, fT, g, S, T, d, cb, cc, cd, fU int32
	var fV, ce, fW, cf, fX, fY, U, fZ, f0, cg, f1, ch, ci, cj, ck, f2 int32
	var bp, f3, Z, cl, cm, f4, f5, f6, cn, f7, bq, f8, co, cp, cq, aa int32
	var f9, cr, cs, ct, cu, cv, cw, ga, br, gb, ab, cx, cy, gc, gd, ge int32
	var cz, gf, bs, gg, F, gh, gi, aF, aG, cA, cB, cC, cD, ac, cE, V int32
	var cF, ad, cG, cH, cI, cJ, cK, gj, cL, cM, cN, cO, ae, c, cP, gk int32
	var gl, gm, cQ, gn, cR, gp, gq, e, gr, cS, cT, gs, gt, gu, gv, gw int32
	var cU, cV, cW, H, cX, gx, bt, cY, gy, gz, q, cZ, gA, bu, gB, af int32
	var c0, c1, gC, gD, gE, c2, gF, bv, gG, I, gH, c3, gI, c4, gJ, gK int32
	var J, gL, c5, c6, c7, aH, gM, c8, c9, da, gN, db, gO, dc, gP, gQ int32
	var t, gR, gS, dd, gT, de, gU, gV, df, gW, gX, gY, gZ, dg, g0, dh int32
	var bw, g1, aI, di, dj, dk, dl, dm, g2, g3, dn, ag, do, dp, g4, dq int32
	var dr, ds, ah, ai, k, g5, dt, g6, du, g7, g8, f, g9, dv, ha, hb int32
	var hc, hd, he, dw, dx, dy, K, dz, hf, bx, dA, hg, hh, i, dB, hi int32
	var by, hj, aj, dC, dD, hk, hl, hm, hn, bz, ho, dE, L, hp, dF, hq int32
	var dG, hr, hs, N, ht, dH, dI, dJ, hu, dK, dL, dM, dN, dO, ak, hv int32
	var bA, O, hw, dP, bB, dQ, bC, dR, hx, P, j, l, dS, hy, W, hz int32
	var hA, dT, Q, dU, dV, dW, hB, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, aJ, d7, d8, d9, hC, ea, hD, eb, aK, aL, R, G, hE, ec, hF int32
	var hG, hH, hI, hJ, bD, hK, ed, bE, ee, hL, ef, bF, eg, hM, hN, bG int32
	var eh, al, hO, hP, bH, hQ, hR, hS, hT, hU, ei, u, hV, hW, hX, hY int32
	var hZ, bI, ej, ek, h0, el, h1, h2, h3, h4, bJ, h5, em, h6, bK, h7 int32
	var am, en, eo, h8, h9, ia, ib, ic, ep, n, o, eq, aM, er, es, et int32
	var eu, ev, ew, X, ex, ey, aN, ez, eA, eB, aO, eC, eD, eE, aP, eF int32
	var eG, eH, aQ, eI, eJ, eK, eL, eM, eN, eO, eP, h, id, eQ, ie, eR int32
	var ig, ih, bL, ii, bM, ij, eS, ik, bN, eT, il, r, s, im, in, eU int32
	var aR, eV, io, ip, iq, eW, ir, aS, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, v, w, x, bO, bP, bQ, bR, aT, aU, aV, aW, aX, aY, an int32
	var ao, ap, aq, ar, as, aZ, e7, e8, y, z, A, p, B, C, D, a0 int32
	var e9, fa, a1, fb, fc, is, at, au, a2, E, av, aw, fd, fe, ff, fg int32
	var fh, fi, fj, fk, a3, fl, fm, a4, fn, fo, a5, fp, fq, a6, fr, fs int32
	var ft, a7, it, iu, iv, a8, fu, fv, a9, fw, fx, ba, fy, fz, bb, fA int32
	var fB, fC, ax, ay int32
	var fD, iw, ix int64
	_, _, _ = fQ, fT, iv
	fE = m.G0
	b = fE - 128
	m.G0 = b
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fD
	bc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fF
	iw = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto q
	}
	if bd == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 70586
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 24710
	fQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b9 = Y + 5792
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 2 {
		goto aQ
	}
	ca = 4
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, Y+98279, b)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fw {
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fx
	if fx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	fC = m.G1
	Fn9254(m, fC+70566, 270, fC+1766)
	a = m.M
	ax = b
	ay = 0
j:
	m.G0 = ax + 128
	return ay
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fu {
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 70586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 24710
	it = m.G10
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, a7+98279, b+32)
	a = m.M
	goto q
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cd + 1
aT:
	fU = m.G5
	if g != fU {
		goto aU
	}
	fV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[389])))
	fW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cf == 0 {
		goto aV
	}
	fX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, T, ce)
	a = m.M
	U = fX
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	fZ = m.G1
	f0 = m.G5
	if U != 0 {
		goto aX
	}
	cg = 0
	y = cg
	z = d
	A = f0
	p = b
	B = cg
	C = fZ + 1766
	D = 292
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if a0 == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if a1 == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	is = m.G1
	Fn9254(m, is+70566, D, C)
	a = m.M
	at = y
	au = z
	a2 = A
	E = p
	av = 0
	aw = B
aY:
	if aw == 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fd {
		goto w
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fe
	if fe != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if au == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+96))
	if a3 == 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if a4 == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if a5 == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if a6 == 0 {
		ax = E
		ay = av
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fr {
		ax = E
		ay = av
		goto j
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fs
	if fs != 0 {
		ax = E
		ay = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ax = E
	ay = av
	goto j
T:
	bj = 0
	switch l2 + -2 {
	case 0:
		bk = bj
		bl = bj
		goto aa
	case 1:
		b2 = bj
		goto ab
	case 2:
		goto aZ
	default:
		goto aN
	}
U:
	fG = m.G1
	fH = Fn9343(m, l3, l1+l2<<2, b+64, b+96, l2, bd, fG+70586)
	a = m.M
	if fH < 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bW != 0 {
		az = bW
		goto a0
	}
	fI = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < bX {
		goto a1
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bX + 1
a1:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	az = bY
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bZ != 0 {
		aB = bZ
		goto a2
	}
	fK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[390])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	aB = aA
a2:
	if 1 < uint32(l2) {
		g = az
		S = aB
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fL == 0 {
		ft = l2
		goto Y
	}
	bi = l2 + 1
	if bi == 2 {
		g = az
		S = aB
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+96+bi<<2)))
	if fM == 0 {
		ft = bi
		goto Y
	}
	g = az
	S = aB
	goto e
V:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	goto U
W:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto V
X:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	goto W
aM:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bS + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	goto X
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	if bk != 0 {
		bo = bk
		goto ba
	}
	fN = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < b6 {
		goto bb
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = b6 + 1
bb:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	bo = b7
ba:
	if bl != 0 {
		g = bo
		S = bl
		goto e
	}
	fP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[390])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	g = bo
	S = aE
	goto e
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b3 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	bk = aD
	bl = b2
	goto aa
aZ:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b2 = aC
	goto ab
aO:
	b9 = Y + 6863
	goto aP
aQ:
	ca = 2
	goto aR
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aZ == 0 {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e7 {
		goto C
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e8
	if e8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	y = ar
	z = an
	A = ao
	p = b
	B = as
	C = ap
	D = aq
	goto a
k:
	an = d
	ao = g
	ap = aW
	aq = aX
	ar = aY
	as = 0
	goto f
ac:
	cP = 0
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+87)))
	if gl&16 == cP {
		goto bf
	}
	ai = cP
	k = d
bg:
	g5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[391])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if du == 0 {
		goto bh
	}
	g7 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	f = g7
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	g9 = m.G1
	dv = 303
	if f != 0 {
		goto bj
	}
	bO = c
	bP = g9 + 1766
	bQ = dv
	bR = 0
ad:
	an = k
	ao = bO
	ap = bP
	aq = bQ
	ar = bR
	as = ai
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = ae
	goto ac
ae:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	ae = cN
	goto g
aU:
	ck = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[392])))
	bp = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[393])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bp, f3)
	a = m.M
	if Z == 0 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	aa = Z
bm:
	f9 = m.G1
	cr = m.Env.PyObject_IsInstance(m, g, aa)
	a = m.M
	if cr != -1 {
		goto bn
	}
	aW = f9 + 1766
	aX = 293
	aY = 0
	goto k
aV:
	fY = m.Env.PyObject_GetAttr(m, T, ce)
	a = m.M
	U = fY
	goto aW
aX:
	f1 = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ch {
		ae = U
		goto g
	}
	ci = m.G5
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj == 0 {
		cN = U
		cO = ci
		goto ae
	}
	ae = U
	goto g
bk:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto af
	}
	f4 = m.G11
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cm, f5)
	a = m.M
	if f6 != 0 {
		goto bo
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	f7 = m.G1
	co = cn
	cp = f7 + 1766
	cq = 293
bp:
	y = 0
	z = d
	A = g
	p = b
	B = co
	C = cp
	D = cq
	goto a
af:
	bq = Fn9257(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	f8 = m.G1
	if bq != 0 {
		aa = bq
		goto bm
	}
	co = 0
	cp = f8 + 1766
	cq = 293
	goto bp
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	if cr != cu {
		c = g
		goto ac
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[392])))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[393])))
	gb = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ga, br, gb)
	a = m.M
	if ab == cv {
		goto bq
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	F = ab
bs:
	gh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = m.G43
	if gh == gi {
		goto bt
	}
	ac = F
	cE = b + 68
	V = 0
	cF = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	ad = Fn9246(m, ac, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if V == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gj = m.G1
	if ad != 0 {
		goto bv
	}
	aW = gj + 1766
	aX = 294
	aY = cI
	goto k
bq:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ai
	}
	gc = m.G11
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cy, gd)
	a = m.M
	if ge != 0 {
		goto bw
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cz
	gf = m.G1
	aW = gf + 1766
	aX = 294
	aY = cz
	goto k
ai:
	bs = Fn9257(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	gg = m.G1
	if bs != 0 {
		F = bs
		goto bs
	}
	aW = gg + 1766
	aX = 294
	aY = 0
	goto k
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bt:
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cA + 1
bx:
	cB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cB {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cB + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	ac = aG
	cE = b + 64
	V = aF
	cF = 2
	goto bu
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		ae = ad
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		ae = ad
		goto g
	}
	cN = ad
	cO = g
	goto ae
l:
	an = d
	ao = c
	ap = aT
	aq = aU
	ar = aV
	as = q
	goto f
bf:
	gm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[394])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cR == 0 {
		goto bz
	}
	gp = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	e = gp
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	gr = m.G1
	cS = 0
	cT = 296
	if e != 0 {
		goto bB
	}
	an = d
	ao = c
	ap = gr + 1766
	aq = cT
	ar = cS
	as = 0
	goto f
bz:
	gq = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	e = gq
	goto bA
bB:
	gs = m.G31
	if e == gs {
		goto ak
	}
	gt = m.G30
	if e == gt {
		goto ak
	}
	gu = m.G5
	if e != gu {
		goto bC
	}
ak:
	gv = m.G31
	cW = base.B2i32(e == gv)
bD:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW != 0 {
		goto bE
	}
	if 1073741823 < H {
		goto al
	}
	cX = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[395])))
	cY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cY {
		q = bt
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cY + 1
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[395])))
	q = gz
am:
	cZ = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[392])))
	bu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[389])))
	gB = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bu, gB)
	a = m.M
	if af == 0 {
		goto bF
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c0 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	I = af
bH:
	gH = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[396])))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if c4 == 0 {
		goto bI
	}
	gJ = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, I, c3)
	a = m.M
	J = gJ
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	gL = m.G1
	c5 = 297
	if J != 0 {
		goto bK
	}
	aT = gL + 1766
	aU = c5
	aV = cS
	goto l
bC:
	gw = m.G1
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cU <= cV {
		cW = cV
		goto bD
	}
	an = d
	ao = c
	ap = gw + 1766
	aq = cT
	ar = 0
	as = cU
	goto f
bE:
	if H < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	q = e
	goto am
bL:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	if H == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto E
bF:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto an
	}
	gC = m.G11
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c1, gD)
	a = m.M
	if gE != 0 {
		goto bM
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	gF = m.G1
	y = c2
	z = d
	A = c
	p = b
	B = q
	C = gF + 1766
	D = 297
	goto a
an:
	bv = Fn9257(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	gG = m.G1
	if bv != 0 {
		I = bv
		goto bH
	}
	y = 0
	z = d
	A = c
	p = b
	B = q
	C = gG + 1766
	D = 297
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, I, c3)
	a = m.M
	J = gK
	goto bJ
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	gM = m.G1
	c8 = Fn9380(m, q, J)
	a = m.M
	if !(aH <= c8) {
		aT = gM + 1766
		aU = c5
		aV = aH
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	if c8 == 0 {
		goto bN
	}
	gN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[397])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dc == 0 {
		goto bO
	}
	gP = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, d, db)
	a = m.M
	t = gP
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	gR = m.G1
	if t != 0 {
		goto bQ
	}
	aT = gR + 1766
	aU = 298
	aV = aH
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ai = q
	k = ah
	goto bg
aq:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ds
	goto h
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dn = 0
	ag = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483645), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g4 = m.G1
	if ag != 0 {
		goto bS
	}
	aT = g4 + 1766
	aU = 300
	aV = dn
	goto l
bO:
	gQ = m.Env.PyObject_GetAttr(m, d, db)
	a = m.M
	t = gQ
	goto bP
bQ:
	gS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[398])))
	gT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if de == 0 {
		goto bT
	}
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+15237)
	a = m.M
	if gV != 0 {
		goto as
	}
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, t, dd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if df != 0 {
		aI = df
		goto at
	}
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto as
	}
	gX = m.G1
	gY = m.G12
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+46857)
	a = m.M
as:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	g0 = m.G1
	y = dg
	z = d
	A = c
	p = b
	B = q
	C = g0 + 1766
	D = 298
	goto a
at:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto au
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		ah = aI
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl == 0 {
		ds = aI
		goto aq
	}
	ah = aI
	goto h
bT:
	dh = 0
	bw = m.Env.PyObject_Call(m, t, dd, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	g1 = m.G1
	if bw != 0 {
		aI = bw
		goto at
	}
	y = dh
	z = d
	A = c
	p = b
	B = q
	C = g1 + 1766
	D = 298
	goto a
bS:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		ah = ag
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	if dr != 0 {
		ah = ag
		goto h
	}
	ds = ag
	goto aq
bh:
	g8 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	f = g8
	goto bi
bj:
	ha = m.G31
	if f == ha {
		goto av
	}
	hb = m.G30
	if f == hb {
		goto av
	}
	hc = m.G5
	if f != hc {
		goto bU
	}
av:
	hd = m.G31
	dy = base.B2i32(f == hd)
bV:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if dy != 0 {
		goto bW
	}
	if 1073741823 < K {
		goto aw
	}
	dz = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hf = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[395])))
	dA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dA {
		i = bx
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dA + 1
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[395])))
	i = hh
ax:
	dB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[392])))
	by = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[389])))
	hj = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hi, by, hj)
	a = m.M
	if aj == 0 {
		goto bX
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dC {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	L = aj
bZ:
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[396])))
	hq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dG == 0 {
		goto b0
	}
	hr = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, L, dF)
	a = m.M
	N = hr
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	ht = m.G1
	dH = 304
	if N != 0 {
		goto b2
	}
	v = c
	w = ht + 1766
	x = dH
b:
	bO = v
	bP = w
	bQ = x
	bR = i
	goto ad
bU:
	he = m.G1
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bV
	}
	bO = c
	bP = he + 1766
	bQ = dv
	bR = dw
	goto ad
bW:
	if K < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	i = f
	goto ax
b3:
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	if K == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto F
bX:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto ay
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dD, hl)
	a = m.M
	if hm != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hn = m.G1
	dE = hn + 1766
b5:
	y = i
	z = k
	A = c
	p = b
	B = ai
	C = dE
	D = 304
	goto a
ay:
	bz = Fn9257(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	ho = m.G1
	if bz != 0 {
		L = bz
		goto bZ
	}
	dE = ho + 1766
	goto b5
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b0:
	hs = m.Env.PyObject_GetAttr(m, L, dF)
	a = m.M
	N = hs
	goto b1
b2:
	dI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dI {
		goto az
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	if dJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	hu = m.G1
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	dL = Fn9363(m, i, N)
	a = m.M
	if !(dK <= dL) {
		v = c
		w = hu + 1766
		x = dH
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dO
	if dL == dO {
		h = c
		goto d
	}
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bA = hv
b6:
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	if O == 0 {
		goto b7
	}
	hw = m.G5
	if O != hw {
		goto b8
	}
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dP != 0 {
		bA = dP
		goto b6
	}
	bB = 0
	P = bB
	j = bB
	l = bB
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		W = k
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = hy
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[399])))
	dT = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hA, b+64, int32(-2147483645), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	if W == dT {
		goto G
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto G
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	hB = m.G1
	if Q == dW {
		goto cb
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dX {
		goto aB
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	if j == dZ {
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
	if P == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if l == 0 {
		h = c
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		h = c
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 == 0 {
		eP = c
		goto aC
	}
	h = c
d:
	id = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[400])))
	ie = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eR == 0 {
		goto cc
	}
	ig = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, T, eQ)
	a = m.M
	bL = ig
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	ii = m.G1
	if bL != 0 {
		goto ce
	}
	v = h
	w = ii + 1766
	x = 311
	goto b
b8:
	dQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dQ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ + 1
cf:
	bC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
cg:
	hx = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	j = bC
	l = hx
	goto b9
aC:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = eP
	goto d
cb:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d6
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ == d6 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	hC = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	hD = m.G85
	eb = 306
	if ea != 0 {
		goto ch
	}
	n = hC + 1766
	o = eb
c:
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = P
	if aM == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if l == 0 {
		v = c
		w = n
		x = o
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		v = c
		w = n
		x = o
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		v = c
		w = n
		x = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = c
	w = n
	x = o
	goto b
M:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == eB {
		goto O
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto O
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == eE {
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = P
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	if aQ == eI {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	if j == 0 {
		goto R
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if l != 0 {
		goto ci
	}
	h = X
	goto d
ch:
	if Q != 0 {
		goto cj
	}
	aK = 306
ck:
	if Q != 0 {
		goto cl
	}
	aL = hB + 1766
cm:
	R = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	G = *(*int32)(unsafe.Add(a, uint32(hD)))
	if R == G {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hE)+84))
	if ec&67108864 == 0 {
		goto cn
	}
	hF = Fn9387(m, R, G)
	a = m.M
	bG = hF
aE:
	if bG != 0 {
		goto m
	}
	n = aL
	o = aK
	goto c
cj:
	aK = 0
	goto ck
cl:
	aL = 0
	goto cm
m:
	eh = m.G1
	Fn9254(m, eh+70566, aK, aL)
	a = m.M
	Fn9361(m, ak, b+116, b+124, b+120)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[395])))
	hO = m.G5
	if al != hO {
		goto co
	}
	hP = m.G5
	if i != hP {
		goto n
	}
S:
	em = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[392])))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[401])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bK, h7)
	a = m.M
	if am == 0 {
		goto cp
	}
	en = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < en {
		X = am
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = en + 1
	X = am
	goto M
cn:
	hG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < hH {
		goto o
	}
	if -1 < ec {
		goto o
	}
	hI = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if hI&1073741824 == 0 {
		goto o
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if hJ&64 == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bD == 0 {
		goto cq
	}
	hK = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= ed {
		goto cr
	}
	n = hK + 1766
	o = eb
	goto c
o:
	hN = m.Env.PyErr_GivenExceptionMatches(m, R, G)
	a = m.M
	bG = hN
	goto aE
cq:
	bF = R
cs:
	if bF == 0 {
		goto ct
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if eg == G {
		goto m
	}
	bF = eg
	goto cs
cr:
	bE = bD + 16
	ee = ed
cu:
	hL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hL == G {
		goto m
	}
	ef = ee + -1
	if ef != 0 {
		bE = bE + 4
		ee = ef
		goto cu
	}
	n = aL
	o = aK
	goto c
ct:
	hM = m.G14
	bG = base.B2i32(G == hM)
	goto aE
aF:
	if el == 0 {
		goto S
	}
	h1 = m.Env.PyThreadState_Get(m)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9277(m, h1, h2, h3, h4)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	h5 = m.G1
	n = h5 + 1766
	o = 309
	goto c
n:
	hU = m.G1
	ei = 308
	u = m.Env.PyObject_RichCompare(m, i, al, int32(3))
	a = m.M
	if u != 0 {
		goto cv
	}
	n = hU + 1766
	o = ei
	goto c
co:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hQ = m.G35
	if bH == hQ {
		goto n
	}
	hR = m.G36
	if bH != hR {
		goto cw
	}
	if i == al {
		goto S
	}
	goto n
cw:
	hS = m.G17
	if bH != hS {
		goto n
	}
	if i == al {
		goto S
	}
	hT = m.Env.PyUnicode_Equal(m, i, al)
	a = m.M
	el = base.B2i32(hT == 0)
	goto aF
cv:
	hV = m.G31
	if u == hV {
		goto aG
	}
	hW = m.G30
	if u == hW {
		goto aG
	}
	hX = m.G5
	if u != hX {
		goto cx
	}
aG:
	hY = m.G31
	bI = base.B2i32(u == hY)
cy:
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	h0 = m.G1
	if 0 <= bI {
		el = bI
		goto aF
	}
	n = h0 + 1766
	o = ei
	goto c
cx:
	hZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bI = hZ
	goto cy
cp:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aI
	}
	h8 = m.G1
	h9 = m.G11
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, eo, ia)
	a = m.M
	if ib != 0 {
		goto cz
	}
	n = h8 + 1766
	o = 310
	goto c
aI:
	ic = m.G1
	ep = Fn9257(m, bK)
	a = m.M
	if ep != 0 {
		X = ep
		goto M
	}
	n = ic + 1766
	o = 310
	goto c
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ci:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(eN <= 1073741823) {
		h = X
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		h = X
		goto d
	}
	eP = X
	goto aC
cc:
	ih = m.Env.PyObject_GetAttr(m, T, eQ)
	a = m.M
	bL = ih
	goto cd
ce:
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	ij = m.G1
	if bM == 0 {
		y = i
		z = k
		A = h
		p = b
		B = ai
		C = ij + 1766
		D = 311
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		bN = bM
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eS + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bN = ik
cA:
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = k
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		r = bN
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eT + 1
	il = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = il
cB:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G20
	if im != in {
		goto cC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eU <= aR {
		goto aJ
	}
	if aR <= eU>>1 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eV + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR + 1
	io = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(io+aR<<2))) = r
p:
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e1 {
		goto aL
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e2
	if e2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		e6 = e3
		goto cE
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e6 = e5
cE:
	at = i
	au = k
	a2 = h
	E = b
	av = e6
	aw = ai
	goto aY
cC:
	eW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aS = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483646), int32(0))
	a = m.M
	if aS != 0 {
		goto cF
	}
	v = h
	w = eW + 1766
	x = 311
	goto b
aJ:
	ip = m.G1
	iq = m.Env.PyList_Append(m, s, r)
	a = m.M
	if 0 <= iq {
		goto p
	}
	v = h
	w = ip + 1766
	x = 311
	goto b
cF:
	eX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eX {
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eY
	if eY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
}
