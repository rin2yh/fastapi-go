//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p35"
	"unsafe"
)

func Fn454(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G30
	d = m.G31
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ + 41444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ + 30144
	gh = m.G10
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aZ+122397, b+16)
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
	Fn388(m, gc+41433, 6441, gc+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9 + 41444
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9 + 30144
	i0 = m.G10
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, a9+122397, b+48)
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
	am = *(*int32)(unsafe.Add(a, uint32(cg+888548+ch<<2)+uint32(_consts[5])))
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
	af = Fn399(m, ao, cx, cy)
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
	gI = Fn782(m, d, cE)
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
	Fn388(m, fF+41433, l, fF+2351)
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
	gl = Fn524(m, l3, bY, b+80, br, b+112, l2, aY, gk+41444, br)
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
	gg = Fn524(m, l3, bY, b+80, bl, b+112, l2, aY, gf+41444, bl)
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
	Fn388(m, ck+41433, 6441, ck+2351)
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
	Fn388(m, cH+41433, 6459, cH+2351)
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
	cs = Fn410(m, bw)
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
	hl = Fn782(m, d, ds)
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
	W = *(*int32)(unsafe.Add(a, uint32(cZ+888548+c0<<2)+uint32(_consts[15])))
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
	at = Fn793(m, g7, g6+88, g8, C, g9, ha, hb)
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
	Fn388(m, dh+32539, a2, dh+2351)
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
	aC = Fn399(m, aB, e7, e6)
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
	aE = Fn590(m, aC, iX, fi)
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
	F = Fn626(m, z, ah, 0)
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
	hF = Fn782(m, d, dL)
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
	hu = Fn782(m, d, dz)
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
	dB = Fn590(m, X, hw, dA)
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
	ia = Fn782(m, d, ej)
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
	dJ = Fn423(m, hB)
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
	hV = Fn782(m, d, d0)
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
	E = Fn782(m, n, Y)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = eb + 30210
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2
		h3 = m.G10
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, eb+29915, b)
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
	er = Fn423(m, iq)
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
	ix = Fn782(m, d, ey)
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
	iG = Fn782(m, d, eF)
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
	a3 = Fn626(m, F, ai, eS)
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
	e1 = Fn410(m, bP)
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
	fh = Fn410(m, bS)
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
	fp = Fn399(m, aF, fn, fo)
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
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, iy, b, cI, by, bz, cJ, bA, cK, iz, iA, cL, iB, cM, iC, cN int32
	var a4, iD, bB, iE, bC, cO, bD, cP, iF, cQ, iG, cR, a5, iH, iI, iJ int32
	var a6, bE, h, cS, cT, cU, cV, iK, bF, iL, aA, cW, cX, iM, iN, iO int32
	var cY, bG, R, iP, cZ, iQ, c0, iR, iS, p, c1, c2, c3, iT, iU, bH int32
	var bI, c4, c5, c6, c7, c8, ai, aB, c9, iV, da, db, dc, dd, c, bJ int32
	var a7, iW, bK, S, iX, de, bL, df, bM, dg, iY, aj, q, r, dh, iZ int32
	var i0, i1, bN, aC, di, dj, dk, dl, dm, dn, i2, bO, i3, aD, do, dp int32
	var i4, i5, i6, bP, T, i7, dq, i8, dr, i9, ja, U, ds, dt, du, bQ int32
	var dv, dw, dx, dy, dz, jb, bR, jc, aE, dA, dB, jd, je, jf, dC, s int32
	var dD, jg, bS, jh, aF, dE, dF, ji, jj, jk, bT, bU, dG, V, jl, dH int32
	var jm, dI, jn, jo, W, dJ, dK, dL, dM, jp, jq, a8, dN, dO, dP, dQ int32
	var dR, dS, bV, dT, dU, dV, jr, bW, js, aG, dW, dX, jt, ju, jv, dY int32
	var t, jw, dZ, jx, d0, jy, jz, k, bX, d1, d2, jA, aH, jB, jC, bY int32
	var jD, jE, jF, u, jG, jH, jI, jJ, jK, bZ, d3, d4, d5, jL, aI, d6 int32
	var d7, d8, d9, ea, jM, b0, jN, aJ, eb, ec, jO, jP, jQ, ed, v, jR int32
	var ee, jS, ef, jT, jU, X, eg, eh, ei, ej, jV, b1, jW, aK, ek, el int32
	var jX, jY, jZ, em, w, j0, en, j1, eo, j2, j3, Y, ep, eq, er, es int32
	var j4, j5, aL, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, j6 int32
	var b2, j7, aM, eF, eG, j8, j9, ka, b3, Z, kb, eH, kc, eI, kd, ke int32
	var H, b4, b5, eJ, eK, eL, kf, b6, kg, aN, eM, eN, kh, ki, kj, b7 int32
	var aa, kk, eO, kl, eP, km, kn, ak, eQ, eR, eS, eT, ko, kp, aO, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, al, e4, kq, kr, ks, kt, ku int32
	var kv, kw, e5, e6, e7, e8, e9, fa, fb, kx, b8, ky, aP, fc, fd, kz int32
	var kA, kB, fe, x, kC, ff, kD, fg, kE, kF, ab, fh, fi, fj, fk, kG int32
	var b9, kH, aQ, fl, fm, kI, kJ, kK, fn, y, kL, fo, kM, fp, kN, kO int32
	var ac, fq, fr, fs, ft, fu, kP, kQ, aR, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, kR, ca, kS, aS, fF, fG, kT, kU, kV, fH, cb, ad, kW int32
	var fI, kX, fJ, kY, kZ, ae, fK, fL, cc, fM, fN, fO, cd, ce, am, fP int32
	var k0, k1, fQ, fR, fS, fT, a9, I, k2, fU, k3, fV, k4, k5, z, J int32
	var fW, fX, k6, fY, k7, fZ, k8, k9, f0, cf, la, lb, lc, ld, f1, cg int32
	var ch, i, f2, f3, f4, le, lf, f5, f6, ba, f7, lg, f8, bb, f9, ga int32
	var aT, lh, li, lj, lk, ci, gb, gc, ll, lm, ln, gd, aU, ge, aV, gf int32
	var aW, aX, gg, gh, l, gi, gj, cj, lo, ck, an, aY, gk, gl, gm, gn int32
	var lp, gp, gq, lq, lr, ls, gr, gs, lt, lu, gt, gu, gv, gw, gx, n int32
	var j, bc, cl, lv, lw, gy, cm, gz, A, gA, lx, cn, gB, ly, lz, gC int32
	var gD, gE, gF, gG, gH, af, ao, ap, gI, lA, lB, gJ, aZ, gK, gL, gM int32
	var gN, gO, gP, gQ, lC, lD, lE, lF, lG, gR, a0, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, co, cp, bd, g5, g6, g7, g8, a1 int32
	var cq, aq, ar, g9, cr, ha, hb, hc, cs, d, e, f, g, ct, cu, cv int32
	var cw, cx, cy, be, hd, he, hf, hg, hh, hi, cz, bf, bg, hj, hk, hl int32
	var hm, B, C, D, E, F, o, hn, bh, ho, hp, hq, hr, hs, bi, ht int32
	var hu, hv, hw, hx, hy, lH, ag, K, lI, hz, lJ, lK, lL, lM, lN, cA int32
	var hA, cB, hB, lO, hC, cC, hD, lP, lQ, cD, hE, hF, hG, lR, lS, bj int32
	var hH, hI, hJ, hK, hL, as, bk, bl, lT, lU, bm, hM, hN, hO, hP, hQ int32
	var hR, cE, G, hS, bn, hT, hU, hV, hW, hX, hY, hZ, h0, L, N, O int32
	var P, Q, bo, h1, h2, ah, at, au, av, a2, bp, h3, h4, bq, h5, h6 int32
	var h7, lV, h8, cF, h9, cG, ia, ib, ic, aw, ax, ay, az, id, ie, ig int32
	var ih, ii, ij, br, ik, il, bs, im, in, bt, io, ip, iq, bu, lW, lX int32
	var lY, bv, ir, is, bw, it, iu, bx, iv, iw, ix, a3 int32
	var lZ, l4 int64
	_, _, _, _, _, _, _, _ = iJ, ks, lk, ln, ls, lE, lU, lY
	cH = 0
	iy = m.G0
	b = iy - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	cI = m.G1
	lZ = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l4
	if l3 == cH {
		goto W
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by < 0 {
		goto u
	}
	if by == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5 + 14838
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5 + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a5 + 30144
	iH = m.G10
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = m.Env.PyErr_Format(m, iI, a5+122397, b+80)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bw == 0 {
		goto v
	}
	it = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < it {
		goto v
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iu
	if iu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bx == 0 {
		goto w
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iv {
		goto w
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iw
	if iw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	ix = m.G1
	Fn3437(m, ix+14797, 340, ix+976)
	a = m.M
	a3 = 0
i:
	m.G0 = b + 192
	return a3
u:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bv == 0 {
		goto h
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ir {
		goto h
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = is
	if is != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu + 14838
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu + 30144
	lW = m.G10
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, bu+122397, b+112)
	a = m.M
	goto u
j:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cU + 1
bu:
	cV = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[38])))
	bF = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[39])))
	iL = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bF, iL)
	a = m.M
	if aA == 0 {
		goto bv
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cW + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	R = aA
bx:
	iP = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[39])))
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if c0 == 0 {
		goto by
	}
	iR = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, R, cZ)
	a = m.M
	p = iR
bz:
	if p == 0 {
		goto aa
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c2
	if c2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	iT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iU = m.G43
	if iT == iU {
		goto bA
	}
	c8 = b + 164
	ai = c3
	aB = p
	c9 = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	iV = Fn3427(m, aB, c8, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iV
	if ai == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	dc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dc {
		goto ac
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dd
	if dd != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ac:
	c = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if c != 0 {
		goto bC
	}
	bJ = 0
	ah = bJ
	at = h
	au = bJ
	av = bJ
	a2 = 346
k:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bp == 0 {
		goto y
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		goto y
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bq == 0 {
		goto z
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h5 {
		goto z
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h6
	if h6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
z:
	h7 = m.G1
	Fn3437(m, h7+14797, a2, h7+976)
	a = m.M
	if ah != 0 {
		goto bD
	}
	aw = 0
	ax = at
	ay = au
	az = av
ad:
	if ay == 0 {
		goto A
	}
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto A
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	ig = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ig {
		goto B
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ih
	if ih != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if ax == 0 {
		goto C
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ii {
		goto C
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ij
	if ij != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if br == 0 {
		goto D
	}
	ik = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ik {
		goto D
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = il
	if il != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs == 0 {
		goto E
	}
	im = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < im {
		goto E
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = in
	if in != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		a3 = aw
		goto i
	}
	io = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < io {
		a3 = aw
		goto i
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ip
	if ip != 0 {
		a3 = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	a3 = aw
	goto i
W:
	if l2 != 2 {
		goto bt
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cO {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cP {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cP + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bD
	iF = m.G31
	cQ = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < cQ {
		goto bG
	}
	iG = m.G31
	*(*int32)(unsafe.Add(a, uint32(iG))) = cQ + 1
bG:
	cR = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cR
	a6 = cR
	goto j
X:
	iz = m.G1
	iA = Fn3632(m, l3, l1+l2<<2, b+160, b+144, l2, by, iz+14838)
	a = m.M
	if iA < 0 {
		goto u
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cL != 0 {
		a4 = cL
		goto bH
	}
	iB = m.G31
	cM = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < cM {
		goto bI
	}
	iC = m.G31
	*(*int32)(unsafe.Add(a, uint32(iC))) = cM + 1
bI:
	cN = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cN
	a4 = cN
bH:
	if 1 < uint32(l2) {
		a6 = a4
		goto j
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if iD == 0 {
		iq = l2
		goto Z
	}
	bB = l2 + 1
	if bB == 2 {
		a6 = a4
		goto j
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b+144+bB<<2)))
	if iE == 0 {
		iq = bB
		goto Z
	}
	a6 = a4
	goto j
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cK + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	goto X
bs:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bz
	goto Y
ae:
	if 1073741823 < cG {
		goto af
	}
	ic = cG + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ic
	if ic != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
af:
	aw = h9
	ax = h8
	ay = ia
	az = ib
	goto ad
c:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bo == 0 {
		ah = L
		at = N
		au = O
		av = P
		a2 = Q
		goto k
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h1 {
		ah = L
		at = N
		au = O
		av = P
		a2 = Q
		goto k
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = h2
	if h2 != 0 {
		ah = L
		at = N
		au = O
		av = P
		a2 = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ah = L
	at = N
	au = O
	av = P
	a2 = Q
	goto k
ag:
	h0 = 0
	L = h0
	N = h
	O = h0
	P = hZ
	Q = 346
	goto c
aa:
	hZ = 0
	goto ag
bv:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto ah
	}
	iM = m.G11
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, cX, iN)
	a = m.M
	if iO != 0 {
		goto bL
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cY
	hZ = cY
	goto ag
ah:
	bG = Fn3440(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	if bG == 0 {
		goto aa
	}
	R = bG
	goto bx
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
by:
	iS = m.Env.PyObject_GetAttr(m, R, cZ)
	a = m.M
	p = iS
	goto bz
bA:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < c4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = c4 + 1
bM:
	c5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < c5 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = c5 + 1
bN:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c6 {
		goto ai
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c7
	if c7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	c8 = b + 160
	ai = bI
	aB = bH
	c9 = 2
	goto bB
bC:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bK = iW
bO:
	S = *(*int32)(unsafe.Add(a, uint32(bK)))
	if S == 0 {
		goto bP
	}
	iX = m.G5
	if S != iX {
		goto bQ
	}
bP:
	de = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if de != 0 {
		bK = de
		goto bO
	}
	bL = 0
	aj = bL
	q = bL
	r = bL
bR:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bS:
	iZ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iZ
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	bN = 0
	aC = m.Env.PyObject_VectorcallMethod(m, i1, b+160, int32(-2147483646), bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aC
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aC != 0 {
		goto bT
	}
	dk = 0
	d = dk
	e = bN
	f = dk
	g = 348
a:
	ct = d
	cu = e
	cv = h
	cw = 0
	cx = f
	cy = g
ak:
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if be == 0 {
		goto F
	}
	hd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hd {
		goto F
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = he
	if he != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	B = cu
	C = ct
	D = cv
	E = cw
	F = cx
	o = cy
d:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hn
	bh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bh == hn {
		goto G
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ho {
		goto G
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hp
	if hp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hq
	if C == hq {
		goto H
	}
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hr {
		goto H
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	if hs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bi == 0 {
		goto I
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ht {
		goto I
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hu
	if hu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hv
	if B == hv {
		goto J
	}
	hw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hw {
		goto J
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hx
	if hx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	hy = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	lH = m.G70
	if hy == 0 {
		G = o
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	K = *(*int32)(unsafe.Add(a, uint32(lH)))
	if ag == K {
		goto K
	}
	lI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(lI)+84))
	if hz&67108864 == 0 {
		goto bU
	}
	lJ = Fn3633(m, ag, K)
	a = m.M
	cD = lJ
al:
	if cD == 0 {
		G = o
		goto e
	}
K:
	hE = m.G1
	Fn3437(m, hE+14797, o, hE+976)
	a = m.M
	Fn3634(m, a7, b+180, b+184, b+188)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hF {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hF + 1
bV:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hG
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	bj = m.Env.PyObject_VectorcallMethod(m, lS, b+160, int32(-2147483647), hG)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hH {
		goto am
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hI
	if hI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if bj != 0 {
		goto bW
	}
	G = 371
e:
	hS = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = aj
	if bn == 0 {
		goto L
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hT {
		goto L
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU
	if hU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
L:
	if q == 0 {
		goto M
	}
	hV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hV {
		goto M
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hW
	if hW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if r == 0 {
		L = c
		N = D
		O = E
		P = F
		Q = G
		goto c
	}
	hX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hX {
		L = c
		N = D
		O = E
		P = F
		Q = G
		goto c
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hY
	if hY != 0 {
		L = c
		N = D
		O = E
		P = F
		Q = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	L = c
	N = D
	O = E
	P = F
	Q = G
	goto c
bQ:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = df + 1
bX:
	bM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dg + 1
bY:
	iY = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	aj = S
	q = bM
	r = iY
	goto bR
an:
	hm = 0
	B = hm
	C = hm
	D = h
	E = hj
	F = hk
	o = hl
	goto d
l:
	hj = bf
	hk = 0
	hl = bg
	goto an
N:
	bf = 0
	bg = cz
	goto l
ao:
	cz = 350
	goto N
ap:
	hi = 0
	B = hf
	C = hi
	D = h
	E = hg
	F = hi
	o = hh
	goto d
bT:
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	dn = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[38])))
	bO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[42])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i2, bO, i3)
	a = m.M
	if aD == 0 {
		goto bZ
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = do + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	T = aD
b1:
	i7 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[43])))
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if dr == 0 {
		goto b2
	}
	i9 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, T, dq)
	a = m.M
	U = i9
b3:
	if U != 0 {
		goto b4
	}
	ds = 0
	d = ds
	e = bN
	f = ds
	g = 350
	goto a
bZ:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b5
	}
	i4 = m.G11
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, dp, i5)
	a = m.M
	if i6 == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	bP = Fn3440(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bP
	if bP == 0 {
		goto ao
	}
	T = bP
	goto b1
b2:
	ja = m.Env.PyObject_GetAttr(m, T, dq)
	a = m.M
	U = ja
	goto b3
b4:
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto ar
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	dv = Fn3656(m, bE, U)
	a = m.M
	if !(bQ <= dv) {
		hf = U
		hg = bQ
		hh = 350
		goto ap
	}
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
as:
	if dv == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dy + 1
b6:
	dz = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[38])))
	bR = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[44])))
	jc = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, jb, bR, jc)
	a = m.M
	if aE == 0 {
		goto b7
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dA {
		s = aE
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dA + 1
	s = aE
at:
	dD = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[38])))
	bS = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[39])))
	jh = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jg, bS, jh)
	a = m.M
	if aF == 0 {
		goto b8
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dE {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aF
	V = aF
ca:
	jl = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[45])))
	jm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dI == 0 {
		goto cb
	}
	jn = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, V, dH)
	a = m.M
	W = jn
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	dJ = 351
	if W == 0 {
		ha = s
		hb = dJ
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dK {
		goto av
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dL
	if dL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	a8 = m.Env.PyObject_VectorcallMethod(m, jq, b+160, int32(-2147483644), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto ax
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	dR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bV
	if a8 == bV {
		aq = bV
		ar = dJ
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dT {
		goto O
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dU
	if dU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
O:
	dV = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[38])))
	bW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[47])))
	js = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jr, bW, js)
	a = m.M
	if aG == 0 {
		goto cd
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dW {
		t = aG
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW + 1
	t = aG
az:
	jw = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[48])))
	jx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if d0 == 0 {
		goto ce
	}
	jy = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, t, dZ)
	a = m.M
	k = jy
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	bX = 355
	if k == 0 {
		aq = t
		ar = bX
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto aA
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	jA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[49])))
	jB = m.G5
	if aH != jB {
		goto cg
	}
	jC = m.G5
	if k != jC {
		goto m
	}
	aI = 1
n:
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d8
	if aI == d8 {
		goto ch
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + 1
ci:
	ea = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[38])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[39])))
	jN = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jM, b0, jN)
	a = m.M
	if aJ == 0 {
		goto cj
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eb {
		v = aJ
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eb + 1
	v = aJ
aC:
	jR = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[50])))
	jS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if ef == 0 {
		goto ck
	}
	jT = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, v, ee)
	a = m.M
	X = jT
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	if X != 0 {
		goto cm
	}
	eg = 0
	B = c
	C = v
	D = h
	E = eg
	F = eg
	o = 356
	goto d
aD:
	cs = 0
	d = cs
	e = cs
	f = cs
	g = 351
	goto a
au:
	hc = 0
	d = ha
	e = hc
	f = hc
	g = hb
	goto a
aE:
	cr = 0
	d = cr
	e = cr
	f = cr
	g = 355
	goto a
b:
	g9 = 0
	d = g9
	e = aq
	f = g9
	g = ar
	goto a
b7:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto cn
	}
	jd = m.G11
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dB, je)
	a = m.M
	if jf == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	dC = Fn3440(m, bR)
	a = m.M
	if dC == 0 {
		goto aD
	}
	s = dC
	goto at
b8:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto aF
	}
	ji = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, dF, jj)
	a = m.M
	if jk != 0 {
		goto co
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bT
	d = s
	e = bT
	f = bT
	g = 351
	goto a
aF:
	bU = Fn3440(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bU
	if bU != 0 {
		V = bU
		goto ca
	}
	dG = 0
	d = s
	e = dG
	f = dG
	g = 351
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
cb:
	jo = m.Env.PyObject_GetAttr(m, V, dH)
	a = m.M
	W = jo
	goto cc
cd:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto cp
	}
	jt = m.G11
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, dX, ju)
	a = m.M
	if jv == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	dY = Fn3440(m, bW)
	a = m.M
	if dY == 0 {
		goto aE
	}
	t = dY
	goto az
ce:
	jz = m.Env.PyObject_GetAttr(m, t, dZ)
	a = m.M
	k = jz
	goto cf
f:
	cq = 0
	d = cq
	e = cq
	f = cq
	g = a1
	goto a
cq:
	jL = m.Env.PyUnicode_Equal(m, k, aH)
	a = m.M
	aI = base.B2i32(jL != 0)
	goto n
m:
	u = m.Env.PyObject_RichCompare(m, k, aH, int32(2))
	a = m.M
	if u == 0 {
		a1 = bX
		goto f
	}
	jG = m.G31
	if u == jG {
		goto aG
	}
	jH = m.G30
	if u == jH {
		goto aG
	}
	jI = m.G5
	if u != jI {
		goto cr
	}
aG:
	jJ = m.G31
	bZ = base.B2i32(u == jJ)
cs:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto aH
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	d5 = 0
	if bZ < d5 {
		aq = d5
		ar = bX
		goto b
	}
	aI = bZ
	goto n
cg:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jD = m.G35
	if bY == jD {
		goto m
	}
	jE = m.G36
	if bY != jE {
		goto ct
	}
	if k != aH {
		goto m
	}
	aI = 1
	goto n
ct:
	jF = m.G17
	if bY != jF {
		goto m
	}
	if k != aH {
		goto cq
	}
	aI = 1
	goto n
cr:
	jK = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bZ = jK
	goto cs
o:
	g8 = 0
	d = g8
	e = c
	f = g8
	g = 356
	goto a
aI:
	cz = 358
	goto N
aJ:
	hf = H
	hg = 0
	hh = 358
	goto ap
g:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e3
	al = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if al != 0 {
		goto cu
	}
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e4 + 8702
	kq = m.G15
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, e4+76502, b)
	a = m.M
	e7 = e3
cv:
	e8 = 0
	d = e8
	e = e7
	f = e8
	g = 360
	goto a
aK:
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	goto g
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
cw:
	eE = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[38])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[39])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, j6, b2, j7)
	a = m.M
	if aM == 0 {
		goto cx
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aM
	Z = aM
cz:
	kb = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[50])))
	kc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if eI == 0 {
		goto cA
	}
	kd = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, Z, eH)
	a = m.M
	H = kd
cB:
	b4 = 0
	b5 = 358
	if H == b4 {
		ha = b4
		hb = b5
		goto au
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto aL
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	eL = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[38])))
	b6 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[39])))
	kg = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kf, b6, kg)
	a = m.M
	if aN == 0 {
		goto cC
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eM {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	aa = aN
cE:
	kk = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[51])))
	kl = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if eP == 0 {
		goto cF
	}
	km = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, aa, eO)
	a = m.M
	ak = km
cG:
	if ak != 0 {
		goto cH
	}
	d = b4
	e = H
	f = 0
	g = b5
	goto a
cj:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto cI
	}
	jO = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ec, jP)
	a = m.M
	if jQ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	ed = Fn3440(m, b0)
	a = m.M
	if ed == 0 {
		goto o
	}
	v = ed
	goto aC
ck:
	jU = m.Env.PyObject_GetAttr(m, v, ee)
	a = m.M
	X = jU
	goto cl
cm:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto aM
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aM:
	ej = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[38])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[39])))
	jW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jV, b1, jW)
	a = m.M
	if aK == 0 {
		goto cJ
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ek {
		w = aK
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ek + 1
	w = aK
aN:
	j0 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[52])))
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eo == 0 {
		goto cK
	}
	j2 = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, w, en)
	a = m.M
	Y = j2
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	ep = 356
	if Y != 0 {
		goto cM
	}
	d = w
	e = c
	f = 0
	g = ep
	goto a
cJ:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto cN
	}
	jX = m.G11
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, el, jY)
	a = m.M
	if jZ == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	em = Fn3440(m, b1)
	a = m.M
	if em == 0 {
		goto o
	}
	w = em
	goto aN
cK:
	j3 = m.Env.PyObject_GetAttr(m, w, en)
	a = m.M
	Y = j3
	goto cL
cM:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto aO
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	es = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, j5, b+160, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto aP
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	ev = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ev {
		goto aQ
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ew
	if ew != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ey {
		goto aR
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ez
	if ez != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eA
	if aL == eA {
		aq = ex
		ar = ep
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eB {
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eC
	if eC == 0 {
		e2 = aL
		goto aK
	}
	goto g
cx:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto cO
	}
	j8 = m.G11
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, eG, j9)
	a = m.M
	if ka == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	b3 = Fn3440(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b3
	if b3 == 0 {
		goto aI
	}
	Z = b3
	goto cz
cA:
	ke = m.Env.PyObject_GetAttr(m, Z, eH)
	a = m.M
	H = ke
	goto cB
cC:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto cP
	}
	kh = m.G11
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, eN, ki)
	a = m.M
	if kj == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	b7 = Fn3440(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	if b7 == 0 {
		goto aJ
	}
	aa = b7
	goto cE
cF:
	kn = m.Env.PyObject_GetAttr(m, aa, eO)
	a = m.M
	ak = kn
	goto cG
cH:
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eQ {
		goto aS
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eR
	if eR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aS:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	eT = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, kp, b+160, int32(-2147483644), eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto aT
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eW {
		goto aU
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eX
	if eX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aU:
	eY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eY {
		goto aV
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eZ
	if eZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	if aO == 0 {
		a1 = b5
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e0 {
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e1
	if e1 != 0 {
		goto g
	}
	e2 = aO
	goto aK
aW:
	if e9 == 0 {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
cQ:
	fb = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[38])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[39])))
	ky = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kx, b8, ky)
	a = m.M
	if aP == 0 {
		goto cR
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fc {
		x = aP
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fc + 1
	x = aP
aX:
	kC = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[50])))
	kD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fg == 0 {
		goto cS
	}
	kE = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, x, ff)
	a = m.M
	ab = kE
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	fh = 361
	if ab != 0 {
		goto cU
	}
	d = c
	e = x
	f = 0
	g = fh
	goto a
cu:
	kt = m.G31
	if al == kt {
		goto aY
	}
	ku = m.G30
	if al == ku {
		goto aY
	}
	kv = m.G5
	if al != kv {
		goto cV
	}
aY:
	kw = m.G31
	e9 = base.B2i32(al == kw)
	goto aW
cV:
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if e5 <= e6 {
		e9 = e6
		goto aW
	}
	e7 = e5
	goto cv
aZ:
	g7 = 0
	d = c
	e = g7
	f = g7
	g = 361
	goto a
a0:
	g6 = 0
	d = c
	e = g6
	f = g6
	g = fh
	goto a
p:
	fE = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[38])))
	ca = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[39])))
	kS = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kR, ca, kS)
	a = m.M
	if aS == 0 {
		goto cW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fF {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fF + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	ad = aS
cY:
	kW = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[43])))
	kX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fJ == 0 {
		goto cZ
	}
	kY = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, ad, fI)
	a = m.M
	ae = kY
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	if ae != 0 {
		goto c1
	}
	cz = 364
	goto N
cR:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto c2
	}
	kz = m.G11
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fd, kA)
	a = m.M
	if kB == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	fe = Fn3440(m, b8)
	a = m.M
	if fe == 0 {
		goto aZ
	}
	x = fe
	goto aX
cS:
	kF = m.Env.PyObject_GetAttr(m, x, ff)
	a = m.M
	ab = kF
	goto cT
cU:
	fi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fi {
		goto a1
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fj
	if fj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	fk = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[38])))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[39])))
	kH = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kG, b9, kH)
	a = m.M
	if aQ == 0 {
		goto c3
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fl {
		y = aQ
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fl + 1
	y = aQ
a2:
	kL = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[54])))
	kM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kM)+72))
	if fp == 0 {
		goto c4
	}
	kN = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, y, fo)
	a = m.M
	ac = kN
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ac
	fq = 361
	if ac != 0 {
		goto c6
	}
	fr = 0
	B = y
	C = c
	D = h
	E = fr
	F = fr
	o = fq
	goto d
c3:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto c7
	}
	kI = m.G11
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_GivenExceptionMatches(m, fm, kJ)
	a = m.M
	if kK == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fn = Fn3440(m, b9)
	a = m.M
	if fn == 0 {
		goto a0
	}
	y = fn
	goto a2
c4:
	kO = m.Env.PyObject_GetAttr(m, y, fo)
	a = m.M
	ac = kO
	goto c5
c6:
	fs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fs {
		goto a3
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	if ft != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	fu = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	aR = m.Env.PyObject_VectorcallMethod(m, kQ, b+160, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto a4
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	fx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fx {
		goto a5
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fy
	if fy != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a5:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fA {
		goto a6
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fB
	if fB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if aR == 0 {
		hj = 0
		hk = fz
		hl = fq
		goto an
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto p
q:
	g5 = 0
	d = g5
	e = bd
	f = g5
	g = 364
	goto a
cW:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto a7
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fG, kU)
	a = m.M
	if kV != 0 {
		goto c8
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fH
	bd = fH
	goto q
a7:
	cb = Fn3440(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	if cb != 0 {
		ad = cb
		goto cY
	}
	bd = 0
	goto q
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
cZ:
	kZ = m.Env.PyObject_GetAttr(m, ad, fI)
	a = m.M
	ae = kZ
	goto c0
c1:
	fK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fK {
		goto a8
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fL
	if fL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a8:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	fM = Fn3656(m, bE, ae)
	a = m.M
	if fM < cc {
		bd = cc
		goto q
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fN {
		goto a9
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fO
	if fO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a9:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cd
	if fM == cd {
		gH = cd
		goto ba
	}
	ce = 0
	am = Fn3627(m, h, ce, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	if am != 0 {
		goto c9
	}
	bf = ce
	bg = 364
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gI {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gI + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gJ = 0
	aZ = m.Env.PyObject_VectorcallMethod(m, lB, b+160, int32(-2147483646), gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gK {
		goto bb
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gL
	if gL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if aZ != 0 {
		goto db
	}
	co = gJ
	cp = 368
bc:
	ct = 0
	cu = co
	cv = af
	cw = ao
	cx = ap
	cy = cp
	goto ak
ba:
	af = h
	ao = 0
	ap = gH
	goto r
c9:
	fP = 0
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[56])))
	fQ = m.Env.PySequence_Contains(m, am, k1)
	a = m.M
	if fQ < fP {
		bd = fP
		goto q
	}
	fR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fR {
		goto bd
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fS
	if fS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bd:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fT
	if fQ != 1 {
		gH = fT
		goto ba
	}
	a9 = 0
	I = Fn3627(m, h, a9, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == a9 {
		gG = a9
		goto be
	}
	k2 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[57])))
	k3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fV == 0 {
		goto dc
	}
	k4 = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, I, fU)
	a = m.M
	z = k4
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	J = 365
	if z == 0 {
		a1 = J
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		goto bf
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bf:
	k6 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[58])))
	k7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(k7)+64))
	if fZ == 0 {
		goto de
	}
	k8 = m.G1
	k9 = m.Env.Py_EnterRecursiveCall(m, k8+19140)
	a = m.M
	if k9 != 0 {
		goto P
	}
	f0 = 0
	cf = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, z, fY, f0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cf == f0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cf
	i = cf
dg:
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f2 {
		goto bg
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f3
	if f3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	le = m.G21
	if f4 == le {
		goto dh
	}
	lf = m.G20
	if f4 != lf {
		goto di
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f5 != 2 {
		aT = f5
		goto bh
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f7 {
		f8 = f6
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = f7 + 1
	lg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f8 = lg
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f9 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = f9 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	aW = ba
	aX = bb
bi:
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gg {
		n = aW
		j = aX
		goto s
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gh
	if gh == 0 {
		gv = i
		gw = aW
		gx = aX
		goto bj
	}
	n = aW
	j = aX
s:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	cl = Fn3627(m, h, 1, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cl
	if cl != 0 {
		goto dl
	}
	B = 0
	C = bc
	D = h
	E = n
	F = j
	o = 366
	goto d
be:
	bf = gG
	bg = 365
	goto l
dc:
	k5 = m.Env.PyObject_GetAttr(m, I, fU)
	a = m.M
	z = k5
	goto dd
de:
	cg = 0
	ch = m.Env.PyObject_Call(m, z, fY, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ch
	if ch == cg {
		gG = cg
		goto be
	}
	i = ch
	goto dg
P:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f1
	bf = f1
	bg = 365
	goto l
df:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto P
	}
	lb = m.G1
	lc = m.G12
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	m.Env.PyErr_SetString(m, ld, lb+55227)
	a = m.M
	goto P
bj:
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	n = gw
	j = gx
	goto s
di:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		a1 = J
		goto f
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gi {
		goto bk
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gj
	if gj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bk:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	lo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(lo)+112))
	an = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	if an == cj {
		gk = cj
		goto dm
	}
	aY = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aY
	if aY != 0 {
		goto dn
	}
	gk = 1
dm:
	gl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gl {
		goto bl
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bl:
	gn = 0
	lp = Fn3657(m)
	a = m.M
	if lp != 0 {
		aq = gn
		ar = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gk
	gp = m.G1
	if an != 0 {
		goto do
	}
	gq = 30144
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp + gq
	lq = m.G25
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, gp+59132, b+64)
	a = m.M
	gr = 0
	d = gr
	e = gn
	f = gr
	g = J
	goto a
dq:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	ge = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ge {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ge + 1
dr:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	gf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gf {
		aW = aU
		aX = aV
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gf + 1
	aW = aU
	aX = aV
	goto bi
bh:
	if aT < 3 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	lh = m.G1
	li = m.G25
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_Format(m, lj, lh+122481, b+32)
	a = m.M
	a1 = J
	goto f
dh:
	ga = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ga == 2 {
		goto dq
	}
	aT = ga
	goto bh
ds:
	ci = 0
	if aT < ci {
		aq = ci
		ar = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	gb = m.G1
	if aT == 1 {
		goto dt
	}
	gc = 30144
du:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gb + gc
	ll = m.G25
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_Format(m, lm, gb+59132, b+48)
	a = m.M
	gd = 0
	d = gd
	e = ci
	f = gd
	g = J
	goto a
dt:
	gc = 122975
	goto du
dn:
	gs = 0
	lt = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lu = Fn3658(m, lt, 2)
	a = m.M
	if gs <= lu {
		goto dv
	}
	d = l
	e = gs
	f = 0
	g = J
	goto a
do:
	gq = 122975
	goto dp
dv:
	gt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gt {
		n = an
		j = aY
		goto s
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gu
	if gu != 0 {
		n = an
		j = aY
		goto s
	}
	gv = l
	gw = an
	gx = aY
	goto bj
dl:
	lv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lw = m.G36
	if lv != lw {
		goto dw
	}
	gy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gy {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gy + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	gz = j
dy:
	A = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	if A == 0 {
		goto bm
	}
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gA {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gA + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	lx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[59])))
	gB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gB {
		gC = cn
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gB + 1
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[59])))
	gC = lz
dA:
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = gz
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gD {
		af = A
		ao = n
		ap = j
		goto r
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gE
	if gE != 0 {
		af = A
		ao = n
		ap = j
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	af = A
	ao = n
	ap = j
	goto r
bm:
	gF = 0
	ct = gF
	cu = gF
	cv = h
	cw = n
	cx = j
	cy = 366
	goto ak
dw:
	cm = m.Env.PyNumber_Long(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cm
	if cm == 0 {
		goto bm
	}
	gz = cm
	goto dy
db:
	gM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gM {
		goto bn
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gN
	if gN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gO + 1
dB:
	gP = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	if gP == 0 {
		gQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = gQ + 60991
		lC = m.G15
		lD = *(*int32)(unsafe.Add(a, uint32(lC)))
		lE = m.Env.PyErr_Format(m, lD, gQ+76502, b+16)
		a = m.M
		co = 0
		cp = 369
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gR = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, lG, b+160, int32(-2147483646), gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bo
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if a0 == 0 {
		co = gR
		cp = 369
		goto bc
	}
	gU = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gU {
		goto bp
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gV
	if gV != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bp:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gW
	if q == gW {
		goto Q
	}
	gX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gX {
		goto Q
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	if aj == 0 {
		goto R
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gZ {
		goto R
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g0
	if g0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g1 {
		goto S
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g2
	if g2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(g3 <= 1073741823) {
		aw = c
		ax = af
		ay = ao
		az = ap
		goto ad
	}
	g4 = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	h8 = af
	cF = c
	h9 = c
	cG = g4
	ia = ao
	ib = ap
	goto ae
bU:
	lK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+84))
	if -1 < lL {
		goto t
	}
	if -1 < hz {
		goto t
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if lM&1073741824 == 0 {
		goto t
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if lN&64 == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if cA == 0 {
		goto dC
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if hA < 1 {
		G = o
		goto e
	}
	cB = cA + 16
	hB = hA
dD:
	lO = *(*int32)(unsafe.Add(a, uint32(cB)))
	if lO == K {
		goto K
	}
	hC = hB + -1
	if hC == 0 {
		G = o
		goto e
	}
	cB = cB + 4
	hB = hC
	goto dD
t:
	lQ = m.Env.PyErr_GivenExceptionMatches(m, ag, K)
	a = m.M
	cD = lQ
	goto al
dC:
	cC = ag
dE:
	if cC == 0 {
		goto dF
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if hD != K {
		cC = hD
		goto dE
	}
	goto K
dF:
	lP = m.G14
	cD = base.B2i32(K == lP)
	goto al
bW:
	hJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hJ {
		goto bq
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hK
	if hK != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bq:
	hL = m.Env.PyThreadState_Get(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bl == 0 {
		goto br
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	if lT == as {
		goto br
	}
	lU = m.Env.PyException_SetTraceback(m, bl, as)
	a = m.M
br:
	bm = *(*int32)(unsafe.Add(a, uint32(hL)+88))
	*(*int32)(unsafe.Add(a, uint32(hL)+88)) = bl
	if bm == 0 {
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
T:
	if bk == 0 {
		goto U
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hO {
		goto U
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hP
	if hP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
U:
	if as == 0 {
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hQ {
		goto V
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hR
	if hR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
V:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cE
	G = 372
	goto e
bD:
	lV = *(*int32)(unsafe.Add(a, uint32(ah)))
	h8 = at
	cF = ah
	h9 = 0
	cG = lV
	ia = au
	ib = av
	goto ae
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, g5, b, c, g6, g7, g8, cq, cr, cs, g9, bB, ha, ak, ct, cu int32
	var hb, hc, hd, he, bC, hf, hg, bD, cv, cw, bE, cx, cy, hh, hi, hj int32
	var hk, hl, hm, Y, cz, cA, hn, cB, cC, ho, hp, cD, hq, hr, w, hs int32
	var ht, aN, aO, cE, cF, cG, cH, cI, al, cJ, Z, cK, aa, cL, cM, cN int32
	var cO, hu, cP, cQ, cR, hv, aP, cS, cT, bF, cU, cV, H, cW, cX, hw int32
	var hx, am, cY, cZ, hy, c0, c1, bG, c2, hz, bH, hA, an, c3, c4, hB int32
	var hC, hD, hE, bI, hF, x, hG, hH, aQ, aR, c5, c6, c7, c8, c9, ao int32
	var da, ab, db, bJ, dc, dd, de, df, hI, hJ, dg, bK, hK, dh, hL, hM int32
	var i, hN, hO, hP, ap, di, aS, dj, hQ, hR, hS, dk, hT, aT, dl, dm int32
	var dn, do, I, dp, dq, hU, hV, aq, dr, ds, hW, dt, du, hX, bL, y int32
	var hY, dv, ar, dw, aU, dx, hZ, as, aV, at, J, dy, dz, h0, h1, au int32
	var dA, dB, dC, dD, dE, dF, bM, dG, dH, av, dI, dJ, dK, aW, dL, dM int32
	var dN, aX, dO, dP, bN, dQ, h2, bO, h3, aw, dR, aY, dS, dT, dU, h4 int32
	var h5, h6, h7, bP, h8, bQ, bR, bS, ax, h9, ia, ib, ic, dV, aZ, dW int32
	var K, id, ie, q, dX, ig, ih, ii, ij, dY, dZ, d0, d1, ik, a0, ay int32
	var il, a1, im, in, l, d2, d3, io, ip, iq, d4, a2, d5, bT, d6, d7 int32
	var d8, d9, ea, ir, is, n, eb, it, iu, iv, iw, ec, ed, ee, ef, ix int32
	var eg, bU, iy, eh, iz, iA, o, bV, ei, bW, iB, iC, z, ej, bX, ek int32
	var el, em, en, bY, iD, iE, a3, eo, ep, eq, er, es, iF, iG, iH, iI int32
	var a4, h, p, j, k, iJ, iK, iL, iM, iN, t, iO, iP, a5, a6, et int32
	var eu, ev, ew, ex, az, bZ, ey, iQ, iR, L, ez, N, eA, eB, eC, eD int32
	var eE, iS, iT, A, iU, iV, u, iW, iX, a7, b0, eF, eG, eH, eI, aA int32
	var b1, eJ, eK, aB, eL, eM, eN, eO, eP, eQ, eR, a8, eS, b2, eT, iY int32
	var aC, eU, eV, eW, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, b3 int32
	var eX, eY, ja, jb, a9, B, b4, b5, aD, eZ, e0, e1, ba, e2, e3, e4 int32
	var bb, e5, e6, e7, jc, e8, jd, e9, je, O, ac, b6, b7, bc, fa, b8 int32
	var b9, ca, aE, v, fb, fc, fd, fe, jf, jg, jh, ji, jj, cb, ff, fg int32
	var jk, cc, jl, jm, jn, jo, jp, fh, jq, jr, js, jt, P, fi, fj, fk int32
	var fl, fm, fn, cd, ju, jv, jw, ad, ce, cf, fo, bd, jx, be, bf, fp int32
	var fq, fr, fs, ft, fu, ae, bg, bh, jy, jz, bi, fv, fw, fx, fy, fz int32
	var fA, af, r, jA, jB, jC, jD, ag, jE, jF, jG, C, jH, jI, bj, bk int32
	var fB, fC, fD, fE, ah, aF, fF, fG, jJ, jK, Q, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, jL, jM, R, fP, fQ, S, jN, fR, fS, cg, jO, jP, jQ int32
	var jR, bl, jS, fT, fU, T, fV, fW, fX, bm, jT, fY, U, jU, bn, ch int32
	var fZ, f0, f1, f2, ai, aG, f3, f4, f5, aH, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, jV, ci, D, jW, gf, aI, gg, bo, gh, jX, aJ, aK, bp int32
	var V, gi, gj, jY, jZ, aj, gk, gl, gm, gn, gp, gq, cj, gr, gs, aL int32
	var gt, gu, gv, bq, gw, gx, gy, br, gz, gA, j0, bs, gB, gC, bt, bu int32
	var bv, bw, gD, ck, cl, cm, aM, bx, s, gE, gF, gG, gH, j1, j2, j3 int32
	var j4, j5, cn, gI, gJ, gK, j6, co, j7, cp, W, j8, gL, j9, gM, ka int32
	var kb, kc, gN, kd, ke, kf, kg, X, gO, gP, kh, gQ, gR, gS, gT, ki int32
	var kj, kk, gU, gV, kl, d, e, f, by, gW, gX, E, F, G, bz, gY int32
	var gZ, bA, g0, g1, km, kn, ko, g2 int32
	var g3, g4 int64
	_ = jz
	g = 0
	g5 = m.G0
	b = g5 - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch g6 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	default:
		g2 = g
	}
bb:
	m.G0 = b + 64
	return g2
e:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g2 = ko
	goto bb
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto e
d:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bz == 0 {
		goto j
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gY {
		goto j
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gZ
	if gZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
j:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bA == 0 {
		goto k
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g0 {
		goto k
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g1
	if g1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
k:
	km = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if km == 0 {
		goto g
	}
	kn = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, kn+14236, F, G)
	a = m.M
	goto g
a:
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if by == 0 {
		E = d
		F = e
		G = f
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gW {
		E = d
		F = e
		G = f
		goto d
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gX
	if gX != 0 {
		E = d
		F = e
		G = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	E = d
	F = e
	G = f
	goto d
l:
	gU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gU {
		goto R
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gV
	if gV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kl = m.G1
	d = l1
	e = 360
	f = kl + 2258
	goto a
bc:
	kj = m.G4
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.Env.PyErr_SetObject(m, kk, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto l
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W == 0 {
		goto h
	}
	j8 = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[61])))
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(j9)+64))
	if gM != 0 {
		goto bd
	}
	ka = m.Env.PyObject_Call(m, W, gL, int32(0))
	a = m.M
	X = ka
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	gO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kh = m.G1
	if X != 0 {
		goto be
	}
	d = l1
	e = 360
	f = kh + 2258
	goto a
m:
	bw = 0
	Fn3951(m, bw)
	a = m.M
	Fn3951(m, bw)
	a = m.M
	Fn3951(m, bw)
	a = m.M
	gD = m.G1
	Fn3995(m, gD+14134, 361, gD+2258)
	a = m.M
	Fn4208(m, l1, b+48, b+56, b+52)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aM == bw {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = Fn4030(m, bx, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	gE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gE {
		goto V
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gF
	if gF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gG {
		goto W
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gH
	if gH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
W:
	if s == 0 {
		goto n
	}
	j1 = m.G31
	if s == j1 {
		goto X
	}
	j2 = m.G30
	if s == j2 {
		goto X
	}
	j3 = m.G5
	if s != j3 {
		goto bf
	}
X:
	j4 = m.G31
	cn = base.B2i32(s == j4)
bg:
	gI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gI {
		goto Y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gJ
	if gJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gK
	if cn < gK {
		goto n
	}
	if cn != 0 {
		goto bh
	}
	j6 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4023(m, j6, ck, cl, cm)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
n:
	Fn4214(m, l1, bt, bv, bu)
	a = m.M
	j7 = m.G1
	d = l1
	e = 360
	f = j7 + 2258
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aK
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gB {
		goto o
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gC
	if gC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
Z:
	if aL == 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gt {
		goto p
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gu
	if gu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gv
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bq == gv {
		goto q
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gw {
		goto q
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gx
	if gx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if br == gy {
		goto r
	}
	gz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gz {
		goto r
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gA
	if gA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto S
aa:
	jH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jI = m.G43
	if jH == jI {
		goto bj
	}
	ah = 0
	aF = C
	fF = b + 4
	fG = -2147483648
bk:
	jJ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	jK = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[62])))
	if Q == 0 {
		goto bl
	}
	fH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fH {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fH + 1
bm:
	fI = m.Env.PyObject_Vectorcall(m, aF, fF, fG, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	if ah == 0 {
		goto s
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fJ {
		goto s
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fK
	if fK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fL {
		goto ab
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fM
	if fM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	fN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fN {
		goto ac
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fO
	if fO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if fI != 0 {
		goto bn
	}
bl:
	jL = m.G1
	d = l1
	e = 360
	f = jL + 2258
	goto a
c:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4214(m, r, jA, jB, jC)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3951(m, jD)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	jE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3951(m, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	jF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3951(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	jG = m.G1
	d = r
	e = 360
	f = jG + 2258
	goto a
t:
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fo)))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(fo))) = jx
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == 0 {
		goto u
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fp {
		goto u
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fq
	if fq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
u:
	if bf == 0 {
		goto v
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fr {
		goto v
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fs
	if fs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
v:
	if be == 0 {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ft {
		goto w
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fu
	if fu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bh == 0 {
		goto ad
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if jy == ae {
		goto ad
	}
	jz = m.Env.PyException_SetTraceback(m, bh, ae)
	a = m.M
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	*(*int32)(unsafe.Add(a, uint32(ad)+88)) = bh
	if bi == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
x:
	if bg == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto z
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	d = ad
	e = ce
	f = cf
	goto a
bo:
	Fn3951(m, b8)
	a = m.M
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	Fn3951(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	Fn3951(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cd
	ju = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4214(m, O, ju, jv, jw)
	a = m.M
	ad = O
	ce = b6
	cf = b7
	goto t
ae:
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fm {
		r = j
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fn
	if fn != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = j
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	fi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fi {
		goto af
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fj
	if fj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if P == 0 {
		r = a9
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fk {
		goto ag
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fl
	if fl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ad = a9
	ce = b4
	cf = b5
	goto t
bp:
	jo = m.G1
	jp = m.Env.Py_EnterRecursiveCall(m, jo+19140)
	a = m.M
	if jp != 0 {
		goto ah
	}
	fh = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, B, e8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fh != 0 {
		P = fh
		goto A
	}
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq != 0 {
		goto ah
	}
	jr = m.G1
	js = m.G12
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	m.Env.PyErr_SetString(m, jt, jr+55227)
	a = m.M
ah:
	P = 0
	goto A
B:
	bc = 0
	Fn3951(m, bc)
	a = m.M
	Fn3951(m, bc)
	a = m.M
	Fn3951(m, bc)
	a = m.M
	fa = m.G1
	Fn3995(m, fa+14134, 361, fa+2258)
	a = m.M
	Fn4208(m, O, b+52, b+48, b+56)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aE == bc {
		goto C
	}
	v = Fn4030(m, ac, aE)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto ai
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ai:
	fd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aj:
	if v == 0 {
		goto C
	}
	jf = m.G31
	if v == jf {
		goto ak
	}
	jg = m.G30
	if v == jg {
		goto ak
	}
	jh = m.G5
	if v != jh {
		goto bq
	}
ak:
	ji = m.G31
	cb = base.B2i32(v == ji)
br:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	if cb < 0 {
		goto C
	}
	if cb != 0 {
		goto bo
	}
	jk = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4023(m, jk, b8, b9, ca)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cc
C:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4214(m, O, jl, jm, jn)
	a = m.M
	r = O
	goto c
am:
	if aD == 0 {
		goto D
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ba == e1 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
E:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bb == e4 {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e5 {
		goto F
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e6
	if e6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
F:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e7
	if B == e7 {
		ad = a9
		ce = b4
		cf = b5
		goto t
	}
	jc = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[61])))
	jd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(jd)+64))
	if e9 != 0 {
		goto bp
	}
	je = m.Env.PyObject_Call(m, B, e8, int32(0))
	a = m.M
	P = je
	goto A
G:
	ax = 0
	Fn3951(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn3951(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3951(m, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ia = m.G70
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = Fn4273(m, l1, ib)
	a = m.M
	if ic != 0 {
		goto bs
	}
	h = 349
	p = 0
b:
	Fn4214(m, l1, bQ, bR, bS)
	a = m.M
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3951(m, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	Fn3951(m, p)
	a = m.M
	Fn3951(m, k)
	a = m.M
	Fn3951(m, k)
	a = m.M
	Fn3951(m, k)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3951(m, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	iL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3951(m, iL)
	a = m.M
	Fn4277(m, j, b+40, b+28, b+24)
	a = m.M
	Fn4208(m, j, b+36, b+32, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[63])))
	t = Fn3985(m, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	if t == k {
		r = j
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iP = m.G43
	if iO == iP {
		goto bt
	}
	ex = b + 4
	az = t
	bZ = 0
	ey = -2147483648
bu:
	iQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	iR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[62])))
	if L == 0 {
		r = j
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ez {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ez + 1
bv:
	N = m.Env.PyObject_Vectorcall(m, az, ex, ey, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	Fn3951(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto ao
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eD
	if eD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ao:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	if N == eE {
		r = j
		goto c
	}
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[64])))
	A = Fn4278(m, N, iT)
	a = m.M
	if A == 0 {
		r = j
		goto c
	}
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[65])))
	u = Fn4278(m, N, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	if u == 0 {
		goto ae
	}
	iW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iX = m.G43
	if iW == iX {
		goto bw
	}
	aA = u
	b1 = 0
	eJ = b + 4
	eK = -2147483648
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b1
	aB = Fn3987(m, aA, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	Fn3951(m, b1)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eL {
		goto ap
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eM
	if eM != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ap:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	if aB == eN {
		goto ae
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eO {
		goto aq
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eP
	if eP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	eQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eQ {
		goto ar
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eR
	if eR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Fn4213(m, j, b+20, b+16, b+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eS + 1
by:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	eT = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[66])))
	aC = m.Env.PyObject_VectorcallMethod(m, iY, b, int32(-2147483647), b2)
	a = m.M
	Fn3951(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	if aC != 0 {
		goto bz
	}
	O = j
	ac = A
	b6 = h
	b7 = eT + 2258
	goto B
bA:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto as
	}
	h4 = m.G11
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dU, h5)
	a = m.M
	if h6 != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	h7 = m.G1
	E = l1
	F = 360
	G = h7 + 2258
	goto d
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
at:
	if av == 0 {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aW == dK {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
J:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dN
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aX == dN {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	dQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[67])))
	bO = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[63])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bO, h3)
	a = m.M
	if aw == bN {
		goto bA
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dR {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	C = aw
	goto aa
au:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cW + 1
bE:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	am = m.Env.PyObject_VectorcallMethod(m, hx, b, int32(-2147483647), cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cY {
		goto av
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ
	if cZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hy = m.G1
	if am != 0 {
		goto bF
	}
	d = l1
	e = 344
	f = hy + 2258
	goto a
aw:
	hs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = m.G43
	if hs == ht {
		goto bG
	}
	cI = b + 4
	al = w
	cJ = -2147483648
	Z = 0
bH:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = Fn3987(m, al, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if Z == cK {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cN {
		goto ax
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cO
	if cO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hu = m.G1
	if aa != 0 {
		goto bI
	}
	d = l1
	e = 343
	f = hu + 2258
	goto a
bJ:
	cD = m.G1
	hq = m.G10
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.Env.PyErr_SetString(m, hr, cD+77816)
	a = m.M
	d = l1
	e = cq
	f = cD + 2258
	goto a
ba:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g4
	hk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g4
	hm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hm
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Y
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC
	ho = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hp
	if l2 != 0 {
		a9 = l1
		B = cB
		b4 = cz
		b5 = cA
		aD = cC
		goto am
	}
	O = l1
	ac = cB
	b6 = cz
	b7 = cA
	goto B
a9:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g3 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g3
	cy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	if l2 != 0 {
		aL = bE
		goto Z
	}
	bt = bE
	bu = cy
	bv = cx
	goto m
a8:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	if l2 != 0 {
		av = bD
		goto at
	}
	bQ = bD
	bR = cw
	bS = cv
	goto G
a7:
	hg = m.G1
	if l2 != 0 {
		goto au
	}
	d = l1
	e = 343
	f = hg + 2258
	goto a
a6:
	g7 = m.G5
	if l2 == g7 {
		goto bK
	}
	g8 = m.G1
	cq = 341
	if l2 != 0 {
		goto bJ
	}
	d = l1
	e = cq
	f = g8 + 2258
	goto a
bK:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	cs = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[67])))
	bB = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[69])))
	ha = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bB, ha)
	a = m.M
	if ak == cr {
		goto bL
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ct + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	w = ak
	goto aw
bL:
	cu = m.Env.PyErr_Occurred(m)
	a = m.M
	if cu == 0 {
		goto ay
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cu, hc)
	a = m.M
	if hd != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	he = m.G1
	d = l1
	e = 343
	f = he + 2258
	goto a
ay:
	bC = Fn3998(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	hf = m.G1
	if bC != 0 {
		w = bC
		goto aw
	}
	d = l1
	e = 343
	f = hf + 2258
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bG:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cE + 1
bO:
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cF + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto az
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	cI = b
	al = aO
	cJ = 1
	Z = aN
	goto bH
bI:
	cP = Fn4229(m, l0, aa, b+60)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto aA
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hv = m.G1
	if cP == 1 {
		goto bQ
	}
	if cP != 0 {
		E = l1
		F = 343
		G = hv + 2258
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cU {
		goto aB
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = cV
	if cV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto au
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cS {
		goto M
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cT
	if cT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
bF:
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto aC
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c1
	if c1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aC:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	c2 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[67])))
	bH = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[70])))
	hA = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bH, hA)
	a = m.M
	if an == bG {
		goto bR
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = c3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	x = an
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hH = m.G43
	if hG == hH {
		goto bU
	}
	c9 = b + 4
	ao = x
	da = -2147483648
	ab = 0
bV:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	bJ = Fn3987(m, ao, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	if ab == db {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dc {
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dd
	if dd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto aD
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hI = m.G1
	if bJ != 0 {
		goto bW
	}
	d = l1
	e = 345
	f = hI + 2258
	goto a
bR:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aE
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, c4, hC)
	a = m.M
	if hD != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hE = m.G1
	d = l1
	e = 345
	f = hE + 2258
	goto a
aE:
	bI = Fn3998(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hF = m.G1
	if bI != 0 {
		x = bI
		goto bT
	}
	d = l1
	e = 345
	f = hF + 2258
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bU:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c5 + 1
bY:
	c6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c6 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c6 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto aF
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	c9 = b
	ao = aR
	da = 1
	ab = aQ
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	hJ = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[71])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dh == 0 {
		goto b0
	}
	hL = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bK, dg)
	a = m.M
	i = hL
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	hN = m.G1
	if i != 0 {
		goto b2
	}
	E = l1
	F = 346
	G = hN + 2258
	goto d
b0:
	hM = m.Env.PyObject_GetAttr(m, bK, dg)
	a = m.M
	i = hM
	goto b1
b2:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hP = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hO != hP {
		goto b3
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if di <= aS {
		goto aG
	}
	if aS <= di>>1 {
		goto aG
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dj + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hQ+aS<<2))) = ap
i:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto aH
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dp + 1
b5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aq = m.Env.PyObject_VectorcallMethod(m, hV, b, int32(-2147483647), dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dr {
		goto aI
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ds
	if ds != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hW = m.G1
	if aq != 0 {
		goto b6
	}
	d = l1
	e = 347
	f = hW + 2258
	goto a
b3:
	dk = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aT = m.Env.PyObject_VectorcallMethod(m, hT, b, int32(-2147483646), int32(0))
	a = m.M
	if aT != 0 {
		goto b7
	}
	d = l1
	e = 346
	f = dk + 2258
	goto a
aG:
	hR = m.G1
	hS = m.Env.PyList_Append(m, i, ap)
	a = m.M
	if 0 <= hS {
		goto i
	}
	d = l1
	e = 346
	f = hR + 2258
	goto a
b7:
	dl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dl {
		goto i
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dm
	if dm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto i
b6:
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto aJ
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bL = hX
b8:
	y = *(*int32)(unsafe.Add(a, uint32(bL)))
	if y == 0 {
		goto b9
	}
	hY = m.G5
	if y != hY {
		goto ca
	}
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if dv != 0 {
		bL = dv
		goto b8
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = ar
	aV = ar
	at = ar
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	dy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dy {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dy + 1
cc:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	au = m.Env.PyObject_VectorcallMethod(m, h1, b, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto aK
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aK:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	if au == dC {
		bQ = as
		bR = aV
		bS = at
		goto G
	}
	dD = Fn4229(m, l0, au, b+60)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto aL
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if dD == 1 {
		goto bC
	}
	if dD != 0 {
		bQ = as
		bR = aV
		bS = at
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dG {
		goto aM
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dH
	if dH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	av = as
	goto at
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dw {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dw + 1
cd:
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dx {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx + 1
ce:
	hZ = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	as = aU
	aV = y
	at = hZ
	goto cb
as:
	bP = Fn3998(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	h8 = m.G1
	if bP != 0 {
		C = bP
		goto aa
	}
	E = l1
	F = 360
	G = h8 + 2258
	goto d
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bs:
	dV = m.G1
	Fn3995(m, dV+14134, 349, dV+2258)
	a = m.M
	Fn4208(m, l1, b+56, b+52, b+48)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dW + 1
cf:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[75])))
	q = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483647), K)
	a = m.M
	Fn3951(m, aZ)
	a = m.M
	dX = 351
	if q == K {
		h = dX
		p = K
		goto b
	}
	ig = m.G31
	if q == ig {
		goto aN
	}
	ih = m.G30
	if q == ih {
		goto aN
	}
	ii = m.G5
	if q != ii {
		goto cg
	}
aN:
	ij = m.G31
	dZ = base.B2i32(q == ij)
ch:
	d0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aO:
	ik = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[71])))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	il = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dZ != 0 {
		goto ci
	}
	if a1 == 0 {
		goto cj
	}
	im = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ay, a0)
	a = m.M
	l = im
ck:
	d2 = 352
	if l == 0 {
		h = d2
		p = K
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d3 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d3 + 1
cl:
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = io
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	d4 = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, iq, b, int32(-2147483646), d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		goto O
	}
	bT = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		d7 = bT
		goto cm
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6
cm:
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	if a2 == 0 {
		h = d2
		p = d4
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d9 {
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ea
	if ea == 0 {
		es = a2
		goto aP
	}
f:
	iF = m.Env.PyThreadState_Get(m)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4023(m, iF, iG, iH, iI)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	h = 358
	p = a4
	goto b
cg:
	dY = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto ch
	}
	h = dX
	p = q
	goto b
aP:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	goto f
ci:
	if a1 == 0 {
		goto cn
	}
	ir = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, ay, a0)
	a = m.M
	n = ir
co:
	eb = 353
	if n == 0 {
		h = eb
		p = K
		goto b
	}
	it = m.G31
	if n == it {
		goto aQ
	}
	iu = m.G30
	if n == iu {
		goto aQ
	}
	iv = m.G5
	if n != iv {
		goto cp
	}
aQ:
	iw = m.G31
	ed = base.B2i32(n == iw)
cq:
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		goto aR
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ef
	if ef != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aR:
	if ed == 0 {
		goto f
	}
	ix = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[71])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if eh == 0 {
		goto cr
	}
	iz = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, bU, eg)
	a = m.M
	o = iz
cs:
	bV = 356
	if o == 0 {
		h = bV
		p = K
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ei {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ei + 1
ct:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	z = m.Env.PyObject_VectorcallMethod(m, iC, b, int32(-2147483647), bW)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ej {
		goto P
	}
	bX = ej + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		el = bX
		goto cu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto P
	}
	el = ek
cu:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = em
	if em != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if z == 0 {
		h = bV
		p = bW
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = en + 1
cv:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[78])))
	a3 = m.Env.PyObject_VectorcallMethod(m, iE, b, int32(-2147483647), bY)
	a = m.M
	Fn3951(m, z)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eo {
		goto aS
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aS:
	if a3 == 0 {
		h = bV
		p = bY
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eq {
		goto f
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = er
	if er != 0 {
		goto f
	}
	es = a3
	goto aP
cj:
	in = m.Env.PyObject_GetAttr(m, ay, a0)
	a = m.M
	l = in
	goto ck
cn:
	is = m.Env.PyObject_GetAttr(m, ay, a0)
	a = m.M
	n = is
	goto co
cp:
	ec = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ec {
		ed = ec
		goto cq
	}
	h = eb
	p = n
	goto b
cr:
	iA = m.Env.PyObject_GetAttr(m, bU, eg)
	a = m.M
	o = iA
	goto cs
bt:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	et = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < et {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = et + 1
cw:
	eu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eu {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eu + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	ex = b
	az = a6
	bZ = a5
	ey = 1
	goto bu
bw:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eF + 1
cy:
	eG = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eG {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eG + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto aU
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aU:
	aA = a7
	b1 = b0
	eJ = b
	eK = 1
	goto bx
bz:
	eU = Fn4229(m, l0, aC, b+60)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eV {
		goto aV
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eW
	if eW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iZ = m.G1
	if eU == 1 {
		goto cA
	}
	if eU != 0 {
		O = j
		ac = A
		b6 = h
		b7 = iZ + 2258
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eX {
		goto aW
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = eY
	if eY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = j
	B = A
	b4 = h
	b5 = ja + 2258
	aD = jb
	goto am
cA:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i6
	i7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i7 + 2258
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i9
	Fn4016(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto e
bq:
	jj = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cb = jj
	goto br
bj:
	bj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fB {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fB + 1
cB:
	fC = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fC {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fC + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	fD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fD {
		goto aX
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fE
	if fE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	ah = bj
	aF = bk
	fF = b
	fG = 1
	goto bk
bn:
	jM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[64])))
	S = m.Env.X_PyType_Lookup(m, fP, fQ)
	a = m.M
	if S == 0 {
		goto cD
	}
	jN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(jN)+136))
	if fR != 0 {
		goto cE
	}
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = fS + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	bl = S
cG:
	jS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[65])))
	T = m.Env.X_PyType_Lookup(m, fT, fU)
	a = m.M
	if T == 0 {
		goto bc
	}
	fV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+136))
	if fW != 0 {
		goto cH
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fX + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	fY = fV
	U = T
cJ:
	jU = m.G43
	if fY == jU {
		goto cK
	}
	ai = 0
	aG = U
	f3 = b + 4
	f4 = -2147483648
cL:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aH = Fn3987(m, aG, f3, f4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if ai == f5 {
		goto Q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f6 {
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f7
	if f7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	f8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f8 {
		goto aY
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f9
	if f9 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aY:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ga
	if aH == ga {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gb {
		goto aZ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gc
	if gc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	gd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gd {
		goto a0
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ge
	if ge != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ci = jV
cM:
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	if D == 0 {
		goto cN
	}
	jW = m.G5
	if D != jW {
		goto cO
	}
cN:
	gf = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gf != 0 {
		ci = gf
		goto cM
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	aJ = aI
	aK = aI
	bp = aI
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	gi = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gi + 1
cQ:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gj
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	aj = m.Env.PyObject_VectorcallMethod(m, jZ, b, int32(-2147483647), gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	gk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a1:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gm
	if aj == gm {
		bt = aJ
		bu = aK
		bv = bp
		goto m
	}
	gn = Fn4229(m, l0, aj, b+60)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gp {
		goto a2
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gq
	if gq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if gn == 1 {
		goto bi
	}
	if gn != 0 {
		bt = aJ
		bu = aK
		bv = bp
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gr = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aL = aJ
	goto Z
cD:
	jP = m.G4
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.Env.PyErr_SetObject(m, jQ, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	jR = m.G1
	d = l1
	e = 360
	f = jR + 2258
	goto a
cE:
	cg = m.T0[fR].(func(*base.Module, int32, int32, int32) int32)(m, S, R, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	jO = m.G1
	if cg != 0 {
		bl = cg
		goto cG
	}
	d = l1
	e = 360
	f = jO + 2258
	goto a
cH:
	bm = m.T0[fW].(func(*base.Module, int32, int32, int32) int32)(m, T, R, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	if bm == 0 {
		goto l
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fY = jT
	U = bm
	goto cJ
cK:
	bn = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fZ {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fZ + 1
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < f0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = f0 + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	f1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f1 {
		goto a4
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f2
	if f2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a4:
	ai = ch
	aG = bn
	f3 = b
	f4 = 1
	goto cL
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	gg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gg {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gg + 1
cT:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	gh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gh + 1
cU:
	jX = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	aJ = bo
	aK = jX
	bp = D
	goto cP
bh:
	Fn3951(m, ck)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	Fn3951(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	Fn3951(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	Fn4214(m, l1, bt, bv, bu)
	a = m.M
	goto S
bf:
	j5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	cn = j5
	goto bg
h:
	gS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < gT {
		goto g
	}
	ki = m.G5
	*(*int32)(unsafe.Add(a, uint32(ki))) = gT + 1
	goto g
bd:
	kb = m.G1
	kc = m.Env.Py_EnterRecursiveCall(m, kb+19140)
	a = m.M
	if kc != 0 {
		goto a5
	}
	gN = m.T0[gM].(func(*base.Module, int32, int32, int32) int32)(m, W, gL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gN != 0 {
		X = gN
		goto T
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd != 0 {
		goto a5
	}
	ke = m.G1
	kf = m.G12
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	m.Env.PyErr_SetString(m, kg, ke+55227)
	a = m.M
a5:
	X = 0
	goto T
be:
	gQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gQ {
		goto h
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gR
	if gR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto h
}
func Fn8841(m *base.Module, l0 int32) int32 {
	a := m.M
	var hp, b, hq, b7, hr, hs, ht, b8, b9, a8, bl, ca, cb, cc, cd, ce int32
	var cf, bm, hu, hv, hw, hx, bn, cg, bo, ch, hy, ci, bp, hz, cj, hA int32
	var ck, cl, cm, cn, co, cp, cq, bq, r, a1, cr, cs, br, hB, hC, aC int32
	var a9, ai, hD, hE, ct, cu, hF, cv, cw, bs, a2, hG, hH, bt, ba, bu int32
	var bv, bb, bc, bw, bd, bx, by, hI, hJ, cx, cy, be, hK, bf, cz, cA int32
	var hL, cB, cC, hM, cD, bg, bz, bA, cE, cF, bB, bC, bD, hN, hO, hP int32
	var cG, hQ, cH, hR, cI, hS, cJ, a3, cK, cL, cM, cN, hT, hU, cO, hV int32
	var hW, hX, hY, bE, hZ, h0, h1, h2, bF, h3, h4, cP, h5, h6, s, bG int32
	var h7, h8, h9, a4, ia, ib, bh, aD, cQ, cR, ic, id, ie, cS, cT, bH int32
	var ig, ih, cU, ii, aE, cV, ij, cW, cX, bI, ik, il, cY, im, aF, cZ int32
	var in, c0, c1, bJ, io, ip, c2, iq, aG, c3, ir, c4, c5, bK, is, it int32
	var c6, iu, aH, c7, iv, c8, c9, bL, iw, ix, da, iy, aI, db, iz, dc int32
	var dd, bM, iA, iB, de, iC, aJ, df, iD, dg, dh, bN, iE, iF, di, iG int32
	var aK, dj, iH, dk, dl, bO, iI, iJ, dm, iK, aL, dn, iL, do, dp, bP int32
	var iM, iN, dq, iO, aM, dr, iP, ds, dt, bQ, iQ, iR, du, iS, aN, dv int32
	var iT, dw, dx, bR, iU, iV, dy, iW, aO, dz, iX, dA, dB, bS, iY, iZ int32
	var dC, i0, aP, dD, i1, dE, dF, bT, i2, i3, dG, i4, aQ, dH, i5, dI int32
	var dJ, bU, i6, i7, dK, i8, aR, dL, i9, dM, dN, bV, ja, jb, dO, jc int32
	var aS, dP, jd, dQ, dR, bW, je, jf, dS, jg, aT, dT, jh, dU, dV, bX int32
	var ji, jj, dW, jk, aU, bY, jl, dX, dY, jm, jn, v, jo, dZ, jp, d0 int32
	var jq, jr, t, d1, d2, js, jt, w, ju, d3, jv, d4, jw, jx, aj, d5 int32
	var d6, d7, x, d8, d9, ea, eb, ec, jy, jz, y, jA, ed, jB, ee, jC int32
	var jD, ak, ef, eg, z, eh, ei, ej, ek, jE, jF, A, jG, el, jH, em int32
	var jI, jJ, al, en, eo, B, ep, eq, er, es, jK, jL, C, jM, et, jN int32
	var eu, jO, jP, am, ev, ew, ex, D, ey, ez, eA, eB, eC, jQ, jR, E int32
	var jS, eD, jT, eE, jU, jV, an, eF, eG, F, eH, eI, eJ, eK, jW, jX int32
	var G, jY, eL, jZ, eM, j0, j1, ao, eN, eO, H, eP, eQ, eR, eS, j2 int32
	var j3, I, j4, eT, j5, eU, j6, j7, ap, eV, eW, eX, J, eY, eZ, e0 int32
	var e1, e2, j8, j9, K, ka, e3, kb, e4, kc, kd, aq, e5, e6, L, e7 int32
	var e8, e9, fa, ke, kf, N, kg, fb, kh, fc, ki, kj, ar, fd, fe, O int32
	var ff, fg, fh, fi, kk, kl, P, km, fj, kn, fk, ko, kp, as, fl, fm int32
	var fn, Q, fo, fp, fq, fr, fs, kq, kr, R, ks, ft, kt, fu, ku, kv int32
	var at, fv, fw, S, fx, fy, fz, fA, kw, kx, T, ky, fB, kz, fC, kA int32
	var kB, au, fD, fE, U, fF, fG, fH, fI, kC, kD, V, kE, fJ, kF, fK int32
	var kG, kH, av, fL, fM, fN, W, fO, fP, fQ, fR, fS, kI, kJ, X, kK int32
	var fT, kL, fU, kM, kN, aw, fV, fW, Y, fX, fY, fZ, f0, kO, kP, Z int32
	var kQ, f1, kR, f2, kS, kT, ax, f3, f4, f5, aa, f6, f7, f8, f9, kU int32
	var kV, ab, kW, ga, kX, gb, kY, kZ, ay, gc, gd, ge, aV, gf, gg, gh int32
	var gi, bZ, gj, k0, k1, k2, gk, gl, k3, k4, ac, k5, gm, k6, gn, k7 int32
	var k8, az, gp, gq, k9, la, gr, gs, gt, b0, lb, lc, gu, ld, aW, le int32
	var gv, gw, lf, lg, ad, lh, li, ae, lj, gx, lk, gy, ll, lm, aA, gz int32
	var gA, aX, gB, gC, gD, gE, gF, gG, ln, lo, lp, gH, gI, b1, lq, lr int32
	var gJ, ls, aY, bi, lt, gK, gL, lu, lv, af, b2, lw, lx, ag, ly, gM int32
	var lz, gN, lA, lB, aB, gO, gP, aZ, gQ, gR, gS, gT, gU, gV, lC, lD int32
	var lE, gW, gX, gY, u, gZ, g0, lF, lG, lH, bj, lI, lJ, lK, lL, ah int32
	var lM, a5, g1, lN, lO, lP, g2, g3, a0, g4, lQ, lR, lS, g5, g6, g7 int32
	var g8, e, f, g, h, l, n, o, g9, ha, i, j, k, hb, hc, a6 int32
	var a7, p, q, hd, he, hf, lT, lU, lV, b3, b4, hg, hh, hi, hj, c int32
	var d, lW, hk, lX, lY, b5, hl, bk, lZ, hm, hn, l1, l2, l3, l4, l5 int32
	var l6, ho, b6 int32
	_, _ = hy, lM
	hp = m.G0
	b = hp - 256
	m.G0 = b
	hq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[79])))
	if b7 == 0 {
		goto aU
	}
	if b7 != l0 {
		goto aV
	}
	b6 = 0
k:
	m.G0 = b + 256
	return b6
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b8 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8 + 1
aW:
	b9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[79]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[80]))) = a8
	bl = 0
	if a8 != 0 {
		goto aX
	}
	c = bl
	d = 1
a:
	lW = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[79])))
	if hk == 0 {
		goto aY
	}
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[80])))
	if c^1|base.B2i32(lY == 0) != 0 {
		bk = hk
		goto aZ
	}
	b5 = m.G1
	Fn8852(m, b5+46841, d, b5+2840)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[79])))
	if hl == 0 {
		goto f
	}
	bk = hl
aZ:
	lZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[79]))) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hm {
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hn
	if hn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[79])))
	if l6 != 0 {
		goto a0
	}
	ho = -1
a1:
	b6 = ho
	goto k
aV:
	hr = m.G1
	hs = m.G6
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	m.Env.PyErr_SetString(m, ht, hr+120626)
	a = m.M
	b6 = -1
	goto k
aX:
	ca = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ca {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ca + 1
a2:
	cb = m.G1
	cc = m.Env.PyImport_AddModuleRef(m, cb+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[81]))) = cc
	if cc == 0 {
		c = bl
		d = 1
		goto a
	}
	cd = m.G1
	ce = m.Env.PyImport_AddModuleRef(m, cd+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82]))) = ce
	if ce == 0 {
		c = bl
		d = 1
		goto a
	}
	cf = 0
	bm = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	hv = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	hw = m.Env.PyObject_SetAttrString(m, hu, bm+104043, hv)
	a = m.M
	if !(cf <= hw) {
		c = cf
		d = 1
		goto a
	}
	hx = m.G7
	bn = *(*int32)(unsafe.Add(a, uint32(hx)))
	if bn&-65536 == 51314688 {
		goto a3
	}
	cg = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bn)>>(uint(cg)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo + 46846
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo + 60639
	ch = b + 48
	hy = m.Env.PyOS_snprintf(m, ch, int32(200), bo+90976, b+cg)
	a = m.M
	ci = 1
	bp = 0
	hz = m.Env.PyErr_WarnEx(m, bp, ch, ci)
	a = m.M
	if hz < bp {
		c = bp
		d = ci
		goto a
	}
a3:
	cj = 0
	hA = m.G1
	ck = m.Env.PyTuple_New(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[83]))) = ck
	if ck == 0 {
		c = cj
		d = 1
		goto a
	}
	cl = 0
	cm = m.G1
	cn = m.Env.PyBytes_FromStringAndSize(m, cm+122975, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[84]))) = cn
	if cn == 0 {
		c = cl
		d = 1
		goto a
	}
	co = 0
	cp = m.G1
	cq = m.Env.PyUnicode_FromStringAndSize(m, cp+122975, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[85]))) = cq
	if cq == 0 {
		c = co
		d = 1
		goto a
	}
	bq = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bq, int32(1031))
	a = m.M
	if r == bq {
		c = bq
		d = 1
		goto a
	}
	a1 = r + 16
	cr = 0
	cs = cr
	br = cr
a4:
	hB = m.G1
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB+441664+br))))
	aC = cs
	a9 = hC | 65280
	ai = br + 1
a5:
	if a9&1 == 0 {
		goto a6
	}
	hD = m.G1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+441664+ai))))
	*(*uint8)(unsafe.Add(a, uint32(a1+aC))) = uint8(hE)
	ct = 1
	bb = aC + ct
	bc = ai + ct
a7:
	if 1031 <= uint32(bb) {
		goto a8
	}
	if a9&512 == 0 {
		cs = bb
		br = bc
		goto a4
	}
	aC = bb
	a9 = int32(uint32(a9) >> 1)
	ai = bc
	goto a5
a8:
	if bc != 652 {
		goto a9
	}
	bw = 0
	bd = bw
	bx = bw
	by = bw
ba:
	hI = m.G1
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+441344+bd))))
	cx = hJ & 31
	cy = 0
	be = m.Env.PyUnicode_DecodeUTF8(m, a1+bx, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	if be == cy {
		bf = be
		goto l
	}
	if uint32(by) < 24 {
		bf = be
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bf = hK
l:
	if bf != 0 {
		goto bb
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	c = 0
	d = 1
	goto a
a6:
	cu = ai + 2
	hF = m.G1
	cv = hF + 441664 + ai
	cw = int32(*(*int8)(unsafe.Add(a, uint32(cv))))
	bs = cw & 255
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cv+1))))
	if cw <= -1 {
		goto bc
	}
	bt = cu
	ba = a2
	bu = bs
n:
	bv = ba + 3
	if bv == 0 {
		goto bd
	}
	base.MemoryCopy(m, a1+aC, a1+(aC-(bu+ba))+-3, bv)
bd:
	bb = bv + aC
	bc = bt
	goto a7
bc:
	if !(base.I32_extend8_s(a2) < 0) {
		bt = cu
		ba = a2 & 31
		bu = a2<<2&384 + bs
		goto n
	}
	hG = m.G1
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG+441664+ai+2))))
	bt = ai + 3
	ba = hH
	bu = a2<<7&16256 + bs
	goto n
o:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = hi
	d = hj
	goto a
a9:
	lT = m.G1
	lU = m.G6
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetString(m, lV, lT+89267)
	a = m.M
	b3 = 1
	b4 = 0
	hg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hg {
		c = b4
		d = b3
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hh
	if hh != 0 {
		c = b4
		d = b3
		goto a
	}
	hi = b4
	hj = b3
	goto o
be:
	hM = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, a1+cB, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[86]))) = cD
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if cD != 0 {
		goto bf
	}
	bz = 1
	bA = 0
	if 1073741823 < bg {
		c = bA
		d = bz
		goto a
	}
	cE = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE == 0 {
		hi = bA
		hj = bz
		goto o
	}
	c = bA
	d = bz
	goto a
bb:
	hL = m.G1
	*(*int32)(unsafe.Add(a, uint32(hL+951540+bd+96))) = bf
	cB = bx + cx
	cC = by + 1
	if cC != 78 {
		bd = bd + 4
		bx = cB
		by = cC
		goto ba
	}
	goto be
bf:
	if 1073741823 < bg {
		goto p
	}
	cF = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bB = 96
bg:
	bC = 1
	bD = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN+951540+bB)))
	hP = m.Env.PyObject_Hash(m, hO)
	a = m.M
	if hP == -1 {
		c = bD
		d = bC
		goto a
	}
	cG = bB + 4
	if cG != 412 {
		bB = cG
		goto bg
	}
	hQ = m.G1
	cH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[87]))) = cH
	if cH == 0 {
		c = bD
		d = bC
		goto a
	}
	hR = m.G1
	cI = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[88]))) = cI
	if cI == 0 {
		c = bD
		d = bC
		goto a
	}
	hS = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hS
	cJ = 1
	a3 = m.Env.PyTuple_Pack(m, cJ, b)
	a = m.M
	if a3 == 0 {
		goto bh
	}
	cK = m.G1
	cL = Fn8842(m, 0, cK+794352, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[89]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cM {
		cO = cL
		goto bi
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cN
	if cN != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bj:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[89])))
	cO = hU
bi:
	if cO != 0 {
		goto bk
	}
bh:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV != 0 {
		c = cJ
		d = 1
		goto a
	}
bk:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW != 0 {
		goto g
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[90])))
	if hY == 0 {
		goto bl
	}
	bE = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[91])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[92])))
	h2 = m.Env.PyObject_SetAttr(m, hZ, h0, h1)
	a = m.M
	if h2 < 0 {
		goto g
	}
bl:
	bF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bF == 0 {
		goto g
	}
	h3 = m.G1
	h4 = m.Env.PyDict_GetItemString(m, bF, h3+46846)
	a = m.M
	if h4 != 0 {
		goto bm
	}
	cP = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[79])))
	h6 = m.Env.PyDict_SetItemString(m, bF, cP+46846, h5)
	a = m.M
	if h6 < 0 {
		goto g
	}
bm:
	s = m.G1
	bG = m.G9
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95]))) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96]))) = s + 951932
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97]))) = s + 951868
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98]))) = s + 951852
	h7 = Fn8843(m)
	a = m.M
	if h7 < 0 {
		goto g
	}
	h8 = Fn8844(m)
	a = m.M
	if h8 < 0 {
		goto g
	}
	h9 = Fn8845(m)
	a = m.M
	if h9 < 0 {
		goto g
	}
	a4 = 1
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[99])))
	bh = 0
	aD = Fn8846(m, ib, bh, bh, bh, bh)
	a = m.M
	if aD != 0 {
		goto bn
	}
	c = a4
	d = 5
	goto a
g:
	hf = 1
	c = hf
	d = hf
	goto a
bn:
	cQ = 0
	cR = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[80])))
	id = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[99])))
	ie = m.Env.PyDict_SetItem(m, ic, id, aD)
	a = m.M
	if cQ <= ie {
		goto bo
	}
	e = aD
	f = 5
	g = cQ
b:
	h = e
	l = f
	n = 0
	o = g
c:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g9 {
		goto q
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ha
	if ha != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if o == 0 {
		a6 = l
		a7 = n
		goto i
	}
	i = l
	j = n
	k = o
d:
	hb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hb {
		a6 = i
		a7 = j
		goto i
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hc
	if hc != 0 {
		a6 = i
		a7 = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a6 = i
	a7 = j
i:
	if a7 == 0 {
		c = a4
		d = a6
		goto a
	}
	p = a6
	q = a7
e:
	hd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hd {
		c = a4
		d = p
		goto a
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = he
	if he != 0 {
		c = a4
		d = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = a4
	d = p
	goto a
bo:
	cS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	bH = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[101])))
	cU = 1
	ii = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[102])))
	aE = Fn8846(m, ih, b+48, cU, ii, cU)
	a = m.M
	if aE == 0 {
		c = 1
		d = 8
		goto a
	}
	cV = 0
	ij = Fn8847(m, aE)
	a = m.M
	if !(cV <= ij) {
		e = aE
		f = 8
		g = cV
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cW {
		goto s
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	if cX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	bI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[103])))
	cY = 1
	im = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	aF = Fn8846(m, il, b+48, cY, im, cY)
	a = m.M
	if aF == 0 {
		c = 1
		d = 9
		goto a
	}
	cZ = 0
	in = Fn8847(m, aF)
	a = m.M
	if !(cZ <= in) {
		e = aF
		f = 9
		g = cZ
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c0 {
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c1
	if c1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
t:
	bJ = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	c2 = 1
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[106])))
	aG = Fn8846(m, ip, b+48, c2, iq, c2)
	a = m.M
	if aG == 0 {
		c = 1
		d = 10
		goto a
	}
	c3 = 0
	ir = Fn8847(m, aG)
	a = m.M
	if !(c3 <= ir) {
		e = aG
		f = 10
		g = c3
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c4 {
		goto u
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c5
	if c5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	bK = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = is
	it = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
	c6 = 1
	iu = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[108])))
	aH = Fn8846(m, it, b+48, c6, iu, c6)
	a = m.M
	if aH == 0 {
		c = 1
		d = 11
		goto a
	}
	c7 = 0
	iv = Fn8847(m, aH)
	a = m.M
	if !(c7 <= iv) {
		e = aH
		f = 11
		g = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c8 {
		goto v
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c9
	if c9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	bL = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[109])))
	da = 1
	iy = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[110])))
	aI = Fn8846(m, ix, b+48, da, iy, da)
	a = m.M
	if aI == 0 {
		c = 1
		d = 12
		goto a
	}
	db = 0
	iz = Fn8847(m, aI)
	a = m.M
	if !(db <= iz) {
		e = aI
		f = 12
		g = db
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dc {
		goto w
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dd
	if dd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	bM = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[111])))
	de = 1
	iC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[112])))
	aJ = Fn8846(m, iB, b+48, de, iC, de)
	a = m.M
	if aJ == 0 {
		c = 1
		d = 13
		goto a
	}
	df = 0
	iD = Fn8847(m, aJ)
	a = m.M
	if !(df <= iD) {
		e = aJ
		f = 13
		g = df
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto x
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	bN = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[113])))
	di = 1
	iG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[114])))
	aK = Fn8846(m, iF, b+48, di, iG, di)
	a = m.M
	if aK == 0 {
		c = 1
		d = 14
		goto a
	}
	dj = 0
	iH = Fn8847(m, aK)
	a = m.M
	if !(dj <= iH) {
		e = aK
		f = 14
		g = dj
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dk {
		goto y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dl
	if dl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
y:
	bO = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[115])))
	dm = 1
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[116])))
	aL = Fn8846(m, iJ, b+48, dm, iK, dm)
	a = m.M
	if aL == 0 {
		c = 1
		d = 15
		goto a
	}
	dn = 0
	iL = Fn8847(m, aL)
	a = m.M
	if !(dn <= iL) {
		e = aL
		f = 15
		g = dn
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
z:
	bP = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[117])))
	dq = 1
	iO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[118])))
	aM = Fn8846(m, iN, b+48, dq, iO, dq)
	a = m.M
	if aM == 0 {
		c = 1
		d = 16
		goto a
	}
	dr = 0
	iP = Fn8847(m, aM)
	a = m.M
	if !(dr <= iP) {
		e = aM
		f = 16
		g = dr
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ds {
		goto A
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dt
	if dt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
A:
	bQ = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119])))
	du = 1
	iS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	aN = Fn8846(m, iR, b+48, du, iS, du)
	a = m.M
	if aN == 0 {
		c = 1
		d = 17
		goto a
	}
	dv = 0
	iT = Fn8847(m, aN)
	a = m.M
	if !(dv <= iT) {
		e = aN
		f = 17
		g = dv
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	bR = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	dy = 1
	iW = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[122])))
	aO = Fn8846(m, iV, b+48, dy, iW, dy)
	a = m.M
	if aO == 0 {
		c = 1
		d = 18
		goto a
	}
	dz = 0
	iX = Fn8847(m, aO)
	a = m.M
	if !(dz <= iX) {
		e = aO
		f = 18
		g = dz
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dA {
		goto C
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB
	if dB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
C:
	bS = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[123])))
	dC = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[124])))
	aP = Fn8846(m, iZ, b+48, dC, i0, dC)
	a = m.M
	if aP == 0 {
		c = 1
		d = 19
		goto a
	}
	dD = 0
	i1 = Fn8847(m, aP)
	a = m.M
	if !(dD <= i1) {
		e = aP
		f = 19
		g = dD
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	bT = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[125])))
	dG = 1
	i4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[126])))
	aQ = Fn8846(m, i3, b+48, dG, i4, dG)
	a = m.M
	if aQ == 0 {
		c = 1
		d = 20
		goto a
	}
	dH = 0
	i5 = Fn8847(m, aQ)
	a = m.M
	if !(dH <= i5) {
		e = aQ
		f = 20
		g = dH
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dI {
		goto E
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dJ
	if dJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	bU = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[127])))
	dK = 1
	i8 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[128])))
	aR = Fn8846(m, i7, b+48, dK, i8, dK)
	a = m.M
	if aR == 0 {
		c = 1
		d = 21
		goto a
	}
	dL = 0
	i9 = Fn8847(m, aR)
	a = m.M
	if !(dL <= i9) {
		e = aR
		f = 21
		g = dL
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dM {
		goto F
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
F:
	bV = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[129])))
	dO = 1
	jc = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[130])))
	aS = Fn8846(m, jb, b+48, dO, jc, dO)
	a = m.M
	if aS == 0 {
		c = 1
		d = 22
		goto a
	}
	dP = 0
	jd = Fn8847(m, aS)
	a = m.M
	if !(dP <= jd) {
		e = aS
		f = 22
		g = dP
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dQ {
		goto G
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dR
	if dR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	bW = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[131])))
	dS = 1
	jg = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[132])))
	aT = Fn8846(m, jf, b+48, dS, jg, dS)
	a = m.M
	if aT == 0 {
		c = 1
		d = 23
		goto a
	}
	dT = 0
	jh = Fn8847(m, aT)
	a = m.M
	if !(dT <= jh) {
		e = aT
		f = 23
		g = dT
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dU {
		goto H
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dV
	if dV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
H:
	bX = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[133])))
	dW = 1
	jk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[134])))
	aU = Fn8846(m, jj, b+48, dW, jk, dW)
	a = m.M
	if aU == 0 {
		c = 1
		d = 24
		goto a
	}
	bY = 0
	jl = Fn8847(m, aU)
	a = m.M
	if !(bY <= jl) {
		e = aU
		f = 24
		g = bY
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[101])))
	v = Fn8848(m, jn)
	a = m.M
	if v == 0 {
		c = 1
		d = 26
		goto a
	}
	jo = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[135])))
	jp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if d0 == 0 {
		goto bp
	}
	jq = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, v, dZ)
	a = m.M
	t = jq
bq:
	if t == 0 {
		g7 = v
		g8 = bY
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto K
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[103])))
	w = Fn8848(m, jt)
	a = m.M
	if w != 0 {
		goto br
	}
	i = 27
	j = 0
	k = t
	goto d
bp:
	jr = m.Env.PyObject_GetAttr(m, v, dZ)
	a = m.M
	t = jr
	goto bq
J:
	e = g7
	f = 26
	g = g8
	goto b
br:
	ju = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[135])))
	jv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if d4 == 0 {
		goto bs
	}
	jw = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, w, d3)
	a = m.M
	aj = jw
bt:
	d5 = 27
	if aj != 0 {
		goto bu
	}
	h = w
	l = d5
	n = 0
	o = t
	goto c
bs:
	jx = m.Env.PyObject_GetAttr(m, w, d3)
	a = m.M
	aj = jx
	goto bt
bu:
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto L
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	x = Fn8849(m, t, aj, 0)
	a = m.M
	if x == 0 {
		i = 26
		j = aj
		k = t
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d8 {
		goto M
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d9
	if d9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ea {
		goto N
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eb
	if eb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	ec = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[105])))
	y = Fn8848(m, jz)
	a = m.M
	if y == 0 {
		h = x
		l = 28
		n = 0
		o = ec
		goto c
	}
	jA = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[135])))
	jB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if ee == 0 {
		goto bv
	}
	jC = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, y, ed)
	a = m.M
	ak = jC
bw:
	if ak != 0 {
		goto bx
	}
	h = x
	l = 28
	n = y
	o = ec
	goto c
bv:
	jD = m.Env.PyObject_GetAttr(m, y, ed)
	a = m.M
	ak = jD
	goto bw
bx:
	ef = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	z = Fn8849(m, x, ak, 0)
	a = m.M
	if z == 0 {
		e = x
		f = d5
		g = ak
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Q:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[107])))
	A = Fn8848(m, jF)
	a = m.M
	if A == 0 {
		p = 29
		q = z
		goto e
	}
	jG = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[135])))
	jH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	em = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if em == 0 {
		goto by
	}
	jI = m.T0[em].(func(*base.Module, int32, int32) int32)(m, A, el)
	a = m.M
	al = jI
bz:
	if al != 0 {
		goto bA
	}
	i = 29
	j = z
	k = A
	goto d
by:
	jJ = m.Env.PyObject_GetAttr(m, A, el)
	a = m.M
	al = jJ
	goto bz
bA:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	B = Fn8849(m, z, al, 0)
	a = m.M
	if B == 0 {
		h = al
		l = 28
		n = z
		o = 0
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto T
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[109])))
	C = Fn8848(m, jL)
	a = m.M
	if C == 0 {
		i = 30
		j = 0
		k = B
		goto d
	}
	jM = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[135])))
	jN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if eu == 0 {
		goto bB
	}
	jO = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, C, et)
	a = m.M
	am = jO
bC:
	ev = 30
	if am == 0 {
		e = C
		f = ev
		g = B
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto U
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	D = Fn8849(m, B, am, 0)
	a = m.M
	if D != 0 {
		goto bD
	}
	i = 29
	j = am
	k = B
	goto d
bB:
	jP = m.Env.PyObject_GetAttr(m, C, et)
	a = m.M
	am = jP
	goto bC
bD:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto V
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto W
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eB
	if eB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	eC = 0
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[111])))
	E = Fn8848(m, jR)
	a = m.M
	if E == 0 {
		h = D
		l = 31
		n = 0
		o = eC
		goto c
	}
	jS = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[135])))
	jT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eE == 0 {
		goto bE
	}
	jU = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, E, eD)
	a = m.M
	an = jU
bF:
	if an != 0 {
		goto bG
	}
	h = D
	l = 31
	n = E
	o = eC
	goto c
bE:
	jV = m.Env.PyObject_GetAttr(m, E, eD)
	a = m.M
	an = jV
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eF {
		goto X
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eG
	if eG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	F = Fn8849(m, D, an, 0)
	a = m.M
	if F == 0 {
		e = D
		f = ev
		g = an
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eH {
		goto Y
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eI
	if eI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[113])))
	G = Fn8848(m, jX)
	a = m.M
	if G == 0 {
		p = 32
		q = F
		goto e
	}
	jY = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[135])))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if eM == 0 {
		goto bH
	}
	j0 = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, G, eL)
	a = m.M
	ao = j0
bI:
	if ao != 0 {
		goto bJ
	}
	i = 32
	j = F
	k = G
	goto d
bH:
	j1 = m.Env.PyObject_GetAttr(m, G, eL)
	a = m.M
	ao = j1
	goto bI
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	H = Fn8849(m, F, ao, 0)
	a = m.M
	if H == 0 {
		h = ao
		l = 31
		n = F
		o = 0
		goto c
	}
	eP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eP {
		goto ab
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eQ
	if eQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ab:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eR {
		goto ac
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eS
	if eS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ac:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[115])))
	I = Fn8848(m, j3)
	a = m.M
	if I == 0 {
		i = 33
		j = 0
		k = H
		goto d
	}
	j4 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[135])))
	j5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if eU == 0 {
		goto bK
	}
	j6 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, I, eT)
	a = m.M
	ap = j6
bL:
	eV = 33
	if ap == 0 {
		e = I
		f = eV
		g = H
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto ad
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	J = Fn8849(m, H, ap, 0)
	a = m.M
	if J != 0 {
		goto bM
	}
	i = 32
	j = ap
	k = H
	goto d
bK:
	j7 = m.Env.PyObject_GetAttr(m, I, eT)
	a = m.M
	ap = j7
	goto bL
bM:
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto ae
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	e0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	e2 = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[117])))
	K = Fn8848(m, j9)
	a = m.M
	if K == 0 {
		h = J
		l = 34
		n = 0
		o = e2
		goto c
	}
	ka = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[135])))
	kb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if e4 == 0 {
		goto bN
	}
	kc = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, K, e3)
	a = m.M
	aq = kc
bO:
	if aq != 0 {
		goto bP
	}
	h = J
	l = 34
	n = K
	o = e2
	goto c
bN:
	kd = m.Env.PyObject_GetAttr(m, K, e3)
	a = m.M
	aq = kd
	goto bO
bP:
	e5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e5 {
		goto ag
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e6
	if e6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	L = Fn8849(m, J, aq, 0)
	a = m.M
	if L == 0 {
		e = J
		f = eV
		g = aq
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto ah
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e8
	if e8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	e9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e9 {
		goto ai
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fa
	if fa != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ai:
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[119])))
	N = Fn8848(m, kf)
	a = m.M
	if N == 0 {
		p = 35
		q = L
		goto e
	}
	kg = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[135])))
	kh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if fc == 0 {
		goto bQ
	}
	ki = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, N, fb)
	a = m.M
	ar = ki
bR:
	if ar != 0 {
		goto bS
	}
	i = 35
	j = L
	k = N
	goto d
bQ:
	kj = m.Env.PyObject_GetAttr(m, N, fb)
	a = m.M
	ar = kj
	goto bR
bS:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	O = Fn8849(m, L, ar, 0)
	a = m.M
	if O == 0 {
		h = ar
		l = 34
		n = L
		o = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
al:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[121])))
	P = Fn8848(m, kl)
	a = m.M
	if P == 0 {
		i = 36
		j = 0
		k = O
		goto d
	}
	km = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[135])))
	kn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if fk == 0 {
		goto bT
	}
	ko = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, P, fj)
	a = m.M
	as = ko
bU:
	fl = 36
	if as == 0 {
		e = P
		f = fl
		g = O
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	Q = Fn8849(m, O, as, 0)
	a = m.M
	if Q != 0 {
		goto bV
	}
	i = 35
	j = as
	k = O
	goto d
bT:
	kp = m.Env.PyObject_GetAttr(m, P, fj)
	a = m.M
	as = kp
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ao:
	fs = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[123])))
	R = Fn8848(m, kr)
	a = m.M
	if R == 0 {
		h = Q
		l = 37
		n = 0
		o = fs
		goto c
	}
	ks = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[135])))
	kt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if fu == 0 {
		goto bW
	}
	ku = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, R, ft)
	a = m.M
	at = ku
bX:
	if at != 0 {
		goto bY
	}
	h = Q
	l = 37
	n = R
	o = fs
	goto c
bW:
	kv = m.Env.PyObject_GetAttr(m, R, ft)
	a = m.M
	at = kv
	goto bX
bY:
	fv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fv {
		goto ap
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	S = Fn8849(m, Q, at, 0)
	a = m.M
	if S == 0 {
		e = Q
		f = fl
		g = at
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fx {
		goto aq
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fy
	if fy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	fz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fz {
		goto ar
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[125])))
	T = Fn8848(m, kx)
	a = m.M
	if T == 0 {
		p = 38
		q = S
		goto e
	}
	ky = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[135])))
	kz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fC == 0 {
		goto bZ
	}
	kA = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, T, fB)
	a = m.M
	au = kA
b0:
	if au != 0 {
		goto b1
	}
	i = 38
	j = S
	k = T
	goto d
bZ:
	kB = m.Env.PyObject_GetAttr(m, T, fB)
	a = m.M
	au = kB
	goto b0
b1:
	fD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fD {
		goto as
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fE
	if fE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	U = Fn8849(m, S, au, 0)
	a = m.M
	if U == 0 {
		h = au
		l = 37
		n = S
		o = 0
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fF {
		goto at
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fG
	if fG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	fH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fH {
		goto au
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fI
	if fI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[127])))
	V = Fn8848(m, kD)
	a = m.M
	if V == 0 {
		i = 39
		j = 0
		k = U
		goto d
	}
	kE = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[135])))
	kF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if fK == 0 {
		goto b2
	}
	kG = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, V, fJ)
	a = m.M
	av = kG
b3:
	fL = 39
	if av == 0 {
		e = V
		f = fL
		g = U
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto av
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	W = Fn8849(m, U, av, 0)
	a = m.M
	if W != 0 {
		goto b4
	}
	i = 38
	j = av
	k = U
	goto d
b2:
	kH = m.Env.PyObject_GetAttr(m, V, fJ)
	a = m.M
	av = kH
	goto b3
b4:
	fO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fO {
		goto aw
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
	if fP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	fQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fQ {
		goto ax
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fR
	if fR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	fS = 0
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[131])))
	X = Fn8848(m, kJ)
	a = m.M
	if X == 0 {
		h = W
		l = 40
		n = 0
		o = fS
		goto c
	}
	kK = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[135])))
	kL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fU == 0 {
		goto b5
	}
	kM = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, X, fT)
	a = m.M
	aw = kM
b6:
	if aw != 0 {
		goto b7
	}
	h = W
	l = 40
	n = X
	o = fS
	goto c
b5:
	kN = m.Env.PyObject_GetAttr(m, X, fT)
	a = m.M
	aw = kN
	goto b6
b7:
	fV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fV {
		goto ay
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fW
	if fW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	Y = Fn8849(m, W, aw, 0)
	a = m.M
	if Y == 0 {
		e = W
		f = fL
		g = aw
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fX {
		goto az
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fY
	if fY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fZ {
		goto aA
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f0
	if f0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aA:
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[129])))
	Z = Fn8848(m, kP)
	a = m.M
	if Z == 0 {
		p = 41
		q = Y
		goto e
	}
	kQ = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[135])))
	kR = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if f2 == 0 {
		goto b8
	}
	kS = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, Z, f1)
	a = m.M
	ax = kS
b9:
	f3 = 41
	if ax == 0 {
		i = f3
		j = Y
		k = Z
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f4 {
		goto aB
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f5
	if f5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	aa = Fn8849(m, Y, ax, 0)
	a = m.M
	if aa != 0 {
		goto ca
	}
	h = ax
	l = 40
	n = Y
	o = 0
	goto c
b8:
	kT = m.Env.PyObject_GetAttr(m, Z, f1)
	a = m.M
	ax = kT
	goto b9
ca:
	f6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f6 {
		goto aC
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f7
	if f7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f8 {
		goto aD
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f9
	if f9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[133])))
	ab = Fn8848(m, kV)
	a = m.M
	if ab == 0 {
		i = 42
		j = 0
		k = aa
		goto d
	}
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[135])))
	kX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if gb == 0 {
		goto cb
	}
	kY = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, ab, ga)
	a = m.M
	ay = kY
cc:
	if ay != 0 {
		goto cd
	}
	e = ab
	f = 42
	g = aa
	goto b
cb:
	kZ = m.Env.PyObject_GetAttr(m, ab, ga)
	a = m.M
	ay = kZ
	goto cc
cd:
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gc {
		goto aE
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gd
	if gd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aE:
	ge = 0
	aV = Fn8849(m, aa, ay, ge)
	a = m.M
	if aV == ge {
		i = f3
		j = ay
		k = aa
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto aF
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aF:
	gh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gh {
		goto aG
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gi
	if gi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	bZ = 0
	gj = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[80])))
	k1 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[135])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aV)
	a = m.M
	if k2 < bZ {
		g7 = aV
		g8 = bZ
		goto J
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gk {
		goto aH
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gl
	if gl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aH:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[99])))
	ac = Fn8848(m, k4)
	a = m.M
	if ac == 0 {
		c = 1
		d = 44
		goto a
	}
	k5 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[136])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gn == 0 {
		goto ce
	}
	k7 = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, ac, gm)
	a = m.M
	az = k7
cf:
	if az != 0 {
		goto cg
	}
	e = ac
	f = 44
	g = bZ
	goto b
ce:
	k8 = m.Env.PyObject_GetAttr(m, ac, gm)
	a = m.M
	az = k8
	goto cf
cg:
	gp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gp {
		goto aI
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gq
	if gq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[137])))
	gr = Fn8850(m, az, la)
	a = m.M
	if !(0 <= gr) {
		p = 44
		q = az
		goto e
	}
	gs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gs {
		goto aJ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gt
	if gt != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aJ:
	if gr == 0 {
		goto ch
	}
	b0 = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[138])))
	gu = 1
	ld = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[139])))
	aW = Fn8846(m, lc, b+48, gu, ld, gu)
	a = m.M
	if aW != 0 {
		goto ci
	}
	c = 1
	d = 45
	goto a
h:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto cj
	}
	c = 1
	d = 51
	goto a
aK:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	goto h
ch:
	b1 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[140])))
	gJ = 1
	ls = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[141])))
	aY = Fn8846(m, lr, b+48, gJ, ls, gJ)
	a = m.M
	if aY != 0 {
		goto ck
	}
	c = 1
	d = 48
	goto a
ci:
	le = Fn8847(m, aW)
	a = m.M
	if !(0 <= le) {
		p = 45
		q = aW
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gv {
		goto aL
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gw
	if gw != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[135])))
	ad = Fn8848(m, lg)
	a = m.M
	if ad == 0 {
		c = 1
		d = 46
		goto a
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[138])))
	ae = Fn8848(m, li)
	a = m.M
	if ae == 0 {
		p = 46
		q = ad
		goto e
	}
	lj = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[135])))
	lk = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(lk)+72))
	if gy == 0 {
		goto cl
	}
	ll = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ae, gx)
	a = m.M
	aA = ll
cm:
	if aA != 0 {
		goto cn
	}
	h = ae
	l = 46
	n = ad
	o = 0
	goto c
cl:
	lm = m.Env.PyObject_GetAttr(m, ae, gx)
	a = m.M
	aA = lm
	goto cm
cn:
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aM:
	aX = Fn8849(m, ad, aA, 1)
	a = m.M
	if aX == 0 {
		i = 46
		j = ad
		k = aA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gB {
		goto aN
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gC
	if gC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	gD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gD {
		goto aO
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gE
	if gE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	gF = 0
	gG = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[80])))
	lo = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[135])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, aX)
	a = m.M
	if !(gF <= lp) {
		e = aX
		f = 46
		g = gF
		goto b
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gH {
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gI
	if gI == 0 {
		gY = aX
		goto aK
	}
	goto h
ck:
	bi = 0
	lt = Fn8847(m, aY)
	a = m.M
	if !(bi <= lt) {
		h = aY
		l = 48
		n = bi
		o = 0
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aP:
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[135])))
	af = Fn8848(m, lv)
	a = m.M
	if af == 0 {
		c = 1
		d = 49
		goto a
	}
	b2 = 49
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[140])))
	ag = Fn8848(m, lx)
	a = m.M
	if ag == 0 {
		h = af
		l = b2
		n = bi
		o = 0
		goto c
	}
	ly = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[135])))
	lz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gN == 0 {
		goto co
	}
	lA = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, ag, gM)
	a = m.M
	aB = lA
cp:
	if aB != 0 {
		goto cq
	}
	h = af
	l = b2
	n = bi
	o = ag
	goto c
co:
	lB = m.Env.PyObject_GetAttr(m, ag, gM)
	a = m.M
	aB = lB
	goto cp
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gO {
		goto aQ
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gP
	if gP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aQ:
	aZ = Fn8849(m, af, aB, 1)
	a = m.M
	if aZ == 0 {
		h = af
		l = b2
		n = aB
		o = 0
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto aR
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	gS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gS {
		goto aS
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gT
	if gT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	gU = 0
	gV = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[80])))
	lD = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[135])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aZ)
	a = m.M
	if !(gU <= lE) {
		i = 49
		j = gU
		k = aZ
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gW {
		goto h
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gX
	if gX != 0 {
		goto h
	}
	gY = aZ
	goto aK
cj:
	gZ = 51
	g0 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[142])))
	lG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[143])))
	lH = m.Env.PyDict_SetItem(m, u, lF, lG)
	a = m.M
	if !(0 <= lH) {
		i = gZ
		j = 0
		k = u
		goto d
	}
	bj = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[144])))
	lJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[145])))
	lK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
	lL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[146])))
	ah = Fn8851(m, lI, lJ, lK, lL)
	a = m.M
	if ah == 0 {
		i = gZ
		j = 0
		k = u
		goto d
	}
	lM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5 + 1
	if a5 == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	g1 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[80])))
	lO = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[144])))
	lP = m.Env.PyDict_SetItem(m, lN, lO, ah)
	a = m.M
	if !(0 <= lP) {
		p = 51
		q = ah
		goto e
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aT
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		goto g
	}
	g4 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[80])))
	lR = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[147])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, a0)
	a = m.M
	if !(0 <= lS) {
		p = 1
		q = a0
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g5 {
		goto f
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g6
	if g6 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto f
aY:
	l1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l1 != 0 {
		goto f
	}
	l2 = m.G1
	l3 = m.G3
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.Env.PyErr_SetString(m, l4, l2+46841)
	a = m.M
	goto f
a0:
	ho = 0
	goto a1
}
func Fn12657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jd, b, bB, je, cv, cw, dh, cx, di, cy, dj, cz, dk, cA, dl, cB int32
	var dm, cC, jf, jg, dn, jh, do, ji, dp, aH, dq, jj, dr, jk, ds, aI int32
	var jl, cD, jm, cE, jn, cF, jo, cG, bC, dt, du, bD, dv, cH, cI, cJ int32
	var dw, cK, dx, cL, dy, cM, dz, jp, dA, jq, dB, cN, jr, dC, js, dD int32
	var a7, jt, dE, dF, ju, jv, jw, ag, U, ah, jx, jy, jz, c, dG, dH int32
	var B, jA, dI, dJ, bE, cO, jB, jC, jD, dK, dL, jE, jF, u, dM, dN int32
	var dO, dP, jG, jH, bF, dQ, cP, dR, dS, dT, dU, dV, jI, dW, jJ, dX int32
	var jK, jL, ai, dY, jM, jN, jO, dZ, d0, jP, d1, jQ, d2, jR, jS, d3 int32
	var d4, d5, jT, jU, aj, d6, d7, jV, d8, jW, d9, jX, jY, ea, eb, ec int32
	var ed, jZ, ee, j0, ef, j1, j2, eg, j3, ak, j4, eh, j5, ei, j6, j7 int32
	var ej, ek, el, em, en, eo, ep, j8, eq, j9, ka, er, kb, es, kc, et int32
	var kd, ke, kf, kg, eu, kh, ki, V, kj, ev, kk, ew, kl, km, w, x int32
	var ex, ey, kn, ez, ko, eA, kp, kq, aJ, cQ, kr, ks, cR, cS, eB, eC int32
	var eD, eE, cT, eF, eG, a8, n, eH, eI, eJ, eK, kt, eL, ku, eM, kv int32
	var kw, o, kx, ky, W, kz, eN, kA, eO, kB, kC, C, X, eP, eQ, kD int32
	var kE, cU, cV, eR, eS, eT, eU, a9, eV, cW, eW, f, eX, eY, eZ, kF int32
	var kG, Y, kH, e0, kI, e1, kJ, kK, D, e2, e3, e4, e5, e6, bG, e7 int32
	var e8, kL, kM, cX, cY, e9, fa, fb, fc, ba, fd, fe, cZ, d, ff, fg int32
	var c0, kN, kO, Z, kP, fh, kQ, fi, kR, kS, E, fj, fk, kT, kU, c1 int32
	var c2, fl, fm, fn, fo, bb, fp, fq, c3, e, fr, fs, c4, kV, kW, kX int32
	var kY, ft, fu, kZ, k0, k1, k2, fv, fw, k3, k4, k5, k6, fx, fy, k7 int32
	var fz, k8, fA, k9, la, lb, lc, fB, fC, ld, fD, le, fE, lf, lg, lh int32
	var li, fF, fG, lj, fH, lk, fI, ll, lm, ln, lo, fJ, fK, bH, lp, lq int32
	var bI, lr, ls, bc, aK, fL, fM, lt, lu, aa, lv, fN, lw, fO, lx, ly int32
	var y, fP, fQ, lz, fR, lA, fS, lB, lC, aL, fT, fU, fV, bJ, lD, lE int32
	var c5, c6, fW, fX, fY, fZ, f0, c7, f1, bd, lF, bK, f2, f3, f4, f5 int32
	var f6, f7, f8, lG, f9, lH, ga, lI, lJ, r, gb, lK, gc, lL, gd, lM int32
	var lN, F, lO, ge, lP, gf, lQ, lR, aM, gg, gh, gi, gj, lS, lT, bL int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, lU, lV, ab, lW, gu, lX, gv int32
	var lY, lZ, q, gw, gx, c8, gy, l4, l5, gz, gA, l6, l7, gB, gC, l8 int32
	var l9, gD, gE, ma, mb, gF, gG, mc, md, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, me, mf, mg, mh, gP, gQ, gR, gS, mi, gT, mj, gU, mk, ml, al int32
	var mm, mn, G, gV, gW, be, g, mo, mp, mq, mr, gX, gY, ms, mt, mu int32
	var mv, gZ, g0, mw, mx, ac, my, g1, mz, g2, mA, mB, v, g3, g4, g5 int32
	var g6, mC, mD, z, g7, c9, g8, g9, ha, mE, mF, mG, mH, hb, hc, hd int32
	var he, mI, mJ, mK, mL, hf, hg, mM, hh, mN, hi, mO, mP, p, hj, mQ int32
	var hk, mR, hl, mS, mT, H, da, mU, hm, mV, hn, mW, mX, ad, ho, hp int32
	var hq, mY, hr, mZ, hs, m0, m1, am, ht, m2, hu, m3, hv, m4, m5, aN int32
	var m6, m7, bM, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, m8 int32
	var m9, hI, na, hJ, nb, nc, s, hK, nd, ne, ae, nf, hL, ng, hM, nh int32
	var ni, aO, hN, hO, hP, nj, nk, nl, bN, hQ, hR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, bO, h1, h2, h3, h4, h5, h6, h7, bf, h8, h9, ia int32
	var ib, ic, id, db, h, i, j, k, l, ie, I, J, K, L, N, O int32
	var P, Q, A, R, S, T, ig, ih, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, ii, ij, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, ik, il, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, b0, b1, b2, b3, b4, b5, b6, b7, b8, im, in, an int32
	var ao, ap, aq, ar, as, at, au, io, ip, dc, dd, de, bz, b9, ca, cb int32
	var cc, cd, ce, cf, cg, iq, ir, is, it, iu, iv, iw, ix, iy, iz, av int32
	var aw, ax, aZ, ay, az, aA, iA, df, a0, a1, a2, a3, a4, a5, a6, iB int32
	var iC, aB, aC, aD, aE, aF, aG, iD, iE, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, t, iN, af, ch, iO, iP, ci, iQ, iR, cj, iS, iT, ck, iU, iV int32
	var cl, iW, iX, cm, iY, iZ, cn, co, nm, nn, no, cp, i0, i1, cq, i2 int32
	var i3, cr, i4, i5, cs, i6, i7, ct, i8, i9, cu, ja, jb, jc, bA int32
	var dg, np, nq, nr int64
	_, _, _ = jt, jw, no
	jd = m.G0
	b = jd - 128
	m.G0 = b
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	bB = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = je
	np = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nr
	if l3 == 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto p
	}
	if cv == 0 {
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
		goto T
	case 5:
		goto U
	case 6:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 30144
	jt = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto a9
	}
	dE = a7 + 6181
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	if l2 < 4 {
		goto bb
	}
	dF = 6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	ju = m.G10
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, a7+122397, b)
	a = m.M
h:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cq == 0 {
		goto q
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i2 {
		goto q
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i3
	if i3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cr == 0 {
		goto r
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i4 {
		goto r
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i5
	if i5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
r:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cs == 0 {
		goto s
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < i6 {
		goto s
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = i7
	if i7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto t
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i8 {
		goto t
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i9
	if i9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
t:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cu == 0 {
		goto u
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ja {
		goto u
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jb
	if jb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
u:
	jc = m.G1
	Fn12445(m, jc+98867, 632, jc+854)
	a = m.M
	bA = 0
i:
	m.G0 = b + 128
	return bA
p:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cp == 0 {
		goto h
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i0 {
		goto h
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i1
	if i1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = co + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = co + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co + 30144
	nm = m.G10
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, co+122397, b+32)
	a = m.M
	goto p
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != 0 {
		goto bd
	}
	jx = m.G1
	jy = m.G6
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	m.Env.PyErr_SetString(m, jz, jx+54429)
	a = m.M
	t = 633
b:
	iN = m.G1
	Fn12445(m, iN+98867, t, iN+854)
	a = m.M
	af = 0
k:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ch == 0 {
		goto v
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iO {
		goto v
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iP
	if iP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
v:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ci == 0 {
		goto w
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iQ {
		goto w
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iR
	if iR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cj == 0 {
		goto x
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iS {
		goto x
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iT
	if iT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ck == 0 {
		goto y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iU {
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iV
	if iV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cl == 0 {
		goto z
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iW {
		goto z
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iX
	if iX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cm == 0 {
		bA = af
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iY {
		bA = af
		goto i
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iZ
	if iZ != 0 {
		bA = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bA = af
	goto i
O:
	cG = 0
	switch l2 + -4 {
	case 0:
		cH = cG
		cI = cG
		goto V
	case 1:
		du = cG
		goto W
	case 2:
		goto be
	default:
		goto a8
	}
P:
	cC = 0
	jf = m.G1
	jg = Fn12564(m, l3, l1+l2<<2, b+64, cC, b+96, l2, cv, jf+102489, cC)
	a = m.M
	if jg < cC {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dn != 0 {
		aH = dn
		goto bf
	}
	jh = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < do {
		goto bg
	}
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(ji))) = do + 1
bg:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dp
	aH = dp
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dq != 0 {
		aI = dq
		goto bh
	}
	jj = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < dr {
		goto bi
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = dr + 1
bi:
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	aI = ds
bh:
	if 3 < uint32(l2) {
		ag = aI
		U = aH
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jl != 0 {
		goto bj
	}
	cn = l2
	goto j
Q:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dm {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dm + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	goto P
R:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dl + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	goto Q
S:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dk {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dk + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	goto R
T:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dj + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cy
	goto S
U:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	di = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < di {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = di + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cx
	goto T
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dh {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dh + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	goto U
bj:
	cD = l2 + 1
	if cD == 4 {
		ag = aI
		U = aH
		goto c
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b+96+cD<<2)))
	if jm == 0 {
		cn = cD
		goto j
	}
	cE = l2 + 2
	if cE == 4 {
		ag = aI
		U = aH
		goto c
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b+96+cE<<2)))
	if jn == 0 {
		cn = cE
		goto j
	}
	cF = l2 + 3
	if cF == 4 {
		ag = aI
		U = aH
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b+96+cF<<2)))
	if jo == 0 {
		cn = cF
		goto j
	}
	ag = aI
	U = aH
	goto c
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dw + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dx + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < dy {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = dy + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dz {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dz + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cM
	if cI != 0 {
		cN = cI
		goto bu
	}
	jp = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < dA {
		goto bv
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = dA + 1
bv:
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dB
	cN = dB
bu:
	if cH != 0 {
		ag = cH
		U = cN
		goto c
	}
	jr = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < dC {
		goto bw
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = dC + 1
bw:
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	ag = dD
	U = cN
	goto c
W:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dv + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	cH = du
	cI = bD
	goto V
be:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dt {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dt + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	du = bC
	goto W
a9:
	dE = a7 + 7131
	goto ba
bb:
	dF = 4
	goto bc
bd:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG + 1
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dI = b + 68
	dJ = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[152])))
	cO = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[153])))
	if cO != jB {
		goto bA
	}
	dK = 24
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(bE+dK)))
	if dL == 0 {
		goto X
	}
	jE = m.T0[dL].(func(*base.Module, int32, int32, int32, int32) int32)(m, bE, dI, -2147483646, 0)
	a = m.M
	u = jE
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dM {
		goto Y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dN
	if dN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	dO = 633
	if u == 0 {
		t = dO
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dP + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	bF = m.Env.PyObject_VectorcallMethod(m, jH, b+64, int32(-2147483645), int32(0))
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto A
	}
	cP = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		dS = cP
		goto bE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto A
	}
	dS = dR
bE:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	if bF == 0 {
		t = dO
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dU {
		goto Z
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = dV
	if dV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	jI = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[155])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if dX == 0 {
		goto bF
	}
	jK = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	ai = jK
bG:
	if ai != 0 {
		goto bH
	}
	t = 634
	goto b
X:
	jF = m.Env.PyObject_VectorcallDict(m, bE, dI, int32(-2147483646), int32(0))
	a = m.M
	u = jF
	goto bC
bA:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+85)))
	if jC&8 == 0 {
		goto X
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cO)+28))
	dK = jD
	goto bB
bF:
	jL = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	ai = jL
	goto bG
bH:
	dY = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[156])))
	jO = m.Env.PyObject_SetItem(m, ai, jN, B)
	a = m.M
	if dY <= jO {
		goto bI
	}
	dc = ai
	dd = dY
	de = 634
aa:
	bz = 0
	b9 = dc
	ca = dd
	cb = bz
	cc = bz
	cd = de
	ce = bz
	cf = bz
	cg = bz
bJ:
	iq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iq {
		av = ca
		aw = cb
		ax = cc
		aZ = cd
		ay = ce
		az = cf
		aA = cg
		goto g
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ir
	if ir != 0 {
		av = ca
		aw = cb
		ax = cc
		aZ = cd
		ay = ce
		az = cf
		aA = cg
		goto g
	}
	is = b9
	it = ca
	iu = cb
	iv = cc
	iw = cd
	ix = ce
	iy = cf
	iz = cg
bK:
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
	av = it
	aw = iu
	ax = iv
	aZ = iw
	ay = ix
	az = iy
	aA = iz
g:
	iA = m.G1
	Fn12445(m, iA+98867, aZ, iA+854)
	a = m.M
	df = 0
	if av == df {
		aB = df
		aC = aw
		aD = ax
		aE = ay
		aF = az
		aG = aA
		goto B
	}
	a0 = df
	a1 = av
	a2 = aw
	a3 = ax
	a4 = ay
	a5 = az
	a6 = aA
C:
	iB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iB {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		aF = a5
		aG = a6
		goto B
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iC
	if iC != 0 {
		aB = a0
		aC = a2
		aD = a3
		aE = a4
		aF = a5
		aG = a6
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aB = a0
	aC = a2
	aD = a3
	aE = a4
	aF = a5
	aG = a6
B:
	if aC == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	if aD == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	if aF == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	if aE == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	if aG == 0 {
		af = aB
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iL {
		af = aB
		goto k
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iM
	if iM != 0 {
		af = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = aB
	goto k
bI:
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto ab
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0
	if d0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ab:
	jP = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[157])))
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(jQ)+76))
	if d2 == 0 {
		goto bL
	}
	jR = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, c, d1, B)
	a = m.M
	d3 = jR
bM:
	if 0 <= d3 {
		goto bN
	}
	t = 635
	goto b
bL:
	jS = m.Env.PyObject_SetAttr(m, c, d1, B)
	a = m.M
	d3 = jS
	goto bM
bN:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d4 + 1
bO:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aj = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto ac
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if aj == 0 {
		t = 636
		goto b
	}
	jV = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[159])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if d9 == 0 {
		goto bP
	}
	jX = m.T0[d9].(func(*base.Module, int32, int32, int32) int32)(m, c, d8, aj)
	a = m.M
	ea = jX
bQ:
	eb = 0
	if eb <= ea {
		goto bR
	}
	dc = aj
	dd = eb
	de = 636
	goto aa
bP:
	jY = m.Env.PyObject_SetAttr(m, c, d8, aj)
	a = m.M
	ea = jY
	goto bQ
bR:
	ec = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ec {
		goto ad
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ed
	if ed != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	jZ = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[160])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(j0)+76))
	if ef == 0 {
		goto bS
	}
	j1 = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, c, ee, dH)
	a = m.M
	eg = j1
bT:
	if 0 <= eg {
		goto bU
	}
	t = 637
	goto b
bS:
	j2 = m.Env.PyObject_SetAttr(m, c, ee, dH)
	a = m.M
	eg = j2
	goto bT
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j3 = m.G38
	ak = Fn12434(m, j3, b+68, -2147483648, 0)
	a = m.M
	if ak == 0 {
		t = 638
		goto b
	}
	j4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[161])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if ei == 0 {
		goto bV
	}
	j6 = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, c, eh, ak)
	a = m.M
	ej = j6
bW:
	ek = 0
	if ek <= ej {
		goto bX
	}
	dc = ak
	dd = ek
	de = 638
	goto aa
bV:
	j7 = m.Env.PyObject_SetAttr(m, c, eh, ak)
	a = m.M
	ej = j7
	goto bW
bX:
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto ae
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[162])))
	ep = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[163])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if eq == 0 {
		goto bY
	}
	j9 = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, c, ep, eo)
	a = m.M
	er = j9
bZ:
	if 0 <= er {
		goto b0
	}
	t = 639
	goto b
bY:
	ka = m.Env.PyObject_SetAttr(m, c, ep, eo)
	a = m.M
	er = ka
	goto bZ
b0:
	kb = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[164])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if et == 0 {
		goto b1
	}
	kd = m.G30
	ke = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, c, es, kd)
	a = m.M
	eu = ke
b2:
	if 0 <= eu {
		goto b3
	}
	t = 640
	goto b
b1:
	kf = m.G30
	kg = m.Env.PyObject_SetAttr(m, c, es, kf)
	a = m.M
	eu = kg
	goto b2
b3:
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[165])))
	V = Fn12432(m, ki)
	a = m.M
	if V == 0 {
		t = 642
		goto b
	}
	kj = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[166])))
	kk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if ew == 0 {
		goto b4
	}
	kl = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, V, ev)
	a = m.M
	w = kl
b5:
	if w != 0 {
		goto b6
	}
	x = 0
	I = x
	J = x
	K = x
	L = x
	N = 642
	O = x
	P = x
	Q = x
	A = V
	R = x
	S = x
	T = x
d:
	ig = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ig {
		goto af
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ih
	if ih != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	if T == 0 {
		bg = I
		bh = J
		bi = K
		bj = L
		bk = N
		bl = O
		bm = P
		bn = Q
		bo = R
		bp = S
		goto H
	}
	bP = I
	bQ = J
	bR = K
	bS = L
	bT = N
	bU = O
	bV = P
	bW = Q
	bX = R
	bY = S
	bZ = T
b7:
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ii {
		bg = bP
		bh = bQ
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		bn = bW
		bo = bX
		bp = bY
		goto H
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ij
	if ij != 0 {
		bg = bP
		bh = bQ
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		bn = bW
		bo = bX
		bp = bY
		goto H
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bg = bP
	bh = bQ
	bi = bR
	bj = bS
	bk = bT
	bl = bU
	bm = bV
	bn = bW
	bo = bX
	bp = bY
H:
	if bp == 0 {
		bq = bg
		br = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		bw = bm
		bx = bn
		by = bo
		goto I
	}
	aP = bg
	aQ = bh
	aR = bi
	aS = bj
	aT = bk
	aU = bl
	aV = bm
	aW = bn
	aX = bo
	aY = bp
J:
	ik = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ik {
		bq = aP
		br = aQ
		bs = aR
		bt = aS
		bu = aT
		bv = aU
		bw = aV
		bx = aW
		by = aX
		goto I
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = il
	if il != 0 {
		bq = aP
		br = aQ
		bs = aR
		bt = aS
		bu = aT
		bv = aU
		bw = aV
		bx = aW
		by = aX
		goto I
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	bq = aP
	br = aQ
	bs = aR
	bt = aS
	bu = aT
	bv = aU
	bw = aV
	bx = aW
	by = aX
I:
	if by == 0 {
		an = bq
		ao = br
		ap = bs
		aq = bt
		ar = bu
		as = bv
		at = bw
		au = bx
		goto K
	}
	b0 = bq
	b1 = br
	b2 = bs
	b3 = bt
	b4 = bu
	b5 = bv
	b6 = bw
	b7 = bx
	b8 = by
b8:
	im = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < im {
		an = b0
		ao = b1
		ap = b2
		aq = b3
		ar = b4
		as = b5
		at = b6
		au = b7
		goto K
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = in
	if in != 0 {
		an = b0
		ao = b1
		ap = b2
		aq = b3
		ar = b4
		as = b5
		at = b6
		au = b7
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	an = b0
	ao = b1
	ap = b2
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = b7
K:
	if an == 0 {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < io {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ip
	if ip != 0 {
		av = ao
		aw = ap
		ax = aq
		aZ = ar
		ay = as
		az = at
		aA = au
		goto g
	}
	is = an
	it = ao
	iu = ap
	iv = aq
	iw = ar
	ix = as
	iy = at
	iz = au
	goto bK
b4:
	km = m.Env.PyObject_GetAttr(m, V, ev)
	a = m.M
	w = km
	goto b5
b6:
	ex = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	kn = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[159])))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if eA == 0 {
		goto b9
	}
	kp = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	aJ = kp
ca:
	if aJ != 0 {
		goto cb
	}
	cQ = 0
	e2 = cQ
	e3 = cQ
	e4 = cQ
	e5 = 642
	e6 = w
cc:
	bG = 0
	b0 = bG
	b1 = e2
	b2 = e3
	b3 = e4
	b4 = e5
	b5 = bG
	b6 = bG
	b7 = bG
	b8 = e6
	goto b8
b9:
	kq = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	aJ = kq
	goto ca
a:
	ie = m.G1
	Fn12445(m, ie+98867, h, ie+854)
	a = m.M
	a0 = 0
	a1 = n
	a2 = o
	a3 = i
	a4 = j
	a5 = k
	a6 = l
	goto C
ah:
	db = 0
	h = ic
	i = db
	j = db
	k = db
	l = id
	goto a
ai:
	ic = ib
	id = 0
	goto ah
aj:
	ia = 0
	h = 645
	i = f
	j = ia
	k = ia
	l = h9
	goto a
cd:
	e7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e7 {
		goto ak
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e8
	if e8 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	kL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kM = m.G43
	if kL == kM {
		goto ce
	}
	ba = D
	fd = -2147483647
	fe = b + 68
	cZ = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cZ
	d = Fn12434(m, ba, fe, fd, 0)
	a = m.M
	Fn12417(m, cZ)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
al:
	c0 = 0
	if d == c0 {
		h9 = c0
		goto aj
	}
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[167])))
	Z = Fn12432(m, kO)
	a = m.M
	if Z == 0 {
		h8 = c0
		goto am
	}
	kP = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[168])))
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fi == 0 {
		goto cg
	}
	kR = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, Z, fh)
	a = m.M
	E = kR
ch:
	if E != 0 {
		goto ci
	}
	fT = 646
	fU = 0
	fV = Z
cj:
	bJ = 0
	bP = bJ
	bQ = n
	bR = o
	bS = f
	bT = fT
	bU = fU
	bV = d
	bW = bJ
	bX = bJ
	bY = bJ
	bZ = fV
	goto b7
cb:
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ks = m.G43
	if kr == ks {
		goto ck
	}
	cT = 0
	eF = b + 68
	eG = -2147483647
	a8 = w
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	n = Fn12434(m, a8, eF, eG, 0)
	a = m.M
	Fn12417(m, cT)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eH {
		goto an
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eI
	if eI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto ao
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ao:
	if n != 0 {
		goto cm
	}
	t = 642
	goto b
ck:
	cR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eB {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eB + 1
cn:
	eC = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eC {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eC + 1
co:
	eD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eD {
		goto ap
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eE
	if eE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	cT = cS
	eF = b + 64
	eG = 2
	a8 = cR
	goto cl
cm:
	kt = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[169])))
	ku = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if eM == 0 {
		goto cp
	}
	kv = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, n, eL)
	a = m.M
	o = kv
cq:
	if o != 0 {
		goto cr
	}
	ib = 643
	goto ai
cp:
	kw = m.Env.PyObject_GetAttr(m, n, eL)
	a = m.M
	o = kw
	goto cq
cr:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[167])))
	W = Fn12432(m, ky)
	a = m.M
	if W == 0 {
		ib = 644
		goto ai
	}
	kz = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[170])))
	kA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if eO == 0 {
		goto cs
	}
	kB = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, W, eN)
	a = m.M
	C = kB
ct:
	if C != 0 {
		goto cu
	}
	X = 0
	I = X
	J = n
	K = o
	L = X
	N = 644
	O = X
	P = X
	Q = X
	A = W
	R = X
	S = X
	T = X
	goto d
cs:
	kC = m.Env.PyObject_GetAttr(m, W, eN)
	a = m.M
	C = kC
	goto ct
cu:
	eP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eP {
		goto aq
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eQ
	if eQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	kD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kE = m.G43
	if kD == kE {
		goto cv
	}
	a9 = C
	eV = b + 68
	cW = 0
	eW = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	f = Fn12434(m, a9, eV, eW, 0)
	a = m.M
	Fn12417(m, cW)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eX {
		goto ar
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eY
	if eY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ar:
	eZ = 0
	if f != 0 {
		goto cx
	}
	ic = 644
	id = eZ
	goto ah
cv:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < eR {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = eR + 1
cy:
	eS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eS {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eS + 1
cz:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto as
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
as:
	a9 = cU
	eV = b + 64
	cW = cV
	eW = 2
	goto cw
cx:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[167])))
	Y = Fn12432(m, kG)
	a = m.M
	if Y == 0 {
		h9 = eZ
		goto aj
	}
	kH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[171])))
	kI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if e1 == 0 {
		goto cA
	}
	kJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, Y, e0)
	a = m.M
	D = kJ
cB:
	if D != 0 {
		goto cd
	}
	e2 = n
	e3 = o
	e4 = f
	e5 = 645
	e6 = Y
	goto cc
cA:
	kK = m.Env.PyObject_GetAttr(m, Y, e0)
	a = m.M
	D = kK
	goto cB
ce:
	cX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e9 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e9 + 1
cC:
	fa = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fa {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fa + 1
cD:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto at
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	ba = cX
	fd = 2
	fe = b + 64
	cZ = cY
	goto cf
am:
	h = 646
	i = f
	j = 0
	k = d
	l = h8
	goto a
cg:
	kS = m.Env.PyObject_GetAttr(m, Z, fh)
	a = m.M
	E = kS
	goto ch
L:
	h = 647
	i = f
	j = e
	k = d
	l = 0
	goto a
au:
	bf = 0
	I = bf
	J = n
	K = o
	L = f
	N = h6
	O = e
	P = d
	Q = bf
	A = h7
	R = bf
	S = bf
	T = bf
	goto d
cE:
	lD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lE = m.G43
	if lD == lE {
		goto cF
	}
	f0 = b + 68
	c7 = 0
	f1 = -2147483646
	bd = y
cG:
	lF = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bK = Fn12434(m, bd, f0, f1, 0)
	a = m.M
	Fn12417(m, c7)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f2 {
		goto av
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f3
	if f3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	f4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f4 {
		goto aw
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	if f5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aw:
	f6 = 0
	if bK != 0 {
		goto cH
	}
	h = 654
	i = f
	j = e
	k = d
	l = f6
	goto a
ci:
	fj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fj {
		goto ax
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	kT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kU = m.G43
	if kT == kU {
		goto cI
	}
	bb = E
	fp = -2147483647
	fq = b + 68
	c3 = 0
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c3
	e = Fn12434(m, bb, fq, fp, 0)
	a = m.M
	Fn12417(m, c3)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ay:
	c4 = 0
	if e == c4 {
		h8 = c4
		goto am
	}
	kV = m.G31
	if f == kV {
		goto az
	}
	kW = m.G30
	if f == kW {
		goto az
	}
	kX = m.G5
	if f != kX {
		goto cK
	}
az:
	kY = m.G31
	fu = base.B2i32(f == kY)
cL:
	if fu != 0 {
		goto M
	}
	kZ = m.G31
	if d == kZ {
		goto aA
	}
	k0 = m.G30
	if d == k0 {
		goto aA
	}
	k1 = m.G5
	if d != k1 {
		goto cM
	}
aA:
	k2 = m.G31
	fw = base.B2i32(d == k2)
cN:
	if fw != 0 {
		goto M
	}
	k3 = m.G31
	if e == k3 {
		goto aB
	}
	k4 = m.G30
	if e == k4 {
		goto aB
	}
	k5 = m.G5
	if e != k5 {
		goto cO
	}
aB:
	k6 = m.G31
	fy = base.B2i32(e == k6)
cP:
	if fy != 0 {
		goto M
	}
	k7 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[157])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(k8)+76))
	if fA == 0 {
		goto cQ
	}
	k9 = m.G5
	la = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, c, fz, k9)
	a = m.M
	fB = la
cR:
	fC = 0
	if fC <= fB {
		goto cS
	}
	h = 648
	i = f
	j = e
	k = d
	l = fC
	goto a
cI:
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fl {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fl + 1
cT:
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fm {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fm + 1
cU:
	fn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	bb = c1
	fp = 2
	fq = b + 64
	c3 = c2
	goto cJ
cK:
	ft = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ft < 0 {
		goto L
	}
	fu = ft
	goto cL
M:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[165])))
	aa = Fn12432(m, lu)
	a = m.M
	if aa != 0 {
		goto cV
	}
	h = 654
	i = f
	j = e
	k = d
	l = c4
	goto a
cM:
	fv = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fv < 0 {
		goto L
	}
	fw = fv
	goto cN
cO:
	fx = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fx < 0 {
		goto L
	}
	fy = fx
	goto cP
cQ:
	lb = m.G5
	lc = m.Env.PyObject_SetAttr(m, c, fz, lb)
	a = m.M
	fB = lc
	goto cR
cS:
	ld = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[159])))
	le = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(le)+76))
	if fE == 0 {
		goto cW
	}
	lf = m.G5
	lg = m.T0[fE].(func(*base.Module, int32, int32, int32) int32)(m, c, fD, lf)
	a = m.M
	fF = lg
cX:
	fG = 0
	if fG <= fF {
		goto cY
	}
	h = 649
	i = f
	j = e
	k = d
	l = fG
	goto a
cW:
	lh = m.G5
	li = m.Env.PyObject_SetAttr(m, c, fD, lh)
	a = m.M
	fF = li
	goto cX
cY:
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[160])))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lk)+76))
	if fI == 0 {
		goto cZ
	}
	ll = m.G5
	lm = m.T0[fI].(func(*base.Module, int32, int32, int32) int32)(m, c, fH, ll)
	a = m.M
	fJ = lm
c0:
	fK = 0
	if fK <= fJ {
		goto c1
	}
	h = 650
	i = f
	j = e
	k = d
	l = fK
	goto a
cZ:
	ln = m.G5
	lo = m.Env.PyObject_SetAttr(m, c, fH, ln)
	a = m.M
	fJ = lo
	goto c0
c1:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lq
	bI = 651
	lr = m.G25
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	bc = Fn12434(m, ls, b+68, -2147483647, bH)
	a = m.M
	if bc == bH {
		h = bI
		i = f
		j = e
		k = d
		l = bH
		goto a
	}
	aK = 0
	Fn12435(m, bc, aK, aK, aK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fL {
		h = bI
		i = f
		j = e
		k = d
		l = aK
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM
	if fM != 0 {
		h = bI
		i = f
		j = e
		k = d
		l = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	h = bI
	i = f
	j = e
	k = d
	l = aK
	goto a
cV:
	lv = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[173])))
	lw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fO == 0 {
		goto c2
	}
	lx = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, aa, fN)
	a = m.M
	y = lx
c3:
	if y != 0 {
		goto c4
	}
	h6 = 654
	h7 = aa
	goto au
c2:
	ly = m.Env.PyObject_GetAttr(m, aa, fN)
	a = m.M
	y = ly
	goto c3
c4:
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto aD
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	lz = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[159])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fS == 0 {
		goto c5
	}
	lB = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	aL = lB
c6:
	if aL != 0 {
		goto cE
	}
	fT = 654
	fU = e
	fV = y
	goto cj
c5:
	lC = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	aL = lC
	goto c6
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fW {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fW + 1
c7:
	fX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fX {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX + 1
c8:
	fY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fY {
		goto aE
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fZ
	if fZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	f0 = b + 64
	c7 = c6
	f1 = 3
	bd = c5
	goto cG
cH:
	f7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aF:
	lG = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[174])))
	lH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if ga == 0 {
		goto c9
	}
	lI = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, c, f9)
	a = m.M
	r = lI
da:
	if r != 0 {
		goto db
	}
	h = 655
	i = f
	j = e
	k = d
	l = f6
	goto a
c9:
	lJ = m.Env.PyObject_GetAttr(m, c, f9)
	a = m.M
	r = lJ
	goto da
db:
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gb + 1
dc:
	lK = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[160])))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gd == 0 {
		goto dd
	}
	lM = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, c, gc)
	a = m.M
	F = lM
de:
	if F != 0 {
		goto df
	}
	gg = 0
dg:
	gh = 0
	I = gh
	J = n
	K = o
	L = f
	N = 655
	O = e
	P = d
	Q = gh
	A = r
	R = gg
	S = 0
	T = r
	goto d
dd:
	lN = m.Env.PyObject_GetAttr(m, c, gc)
	a = m.M
	F = lN
	goto de
dh:
	gi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bL = m.Env.PyObject_VectorcallMethod(m, lT, b+64, int32(-2147483645), int32(0))
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gk {
		goto aH
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	if gl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto aI
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto aJ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	gr = 0
	if bL != 0 {
		goto di
	}
	h = 655
	i = f
	j = e
	k = d
	l = gr
	goto a
df:
	lO = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[176])))
	lP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gf == 0 {
		goto dj
	}
	lQ = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, F, ge)
	a = m.M
	aM = lQ
dk:
	if aM != 0 {
		goto dh
	}
	gg = F
	goto dg
dj:
	lR = m.Env.PyObject_GetAttr(m, F, ge)
	a = m.M
	aM = lR
	goto dk
di:
	gs = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gs {
		goto aK
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gt
	if gt != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aK:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[177])))
	ab = Fn12432(m, lV)
	a = m.M
	if ab == 0 {
		h = 668
		i = f
		j = e
		k = d
		l = gr
		goto a
	}
	lW = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[178])))
	lX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if gv == 0 {
		goto dl
	}
	lY = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, ab, gu)
	a = m.M
	q = lY
dm:
	if q != 0 {
		goto dn
	}
	h6 = 668
	h7 = ab
	goto au
dl:
	lZ = m.Env.PyObject_GetAttr(m, ab, gu)
	a = m.M
	q = lZ
	goto dm
dn:
	gw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gw {
		goto aL
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gx
	if gx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	c8 = 0
	gy = 668
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[179])))
	gz = Fn12433(m, q, l5)
	a = m.M
	if gz < c8 {
		h2 = gy
		h3 = c8
		h4 = q
		goto aM
	}
	if gz != 0 {
		goto l
	}
	gA = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[180])))
	gB = Fn12433(m, q, l7)
	a = m.M
	if gB < gA {
		bO = gA
		goto m
	}
	if gB != 0 {
		goto l
	}
	gC = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[181])))
	gD = Fn12433(m, q, l9)
	a = m.M
	if gD < gC {
		bO = gC
		goto m
	}
	if gD != 0 {
		goto l
	}
	gE = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[182])))
	gF = Fn12433(m, q, mb)
	a = m.M
	if gF < gE {
		bO = gE
		goto m
	}
	if gF != 0 {
		goto l
	}
	gG = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[183])))
	gH = Fn12433(m, q, md)
	a = m.M
	if gH < gG {
		bO = gG
		goto m
	}
	gI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gI {
		goto aN
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gJ
	if gJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	if gH != 0 {
		goto n
	}
	gK = m.G30
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < gL {
		g = gK
		goto e
	}
	gM = m.G30
	*(*int32)(unsafe.Add(a, uint32(gM))) = gL + 1
	g = gM
e:
	mo = m.G31
	if e == mo {
		goto aO
	}
	mp = m.G30
	if e == mp {
		goto aO
	}
	mq = m.G5
	if e != mq {
		goto do
	}
aO:
	mr = m.G31
	gY = base.B2i32(e == mr)
dp:
	if gY != 0 {
		goto aP
	}
	ms = m.G31
	if d == ms {
		goto aQ
	}
	mt = m.G30
	if d == mt {
		goto aQ
	}
	mu = m.G5
	if d != mu {
		goto dq
	}
aQ:
	mv = m.G31
	g0 = base.B2i32(d == mv)
dr:
	if g0 == 0 {
		goto f
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[177])))
	ac = Fn12432(m, mx)
	a = m.M
	if ac != 0 {
		goto ds
	}
	h = 671
	i = f
	j = e
	k = d
	l = g
	goto a
aM:
	h5 = 0
	aP = h5
	aQ = n
	aR = o
	aS = f
	aT = h2
	aU = e
	aV = d
	aW = h5
	aX = h3
	aY = h4
	goto J
m:
	h1 = 0
	aP = bO
	aQ = n
	aR = o
	aS = f
	aT = gy
	aU = e
	aV = d
	aW = h1
	aX = h1
	aY = q
	goto J
n:
	me = m.G31
	if d == me {
		goto aR
	}
	mf = m.G30
	if d == mf {
		goto aR
	}
	mg = m.G5
	if d != mg {
		goto dt
	}
aR:
	mh = m.G31
	gR = base.B2i32(d == mh)
du:
	if gR != 0 {
		goto dv
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
	g = d
	goto e
l:
	gN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gN {
		goto n
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	if gO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
dt:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if gP <= gQ {
		gR = gQ
		goto du
	}
	h = 669
	i = f
	j = e
	k = d
	l = gP
	goto a
dv:
	mi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[184])))
	mj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mj)+72))
	if gU == 0 {
		goto dw
	}
	mk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, n, gT)
	a = m.M
	al = mk
dx:
	if al != 0 {
		goto dy
	}
	h = 669
	i = f
	j = e
	k = d
	l = 0
	goto a
dw:
	ml = m.Env.PyObject_GetAttr(m, n, gT)
	a = m.M
	al = ml
	goto dx
dy:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[162])))
	G = Fn12658(m, al, mn)
	a = m.M
	if G == 0 {
		h2 = 669
		h3 = 0
		h4 = al
		goto aM
	}
	gV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gV {
		goto aS
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gW
	if gW != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	if be == 1073741823 {
		g = G
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		g = G
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	g = G
	goto e
do:
	gX = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= gX {
		gY = gX
		goto dp
	}
	h = 670
	i = f
	j = e
	k = d
	l = g
	goto a
f:
	m8 = m.G5
	if U == m8 {
		goto o
	}
	m9 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[174])))
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hJ == 0 {
		goto dz
	}
	nb = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, c, hI)
	a = m.M
	s = nb
dA:
	if s != 0 {
		goto dB
	}
	h = 679
	i = f
	j = e
	k = d
	l = g
	goto a
aP:
	mM = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[174])))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if hi == 0 {
		goto dC
	}
	mO = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, hh)
	a = m.M
	p = mO
dD:
	if p != 0 {
		goto dE
	}
	h = 674
	i = f
	j = e
	k = d
	l = g
	goto a
dq:
	gZ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto dr
	}
	h = 670
	i = f
	j = e
	k = d
	l = g
	goto a
ds:
	my = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[178])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if g2 == 0 {
		goto dF
	}
	mA = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, ac, g1)
	a = m.M
	v = mA
dG:
	if v != 0 {
		goto dH
	}
	aP = 0
	aQ = n
	aR = o
	aS = f
	aT = 671
	aU = e
	aV = d
	aW = g
	aX = c8
	aY = ac
	goto J
dF:
	mB = m.Env.PyObject_GetAttr(m, ac, g1)
	a = m.M
	v = mB
	goto dG
dH:
	g3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g3 {
		goto aT
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g4
	if g4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	g5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g5 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g5 + 1
dI:
	g6 = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	z = m.Env.PyObject_VectorcallMethod(m, mD, b+64, int32(-2147483646), int32(0))
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g7 {
		goto N
	}
	c9 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c9
	if c9 != 0 {
		g9 = c9
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g8 {
		goto N
	}
	g9 = g8
dJ:
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ha
	if ha != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if z == 0 {
		h = 671
		i = f
		j = e
		k = d
		l = g
		goto a
	}
	mE = m.G31
	if z == mE {
		goto aU
	}
	mF = m.G30
	if z == mF {
		goto aU
	}
	mG = m.G5
	if z != mG {
		goto dK
	}
aU:
	mH = m.G31
	hc = base.B2i32(z == mH)
dL:
	hd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hd {
		goto aV
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = he
	if he != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	if hc != 0 {
		goto f
	}
	mI = m.G31
	if g == mI {
		goto aW
	}
	mJ = m.G30
	if g == mJ {
		goto aW
	}
	mK = m.G5
	if g != mK {
		goto dM
	}
aW:
	mL = m.G31
	hg = base.B2i32(g == mL)
dN:
	if hg != 0 {
		goto f
	}
	goto aP
dK:
	hb = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= hb {
		hc = hb
		goto dL
	}
	b9 = z
	ca = n
	cb = o
	cc = f
	cd = 671
	ce = e
	cf = d
	cg = g
	goto bJ
dM:
	hf = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= hf {
		hg = hf
		goto dN
	}
	h = 672
	i = f
	j = e
	k = d
	l = g
	goto a
dC:
	mP = m.Env.PyObject_GetAttr(m, c, hh)
	a = m.M
	p = mP
	goto dD
dE:
	hj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hj {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hj + 1
dO:
	mQ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[174])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if hl == 0 {
		goto dP
	}
	mS = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	H = mS
dQ:
	da = 0
	if H != 0 {
		goto dR
	}
	ho = 0
dS:
	I = da
	J = n
	K = o
	L = f
	N = 674
	O = e
	P = d
	Q = g
	A = p
	R = 0
	S = ho
	T = p
	goto d
dP:
	mT = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	H = mT
	goto dQ
dT:
	hp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hp {
		goto aX
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hq
	if hq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	mY = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[159])))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if hs == 0 {
		goto dU
	}
	m0 = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	am = m0
dV:
	ht = 675
	if am != 0 {
		goto dW
	}
	I = da
	J = n
	K = o
	L = f
	N = ht
	O = e
	P = d
	Q = g
	A = p
	R = ad
	S = 0
	T = p
	goto d
dR:
	mU = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[187])))
	mV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hn == 0 {
		goto dX
	}
	mW = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, H, hm)
	a = m.M
	ad = mW
dY:
	if ad != 0 {
		goto dT
	}
	ho = H
	goto dS
dX:
	mX = m.Env.PyObject_GetAttr(m, H, hm)
	a = m.M
	ad = mX
	goto dY
dU:
	m1 = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	am = m1
	goto dV
dW:
	m2 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[188])))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if hv == 0 {
		goto dZ
	}
	m4 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, c, hu)
	a = m.M
	aN = m4
d0:
	if aN != 0 {
		goto d1
	}
	I = da
	J = n
	K = o
	L = f
	N = ht
	O = e
	P = d
	Q = g
	A = p
	R = ad
	S = am
	T = p
	goto d
dZ:
	m5 = m.Env.PyObject_GetAttr(m, c, hu)
	a = m.M
	aN = m5
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bM = m.Env.PyObject_VectorcallMethod(m, m7, b+64, int32(-2147483644), int32(0))
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hw {
		goto aY
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hx
	if hx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aY:
	hy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hy {
		goto aZ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hz
	if hz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aZ:
	hA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hA {
		goto a0
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hB
	if hB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hC {
		goto a1
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hD
	if hD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	hE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	if bM == 0 {
		h = 674
		i = f
		j = e
		k = d
		l = g
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hG {
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hH
	if hH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto f
o:
	hY = m.G5
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < hZ {
		a0 = hY
		a1 = n
		a2 = o
		a3 = f
		a4 = e
		a5 = d
		a6 = g
		goto C
	}
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h0))) = hZ + 1
	a0 = h0
	a1 = n
	a2 = o
	a3 = f
	a4 = e
	a5 = d
	a6 = g
	goto C
dz:
	nc = m.Env.PyObject_GetAttr(m, c, hI)
	a = m.M
	s = nc
	goto dA
dB:
	hK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hK + 1
d2:
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[189])))
	ae = Fn12432(m, ne)
	a = m.M
	if ae != 0 {
		goto d3
	}
	hN = 0
d4:
	I = s
	J = n
	K = o
	L = f
	N = 679
	O = e
	P = d
	Q = g
	A = s
	R = 0
	S = hN
	T = 0
	goto d
d5:
	hO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hO {
		goto a3
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hP
	if hP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a3:
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bN = m.Env.PyObject_VectorcallMethod(m, nl, b+64, int32(-2147483644), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hQ {
		goto a4
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hR
	if hR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	hS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hS {
		goto a5
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hT
	if hT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	hU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hU {
		goto a6
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hV
	if hV != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	if bN != 0 {
		goto d6
	}
	h = 679
	i = f
	j = e
	k = d
	l = g
	goto a
d3:
	nf = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[190])))
	ng = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hM == 0 {
		goto d7
	}
	nh = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, ae, hL)
	a = m.M
	aO = nh
d8:
	if aO != 0 {
		goto d5
	}
	hN = ae
	goto d4
d7:
	ni = m.Env.PyObject_GetAttr(m, ae, hL)
	a = m.M
	aO = ni
	goto d8
d6:
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto o
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto o
}
func Fn12957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c7, jd, b, bd, c8, je, jf, c9, x, da, db, dc, jg, jh, dd, de int32
	var df, dg, bX, dh, bY, ji, di, jj, bZ, be, bf, dj, bg, aF, dk, b0 int32
	var b1, r, K, L, jk, jl, dl, jm, b2, dm, b3, dn, b4, do, b5, dp int32
	var dq, jn, jo, jp, dr, ds, jq, aG, jr, js, b6, jt, ju, jv, jw, dt int32
	var G, jx, jy, jz, jA, jB, b7, du, dv, dw, jC, b8, dx, jD, jE, dy int32
	var dz, dA, H, b9, dB, dC, dD, jF, ar, ca, jG, jH, i, dE, dF, dG int32
	var dH, jI, jJ, jK, jL, dI, dJ, N, jM, jN, jO, cb, dK, jP, jQ, cc int32
	var dL, cd, dM, jR, jS, jT, jU, aH, ce, dN, dO, jV, jW, jX, jY, aI int32
	var cf, dP, dQ, jZ, dR, dS, dT, aJ, cg, dU, dV, dW, dX, j0, dY, dZ int32
	var j1, j2, s, l, d0, j3, d1, j4, j5, j6, j7, aK, ch, d2, d3, j8 int32
	var d4, j9, ka, kb, kc, kd, d5, ke, d6, kf, aL, kg, d7, aM, d8, d9 int32
	var ci, ea, eb, d, h, ec, kh, cj, ki, aN, ed, ee, kj, kk, kl, ck int32
	var aO, aP, aQ, ef, eg, ab, km, eh, kn, ei, ko, kp, C, t, ej, ek int32
	var kq, kr, as, aR, el, em, cl, en, eo, O, ac, bh, bi, ep, I, eq int32
	var er, es, et, eu, ks, ev, ew, ad, kt, ex, ey, ku, kv, ez, j, kw int32
	var eA, eB, ae, eC, eD, eE, bj, kx, af, eF, ky, bk, cm, eG, eH, eI int32
	var eJ, aS, at, eK, eL, eM, aT, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var aU, kz, cn, ag, kA, eW, co, eX, cp, eY, kB, P, o, p, eZ, e0 int32
	var kC, cq, kD, aV, e1, e2, kE, kF, kG, e3, cr, kH, kI, e4, e5, ah int32
	var kJ, e6, kK, e7, kL, kM, D, e8, e9, aW, fa, kN, cs, fb, kO, kP int32
	var fc, kQ, ct, fd, kR, kS, fe, kT, kU, bl, cu, ff, fg, fh, fi, fj int32
	var aX, fk, fl, kV, kW, kX, bm, fm, fn, cv, fo, fp, fq, fr, bn, fs int32
	var ft, au, kY, cw, ai, kZ, fu, cx, fv, cy, fw, k0, Q, y, z, fx int32
	var k1, k2, av, aY, fy, fz, cz, fA, fB, v, bo, bp, E, k3, R, fC int32
	var aZ, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, bq, br, fX, fY, fZ, f0, k4, f1, aj, S, k5 int32
	var f2, k6, k7, k8, k9, la, cA, f3, f4, cB, f5, lb, f6, cC, f7, lc int32
	var ld, cD, cE, f8, u, le, cF, ak, lf, f9, cG, ga, cH, gb, lg, bs int32
	var bt, bu, gc, lh, li, J, lj, lk, a0, a1, gd, ge, cI, gf, gg, A int32
	var bv, w, bw, ll, al, gh, bx, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, lm, gt, ln, cJ, gu, gv, cK, gw, gx, cL, gy, gz, gA, gB, am int32
	var gC, gD, gE, gF, T, gG, a2, gH, a3, gI, n, F, gJ, lo, cM, lp int32
	var a4, gK, gL, lq, lr, ls, gM, q, lt, lu, lv, lw, gN, lx, gO, cN int32
	var gP, gQ, cO, gR, ly, gS, cP, gT, lz, a5, gU, cQ, cR, gV, lA, gW int32
	var cS, aw, lB, lC, lD, by, cT, gX, cU, gY, lE, gZ, cV, g0, lF, g1 int32
	var a6, cW, lG, bz, g2, g3, lH, lI, bA, g4, g5, g6, g7, g8, g9, bB int32
	var ha, hb, hc, lJ, hd, lK, cX, he, hf, cY, hg, hh, cZ, hi, hj, lL int32
	var lM, lN, c0, bC, hk, hl, hm, lO, c1, lP, lQ, hn, ho, hp, hq, hr int32
	var hs, lR, ht, lS, hu, lT, lU, lV, hv, lW, lX, lY, lZ, ax, hw, hx int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, bD, hH, hI, hJ, hK, hL, hM int32
	var l5, hN, l6, hO, l7, l8, l9, hP, ma, mb, mc, md, ay, hQ, hR, hS int32
	var me, hT, mf, mg, c2, hU, bE, bF, bG, bH, hV, bI, hW, hX, hY, hZ int32
	var h0, h1, bJ, bK, bL, bM, h2, h3, h4, U, V, W, bN, h5, h6, h7 int32
	var h8, h9, ia, ib, a7, bO, ic, id, bP, ie, ig, ih, az, aA, aB, aC int32
	var mh, ii, mi, mj, mk, ij, ml, mm, mn, mo, B, ik, il, im, in, mp int32
	var mq, mr, ms, mt, c3, io, ip, mu, c4, iq, ir, is, it, iu, iv, iw int32
	var ix, iy, bQ, iz, iA, iB, iC, iD, iE, iF, iG, X, k, an, iH, iI int32
	var mv, mw, aD, aE, iJ, iK, c5, iL, iM, bR, Y, bS, ao, mx, my, ap int32
	var iN, c6, iO, iP, iQ, iR, iS, iT, iU, iV, bT, iW, iX, iY, iZ, i0 int32
	var i1, e, c, f, g, bU, i2, i3, a8, aq, a9, ba, bV, i4, i5, bW int32
	var i6, i7, i8, Z, bb, aa, bc, i9, ja, jb, jc int32
	_ = lI
	c7 = 0
	jd = m.G0
	b = jd - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c7
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bd < 1073741824 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
aB:
	c8 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c9 = 0
	x = m.Env.PyObject_VectorcallMethod(m, jf, b, int32(-2147483646), c9)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < da {
		goto aC
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = db
	if db != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if x != 0 {
		goto bJ
	}
	a8 = l1
	aq = b
	a9 = c9
	ba = 52
l:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bV == 0 {
		goto x
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i4 {
		goto x
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i5
	if i5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
x:
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bW == 0 {
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i6 {
		goto y
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i7
	if i7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
y:
	i8 = m.G1
	Fn12914(m, i8+79217, ba, i8+2184)
	a = m.M
	Z = a8
	bb = aq
	aa = a9
	bc = 0
m:
	if aa == 0 {
		goto z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i9 {
		goto z
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ja
	if ja != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	jb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jb {
		goto A
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jc
	if jc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	m.G0 = bb + 32
	return bc
bI:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	if bd == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd + 2
	goto aB
bJ:
	dc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jg = m.G20
	if dc == jg {
		goto bK
	}
	jh = m.G21
	if dc != jh {
		goto bL
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	dd = 0
	de = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < de {
		bg = dd
		aF = dd
		goto B
	}
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = df
	dg = 0
	bZ = df
	be = dg
	bf = dg
bM:
	if 1073741823 < bZ {
		bg = be
		aF = bf
		goto B
	}
	dj = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dj
	if dj != 0 {
		bg = be
		aF = bf
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bg = be
	aF = bf
B:
	dk = 4
	b0 = b + dk
	b1 = b | dk
	r = 0
	K = bg
aD:
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF != 0 {
		goto bN
	}
	jk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jl = m.G20
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if jk != jl {
		goto bO
	}
	if dl <= K {
		goto n
	}
	jm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(jm+K<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dm < 1073741824 {
		b4 = b2
		do = dm
		goto aE
	}
	b5 = b2
aF:
	H = b5
	b9 = K + 1
bP:
	if r == 0 {
		goto C
	}
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dC
	if dC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	dD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dD {
		ar = H
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dD + 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ar = jF
bQ:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[193])))
	i = m.Env.PyObject_VectorcallMethod(m, jH, b, int32(-2147483647), ca)
	a = m.M
	if ar == ca {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if i != 0 {
		goto bR
	}
	e = l1
	c = b
	f = H
	g = 53
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bU == 0 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i2 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3
	if i3 != 0 {
		a8 = e
		aq = c
		a9 = f
		ba = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a8 = e
	aq = c
	a9 = f
	ba = g
	goto l
aG:
	km = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[194])))
	kn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ei == 0 {
		goto bS
	}
	ko = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, ab, eh)
	a = m.M
	C = ko
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	t = 61
	if C == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kr = m.G43
	if kq == kr {
		goto bU
	}
	O = 0
	ac = C
	bh = b0
	bi = -2147483648
E:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	I = Fn12936(m, ac, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if O == ep {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < es {
		goto aI
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = et
	if et != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aI:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eu
	if I == eu {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	ks = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[195])))
	ad = m.Env.X_PyType_Lookup(m, ev, ew)
	a = m.M
	if ad == 0 {
		goto bV
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kt)+136))
	if ex != 0 {
		goto bW
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ey {
		j = ad
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ey + 1
	j = ad
aJ:
	kw = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[196])))
	ae = m.Env.X_PyType_Lookup(m, eA, eB)
	a = m.M
	if ae == 0 {
		goto bX
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+136))
	if eD != 0 {
		goto bY
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eE + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = ae
	eF = eC
b0:
	ky = m.G43
	if eF == ky {
		goto b1
	}
	aS = af
	at = 0
	eK = -2147483648
	eL = b0
b2:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aT = Fn12936(m, aS, eL, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	if at == eM {
		goto G
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		goto G
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
G:
	eP = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eR
	if aT == eR {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto aL
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aL:
	eU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eU {
		goto aM
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eV
	if eV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cn = kz
b3:
	ag = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ag == 0 {
		goto b4
	}
	kA = m.G5
	if ag != kA {
		goto b5
	}
b4:
	eW = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if eW != 0 {
		cn = eW
		goto b3
	}
	co = 0
	P = co
	o = co
	p = co
b6:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eZ
	e0 = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[197])))
	cq = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[198])))
	kD = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cq, kD)
	a = m.M
	if aV == eZ {
		goto b7
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e1 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	ah = aV
b9:
	kJ = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[199])))
	kK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if e7 == 0 {
		goto ca
	}
	kL = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, ah, e6)
	a = m.M
	D = kL
cb:
	if D == 0 {
		goto aN
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto aO
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aO:
	aW = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	if aW != 0 {
		goto cc
	}
	fa = 0
	bJ = fa
	bK = D
	bL = fa
	bM = 62
cd:
	h2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h2 {
		U = bJ
		V = bL
		W = bM
		goto o
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h3
	if h3 != 0 {
		U = bJ
		V = bL
		W = bM
		goto o
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	U = bJ
	V = bL
	W = bM
o:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bN == 0 {
		goto I
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h5 {
		goto I
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6
	if h6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h7
	if U == h7 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < h8 {
		goto J
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h9
	if h9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if V == 0 {
		a7 = W
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ia {
		a7 = W
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ib
	if ib != 0 {
		a7 = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	a7 = W
p:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO == 0 {
		goto K
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ic {
		goto K
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = id
	if id != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bP == 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ie {
		goto L
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig
	if ig != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
L:
	ih = m.G1
	Fn12914(m, ih+79217, a7, ih+2184)
	a = m.M
	Fn12965(m, aU, b+20, b+24, b+28)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aC == 0 {
		goto M
	}
	mh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if ii != 0 {
		goto ce
	}
	mi = m.Env.PyObject_Call(m, j, aC, int32(0))
	a = m.M
	B = mi
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ik {
		goto aQ
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = il
	if il != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	im = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < im {
		goto aR
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = in
	if in != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	if B == 0 {
		goto M
	}
	mp = m.G31
	if B == mp {
		goto aS
	}
	mq = m.G30
	if B == mq {
		goto aS
	}
	mr = m.G5
	if B != mr {
		goto cf
	}
aS:
	ms = m.G31
	c3 = base.B2i32(B == ms)
cg:
	io = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < io {
		goto aT
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ip
	if ip != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	if c3 < 0 {
		goto M
	}
	if c3 != 0 {
		goto ch
	}
	mu = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn12968(m, mu, az, aA, aB)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
M:
	iV = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = P
	if bT == 0 {
		goto N
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iW {
		goto N
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iX
	if iX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
N:
	if p == 0 {
		goto O
	}
	iY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iY {
		goto O
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iZ
	if iZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	if o == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i1
	if i1 != 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
P:
	ef = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ef {
		e = l1
		c = b
		f = aO
		g = aQ
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eg
	if eg != 0 {
		e = l1
		c = b
		f = aO
		g = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = l1
	c = b
	f = aO
	g = aQ
	goto a
bL:
	bX = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	dh = 52
	bY = 0
	if bX == bY {
		aO = bY
		aP = x
		aQ = dh
		goto P
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	if di == 0 {
		aO = bY
		aP = x
		aQ = dh
		goto P
	}
	jj = *(*int32)(unsafe.Add(a, uint32(x)))
	bZ = jj
	be = -1
	bf = di
	goto bM
c:
	ec = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[197])))
	cj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[198])))
	ki = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cj, ki)
	a = m.M
	if aN == 0 {
		goto ci
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ed {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ed + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	ab = aN
	goto aG
ck:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ea {
		goto aU
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = eb
	if eb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = l1
	h = i
	goto c
n:
	dr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dr {
		goto aV
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ds
	if ds != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	jq = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[200])))
	jr = m.G5
	if aG != jr {
		goto cl
	}
	js = m.G5
	if l3 != js {
		goto q
	}
	d = l1
	h = r
	goto c
bN:
	dp = m.T0[aF].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if dp != 0 {
		H = dp
		b9 = K
		goto bP
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto n
	}
	jn = m.G22
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = Fn12908(m, dq, jo)
	a = m.M
	if jp != 0 {
		goto cm
	}
	e = l1
	c = b
	f = r
	g = 52
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b4))) = do + 1
	b5 = b4
	goto aF
bO:
	if dl <= K {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L+K<<2+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dn {
		b5 = b3
		goto aF
	}
	b4 = b3
	do = dn
	goto aE
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aW:
	if dw == 0 {
		d = l1
		h = r
		goto c
	}
	jC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[201])))
	dx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dx {
		dy = b8
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dx + 1
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[201])))
	dy = jE
cn:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dz {
		goto aX
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dA
	if dA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aX:
	d = dy
	h = r
	goto c
q:
	dt = 57
	G = m.Env.PyObject_RichCompare(m, l3, aG, int32(3))
	a = m.M
	if G == 0 {
		e = l1
		c = b
		f = r
		g = dt
		goto a
	}
	jx = m.G31
	if G == jx {
		goto aY
	}
	jy = m.G30
	if G == jy {
		goto aY
	}
	jz = m.G5
	if G != jz {
		goto co
	}
aY:
	jA = m.G31
	b7 = base.B2i32(G == jA)
cp:
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < du {
		goto aZ
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	if dv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	if b7 < 0 {
		e = l1
		c = b
		f = r
		g = dt
		goto a
	}
	dw = b7
	goto aW
cl:
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jt = m.G35
	if b6 == jt {
		goto q
	}
	ju = m.G36
	if b6 != ju {
		goto cq
	}
	if l3 == aG {
		d = l1
		h = r
		goto c
	}
	goto q
cq:
	jv = m.G17
	if b6 != jv {
		goto q
	}
	if l3 == aG {
		d = l1
		h = r
		goto c
	}
	jw = m.Env.PyUnicode_Equal(m, l3, aG)
	a = m.M
	dw = base.B2i32(jw == 0)
	goto aW
co:
	jB = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	b7 = jB
	goto cp
bR:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dG {
		goto a0
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dH
	if dH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	jI = m.G31
	if i == jI {
		goto a1
	}
	jJ = m.G30
	if i == jJ {
		goto a1
	}
	jK = m.G5
	if i != jK {
		goto cr
	}
a1:
	jL = m.G31
	dJ = base.B2i32(i == jL)
cs:
	if dJ == 0 {
		r = i
		K = b9
		goto aD
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G20
	if N != jM {
		goto ct
	}
	jN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jN == 0 {
		goto e
	}
	jO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(jO)))
	dK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if dK < 1073741824 {
		cd = cb
		dM = dK
		goto a2
	}
	l = cb
Q:
	d0 = 0
	j3 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[202])))
	if l == d1 {
		aM = d0
		goto r
	}
	j4 = m.G5
	if l != j4 {
		goto cu
	}
	aM = 1
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d8 {
		goto a3
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d9
	if d9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	if aM == 0 {
		r = i
		K = b9
		goto aD
	}
	goto ck
cr:
	dI = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto cs
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
b:
	if s != 0 {
		l = s
		goto Q
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
e:
	j2 = Fn12962(m, i, 0)
	a = m.M
	s = j2
	goto b
cv:
	jR = m.G9
	if N != jR {
		goto cw
	}
	jS = m.G9
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+56))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	aH = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aH != 0 {
		goto cx
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(cd))) = dM + 1
	l = cd
	goto Q
ct:
	jP = m.G21
	if N != jP {
		goto cv
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jQ == 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= dL {
		l = cc
		goto Q
	}
	cd = cc
	dM = dL
	goto a2
cw:
	jV = m.G28
	if N != jV {
		goto cy
	}
	jW = m.G28
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+56))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	aI = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aI != 0 {
		goto cz
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
cx:
	ce = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, i, aH)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dN {
		s = ce
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dO
	if dO != 0 {
		s = ce
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	s = ce
	goto b
cy:
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+84))
	dR = jZ & 96
	if dR == 32 {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if dS == 0 {
		goto R
	}
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if dT == 0 {
		goto R
	}
	aJ = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	if aJ != 0 {
		goto cA
	}
	e = l1
	c = b
	f = i
	g = 54
	goto a
cz:
	cf = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dP {
		s = cf
		goto b
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dQ
	if dQ != 0 {
		s = cf
		goto b
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	s = cf
	goto b
R:
	dW = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if dW == 0 {
		goto a4
	}
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	if dX == 0 {
		goto a4
	}
	j0 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	s = j0
	goto b
cA:
	cg = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, i, aJ)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		s = cg
		goto b
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		s = cg
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	s = cg
	goto b
a4:
	if dR != 32 {
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)+56))
	if dY == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto e
	}
	j1 = Fn12961(m, i, dZ, 0)
	a = m.M
	s = j1
	goto b
cu:
	j5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j6 = m.G17
	if j5 != j6 {
		goto cB
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if j7 != 1 {
		goto cC
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ch = aK & 32
	d2 = int32(uint32(aK)>>2) & 7
	if d2 == 1 {
		goto cD
	}
	if d2 != 2 {
		goto cE
	}
	if ch == 0 {
		goto cF
	}
	if aK&64 != 0 {
		goto cG
	}
	d3 = 28
cH:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(l+d3))))
	aL = j8
s:
	if aL == 35 {
		aM = d0
		goto r
	}
cC:
	aM = 1
	goto r
cB:
	kg = m.Env.PyObject_RichCompare(m, l, d1, int32(3))
	a = m.M
	d7 = Fn12963(m, kg)
	a = m.M
	if d7 < 0 {
		aO = i
		aP = l
		aQ = 54
		goto P
	}
	aM = d7
	goto r
cE:
	if ch == 0 {
		goto cI
	}
	if aK&64 != 0 {
		goto cJ
	}
	d5 = 28
cK:
	d6 = l + d5
cL:
	kf = *(*int32)(unsafe.Add(a, uint32(d6)))
	aL = kf
	goto s
cF:
	kc = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(kc))))
	aL = kd
	goto s
cD:
	if ch == 0 {
		goto cM
	}
	if aK&64 != 0 {
		goto cN
	}
	d4 = 28
cO:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l+d4))))
	aL = j9
	goto s
cG:
	d3 = 20
	goto cH
cM:
	ka = *(*int32)(unsafe.Add(a, uint32(l)+28))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	aL = kb
	goto s
cN:
	d4 = 20
	goto cO
cI:
	ke = *(*int32)(unsafe.Add(a, uint32(l)+28))
	d6 = ke
	goto cL
cJ:
	d5 = 20
	goto cK
ci:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto a5
	}
	kj = m.G11
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, ee, kk)
	a = m.M
	if kl != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	e = d
	c = b
	f = h
	g = 61
	goto a
a5:
	ck = Fn12913(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ck
	if ck != 0 {
		ab = ck
		goto aG
	}
	e = d
	c = b
	f = h
	g = 61
	goto a
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
bS:
	kp = m.Env.PyObject_GetAttr(m, ab, eh)
	a = m.M
	C = kp
	goto bT
bU:
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < el {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = el + 1
cQ:
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < em {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = em + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	cl = 1
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		O = aR
		ac = as
		bh = b
		bi = cl
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		O = aR
		ac = as
		bh = b
		bi = cl
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = aR
	ac = as
	bh = b
	bi = cl
	goto E
bW:
	ez = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, ad, I, ev)
	a = m.M
	if ez == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	j = ez
	goto aJ
bV:
	ku = m.G4
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	m.Env.PyErr_SetObject(m, kv, ew)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
d:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iI {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iI + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l0
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mw = m.G43
	if mv == mw {
		goto cT
	}
	bR = -2147483645
	Y = iH
	bS = b1
	ao = l0
S:
	mx = m.G30
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = mx
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	my = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[203])))
	if ap == 0 {
		goto cU
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = iN + 1
cV:
	c6 = m.Env.PyObject_Vectorcall(m, ao, bS, bR, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = c6
	if Y == 0 {
		goto T
	}
	iO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iO {
		goto T
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iP
	if iP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iQ {
		goto a6
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iR
	if iR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a6:
	iS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iS {
		goto a7
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iT
	if iT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	if c6 != 0 {
		goto cW
	}
cU:
	e = X
	c = k
	f = an
	g = 75
	goto a
a8:
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
	X = d
	k = b
	an = h
	goto d
a9:
	U = 0
	V = h4
	W = 62
	goto o
aN:
	h4 = 0
	goto a9
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e4 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e5
	if e5 != 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = d
	c = b
	f = h
	g = t
	goto a
bX:
	kH = m.G4
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetObject(m, kI, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto H
bY:
	bj = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, ae, I, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	if bj == 0 {
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	af = bj
	eF = kx
	goto b0
b1:
	bk = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eG {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eG + 1
cX:
	eH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eH {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = eH + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	eI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eI {
		goto ba
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eJ
	if eJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ba:
	aS = bk
	at = cm
	eK = 1
	eL = b
	goto b2
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eX + 1
cZ:
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eY {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eY + 1
c0:
	kB = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	P = ag
	o = kB
	p = cp
	goto b6
b7:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto bb
	}
	kE = m.G11
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, e2, kF)
	a = m.M
	if kG != 0 {
		goto c1
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	h4 = e3
	goto a9
bb:
	cr = Fn12913(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cr
	if cr != 0 {
		ah = cr
		goto b9
	}
	goto aN
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
ca:
	kM = m.Env.PyObject_GetAttr(m, ah, e6)
	a = m.M
	D = kM
	goto cb
cc:
	kN = m.G88
	cs = *(*int32)(unsafe.Add(a, uint32(kN)))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fb {
		fc = cs
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fb + 1
	kO = m.G88
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	fc = kP
c2:
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = fc
	kQ = m.G55
	ct = *(*int32)(unsafe.Add(a, uint32(kQ)))
	fd = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < fd {
		fe = ct
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = fd + 1
	kR = m.G55
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	fe = kS
c3:
	*(*int32)(unsafe.Add(a, uint32(aW)+20)) = fe
	kT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	kU = m.G43
	if kT == kU {
		goto c4
	}
	fj = 0
	aX = D
	fk = b0
	fl = -2147483646
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kW
	kX = Fn12936(m, aX, fk, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kX
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bm == 0 {
		goto U
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fm {
		goto U
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fn
	if fn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fo {
		goto bc
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fp
	if fp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bd
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bn != 0 {
		goto c6
	}
	a7 = 62
	goto p
c4:
	bl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	cu = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ff {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ff + 1
c7:
	fg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fg {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fg + 1
c8:
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto be
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fi
	if fi != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
be:
	fj = bl
	aX = cu
	fk = b
	fl = 3
	goto c5
c6:
	fs = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fs {
		goto bf
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ft
	if ft != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(au)+92))
	cw = kY
c9:
	ai = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ai == 0 {
		goto da
	}
	kZ = m.G5
	if ai != kZ {
		goto db
	}
da:
	fu = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if fu != 0 {
		cw = fu
		goto c9
	}
	cx = 0
	Q = cx
	y = cx
	z = cx
dc:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fx {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fx + 1
dd:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k2 = m.G43
	if k1 == k2 {
		goto de
	}
	v = 0
	bo = -2147483645
	bp = b1
	E = l0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	k3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	if R == 0 {
		goto df
	}
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fC + 1
dg:
	aZ = m.Env.PyObject_Vectorcall(m, E, bp, bo, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	if v == 0 {
		goto W
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fD {
		goto W
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fE
	if fE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	fF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fF {
		goto bg
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fG
	if fG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bh
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fI
	if fI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fJ
	if aZ == fJ {
		goto dh
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fK {
		goto bi
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fL
	if fL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fM
	if y == fM {
		goto X
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fN {
		goto X
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fO
	if fO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if Q == 0 {
		goto Y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Y
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	if z == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	if p == 0 {
		goto Z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hn {
		goto Z
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ho
	if ho != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	hp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hp {
		goto aa
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hq
	if hq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if o == 0 {
		goto ab
	}
	hr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hr {
		goto ab
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hs
	if hs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	lR = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[206])))
	lS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(lS)+64))
	if hu != 0 {
		goto di
	}
	lT = m.Env.PyObject_Call(m, j, ht, int32(0))
	a = m.M
	ax = lT
bj:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto bk
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bk:
	if ax == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hy {
		X = d
		k = b
		an = h
		goto d
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hz
	if hz != 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iG = ax
	goto a8
db:
	fv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fv {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv + 1
dj:
	cy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fw {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fw + 1
dk:
	k0 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	Q = ai
	y = cy
	z = k0
	goto dc
de:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fy {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fy + 1
dl:
	fz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fz {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fz + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	cz = 4
	fA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fA {
		v = aY
		bo = cz
		bp = b
		E = av
		goto V
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB
	if fB != 0 {
		v = aY
		bo = cz
		bp = b
		E = av
		goto V
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	v = aY
	bo = cz
	bp = b
	E = av
	goto V
ac:
	hV = *(*int32)(unsafe.Add(a, uint32(au)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = Q
	if bI == 0 {
		goto ad
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hW {
		goto ad
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hX
	if hX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ad:
	if y == 0 {
		goto ae
	}
	hY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hY {
		goto ae
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hZ
	if hZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ae:
	if z == 0 {
		goto af
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h0 {
		goto af
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h1
	if h1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	if bF == 0 {
		U = bE
		V = bG
		W = bH
		goto o
	}
	bJ = bE
	bK = bF
	bL = bG
	bM = bH
	goto cd
ag:
	hU = 0
	bE = hU
	bF = bq
	bG = hU
	bH = c2
	goto ac
f:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hF
	Fn12967(m, u, bt, bs, bu)
	a = m.M
	Fn12967(m, au, y, Q, z)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = P
	if bD == hF {
		goto ah
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hH {
		goto ah
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hI
	if hI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ah:
	if p == 0 {
		goto ai
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hJ {
		goto ai
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hK
	if hK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	if o == 0 {
		goto aj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	l5 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[206])))
	l6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(l6)+64))
	if hO != 0 {
		goto dn
	}
	l7 = m.Env.PyObject_Call(m, j, hN, int32(0))
	a = m.M
	ay = l7
bl:
	hQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hQ {
		goto bm
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hR
	if hR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bm:
	if ay == 0 {
		e = d
		c = b
		f = h
		g = t
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ay)))
	me = m.G5
	if 1073741823 < hS {
		Z = d
		bb = b
		aa = h
		bc = me
		goto m
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hT
	mf = m.G5
	if hT != 0 {
		Z = d
		bb = b
		aa = h
		bc = mf
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	mg = m.G5
	Z = d
	bb = b
	aa = h
	bc = mg
	goto m
bn:
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	goto f
bo:
	Fn12967(m, u, bt, bs, bu)
	a = m.M
	bE = hA
	bF = hB
	bG = hC
	bH = hD
	goto ac
u:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if br == bq {
		goto ak
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto ak
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fY
	if fY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ak:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(au)+88))
	k4 = m.G58
	f1 = 64
	if f0 == fZ {
		c2 = f1
		goto ag
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(k4)))
	if aj == S {
		goto al
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(k5)+84))
	if f2&67108864 == 0 {
		goto do
	}
	k6 = Fn12964(m, aj, S)
	a = m.M
	cD = k6
bp:
	cE = 0
	if cD == cE {
		bE = cE
		bF = bq
		bG = cE
		bH = f1
		goto ac
	}
al:
	f8 = m.G1
	Fn12914(m, f8+79217, 64, f8+2184)
	a = m.M
	Fn12965(m, au, b+28, b+24, b+20)
	a = m.M
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(u)+92))
	cF = le
dp:
	ak = *(*int32)(unsafe.Add(a, uint32(cF)))
	if ak == 0 {
		goto dq
	}
	lf = m.G5
	if ak != lf {
		goto dr
	}
dq:
	f9 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if f9 != 0 {
		cF = f9
		goto dp
	}
	cG = 0
	bs = cG
	bt = cG
	bu = cG
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gc {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc + 1
dt:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[191])))
	J = m.Env.PyNumber_Add(m, d, li)
	a = m.M
	if J == 0 {
		am = l0
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lk = m.G43
	if lj == lk {
		goto du
	}
	A = l0
	bv = b1
	w = 0
	bw = -2147483645
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	ll = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[205])))
	if al == 0 {
		goto dv
	}
	gh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gh + 1
dw:
	bx = m.Env.PyObject_Vectorcall(m, A, bv, bw, al)
	a = m.M
	if w == 0 {
		goto an
	}
	gi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gi {
		goto an
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	gk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gk {
		goto bq
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gl
	if gl != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bq:
	gm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gm {
		goto br
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gn
	if gn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gp {
		goto bs
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gq
	if gq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bs:
	if bx == 0 {
		goto h
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gr {
		goto bt
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gs
	if gs != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bt:
	lm = m.G5
	gt = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < gt {
		goto dx
	}
	ln = m.G5
	*(*int32)(unsafe.Add(a, uint32(ln))) = gt + 1
dx:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gu {
		goto bu
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gv
	if gv != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gw = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gw {
		goto bv
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gx
	if gx != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gy {
		goto f
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gz
	if gz != 0 {
		goto f
	}
	hE = cL
	goto bn
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto u
df:
	if v == 0 {
		goto ao
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		goto ao
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	if fU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fV {
		goto u
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fW
	if fW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto u
do:
	k7 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+84))
	if -1 < k8 {
		goto v
	}
	if -1 < f2 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if k9&1073741824 == 0 {
		goto v
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if la&64 == 0 {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if cA == 0 {
		goto dy
	}
	f3 = 64
	f4 = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if f4 < 1 {
		c2 = f3
		goto ag
	}
	cB = cA + 16
	f5 = f4
dz:
	lb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if lb == S {
		goto al
	}
	f6 = f5 + -1
	if f6 == 0 {
		c2 = f3
		goto ag
	}
	cB = cB + 4
	f5 = f6
	goto dz
v:
	ld = m.Env.PyErr_GivenExceptionMatches(m, aj, S)
	a = m.M
	cD = ld
	goto bp
dy:
	cC = aj
dA:
	if cC == 0 {
		goto dB
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if f7 != S {
		cC = f7
		goto dA
	}
	goto al
dB:
	lc = m.G14
	cD = base.B2i32(S == lc)
	goto bp
dr:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ga + 1
dC:
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gb + 1
dD:
	lg = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	bs = ak
	bt = cH
	bu = lg
	goto ds
h:
	T = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	if T != 0 {
		goto dE
	}
	gG = 0
	n = gG
	F = gG
ap:
	gJ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[197])))
	cM = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[207])))
	lp = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, cM, lp)
	a = m.M
	if a4 == 0 {
		goto dF
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gK {
		q = a4
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gK + 1
	q = a4
bw:
	if n == q {
		bz = 1
		goto w
	}
	lt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+84))
	if -1 < lu {
		goto aq
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if lv&64 == 0 {
		goto aq
	}
	lw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(lw)+84))
	if -1 < gN {
		goto bx
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if lx&64 == 0 {
		goto bx
	}
	gO = 1
	if n == q {
		a5 = gO
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cN == 0 {
		goto dG
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if gQ < 1 {
		a5 = gP
		goto i
	}
	cO = cN + 16
	gR = gQ
dH:
	ly = *(*int32)(unsafe.Add(a, uint32(cO)))
	if ly == q {
		goto dI
	}
	gS = gR + -1
	if gS == 0 {
		a5 = gP
		goto i
	}
	cO = cO + 4
	gR = gS
	goto dH
g:
	gC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gC {
		goto by
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gD
	if gD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
by:
	if J == 0 {
		goto h
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gE {
		goto h
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	if gF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
du:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
dJ:
	ge = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ge {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ge + 1
dK:
	cI = 4
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gf {
		A = a0
		bv = b
		w = a1
		bw = cI
		goto am
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gg
	if gg != 0 {
		A = a0
		bv = b
		w = a1
		bw = cI
		goto am
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	A = a0
	bv = b
	w = a1
	bw = cI
	goto am
dv:
	if w == 0 {
		am = A
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		am = A
		goto g
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		am = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	am = A
	goto g
dE:
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gH + 1
dL:
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if a3 == 0 {
		n = a2
		F = 0
		goto ap
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gI {
		n = a2
		F = a3
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gI + 1
	n = a2
	F = a3
	goto ap
dF:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto dM
	}
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, gL, lr)
	a = m.M
	if ls == 0 {
		goto dN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dM:
	gM = Fn12913(m, cM)
	a = m.M
	if gM != 0 {
		q = gM
		goto bw
	}
dN:
	hA = T
	hB = n
	hC = F
	hD = 69
	goto bo
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g2 {
		goto bz
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	if g3 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bz:
	if T == 0 {
		goto bA
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if lH == F {
		goto bA
	}
	lI = m.Env.PyException_SetTraceback(m, T, F)
	a = m.M
bA:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = T
	if bA == 0 {
		goto ar
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g4 {
		goto ar
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g5
	if g5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ar:
	if n == 0 {
		goto as
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g6 {
		goto as
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g7
	if g7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if F == 0 {
		goto at
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g8 {
		goto at
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g9
	if g9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if bz == 0 {
		goto dO
	}
	bB = *(*int32)(unsafe.Add(a, uint32(u)+88))
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = ha
	if bB == ha {
		goto au
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		goto au
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
au:
	lJ = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < hd {
		goto dP
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = hd + 1
dP:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	he = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < he {
		goto bB
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hf
	if hf != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hg {
		goto bC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hh
	if hh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hi {
		goto f
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hj
	if hj == 0 {
		hE = cZ
		goto bn
	}
	goto f
aq:
	lG = m.Env.PyErr_GivenExceptionMatches(m, n, q)
	a = m.M
	bz = lG
	goto w
bx:
	if gN&67108864 == 0 {
		goto aq
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= cQ {
		goto dQ
	}
	cW = 0
bD:
	bz = cW
	goto w
bE:
	bz = gU
	goto w
i:
	gU = a5
	goto bE
dG:
	cP = n
dR:
	if cP == 0 {
		goto dS
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if gT != q {
		cP = gT
		goto dR
	}
	a5 = gO
	goto i
dI:
	gU = 1
	goto bE
dS:
	lz = m.G14
	a5 = base.B2i32(q == lz)
	goto i
dQ:
	cR = q + 16
	gV = cQ
dT:
	lA = *(*int32)(unsafe.Add(a, uint32(cR)))
	if n == lA {
		goto dU
	}
	gW = gV + -1
	if gW != 0 {
		cR = cR + 4
		gV = gW
		goto dT
	}
	cS = 0
dV:
	aw = *(*int32)(unsafe.Add(a, uint32(q+16+cS<<2)))
	lB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+84))
	if -1 < lC {
		goto j
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if lD&64 == 0 {
		goto j
	}
	by = 1
	if n == aw {
		a6 = by
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if cT == 0 {
		goto dW
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if gX < 1 {
		goto j
	}
	cU = cT + 16
	gY = gX
dX:
	lE = *(*int32)(unsafe.Add(a, uint32(cU)))
	if lE == aw {
		a6 = by
		goto k
	}
	gZ = gY + -1
	if gZ == 0 {
		goto j
	}
	cU = cU + 4
	gY = gZ
	goto dX
dU:
	cW = 1
	goto bD
k:
	cW = a6
	goto bD
dY:
	a6 = 0
	goto k
j:
	g1 = cS + 1
	if g1 != cQ {
		cS = g1
		goto dV
	}
	goto dY
dW:
	cV = n
dZ:
	if cV == 0 {
		goto d0
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cV)+128))
	if g0 != aw {
		cV = g0
		goto dZ
	}
	a6 = by
	goto k
d0:
	lF = m.G14
	if aw == lF {
		a6 = by
		goto k
	}
	goto j
dO:
	lL = m.G58
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = Fn12966(m, u, lM)
	a = m.M
	if lN == 0 {
		c0 = 0
		hA = c0
		hB = c0
		hC = c0
		hD = 67
		goto bo
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)+88))
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = hk
	if bC == hk {
		goto av
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hl {
		goto av
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hm
	if hm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
av:
	Fn12967(m, u, bt, bs, bu)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn12899(m, lO)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	lP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12899(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12899(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1
	Fn12967(m, au, y, Q, z)
	a = m.M
	goto t
di:
	lU = m.G1
	lV = m.Env.Py_EnterRecursiveCall(m, lU+19140)
	a = m.M
	if lV != 0 {
		goto bF
	}
	hv = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, j, ht, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hv != 0 {
		ax = hv
		goto bj
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto bF
	}
	lX = m.G1
	lY = m.G12
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	m.Env.PyErr_SetString(m, lZ, lX+55227)
	a = m.M
bF:
	ax = 0
	goto bj
dn:
	l8 = m.G1
	l9 = m.Env.Py_EnterRecursiveCall(m, l8+19140)
	a = m.M
	if l9 != 0 {
		goto bG
	}
	hP = m.T0[hO].(func(*base.Module, int32, int32, int32) int32)(m, j, hN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hP != 0 {
		ay = hP
		goto bl
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma != 0 {
		goto bG
	}
	mb = m.G1
	mc = m.G12
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	m.Env.PyErr_SetString(m, md, mb+55227)
	a = m.M
bG:
	ay = 0
	goto bl
ce:
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+19140)
	a = m.M
	if mk != 0 {
		goto bH
	}
	ij = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, j, aC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ij != 0 {
		B = ij
		goto aP
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		goto bH
	}
	mm = m.G1
	mn = m.G12
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+55227)
	a = m.M
bH:
	B = 0
	goto aP
cf:
	mt = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	c3 = mt
	goto cg
ch:
	if az == 0 {
		goto aw
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = is
	if aA == is {
		goto ax
	}
	it = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < it {
		goto ax
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iu
	if iu != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ax:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iv
	if aB == iv {
		goto ay
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ay:
	iy = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = P
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iz
	if bQ == iz {
		goto az
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iA {
		goto az
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iB
	if iB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
az:
	if p == 0 {
		goto aA
	}
	iC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iC {
		goto aA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iD
	if iD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aA:
	if o == 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		X = d
		k = b
		an = h
		goto d
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		X = d
		k = b
		an = h
		goto d
	}
	iG = o
	goto a8
cT:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iJ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ + 1
d1:
	iK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iK {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iK + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	c5 = 4
	iL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iL {
		bR = c5
		Y = aD
		bS = k
		ao = aE
		goto S
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM
	if iM != 0 {
		bR = c5
		Y = aD
		bS = k
		ao = aE
		goto S
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	bR = c5
	Y = aD
	bS = k
	ao = aE
	goto S
cW:
	iU = 0
	Fn12899(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = iU
	Z = X
	bb = k
	aa = an
	bc = c6
	goto m
}
