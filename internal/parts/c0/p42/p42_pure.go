//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p41"
	"unsafe"
)

func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, gw, b, ct, aP, cu, bd, cv, be, cw, bf, cx, bg, gx, gy, bh int32
	var cy, bi, cz, bj, cA, aQ, gz, gA, gB, bk, gC, gD, cB, cC, bl, bm int32
	var gE, bn, bo, N, O, gF, gG, gH, gI, cD, f, bp, d, cE, cF, cG int32
	var gJ, gK, P, bq, cH, cI, cJ, gL, gM, gN, gO, gP, gQ, gR, gS, cK int32
	var cL, gT, G, n, e, cM, cN, gU, gV, cO, br, am, bs, aR, cP, cQ int32
	var cR, aS, gW, gX, cS, gY, cT, bt, bu, cU, cV, cW, cX, cY, H, gZ int32
	var l, Q, R, g0, g1, S, cZ, c0, c1, c2, c, c3, c4, an, c5, c6 int32
	var g2, g3, c7, c8, c9, T, da, db, dc, dd, de, y, df, dg, dh, bv int32
	var g4, g5, di, dj, g6, g7, g8, U, aT, dk, dl, dm, dn, do, dp, g9 int32
	var bw, ha, ao, dq, dr, hb, hc, hd, bx, by, he, bz, ds, hf, hg, dt int32
	var A, bA, V, hh, hi, hj, W, du, dv, hk, hl, aU, bB, dw, dx, dy int32
	var dz, X, ap, dA, dB, aV, dC, dD, dE, dF, dG, dH, dI, bC, dJ, dK int32
	var dL, B, dM, dN, hm, bD, hn, aq, dO, dP, ho, hp, hq, bE, bF, I int32
	var dQ, hr, hs, ht, ar, hu, hv, hw, hx, dR, dS, Y, Z, dT, dU, bG int32
	var bH, dV, dW, C, J, aW, aX, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, as, aa, K, ab, hy, hz, hA, hB, d8, d9, ea, hC, hD, hE int32
	var eb, hF, hG, z, hH, hI, bI, ec, ed, ee, hJ, bJ, ef, hK, hL, ac int32
	var bK, eg, hM, at, bL, bM, eh, bN, ei, ej, ek, aY, hN, hO, el, hP int32
	var hQ, D, bO, ad, em, en, hR, hS, eo, ep, eq, er, es, hT, bP, hU int32
	var au, et, eu, hV, hW, hX, ev, g, ew, hY, bQ, hZ, av, ex, ey, h0 int32
	var h1, h2, ez, o, aw, ax, h3, h4, bR, bS, eA, eB, eC, eD, ay, ae int32
	var eE, eF, h5, eG, eH, eI, eJ, eK, eL, az, bT, af, eM, eN, h6, h7 int32
	var h8, bU, h9, ia, bV, bW, eO, eP, eQ, eR, ag, aA, eS, eT, ib, eU int32
	var eV, eW, eX, bX, eY, eZ, e0, e1, e2, e3, ic, bY, e4, id, ie, E int32
	var L, e5, ig, bZ, ih, aB, e6, e7, ii, ij, ik, b0, F, e8, b1, aC int32
	var il, im, aZ, b2, e9, fa, fb, fc, aD, fd, ah, fe, in, io, b3, ff int32
	var fg, fh, fi, fj, fk, b4, b5, b6, b7, fl, fm, b8, b9, ca, fn, ai int32
	var aj, ak, al, fo, cb, cc, cd, ce, fp, fq, fr, fs, ft, fu, fv, cf int32
	var cg, ch, ci, cj, ck, cl, aE, a0, fw, fx, fy, fz, cm, cn, co, cp int32
	var cq, cr, fA, fB, fC, fD, fE, a1, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var aF, p, q, h, r, i, s, t, u, j, k, v, w, x, a2, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, a3, fV, fW, fX, fY, fZ, a4, aG, aH int32
	var a5, aI, aJ, aK, aL, aM, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, a6, gg, gh, a7, gi, gj, a8, gk, gl, aN int32
	var a9, ip, iq, ir, ba, gm, gn, bb, gp, gq, bc, gr, gs, gt, aO int32
	var is, it, iu, iv, gu, gv int64
	var iw float64
	_, _ = gB, ir
	cs = 0
	gw = m.G0
	b = gw - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ct = m.G1
	is = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = is
	it = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	if l3 == cs {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto g
	}
	if aP == 0 {
		goto O
	}
	cu = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + 62202
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ + 30796
	gz = m.G10
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aQ+124823, b)
	a = m.M
h:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bb == 0 {
		goto l
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gp {
		goto l
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gq
	if gq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gr {
		goto m
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gs
	if gs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
m:
	gt = m.G1
	Fn389(m, gt+62191, 5889, gt+2451)
	a = m.M
	aO = 0
i:
	m.G0 = b + 112
	return aO
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba == 0 {
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto h
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 62202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9 + 30796
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, a9+124823, b+32)
	a = m.M
	goto g
aU:
	aN = O + 2
	goto c
aV:
	aN = O + 3
	goto c
aW:
	aN = l2 + bm
	goto c
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
aX:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cF + 1
aY:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gJ = m.G36
	gK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[2])))
	if cG != gJ {
		goto aZ
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bq&1 == 0 {
		goto a0
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		e = P
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cH + 1
	e = P
R:
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		goto S
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = m.G17
	if gU != gV {
		goto a1
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cO + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	am = d
a3:
	bs = 5901
	aR = 0
	cP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if cP == -1 {
		bt = bs
		bu = aR
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto T
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	aS = m.Env.PyLong_FromSsize_t(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	if aS == 0 {
		bt = bs
		bu = aR
		goto n
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gX = m.G36
	if gW == gX {
		l = aS
		goto U
	}
	cS = 0
	gY = Fn709(m, b+108)
	a = m.M
	if cS <= gY {
		goto a4
	}
	cT = 0
	cV = cS
	cW = bs
	cX = cT
	cY = cT
a5:
	H = 0
	p = d
	q = H
	h = H
	r = e
	i = cV
	s = H
	t = H
	u = cW
	j = cX
	k = cY
	v = H
	w = H
	x = H
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a2 == 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fN {
		goto o
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO
	if fO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	fP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fP {
		goto p
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fQ
	if fQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fR {
		goto q
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fS
	if fS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if k == 0 {
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto r
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto s
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fV {
		goto s
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fW
	if fW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	fX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fX {
		goto t
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fY
	if fY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	fZ = m.G1
	Fn389(m, fZ+62191, u, fZ+2451)
	a = m.M
	a4 = p
	aG = q
	aH = 0
	a5 = r
	aI = s
	aJ = t
	aK = v
	aL = w
	aM = x
a6:
	if aI == 0 {
		goto u
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f0 {
		goto u
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f1
	if f1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	if aG == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f8 {
		goto y
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f9
	if f9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	gc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gc {
		goto V
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gd
	if gd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
V:
	ge = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ge {
		goto W
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gf
	if gf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a6 == 0 {
		goto A
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gg {
		goto A
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gh
	if gh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a7 == 0 {
		goto B
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gi {
		goto B
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gj
	if gj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		aO = aH
		goto i
	}
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gk {
		aO = aH
		goto i
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gl
	if gl != 0 {
		aO = aH
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aO = aH
	goto i
X:
	cB = 3
	cC = l2 & cB
	if cC == cB {
		bo = l2
		goto a7
	}
	bl = b + 88 + l2<<2
	bm = 0
a8:
	gE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gE == 0 {
		goto aW
	}
	bn = bm + 1
	if cC^bn != 3 {
		bl = bl + 4
		bm = bn
		goto a8
	}
	bo = l2 + bn
a7:
	if uint32(l2) < 3 {
		goto j
	}
	N = b + 88 + bo<<2
	O = bo
a9:
	gF = *(*int32)(unsafe.Add(a, uint32(N)))
	if gF == 0 {
		aN = O
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if gG != 0 {
		goto ba
	}
	aN = O + 1
	goto c
aR:
	bk = 0
	gC = m.G1
	gD = Fn526(m, l3, cu, b+64, bk, b+88, l2, aP, gC+62202, bk)
	a = m.M
	if gD < bk {
		goto g
	}
	goto X
O:
	if l2 != 3 {
		goto aT
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cy {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cy + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cz {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cA + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	goto j
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cx {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cx + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bg = 0
	gx = m.G1
	gy = Fn526(m, l3, cu, b+64, bg, b+88, l2, aP, gx+62202, bg)
	a = m.M
	if gy < bg {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto X
Q:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cw + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	goto P
aS:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cv {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cv + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	goto Q
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if gH == 0 {
		goto aU
	}
	gI = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if gI == 0 {
		goto aV
	}
	cD = O + 4
	if cD != 3 {
		N = N + 16
		O = cD
		goto a9
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if G != 0 {
		e = G
		goto R
	}
	n = 0
	p = d
	q = n
	h = n
	r = f
	i = n
	s = n
	t = n
	u = 5896
	j = n
	k = n
	v = n
	w = n
	x = n
	goto a
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cI != 0 {
		goto bi
	}
	cL = cK
bj:
	gT = m.Env.PyLong_FromLong(m, cL+2)
	a = m.M
	G = gT
	goto d
aZ:
	gQ = m.G35
	if cG != gQ {
		goto bk
	}
	iw = *(*float64)(unsafe.Add(a, uint32(f)+8))
	gR = m.Env.PyFloat_FromDouble(m, base.F64_add(iw, float64(2)))
	a = m.M
	G = gR
	goto d
a0:
	cI = bq & 2
	cJ = int32(uint32(bq) >> 3)
	if cJ == 1 {
		goto bh
	}
	if cJ != 2 {
		goto bl
	}
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	gu = iu<<30 | iv
	if cI != 0 {
		goto bm
	}
	gv = gu
bn:
	gL = m.Env.PyLong_FromLongLong(m, gv+2)
	a = m.M
	G = gL
	goto d
bl:
	gM = m.G36
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+48))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	G = gP
	goto d
bm:
	gv = 0 - gu
	goto bn
bk:
	gS = m.Env.PyNumber_InPlaceAdd(m, f, P)
	a = m.M
	G = gS
	goto d
bi:
	cL = 0 - cK
	goto bj
U:
	Q = Fn627(m, bp, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q == 0 {
		goto Y
	}
	R = Fn627(m, bp, l)
	a = m.M
	if R == 0 {
		goto Y
	}
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[3])))
	S = Fn591(m, R, g1)
	a = m.M
	if S != 0 {
		goto bo
	}
	cZ = 0
	fJ = R
	fK = cZ
	fL = aR
	fM = cZ
bp:
	aF = 0
	p = d
	q = aF
	h = fJ
	r = e
	i = fK
	s = l
	t = aF
	u = 5902
	j = fL
	k = fM
	v = aF
	w = aF
	x = aF
	goto a
a4:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = gZ
	goto U
n:
	cU = 0
	cV = cU
	cW = bt
	cX = bu
	cY = cU
	goto a5
a1:
	br = m.Env.PyObject_Str(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	if br != 0 {
		am = br
		goto a3
	}
	bt = 5901
	bu = 0
	goto n
Z:
	fJ = 0
	fK = fG
	fL = fH
	fM = fI
	goto bp
Y:
	fF = 0
	fG = fF
	fH = aR
	fI = fF
	goto Z
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	c2 = 0
	c = Fn395(m, Q, S, c2)
	a = m.M
	if c == 0 {
		fG = S
		fH = c2
		fI = 0
		goto Z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = an
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[4])))
	c7 = Fn403(m, e, g3)
	a = m.M
	if 0 <= c7 {
		goto bq
	}
	da = 5905
	db = an
	dc = 0
br:
	dd = 0
	fA = dd
	fB = dd
	fC = da
	fD = db
	fE = dc
bs:
	a1 = 0
	p = d
	q = c
	h = fA
	r = e
	i = fB
	s = l
	t = a1
	u = fC
	j = fD
	k = fE
	v = a1
	w = a1
	x = a1
	goto a
C:
	cr = 0
	p = d
	q = c
	h = cm
	r = e
	i = cn
	s = l
	t = cr
	u = co
	j = cp
	k = cq
	v = cr
	w = cr
	x = y
	goto a
ad:
	cm = bv
	cn = 0
	co = fx
	cp = fy
	cq = fz
	goto C
k:
	fw = 0
	fx = a0
	fy = fw
	fz = fw
	goto ad
D:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(cg))) = aE
	p = cf
	q = c
	h = aE
	r = e
	i = aE
	s = l
	t = ch
	u = ci
	j = aE
	k = aE
	v = cj
	w = ck
	x = cl
	goto a
ae:
	hy = m.G31
	if c == hy {
		goto af
	}
	hz = m.G30
	if c == hz {
		goto af
	}
	hA = m.G5
	if c != hA {
		goto bt
	}
af:
	hB = m.G31
	ea = base.B2i32(c == hB)
bu:
	if ea == 0 {
		goto bv
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hD = m.G36
	if hC != hD {
		goto bw
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hE&2 != 0 {
		goto bx
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		ac = c
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eb + 1
	ac = c
ag:
	bK = m.Env.PyObject_Str(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if bK != 0 {
		goto by
	}
	eg = 0
	fq = ac
	fr = eg
	fs = 5920
	ft = an
	fu = eg
bz:
	fv = 0
	p = aa
	q = c
	h = fq
	r = e
	i = fr
	s = l
	t = K
	u = fs
	j = ft
	k = fu
	v = fv
	w = fv
	x = ab
	goto a
e:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	dN = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[5])))
	bD = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[6])))
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bD, hn)
	a = m.M
	if aq == dM {
		goto bA
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dO {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dO + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	I = aq
bC:
	dQ = 5913
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[7])))
	ht = m.G5
	ar = m.Env.PyNumber_Power(m, hs, e, ht)
	a = m.M
	if ar == 0 {
		dR = dQ
		goto ah
	}
	hu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hv = m.G43
	if hu == hv {
		goto bD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	C = hx
	J = hw
	aW = b + 68
	aX = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	dX = Fn400(m, J, aW, aX)
	a = m.M
	if C == 0 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dY {
		goto F
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dZ
	if dZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d2 {
		goto aj
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d3
	if d3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	if dX != 0 {
		aa = B
		K = dX
		ab = y
		goto ae
	}
	d5 = dQ
	d6 = 0
	d7 = d4
bE:
	as = 0
	p = B
	q = c
	h = as
	r = e
	i = as
	s = l
	t = as
	u = d5
	j = d6
	k = d7
	v = as
	w = as
	x = y
	goto a
ak:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = dL
	goto e
al:
	bA = 5910
	V = m.Env.PyNumber_Negative(m, y)
	a = m.M
	if V == 0 {
		a0 = bA
		goto k
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[7])))
	hj = m.G5
	W = m.Env.PyNumber_Power(m, hi, V, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	if W != 0 {
		goto bF
	}
	fx = bA
	fy = 0
	fz = V
	goto ad
bG:
	he = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[4])))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ds {
		dt = bz
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ds + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[4])))
	dt = hg
bH:
	aa = d
	K = dt
	ab = 0
	goto ae
bI:
	de = 0
	y = Fn395(m, T, c, de)
	a = m.M
	if y != 0 {
		goto bJ
	}
	df = 0
	fA = T
	fB = df
	fC = c8
	fD = df
	fE = de
	goto bs
bq:
	if c7 == 0 {
		goto bG
	}
	c8 = 5906
	c9 = 0
	T = Fn592(m, bp, e, c9)
	a = m.M
	if T != 0 {
		goto bI
	}
	da = c8
	db = 0
	dc = c9
	goto br
bJ:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto am
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	bv = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[4])))
	di = Fn597(m, y, g5)
	a = m.M
	if !(bv <= di) {
		a0 = 5907
		goto k
	}
	if di == 0 {
		goto bK
	}
	dj = 5908
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[7])))
	g8 = m.G5
	U = m.Env.PyNumber_Power(m, g7, y, g8)
	a = m.M
	if U == 0 {
		a0 = dj
		goto k
	}
	aT = Fn574(m, d, U, 1)
	a = m.M
	if aT != 0 {
		goto bL
	}
	dk = 0
	cm = bv
	cn = U
	co = dj
	cp = dk
	cq = dk
	goto C
bK:
	dp = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[5])))
	bw = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[8])))
	ha = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bw, ha)
	a = m.M
	if ao == 0 {
		goto bM
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dq {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dq + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	A = ao
	goto al
bL:
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		B = aT
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do == 0 {
		dL = aT
		goto ak
	}
	B = aT
	goto e
bM:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto ao
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, dr, hc)
	a = m.M
	if hd != 0 {
		goto bO
	}
	bx = 0
	cf = d
	cg = b + 108
	ch = bx
	ci = 5910
	cj = bx
	ck = bx
	cl = y
	goto D
ao:
	by = Fn411(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if by != 0 {
		A = by
		goto al
	}
	a0 = 5910
	goto k
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
bF:
	du = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < du {
		goto ap
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dv
	if dv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	hk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hl = m.G43
	if hk == hl {
		goto bP
	}
	X = 0
	ap = A
	dA = b + 68
	dB = -2147483646
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aV = Fn400(m, ap, dA, dB)
	a = m.M
	if X == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dE {
		goto aq
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	if dF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aV != 0 {
		goto bR
	}
	bC = 0
	cm = bC
	cn = bC
	co = bA
	cp = bC
	cq = dG
	goto C
bP:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dw {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw + 1
bS:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dx {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	dy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	X = bB
	ap = aU
	dA = b + 64
	dB = 3
	goto bQ
bR:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		B = aV
		goto e
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		B = aV
		goto e
	}
	dL = aV
	goto ak
bD:
	Y = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dT + 1
bU:
	dU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dU + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	bG = 3
	bH = b + 64
	dV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dV {
		C = Y
		J = Z
		aW = bH
		aX = bG
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dW
	if dW != 0 {
		C = Y
		J = Z
		aW = bH
		aX = bG
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = Y
	J = Z
	aW = bH
	aX = bG
	goto E
ah:
	dS = 0
	d5 = dR
	d6 = dS
	d7 = dS
	goto bE
bA:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto at
	}
	ho = m.G11
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, dP, hp)
	a = m.M
	if hq != 0 {
		goto bW
	}
	bE = 0
	cf = B
	cg = b + 104
	ch = bE
	ci = 5913
	cj = bE
	ck = bE
	cl = y
	goto D
at:
	bF = Fn411(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	if bF != 0 {
		I = bF
		goto bC
	}
	dR = 5913
	goto ah
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
H:
	fp = 0
	fq = fp
	fr = fp
	fs = cc
	ft = cd
	fu = ce
	goto bz
bt:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bu
	}
	cc = 5919
	cd = 0
	ce = d8
	goto H
I:
	cc = cb
	cd = an
	ce = 0
	goto H
b:
	fo = 0
	p = aa
	q = c
	h = fo
	r = e
	i = ai
	s = l
	t = K
	u = aj
	j = ak
	k = al
	v = fo
	w = D
	x = ab
	goto a
J:
	fn = 0
	ai = fn
	aj = b9
	ak = fn
	al = ca
	goto b
au:
	b8 = 0
	ai = b8
	aj = 5924
	ak = b8
	al = b8
	goto b
av:
	fm = 0
	ai = g
	aj = fl
	ak = fm
	al = fm
	goto b
aw:
	fl = 5924
	goto av
f:
	e5 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[5])))
	bZ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[8])))
	ih = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ig, bZ, ih)
	a = m.M
	if aB == 0 {
		goto bX
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = e6 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	F = aB
bZ:
	e8 = 5931
	b1 = 0
	aC = Fn592(m, E, K, b1)
	a = m.M
	if aC == b1 {
		b5 = e8
		b6 = b1
		goto K
	}
	il = *(*int32)(unsafe.Add(a, uint32(F)+4))
	im = m.G43
	if il == im {
		goto b0
	}
	aD = F
	fd = b + 68
	ah = 0
	fe = -2147483646
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = io
	b3 = Fn400(m, aD, fd, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	if ah == 0 {
		goto L
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ff {
		goto L
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fg
	if fg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	fh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	fj = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ay:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	if b3 == b4 {
		b5 = e8
		b6 = b4
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a4 = aa
	aG = c
	aH = b3
	a5 = e
	aI = l
	aJ = K
	aK = E
	aL = L
	aM = ab
	goto a6
az:
	if 1073741823 < bM {
		goto aA
	}
	eh = bM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aA:
	bN = 5920
	ei = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ei == -1 {
		cb = bN
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aB:
	aY = m.Env.PyLong_FromSsize_t(m, ei+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if aY == 0 {
		cb = bN
		goto I
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hO = m.G36
	if hN == hO {
		D = aY
		goto aC
	}
	el = 0
	hP = Fn709(m, b+104)
	a = m.M
	if el <= hP {
		goto b2
	}
	cc = bN
	cd = 0
	ce = el
	goto H
bv:
	ee = 0
	hJ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[4])))
	ef = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ef {
		E = bJ
		L = ee
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ef + 1
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[4])))
	E = hL
	L = ee
	goto f
aD:
	if z != 0 {
		goto b3
	}
	cb = 5920
	goto I
bw:
	hG = m.Env.PyNumber_Absolute(m, c)
	a = m.M
	z = hG
	goto aD
bx:
	hF = Fn598(m, c)
	a = m.M
	z = hF
	goto aD
b3:
	hH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hI = m.G17
	if hH != hI {
		ac = z
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		ed = bI
		goto b4
	}
	ec = bI + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	ed = ec
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	at = z
	bL = z
	bM = ed
	goto az
by:
	hM = *(*int32)(unsafe.Add(a, uint32(ac)))
	at = bK
	bL = ac
	bM = hM
	goto az
aC:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	ad = Fn627(m, e, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	em = 5921
	if ad == bO {
		b9 = em
		ca = bO
		goto J
	}
	en = 0
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[4])))
	eo = Fn597(m, ad, hS)
	a = m.M
	if eo < en {
		b9 = em
		ca = en
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aE:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = er
	if eo == er {
		goto b5
	}
	es = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[5])))
	bP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[8])))
	hU = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bP, hU)
	a = m.M
	if au == 0 {
		goto b6
	}
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		g = au
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = et + 1
	g = au
aF:
	ew = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[5])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[10])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bQ, hZ)
	a = m.M
	if av == 0 {
		goto b7
	}
	ex = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ex {
		o = av
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ex + 1
	o = av
aG:
	aw = 5924
	ax = Fn627(m, e, D)
	a = m.M
	if ax != 0 {
		goto b8
	}
	ai = g
	aj = aw
	ak = o
	al = 0
	goto b
b2:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	D = hQ
	goto aC
b5:
	ic = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[4])))
	e4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e4 {
		E = bY
		L = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = e4 + 1
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[4])))
	E = ie
	L = D
	goto f
b6:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu == 0 {
		goto b9
	}
	hV = m.G11
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, eu, hW)
	a = m.M
	if hX == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	ev = Fn411(m, bP)
	a = m.M
	if ev == 0 {
		goto au
	}
	g = ev
	goto aF
b7:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto ca
	}
	h0 = m.G11
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, ey, h1)
	a = m.M
	if h2 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ez = Fn411(m, bQ)
	a = m.M
	if ez == 0 {
		goto aw
	}
	o = ez
	goto aG
b8:
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h4 = m.G43
	if h3 == h4 {
		goto cb
	}
	ay = o
	ae = 0
	eE = b + 68
	eF = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	h5 = Fn400(m, ay, eE, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h5
	if ae == 0 {
		goto M
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eG {
		goto M
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eH
	if eH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	eI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		fl = aw
		goto av
	}
	bT = 0
	af = Fn574(m, c, az, bT)
	a = m.M
	if af != 0 {
		goto cd
	}
	ai = g
	aj = aw
	ak = 0
	al = bT
	goto b
cb:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eA {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eA + 1
ce:
	eB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eB + 1
cf:
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	ay = bR
	ae = bS
	eE = b + 64
	eF = 2
	goto cc
cd:
	eM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[7])))
	h8 = m.G5
	bU = m.Env.PyNumber_Power(m, h7, D, h8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	if bU == 0 {
		ai = g
		aj = aw
		ak = af
		al = bT
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ia = m.G43
	if h9 == ia {
		goto cg
	}
	ag = 0
	aA = g
	eS = b + 68
	eT = -2147483646
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ib = Fn400(m, aA, eS, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ib
	if ag == 0 {
		goto N
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eU {
		goto N
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eV
	if eV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	eW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eW {
		goto aL
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eX
	if eX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e1 {
		goto aN
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e2
	if e2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aN:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e3 == 0 {
		b9 = aw
		ca = e0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	E = e3
	L = D
	goto f
cg:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eO + 1
ci:
	eP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eP {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eP + 1
cj:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto aO
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	ag = bW
	aA = bV
	eS = b + 64
	eT = 3
	goto ch
K:
	b7 = 0
	p = aa
	q = c
	h = b7
	r = e
	i = b7
	s = l
	t = K
	u = b5
	j = b6
	k = b7
	v = E
	w = L
	x = ab
	goto a
bX:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto aP
	}
	ii = m.G11
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, e7, ij)
	a = m.M
	if ik != 0 {
		goto ck
	}
	cf = aa
	cg = b + 108
	ch = K
	ci = 5931
	cj = E
	ck = L
	cl = ab
	goto D
aP:
	b0 = Fn411(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	if b0 != 0 {
		F = b0
		goto bZ
	}
	b5 = 5931
	b6 = an
	goto K
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
b0:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < e9 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = e9 + 1
cl:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	fb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	aD = aZ
	fd = b + 64
	ah = b2
	fe = 3
	goto b1
}
func Fn1720(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn1719(m, l0, l1, 0)
	return a
}
func Fn9706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var il, b, dl, im, br, dm, b6, dn, b7, do, b8, in, io, b9, dp, ca int32
	var dq, bs, ip, iq, ir, cb, is, it, dr, cc, cd, ds, iu, dt, du, ce int32
	var ak, al, iv, iw, ix, iy, dv, E, h, dw, dx, iz, iA, q, dy, dz int32
	var cf, dA, iB, iC, iD, iE, dB, dC, dD, dE, dF, dG, iF, cg, dH, iG int32
	var iH, bt, dI, dJ, j, dK, dL, iI, iJ, ch, i, dM, dN, iK, iL, dO int32
	var iM, dP, iN, iO, bu, aH, dQ, ci, dR, iP, dS, dT, dU, dV, dW, d int32
	var cj, iQ, iR, dX, iS, dY, iT, dZ, iU, iV, am, d0, d1, iW, iX, d2 int32
	var iY, d3, iZ, i0, F, i1, d4, i2, d5, i3, i4, r, d6, d7, i5, i6 int32
	var i7, i8, d8, d9, ea, eb, ec, i9, ed, ja, ee, jb, jc, G, ef, jd int32
	var eg, je, eh, jf, jg, ac, ei, ej, ek, jh, ji, jj, el, em, en, aI int32
	var eo, ep, e, eq, jk, g, er, jl, bv, aJ, jm, es, et, bw, aK, ck int32
	var eu, f, jn, c, ev, ew, ex, cl, ey, bx, jo, aL, jp, jq, cm, jr int32
	var js, jt, ju, ez, H, jv, jw, jx, jy, jz, cn, eA, eB, eC, eD, jA int32
	var jB, aM, jC, jD, co, jE, jF, jG, eE, I, jH, jI, jJ, jK, jL, cp int32
	var eF, eG, eH, jM, aN, eI, eJ, eK, eL, eM, eN, jN, jO, jP, jQ, by int32
	var bz, bA, eO, eP, jR, aO, jS, jT, cq, jU, jV, jW, jX, eQ, J, jY int32
	var jZ, j0, j1, j2, cr, eR, eS, eT, eU, j3, aP, j4, j5, cs, j6, j7 int32
	var j8, j9, eV, K, ka, kb, kc, kd, ke, ct, eW, eX, eY, eZ, e0, kf int32
	var cu, kg, aQ, e1, e2, kh, ki, kj, e3, L, kk, e4, kl, e5, km, kn int32
	var N, cv, e6, e7, e8, ko, kp, cw, cx, e9, fa, fb, fc, aR, fd, fe int32
	var an, kq, ff, ao, fg, fh, fi, fj, bB, kr, ks, k, fk, fl, fm, fn int32
	var kt, cy, fo, ku, kv, fp, cz, fq, fr, kw, ap, kx, cA, ky, fs, kz int32
	var cB, kA, kB, kC, kD, kE, kF, kG, cC, kH, aS, ft, fu, kI, kJ, fv int32
	var fw, kK, fx, cD, kL, aT, fy, fz, kM, kN, fA, fB, kO, fC, l, fD int32
	var kP, fE, cE, fF, fG, cF, fH, fI, kQ, fJ, cG, fK, fL, fM, fN, fO int32
	var kR, cH, kS, aU, fP, fQ, kT, kU, kV, fR, O, kW, fS, kX, fT, kY int32
	var kZ, P, cI, fU, fV, k0, k1, cJ, cK, fW, fX, fY, fZ, aq, f0, f1 int32
	var aV, k2, f2, ar, f3, f4, f5, f6, bC, k3, k4, n, f7, f8, f9, ga int32
	var k5, cL, gb, k6, k7, gc, cM, gd, ge, k8, as, k9, cN, la, gf, lb int32
	var cO, lc, ld, le, lf, lg, lh, li, cP, lj, aW, gg, gh, lk, ll, gi int32
	var gj, lm, gk, cQ, ln, aX, gl, gm, lo, lp, gn, gp, lq, gq, o, gr int32
	var lr, gs, gt, gu, gv, gw, gx, ls, lt, lu, lv, gy, gz, gA, gB, gC int32
	var gD, cR, gE, gF, cS, gG, gH, gI, gJ, cT, cU, p, cV, lw, gK, lx int32
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, bD, s, ad, cW, lI, gL int32
	var lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, aY, aa, lV, lW int32
	var gM, gN, lX, lY, cX, gO, gP, gQ, gR, Q, gS, gT, gU, gV, gW, bE int32
	var gX, lZ, l4, cY, gY, gZ, ae, af, g0, g1, g2, g3, g4, g5, g6, aZ int32
	var g7, g8, g9, ha, at, hb, l5, au, av, hc, hd, he, l6, cZ, l7, a0 int32
	var hf, hg, l8, l9, ma, hh, R, mb, hi, mc, hj, md, me, t, hk, hl int32
	var mf, mg, aw, c0, mh, mi, c1, c2, hm, hn, ho, hp, hq, ax, hr, ag int32
	var mj, ah, hs, bF, ht, hu, hv, hw, hx, hy, hz, hA, c3, hB, hC, hD int32
	var hE, hF, hG, hH, hI, hJ, c4, c5, c6, c7, bG, S, T, U, V, W int32
	var X, Y, Z, hK, u, v, w, x, y, z, A, B, C, D, hL, hM int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, hN, hO, ba, bb, bc, bd, be, bf, ai, bg, hP, hQ, bH, bI int32
	var bJ, bK, bL, bM, bN, hR, hS, bO, bP, bQ, bR, aj, bS, hT, hU, bT int32
	var c8, c9, da, db, hV, bU, bV, bW, bX, bY, bZ, dc, dd, de, df, dg int32
	var dh, di, dj, dk, hW, bh, bi, ab, bj, bk, bl, bm, bn, hX, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, b0, h7, h8, h9, ia, b1, ib, ic, b2 int32
	var id, ie, bo, b3, mk, ml, mm, b4, ig, ih, b5, ii, ij, ik, bp, bq int32
	var mn int64
	_, _, _ = ir, lv, mm
	il = m.G0
	b = il - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	dl = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = im
	mn = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mn
	if l3 == 0 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto i
	}
	if br == 0 {
		goto Z
	}
	dm = l1 + l2<<2
	switch l2 {
	case 0:
		goto bd
	case 1:
		goto aa
	case 2:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs + 40135
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs + 30796
	ip = m.G10
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, bs+124823, b+16)
	a = m.M
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b5 == 0 {
		goto x
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ii {
		goto x
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ij
	if ij != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
x:
	ik = m.G1
	Fn9193(m, ik+40101, 1851, ik+967)
	a = m.M
	bp = b
	bq = 0
k:
	m.G0 = bp + 112
	return bq
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == 0 {
		goto j
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ig {
		goto j
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ih
	if ih != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3 + 40135
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3 + 30796
	mk = m.G10
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, b3+124823, b+48)
	a = m.M
	goto i
bg:
	bo = ak + 2
	goto h
bh:
	bo = ak + 3
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dw {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dw + 1
bi:
	dx = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	q = m.Env.PyObject_VectorcallMethod(m, iA, b+96, int32(-2147483646), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cf = 0
	if q != 0 {
		goto bj
	}
	dA = 0
	dD = dA
	dE = 1866
	dF = dA
bk:
	c8 = dD
	c9 = dE
	da = dF
	db = 0
ac:
	hV = 0
	bU = c8
	bV = hV
	bW = c9
	bX = da
	bY = db
	bZ = hV
y:
	dc = bU
	dd = bV
	de = b
	df = bW
	dg = cf
	dh = bX
	di = bY
	dj = bZ
	dk = 0
ad:
	hW = m.G1
	Fn9193(m, hW+40101, df, hW+967)
	a = m.M
	bh = dc
	bi = dd
	ab = de
	bj = dg
	bk = dh
	bl = di
	bm = dj
	bn = dk
bl:
	if bh == 0 {
		goto z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hX {
		goto z
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hY
	if hY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	if bk == 0 {
		goto A
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hZ {
		goto A
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h0
	if h0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	if bl == 0 {
		goto B
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h1 {
		goto B
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h2
	if h2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
B:
	if bm == 0 {
		goto C
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h3 {
		goto C
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = h4
	if h4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
C:
	if bi == 0 {
		goto D
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h5 {
		goto D
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h6
	if h6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
D:
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+108))
	if b0 == 0 {
		goto E
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h7 {
		goto E
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h8
	if h8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
E:
	if bn == 0 {
		goto F
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h9 {
		goto F
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ia
	if ia != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
F:
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if b1 == 0 {
		goto G
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		goto G
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
G:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)+76))
	if b2 == 0 {
		bp = ab
		bq = bj
		goto k
	}
	id = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < id {
		bp = ab
		bq = bj
		goto k
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = ie
	if ie != 0 {
		bp = ab
		bq = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	bp = ab
	bq = bj
	goto k
ae:
	dr = (2 - l2) & 3
	if dr == 0 {
		ce = l2
		goto bm
	}
	cc = l2
	cd = b + 72 + l2<<2
	ds = dr
bn:
	iu = *(*int32)(unsafe.Add(a, uint32(cd)))
	if iu == 0 {
		bo = cc
		goto h
	}
	dt = cc + 1
	du = ds + -1
	if du != 0 {
		cc = dt
		cd = cd + 4
		ds = du
		goto bn
	}
	ce = dt
bm:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = ce
	al = b + 72 + ce<<2
bo:
	iv = *(*int32)(unsafe.Add(a, uint32(al)))
	if iv == 0 {
		bo = ak
		goto h
	}
	iw = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if iw != 0 {
		goto bp
	}
	bo = ak + 1
	goto h
bd:
	cb = 0
	is = m.G1
	it = Fn9492(m, l3, dm, b+96, cb, b+72, l2, br, is+40135, cb)
	a = m.M
	if it < cb {
		goto i
	}
	goto ae
Z:
	if l2 != 2 {
		goto bf
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dp {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dp + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dq {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dq + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	goto l
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < do {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = do + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = 0
	in = m.G1
	io = Fn9492(m, l3, dm, b+96, b8, b+72, l2, br, in+40135, b8)
	a = m.M
	if io < b8 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ae
be:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
	goto aa
bp:
	ix = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if ix == 0 {
		goto bg
	}
	iy = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if iy == 0 {
		goto bh
	}
	dv = ak + 4
	if dv != 2 {
		ak = dv
		al = al + 16
		goto bo
	}
	goto l
af:
	if dG == 0 {
		goto bu
	}
	j = q
H:
	dK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dK + 1
bv:
	dL = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	ch = 0
	i = m.Env.PyObject_VectorcallMethod(m, iJ, b+96, int32(-2147483646), ch)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto ag
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if i != 0 {
		goto bw
	}
	c8 = j
	c9 = 1870
	da = 0
	db = ch
	goto ac
bj:
	iB = m.G31
	if q == iB {
		goto ah
	}
	iC = m.G30
	if q == iC {
		goto ah
	}
	iD = m.G5
	if q != iD {
		goto bx
	}
ah:
	iE = m.G31
	dG = base.B2i32(q == iE)
	goto af
bx:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dB <= dC {
		dG = dC
		goto af
	}
	dD = q
	dE = 1867
	dF = dB
	goto bk
bu:
	iF = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[16])))
	dH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dH {
		bt = cg
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dH + 1
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[16])))
	bt = iH
by:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		j = bt
		goto H
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		j = bt
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = bt
	goto H
bw:
	iK = m.G5
	if i == iK {
		goto bz
	}
	iL = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[17])))
	iM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if dP == 0 {
		goto bA
	}
	iN = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, i, dO)
	a = m.M
	bu = iN
bB:
	if bu != 0 {
		goto bC
	}
	c8 = j
	c9 = 1872
	da = i
	db = ch
	goto ac
m:
	bU = j
	bV = cj
	bW = bT
	bX = i
	bY = d
	bZ = 0
	goto y
n:
	if aj == 0 {
		goto I
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hT {
		goto I
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hU
	if hU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	dc = j
	dd = bO
	de = b
	df = bP
	dg = cf
	dh = i
	di = bQ
	dj = bR
	dk = bS
	goto ad
ai:
	hR = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hR {
		bO = bI
		bP = bJ
		bQ = bK
		bR = bL
		aj = bM
		bS = bN
		goto n
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hS
	if hS != 0 {
		bO = bI
		bP = bJ
		bQ = bK
		bR = bL
		aj = bM
		bS = bN
		goto n
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	bO = bI
	bP = bJ
	bQ = bK
	bR = bL
	aj = bM
	bS = bN
	goto n
o:
	if ai == 0 {
		goto J
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hP {
		goto J
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hQ
	if hQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	if ba == 0 {
		bO = bb
		bP = bc
		bQ = bd
		bR = be
		aj = bf
		bS = bg
		goto n
	}
	bH = ba
	bI = bb
	bJ = bc
	bK = bd
	bL = be
	bM = bf
	bN = bg
	goto ai
p:
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		ba = ay
		bb = az
		bc = aB
		bd = aC
		be = aD
		bf = aE
		ai = aF
		bg = aG
		goto o
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		ba = ay
		bb = az
		bc = aB
		bd = aC
		be = aD
		bf = aE
		ai = aF
		bg = aG
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ba = ay
	bb = az
	bc = aB
	bd = aC
	be = aD
	bf = aE
	ai = aF
	bg = aG
	goto o
q:
	if a3 == 0 {
		ba = a1
		bb = a2
		bc = a4
		bd = a5
		be = a6
		bf = a7
		ai = a8
		bg = a9
		goto o
	}
	ay = a1
	az = a2
	aA = a3
	aB = a4
	aC = a5
	aD = a6
	aE = a7
	aF = a8
	aG = a9
	goto p
b:
	hL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hL {
		a1 = u
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		goto q
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hM
	if hM != 0 {
		a1 = u
		a2 = w
		a3 = x
		a4 = y
		a5 = z
		a6 = A
		a7 = B
		a8 = C
		a9 = D
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	a1 = u
	a2 = w
	a3 = x
	a4 = y
	a5 = z
	a6 = A
	a7 = B
	a8 = C
	a9 = D
	goto q
a:
	hK = 0
	u = hK
	v = S
	w = T
	x = U
	y = V
	z = W
	A = X
	B = hK
	C = Y
	D = Z
	goto b
K:
	bG = 0
	S = c4
	T = bG
	U = bG
	V = c5
	W = c6
	X = c7
	Y = bG
	Z = bG
	goto a
L:
	cj = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[18])))
	dX = m.Env.PySequence_Contains(m, h, iR)
	a = m.M
	if cj <= dX {
		goto bD
	}
	bT = 1876
	goto m
bz:
	dU = m.G30
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < dV {
		d = dU
		goto L
	}
	dW = m.G30
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV + 1
	d = dW
	goto L
bA:
	iO = m.Env.PyObject_GetAttr(m, i, dO)
	a = m.M
	bu = iO
	goto bB
bC:
	aH = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aH == 0 {
		dQ = 0
		c4 = bu
		c5 = 1872
		c6 = dQ
		c7 = dQ
		goto K
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dR {
		dS = ci
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dR + 1
	iP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dS = iP
bE:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dT + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = bu
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = i
	d = aH
	goto L
bD:
	if dX != 0 {
		goto d
	}
	iS = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[19])))
	iT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if dZ == 0 {
		goto bG
	}
	iU = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, E, dY)
	a = m.M
	am = iU
bH:
	if am != 0 {
		goto bI
	}
	bT = 1877
	goto m
d:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto bJ
	}
	bT = 1882
	goto m
bG:
	iV = m.Env.PyObject_GetAttr(m, E, dY)
	a = m.M
	am = iV
	goto bH
bI:
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	iW = m.G5
	if am == iW {
		goto d
	}
	iX = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[19])))
	iY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if d3 == 0 {
		goto bK
	}
	iZ = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, E, d2)
	a = m.M
	F = iZ
bL:
	if F != 0 {
		goto bM
	}
	bT = 1878
	goto m
bK:
	i0 = m.Env.PyObject_GetAttr(m, E, d2)
	a = m.M
	F = i0
	goto bL
bM:
	i1 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[20])))
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if d5 == 0 {
		goto bN
	}
	i3 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, F, d4)
	a = m.M
	r = i3
bO:
	if r != 0 {
		goto bP
	}
	el = F
	em = 1878
	en = 0
bQ:
	aI = 0
	ay = aI
	az = aI
	aA = el
	aB = em
	aC = d
	aD = aI
	aE = en
	aF = aI
	aG = aI
	goto p
bN:
	i4 = m.Env.PyObject_GetAttr(m, F, d4)
	a = m.M
	r = i4
	goto bO
bR:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ep
	if ep != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
bP:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	i5 = m.G31
	if r == i5 {
		goto al
	}
	i6 = m.G30
	if r == i6 {
		goto al
	}
	i7 = m.G5
	if r != i7 {
		goto bS
	}
al:
	i8 = m.G31
	ea = base.B2i32(r == i8)
bT:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
am:
	if ea == 0 {
		goto d
	}
	i9 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[19])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if ee == 0 {
		goto bU
	}
	jb = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, E, ed)
	a = m.M
	G = jb
bV:
	if G != 0 {
		goto bW
	}
	ef = 0
	bU = j
	bV = ef
	bW = 1880
	bX = i
	bY = d
	bZ = ef
	goto y
bS:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if d8 <= d9 {
		ea = d9
		goto bT
	}
	c4 = r
	c5 = 1878
	c6 = d
	c7 = d8
	goto K
bU:
	jc = m.Env.PyObject_GetAttr(m, E, ed)
	a = m.M
	G = jc
	goto bV
bW:
	jd = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[20])))
	je = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if eh == 0 {
		goto bX
	}
	jf = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, G, eg)
	a = m.M
	ac = jf
bY:
	if ac != 0 {
		goto bZ
	}
	c4 = G
	c5 = 1880
	c6 = d
	c7 = 0
	goto K
bX:
	jg = m.Env.PyObject_GetAttr(m, G, eg)
	a = m.M
	ac = jg
	goto bY
bZ:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	ek = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[21])))
	jj = m.Env.PyObject_SetItem(m, h, ji, ac)
	a = m.M
	if ek <= jj {
		goto bR
	}
	el = ac
	em = 1879
	en = ek
	goto bQ
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eq {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eq + 1
b0:
	jk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jk))) = j
	g = m.Env.PySequence_List(m, h)
	a = m.M
	if g == 0 {
		bU = j
		bV = cj
		bW = 1883
		bX = i
		bY = d
		bZ = e
		goto y
	}
	er = 0
	jl = m.Env.PyList_Sort(m, g)
	a = m.M
	if !(er <= jl) {
		bv = 0
		ay = bv
		az = bv
		aA = g
		aB = 1883
		aC = d
		aD = e
		aE = er
		aF = bv
		aG = bv
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
	if aJ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	jm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= jm {
		goto b1
	}
	es = 0
	au = es
	av = es
b2:
	hc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hc {
		goto ao
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hd
	if hd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	he = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[22])))
	cZ = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[23])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, l6, cZ, l7)
	a = m.M
	if a0 == 0 {
		goto b3
	}
	hf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hf {
		R = a0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hf + 1
	R = a0
ap:
	mb = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[24])))
	mc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if hj == 0 {
		goto b4
	}
	md = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, R, hi)
	a = m.M
	t = md
b5:
	if t != 0 {
		goto b6
	}
	bH = R
	bI = au
	bJ = 1899
	bK = d
	bL = e
	bM = 0
	bN = av
	goto ai
b1:
	et = b + 88
	bw = 0
	aK = bw
	ck = bw
	eu = bw
	f = bw
b7:
	jn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = *(*int32)(unsafe.Add(a, uint32(jn+ck)))
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
b8:
	if aK == 0 {
		goto N
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto N
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		bx = cl
		goto b9
	}
	ey = cl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	bx = ey
b9:
	jo = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[13])))
	jp = m.G5
	if aL != jp {
		goto ca
	}
	jq = m.G5
	if c != jq {
		goto r
	}
	aZ = bx
O:
	if 1073741823 < aZ {
		at = f
		goto s
	}
	g7 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 != 0 {
		at = f
		goto s
	}
	g8 = c
	g9 = f
cb:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	ha = g9
cc:
	at = ha
s:
	hb = eu + 1
	l5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hb < l5 {
		aK = c
		ck = ck + 4
		eu = hb
		f = at
		goto b7
	}
	au = c
	av = at
	goto b2
aq:
	S = g
	T = c
	U = c
	V = g6
	W = d
	X = e
	Y = 0
	Z = f
	goto a
ar:
	S = g
	T = c
	U = c
	V = g4
	W = d
	X = e
	Y = g5
	Z = f
	goto a
as:
	if eD == 0 {
		goto cd
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = jA
	goto O
r:
	ez = 1884
	H = m.Env.PyObject_RichCompare(m, c, aL, int32(2))
	a = m.M
	if H == 0 {
		g6 = ez
		goto aq
	}
	jv = m.G31
	if H == jv {
		goto at
	}
	jw = m.G30
	if H == jw {
		goto at
	}
	jx = m.G5
	if H != jx {
		goto ce
	}
at:
	jy = m.G31
	cn = base.B2i32(H == jy)
cf:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto au
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	eC = 0
	if cn < eC {
		g4 = ez
		g5 = eC
		goto ar
	}
	eD = cn
	goto as
ca:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jr = m.G35
	if cm == jr {
		goto r
	}
	js = m.G36
	if cm != js {
		goto cg
	}
	if c == aL {
		aZ = bx
		goto O
	}
	goto r
cg:
	jt = m.G17
	if cm != jt {
		goto r
	}
	if c == aL {
		aZ = bx
		goto O
	}
	ju = m.Env.PyUnicode_Equal(m, c, aL)
	a = m.M
	eD = base.B2i32(ju != 0)
	goto as
ce:
	jz = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	cn = jz
	goto cf
cd:
	jB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[15])))
	jC = m.G5
	if aM != jC {
		goto ch
	}
	jD = m.G5
	if c != jD {
		goto t
	}
	aN = 1
u:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if aN != 0 {
		at = f
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+52))
	eM = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	if eM == 0 {
		goto aw
	}
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if eN == 0 {
		goto aw
	}
	jN = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	by = jN
ax:
	bz = 0
	if by != 0 {
		goto ci
	}
	ae = 1886
	af = f
e:
	g0 = 0
	g1 = ae
	g2 = af
cj:
	g3 = 0
	u = g3
	v = g
	w = c
	x = g0
	y = g1
	z = d
	A = e
	B = bz
	C = g3
	D = g2
	goto b
ck:
	jM = m.Env.PyUnicode_Equal(m, c, aM)
	a = m.M
	aN = base.B2i32(jM != 0)
	goto u
t:
	eE = 1884
	I = m.Env.PyObject_RichCompare(m, c, aM, int32(2))
	a = m.M
	if I == 0 {
		g6 = eE
		goto aq
	}
	jH = m.G31
	if I == jH {
		goto ay
	}
	jI = m.G30
	if I == jI {
		goto ay
	}
	jJ = m.G5
	if I != jJ {
		goto cl
	}
ay:
	jK = m.G31
	cp = base.B2i32(I == jK)
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto az
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	eH = 0
	if cp < eH {
		g4 = eE
		g5 = eH
		goto ar
	}
	aN = cp
	goto u
ch:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = m.G35
	if co == jE {
		goto t
	}
	jF = m.G36
	if co != jF {
		goto cn
	}
	if c != aM {
		goto t
	}
	aN = 1
	goto u
cn:
	jG = m.G17
	if co != jG {
		goto t
	}
	if c != aM {
		goto ck
	}
	aN = 1
	goto u
cl:
	jL = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cp = jL
	goto cm
aw:
	if eL == 0 {
		goto co
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	if jO != 0 {
		jP = Fn9520(m, h, c)
		a = m.M
		by = jP
		goto ax
	}
co:
	jQ = Fn9521(m, h, c)
	a = m.M
	by = jQ
	goto ax
ci:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	if bA == 0 {
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eO {
		goto P
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eP
	if eP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
P:
	jR = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[18])))
	jS = m.G5
	if aO != jS {
		goto cp
	}
	jT = m.G5
	if c != jT {
		goto v
	}
Q:
	fO = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[22])))
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[25])))
	kS = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kR, cH, kS)
	a = m.M
	if aU == 0 {
		goto cq
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fP {
		O = aU
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fP + 1
	O = aU
aA:
	kW = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[26])))
	kX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fT == 0 {
		goto cr
	}
	kY = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, O, fS)
	a = m.M
	P = kY
cs:
	cI = 1888
	if P == 0 {
		gy = O
		gz = cI
		gA = bz
		gB = f
		goto aB
	}
	fU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fU {
		goto aC
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fV
	if fV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	k0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k1 = m.G43
	if k0 == k1 {
		goto ct
	}
	aq = 0
	f0 = -2147483647
	f1 = et
	aV = P
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k2
	f2 = 0
	ar = Fn9203(m, aV, f1, f0, f2)
	a = m.M
	if aq == f2 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f3 {
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f4
	if f4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
R:
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f5 {
		goto aD
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f6
	if f6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aD:
	bC = 0
	if ar == bC {
		gI = cI
		gJ = bC
		goto aE
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[27])))
	n = m.Env.PyUnicode_Join(m, k4, ar)
	a = m.M
	if n == 0 {
		S = g
		T = c
		U = ar
		V = cI
		W = d
		X = e
		Y = bC
		Z = f
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	if f == 0 {
		goto S
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	k5 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[28])))
	gb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gb {
		gc = cL
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gb + 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[28])))
	gc = k7
cv:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gd {
		goto aG
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ge
	if ge != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aG:
	k8 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[29])))
	if as == 0 {
		goto cw
	}
	k9 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[30])))
	if cN == 4 {
		goto cx
	}
	switch cN + -128 {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
	}
	switch cN + -1 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
cz:
	cP = m.G1
	lj = m.G0
	aW = lj - 16
	m.G0 = aW
	gg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[31])))
	if gg != 0 {
		gi = gg
		goto cD
	}
	gh = 0
	lk = Fn9658(m, cP+981836)
	a = m.M
	if lk < gh {
		gk = gh
		goto cE
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[31])))
	gi = ll
cD:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = n
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = gj
	lm = Fn9203(m, gi, aW+12, -2147483647, gj)
	a = m.M
	gk = lm
cE:
	m.G0 = aW + 16
	o = gk
f:
	if o != 0 {
		goto cF
	}
	S = g
	T = c
	U = 0
	V = 1890
	W = d
	X = e
	Y = bC
	Z = n
	goto a
aH:
	ae = 1888
	af = f
	goto e
c:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lw = m.G17
	if cV != lw {
		goto cG
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gK {
		s = c
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gK + 1
	s = c
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lI = m.G17
	if cW != lI {
		goto cH
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		aa = ad
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gL + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aY = lJ
T:
	if aY != 0 {
		aa = aY
		goto aJ
	}
	g0 = s
	g1 = 1897
	g2 = p
	goto cj
U:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	p = cU
	goto c
aE:
	S = g
	T = c
	U = 0
	V = gI
	W = d
	X = e
	Y = gJ
	Z = f
	goto a
cI:
	gD = Fn9707(m, b+108, o)
	a = m.M
	if gD != 0 {
		goto cJ
	}
	cR = 0
	u = cR
	v = g
	w = c
	x = cR
	y = 1890
	z = d
	A = e
	B = o
	C = cR
	D = n
	goto b
aB:
	gC = 0
	u = gy
	v = g
	w = c
	x = gC
	y = gz
	z = d
	A = e
	B = gA
	C = gC
	D = gB
	goto b
aK:
	gx = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ls
	lt = m.G10
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = m.Env.PyErr_Format(m, lu, gx+30561, b)
	a = m.M
	gy = gs
	gz = gu
	gA = gv
	gB = gw
	goto aB
aL:
	S = g
	T = c
	U = fM
	V = fN
	W = d
	X = e
	Y = 0
	Z = f
	goto a
aM:
	if eU != 0 {
		goto Q
	}
	j3 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[21])))
	j4 = m.G5
	if aP != j4 {
		goto cK
	}
	j5 = m.G5
	if c != j5 {
		goto w
	}
V:
	e0 = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[22])))
	cu = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[25])))
	kg = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cu, kg)
	a = m.M
	if aQ == 0 {
		goto cL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e1 {
		L = aQ
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e1 + 1
	L = aQ
aN:
	kk = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[26])))
	kl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if e5 == 0 {
		goto cM
	}
	km = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, L, e4)
	a = m.M
	N = km
cN:
	cv = 1892
	if N != 0 {
		goto cO
	}
	e6 = 0
	u = e6
	v = g
	w = c
	x = e6
	y = cv
	z = d
	A = e
	B = bz
	C = L
	D = f
	goto b
v:
	eQ = 1887
	J = m.Env.PyObject_RichCompare(m, c, aO, int32(2))
	a = m.M
	if J == 0 {
		ae = eQ
		af = f
		goto e
	}
	jY = m.G31
	if J == jY {
		goto aO
	}
	jZ = m.G30
	if J == jZ {
		goto aO
	}
	j0 = m.G5
	if J != j0 {
		goto cP
	}
aO:
	j1 = m.G31
	cr = base.B2i32(J == j1)
cQ:
	eR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eR {
		goto aP
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eS
	if eS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	eT = 0
	if cr < eT {
		fM = eT
		fN = eQ
		goto aL
	}
	eU = cr
	goto aM
cp:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jU = m.G35
	if cq == jU {
		goto v
	}
	jV = m.G36
	if cq != jV {
		goto cR
	}
	if c == aO {
		goto Q
	}
	goto v
cR:
	jW = m.G17
	if cq != jW {
		goto v
	}
	if c == aO {
		goto Q
	}
	jX = m.Env.PyUnicode_Equal(m, c, aO)
	a = m.M
	eU = base.B2i32(jX != 0)
	goto aM
cP:
	j2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cr = j2
	goto cQ
aQ:
	ae = 1892
	af = f
	goto e
cS:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = m.Env.PyObject_Repr(m, kQ)
	a = m.M
	if fJ != 0 {
		goto cT
	}
	ae = 1896
	af = f
	goto e
aR:
	if eZ == 0 {
		goto cS
	}
	goto V
w:
	eV = 1891
	K = m.Env.PyObject_RichCompare(m, c, aP, int32(2))
	a = m.M
	if K == 0 {
		ae = eV
		af = f
		goto e
	}
	ka = m.G31
	if K == ka {
		goto aS
	}
	kb = m.G30
	if K == kb {
		goto aS
	}
	kc = m.G5
	if K != kc {
		goto cU
	}
aS:
	kd = m.G31
	ct = base.B2i32(K == kd)
cV:
	eW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	eY = 0
	if ct < eY {
		fM = eY
		fN = eV
		goto aL
	}
	eZ = ct
	goto aR
cK:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j6 = m.G35
	if cs == j6 {
		goto w
	}
	j7 = m.G36
	if cs != j7 {
		goto cW
	}
	if c == aP {
		goto V
	}
	goto w
cW:
	j8 = m.G17
	if cs != j8 {
		goto w
	}
	if c == aP {
		goto V
	}
	j9 = m.Env.PyUnicode_Equal(m, c, aP)
	a = m.M
	eZ = base.B2i32(j9 != 0)
	goto aR
cU:
	ke = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	ct = ke
	goto cV
cL:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cX
	}
	kh = m.G11
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, e2, ki)
	a = m.M
	if kj == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	e3 = Fn9213(m, cu)
	a = m.M
	if e3 == 0 {
		goto aQ
	}
	L = e3
	goto aN
cM:
	kn = m.Env.PyObject_GetAttr(m, L, e4)
	a = m.M
	N = kn
	goto cN
cO:
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e7 {
		goto aU
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e8
	if e8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	ko = *(*int32)(unsafe.Add(a, uint32(N)+4))
	kp = m.G43
	if ko == kp {
		goto cY
	}
	aR = N
	fd = -2147483647
	fe = et
	an = 0
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	kq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kq
	ff = 0
	ao = Fn9203(m, aR, fe, fd, ff)
	a = m.M
	if an == ff {
		goto W
	}
	fg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fg {
		goto W
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aV:
	bB = 0
	if ao == bB {
		gI = cv
		gJ = bB
		goto aE
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[27])))
	k = m.Env.PyUnicode_Join(m, ks, ao)
	a = m.M
	if k == 0 {
		S = g
		T = c
		U = ao
		V = cv
		W = d
		X = e
		Y = bB
		Z = f
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aW:
	if f == 0 {
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fm {
		goto X
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fn
	if fn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	kt = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[32])))
	fo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fo {
		fp = cy
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fo + 1
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[32])))
	fp = kv
c0:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fq {
		goto aX
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = fr
	if fr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aX:
	kw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[29])))
	if ap == 0 {
		goto c1
	}
	kx = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[30])))
	if cA == 4 {
		goto c2
	}
	switch cA + -128 {
	case 0:
		goto c3
	case 1:
		goto c4
	case 2:
		goto c5
	default:
	}
	switch cA + -1 {
	case 0:
		goto c6
	default:
	case 2:
		goto c7
	}
c4:
	cC = m.G1
	kH = m.G0
	aS = kH - 16
	m.G0 = aS
	ft = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[31])))
	if ft != 0 {
		fv = ft
		goto c8
	}
	fu = 0
	kI = Fn9658(m, cC+981836)
	a = m.M
	if kI < fu {
		fx = fu
		goto c9
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[31])))
	fv = kJ
c8:
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = k
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = fw
	kK = Fn9203(m, fv, aS+12, -2147483647, fw)
	a = m.M
	fx = kK
c9:
	m.G0 = aS + 16
	l = fx
g:
	if l != 0 {
		goto da
	}
	S = g
	T = c
	U = 0
	V = 1894
	W = d
	X = e
	Y = bB
	Z = k
	goto a
cY:
	cw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e9 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e9 + 1
db:
	fa = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fa {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fa + 1
dc:
	fb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fb {
		goto aY
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fc
	if fc != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aY:
	aR = cw
	fd = 2
	fe = b + 84
	an = cx
	goto cZ
c1:
	cD = m.G1
	kL = m.G0
	aT = kL - 16
	m.G0 = aT
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[31])))
	if fy != 0 {
		fA = fy
		goto dd
	}
	fz = 0
	kM = Fn9658(m, cD+981836)
	a = m.M
	if kM < fz {
		fC = fz
		goto de
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[31])))
	fA = kN
dd:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = k
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = fB
	kO = Fn9203(m, fA, aT+12, -2147483647, fB)
	a = m.M
	fC = kO
de:
	m.G0 = aT + 16
	l = fC
	goto g
c6:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[33])))
	kG = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, kF)
	a = m.M
	l = kG
	goto g
c7:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[33])))
	kD = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, kC, 0)
	a = m.M
	l = kD
	goto g
c5:
	cB = 0
	kA = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, cB, cB, cB)
	a = m.M
	l = kA
	goto g
c3:
	fs = 0
	kz = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, k, fs, fs)
	a = m.M
	l = kz
	goto g
c2:
	ky = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	l = ky
	goto g
da:
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kP = m.G17
	if fD != kP {
		gs = l
		gt = fD
		gu = 1894
		gv = 0
		gw = k
		goto aK
	}
	fE = Fn9707(m, b+108, l)
	a = m.M
	if fE == 0 {
		cE = 0
		u = l
		v = g
		w = c
		x = cE
		y = 1894
		z = d
		A = e
		B = cE
		C = cE
		D = k
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto aZ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	if fG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fE
	fH = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fH {
		p = k
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fI
	if fI == 0 {
		cT = cF
		cU = k
		goto U
	}
	p = k
	goto c
cT:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if !(fK <= 1073741823) {
		p = f
		goto c
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fL
	if fL != 0 {
		p = f
		goto c
	}
	cT = cG
	cU = f
	goto U
cq:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto df
	}
	kT = m.G11
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fQ, kU)
	a = m.M
	if kV == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	fR = Fn9213(m, cH)
	a = m.M
	if fR == 0 {
		goto aH
	}
	O = fR
	goto aA
cr:
	kZ = m.Env.PyObject_GetAttr(m, O, fS)
	a = m.M
	P = kZ
	goto cs
ct:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fW {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fW + 1
dg:
	fX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fX {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fX + 1
dh:
	fY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fY {
		goto a0
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fZ
	if fZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a0:
	aq = cK
	f0 = 2
	f1 = b + 84
	aV = cJ
	goto cu
cw:
	cQ = m.G1
	ln = m.G0
	aX = ln - 16
	m.G0 = aX
	gl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[31])))
	if gl != 0 {
		gn = gl
		goto di
	}
	gm = 0
	lo = Fn9658(m, cQ+981836)
	a = m.M
	if lo < gm {
		gq = gm
		goto dj
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[31])))
	gn = lp
di:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = n
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = gp
	lq = Fn9203(m, gn, aX+12, -2147483647, gp)
	a = m.M
	gq = lq
dj:
	m.G0 = aX + 16
	o = gq
	goto f
cB:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[33])))
	li = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, lh)
	a = m.M
	o = li
	goto f
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[33])))
	lf = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, n, le, 0)
	a = m.M
	o = lf
	goto f
cA:
	cO = 0
	lc = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, cO, cO, cO)
	a = m.M
	o = lc
	goto f
cy:
	gf = 0
	lb = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, n, gf, gf)
	a = m.M
	o = lb
	goto f
cx:
	la = m.T0[as].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	o = la
	goto f
cF:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lr = m.G17
	if gr == lr {
		goto cI
	}
	gs = 0
	gt = gr
	gu = 1890
	gv = o
	gw = n
	goto aK
cJ:
	gE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gE {
		goto a1
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gF
	if gF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a1:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gD
	gG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gG {
		p = n
		goto c
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = gH
	if gH == 0 {
		cT = cS
		cU = n
		goto U
	}
	p = n
	goto c
cG:
	lx = m.G36
	if cV != lx {
		goto dk
	}
	ly = m.G36
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+44))
	lA = m.T0[lz].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bD = lA
a2:
	if bD != 0 {
		s = bD
		goto aI
	}
	ae = 1897
	af = p
	goto e
dk:
	lB = m.G35
	if cV == lB {
		lC = m.G35
		lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
		lE = m.T0[lD].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bD = lE
		goto a2
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[34])))
	lH = m.Env.PyObject_Format(m, c, lG)
	a = m.M
	bD = lH
	goto a2
aJ:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	gM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	gN = 1897
	lX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	lY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cX = 2
	gO = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gP = 25
	gQ = 31
	gR = 7
	Q = Fn9547(m, b+96, 3, lX+lY+cX, gO<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(gO)>>(uint(cX)%32))&gR|(gM<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(gM)>>(uint(cX)%32))&gR))
	a = m.M
	if Q != 0 {
		goto dl
	}
	u = aa
	v = g
	w = c
	x = s
	y = gN
	z = d
	A = e
	B = bz
	C = 0
	D = p
	goto b
cH:
	lK = m.G36
	if cW == lK {
		lL = m.G36
		lM = *(*int32)(unsafe.Add(a, uint32(lL)+44))
		lN = m.T0[lM].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		aY = lN
		goto T
	}
	lO = m.G35
	if cW == lO {
		lP = m.G35
		lQ = *(*int32)(unsafe.Add(a, uint32(lP)+44))
		lR = m.T0[lQ].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		aY = lR
		goto T
	}
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[34])))
	lU = m.Env.PyObject_Format(m, ad, lT)
	a = m.M
	aY = lU
	goto T
dl:
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto a3
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a3:
	gU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gU {
		goto a4
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gV
	if gV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a4:
	gW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gW <= bE {
		goto a5
	}
	if bE <= gW>>1 {
		goto a5
	}
	gX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bE + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(lZ+bE<<2))) = Q
dn:
	gY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gY {
		ha = p
		goto cc
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gZ
	if gZ != 0 {
		at = p
		goto s
	}
	g8 = Q
	g9 = p
	goto cb
a5:
	l4 = m.Env.PyList_Append(m, e, Q)
	a = m.M
	if l4 != -1 {
		goto dn
	}
	cY = 0
	u = cY
	v = g
	w = c
	x = cY
	y = gN
	z = d
	A = e
	B = Q
	C = cY
	D = p
	goto b
a6:
	dc = j
	dd = au
	de = b
	df = 1899
	dg = cf
	dh = i
	di = d
	dj = e
	dk = av
	goto ad
b3:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto do
	}
	l8 = m.G11
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_GivenExceptionMatches(m, hg, l9)
	a = m.M
	if ma == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	hh = Fn9213(m, cZ)
	a = m.M
	if hh == 0 {
		goto a6
	}
	R = hh
	goto ap
b4:
	me = m.Env.PyObject_GetAttr(m, R, hi)
	a = m.M
	t = me
	goto b5
b6:
	hk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hk {
		goto a7
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hl
	if hl != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[36])))
	aw = m.Env.PyUnicode_Join(m, mg, e)
	a = m.M
	if aw == 0 {
		c0 = 0
		ay = c0
		az = au
		aA = t
		aB = 1899
		aC = d
		aD = e
		aE = c0
		aF = c0
		aG = av
		goto p
	}
	mh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mi = m.G43
	if mh == mi {
		goto dp
	}
	hq = b + 88
	ax = t
	hr = -2147483647
	ag = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	mj = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[37])))
	if ah == 0 {
		hB = aw
		hC = ax
		hD = ag
		goto dr
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hs {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hs + 1
ds:
	bF = m.Env.PyObject_Vectorcall(m, ax, hq, hr, ah)
	a = m.M
	if ag == 0 {
		goto Y
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ht {
		goto Y
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hu
	if hu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	hv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hv {
		goto a8
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hw
	if hw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a8:
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hx {
		goto a9
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hy
	if hy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	hz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hz {
		goto ba
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hA
	if hA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	if bF != 0 {
		goto dt
	}
	c3 = 0
	hB = c3
	hC = c3
	hD = c3
dr:
	a1 = hB
	a2 = au
	a3 = hC
	a4 = 1899
	a5 = d
	a6 = e
	a7 = hD
	a8 = 0
	a9 = av
	goto q
dp:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hm {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = hm + 1
du:
	hn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hn {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn + 1
dv:
	ho = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ho {
		goto bb
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hp
	if hp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	hq = b + 84
	ax = c1
	hr = 2
	ag = c2
	goto dq
dt:
	hE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bc:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < hH {
		hJ = hG
		goto dw
	}
	hI = m.G5
	*(*int32)(unsafe.Add(a, uint32(hI))) = hH + 1
	hJ = hI
dw:
	bh = j
	bi = au
	ab = b
	bj = hJ
	bk = i
	bl = d
	bm = e
	bn = av
	goto bl
}
func Fn10511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, hv, b, c, hw, hx, cf, hy, hz, hA, hB, cg, bw, hC, ch, hD int32
	var hE, R, hF, ci, cj, X, hG, ck, cl, cm, S, hH, cn, co, Y, cp int32
	var cq, cr, aO, hI, Z, cs, hJ, aP, bx, ct, cu, cv, cw, aA, an, cx int32
	var cy, cz, ao, cA, cB, cC, cD, cE, cF, cG, cH, by, hK, aQ, cI, cJ int32
	var bz, hL, cK, cL, bA, bB, aR, cM, aa, bC, cN, cO, hM, bD, ab, hN int32
	var cP, bE, cQ, bF, cR, hO, aB, aC, aD, ac, cS, cT, hP, hQ, ap, cU int32
	var cV, cW, cX, cY, cZ, c0, bG, c1, c2, aS, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, hR, hS, hT, bH, bI, bJ, di int32
	var dj, dk, dl, dm, dn, do, hU, hV, ad, bK, dp, dq, hW, hX, d, e int32
	var f, g, hY, dr, bL, hZ, ds, h0, h1, aT, h2, dt, bM, h3, du, h4 int32
	var h5, v, bN, dv, h6, h7, aq, bO, dw, dx, dy, h8, h9, ia, ib, ic int32
	var id, ie, ig, dz, dA, ih, ae, ar, dB, dC, dD, ii, dE, bP, ij, dF int32
	var ik, il, dG, dH, dI, T, dJ, im, in, as, bQ, dK, dL, dM, io, ip int32
	var iq, ir, is, it, iu, iv, dN, dO, iw, af, aE, ix, dP, bR, iy, dQ int32
	var iz, iA, ag, dR, dS, dT, dU, dV, dW, B, aU, dX, iB, iC, at, dY int32
	var dZ, d0, d1, d2, d3, d4, bS, d5, d6, aV, d7, d8, d9, iD, iE, au int32
	var ea, eb, ec, ed, ee, ef, eg, bT, eh, ei, ej, D, h, w, x, bU int32
	var ek, iF, el, em, iG, en, bV, iH, eo, iI, iJ, y, ep, eq, iK, iL int32
	var er, bW, iM, es, et, iN, iO, iP, iQ, iR, iS, iT, iU, eu, ev, iV int32
	var z, ew, ex, ey, iW, ez, bX, iX, eA, iY, iZ, eB, eC, eD, ah, eE int32
	var eF, i0, i1, aW, eG, eH, eI, eJ, eK, aX, eL, eM, eN, eO, eP, eQ int32
	var eR, bY, eS, i2, eT, i3, eU, i4, i5, i6, eV, i7, i8, i9, ja, ai int32
	var eW, eX, eY, eZ, e0, e1, e2, jb, aY, e3, e4, bZ, b0, aZ, e5, aF int32
	var l, n, o, p, A, H, a0, a1, e6, e7, e8, a2, e9, fa, fb, a3 int32
	var fc, fd, fe, I, b1, jc, ff, fg, fh, b2, fi, aG, fj, b3, fk, J int32
	var K, b4, jd, fl, b5, je, fm, jf, jg, q, b6, fn, jh, ji, fo, b7 int32
	var jj, fp, fq, jk, jl, jm, jn, jo, jp, jq, jr, fr, fs, js, C, ft int32
	var fu, fv, jt, fw, b8, ju, fx, jv, jw, fy, fz, fA, fB, aj, fC, b9 int32
	var jx, jy, aH, fD, fE, fF, fG, fH, a4, fI, fJ, fK, fL, fM, fN, fO int32
	var av, a5, a6, jz, jA, a7, fP, fQ, fR, fS, fT, fU, ca, aI, aJ, fV int32
	var a8, fW, fX, fY, fZ, f0, f1, a9, f2, f3, f4, ba, f5, f6, f7, bb int32
	var f8, f9, ga, bc, bd, be, bf, bg, bh, bi, gb, gc, r, s, k, t int32
	var u, E, gd, bj, ge, gf, gg, bk, gh, gi, gj, gk, jB, jC, jD, aw int32
	var jE, gl, jF, jG, jH, gm, jI, jJ, jK, jL, ak, gn, gp, gq, gr, gs int32
	var gt, gu, jM, gv, gw, jN, jO, jP, al, F, aK, L, U, V, jQ, jR int32
	var jS, jT, jU, cb, gx, gy, jV, jW, jX, jY, cc, G, ax, N, O, gz int32
	var bl, gA, gB, gC, gD, bm, gE, gF, bn, gG, gH, gI, bo, gJ, gK, gL int32
	var bp, gM, gN, gO, bq, gP, gQ, gR, gS, gT, gU, gV, jZ, gW, j0, gX int32
	var j1, j2, j3, gY, j4, j5, j6, j7, am, gZ, g0, g1, g2, g3, g4, g5 int32
	var j8, br, g6, g7, cd, ce, g8, g9, ha, j9, i, j, bs, hb, hc, ay int32
	var aL, W, aM, bt, hd, he, bu, hf, hg, ka, hh, az, aN, P, kb, hi int32
	var hj int32
	var hk, hl, hm, bv, kc, kd, hn, ho, ke, kf, hp, hq, kg, kh, hr, hs int64
	var ki, kj, ht, hu int64
	var kk, kl, km, kn float64
	_ = jA
	Q = 0
	hv = m.G0
	b = hv - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hw {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	default:
		hi = b
		hj = Q
	}
a6:
	m.G0 = hi + 48
	return hj
d:
	kb = *(*int32)(unsafe.Add(a, uint32(P)+44))
	hi = P
	hj = kb
	goto a6
g:
	*(*int32)(unsafe.Add(a, uint32(az)+56)) = -1
	Fn10281(m, az)
	a = m.M
	P = aN
	goto d
h:
	bt = *(*int32)(unsafe.Add(a, uint32(W)+36))
	if bt == 0 {
		goto r
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hd {
		goto r
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = he
	if he != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
r:
	bu = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if bu == 0 {
		goto s
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hf {
		goto s
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hg
	if hg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	ka = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if ka == 0 {
		az = ay
		aN = W
		goto g
	}
	hh = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, hh+14515, aM, hh+1767)
	a = m.M
	az = ay
	aN = W
	goto g
a:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bs == 0 {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hb {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hc
	if hc != 0 {
		ay = l0
		aL = i
		W = b
		aM = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ay = l0
	aL = i
	W = b
	aM = j
	goto h
i:
	g9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < ha {
		az = l0
		aN = b
		goto g
	}
	j9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j9))) = ha + 1
	az = l0
	aN = b
	goto g
ae:
	if 1073741823 < ce {
		goto i
	}
	g8 = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = g8
	if g8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto i
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bn == 0 {
		goto t
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gG {
		goto t
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gH
	if gH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
t:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gI
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo == gI {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL
	bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bp == gL {
		goto v
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto v
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
v:
	gO = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = aK
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gP
	if bq == gP {
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gQ {
		goto w
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gR
	if gR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	gS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gS {
		goto x
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gT
	if gT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	if V == 0 {
		goto y
	}
	gU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gU {
		goto y
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gV
	if gV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if L == 0 {
		goto i
	}
	jZ = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[38])))
	j0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(j0)+64))
	if gX != 0 {
		goto a8
	}
	j1 = m.Env.PyObject_Call(m, L, gW, int32(0))
	a = m.M
	am = j1
af:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto ag
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	g1 = 518
	if am == 0 {
		i = al
		j = g1
		goto a
	}
	g2 = Fn10450(m, l0, am, b+44)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto ah
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	if g2 == 1 {
		goto a9
	}
	if g2 != 0 {
		i = al
		j = g1
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(g5)))
	cd = g5
	ce = j8
	goto ae
f:
	gz = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = ax
	if bl == 0 {
		goto z
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gA {
		goto z
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gB
	if gB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	gC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gC {
		goto A
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gD
	if gD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	bm = 518
	if O == 0 {
		i = G
		j = bm
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gE {
		i = G
		j = bm
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gF
	if gF != 0 {
		i = G
		j = bm
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	i = G
	j = bm
	goto a
B:
	jQ = m.G31
	if F == jQ {
		goto ai
	}
	jR = m.G30
	if F == jR {
		goto ai
	}
	jS = m.G5
	if F != jS {
		goto ba
	}
ai:
	jT = m.G31
	cb = base.B2i32(F == jT)
bb:
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gx {
		goto aj
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gy
	if gy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if cb < 0 {
		G = al
		ax = aK
		N = U
		O = V
		goto f
	}
	if cb != 0 {
		goto a7
	}
	jV = m.Env.PyThreadState_Get(m)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10298(m, jV, jW, jX, jY)
	a = m.M
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	G = al
	ax = aK
	N = U
	O = V
	goto f
c:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gd
	bj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bj == gd {
		goto C
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ge {
		goto C
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf
	if gf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bk == gg {
		goto D
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gh {
		goto D
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gi
	if gi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
D:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gj
	gk = m.G1
	Fn10270(m, gk+14322, E, gk+1767)
	a = m.M
	Fn10453(m, r, b+40, b+36, b+32)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jD
	aw = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if aw == gj {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	jE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jE)+64))
	if gl != 0 {
		goto bc
	}
	jF = m.Env.PyObject_Call(m, k, aw, int32(0))
	a = m.M
	ak = jF
ak:
	gn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gn {
		goto al
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gp
	if gp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	gq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
am:
	if ak == 0 {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	gs = Fn10450(m, l0, ak, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	if gs == 1 {
		goto bd
	}
	if gs != 0 {
		G = r
		ax = s
		N = t
		O = u
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	al = r
	F = jM
	aK = s
	L = gv
	U = t
	V = u
	goto B
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		r = bc
		s = be
		k = bf
		t = bg
		u = bh
		E = bi
		goto c
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		r = bc
		s = be
		k = bf
		t = bg
		u = bh
		E = bi
		goto c
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	r = bc
	s = be
	k = bf
	t = bg
	u = bh
	E = bi
	goto c
b:
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1 == a0 {
		goto E
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e6 {
		goto E
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e7
	if e7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
E:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a2 == e8 {
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
F:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a3 == fb {
		goto G
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fc {
		goto G
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fd
	if fd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	fe = *(*int32)(unsafe.Add(a, uint32(H)+92))
	I = *(*int32)(unsafe.Add(a, uint32(fe)))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	if I == b1 {
		goto be
	}
	jc = m.G5
	if I != jc {
		goto bf
	}
be:
	ff = 0
	if I == ff {
		goto H
	}
	fg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fg {
		goto H
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fh
	if fh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	fk = 0
	J = fk
	K = fk
	b4 = ff
bg:
	Fn10453(m, H, b+28, b+24, b+20)
	a = m.M
	jd = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[39])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	je = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(je)+72))
	if fm == 0 {
		goto bh
	}
	jf = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, b5, fl)
	a = m.M
	q = jf
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	b6 = 530
	if q != 0 {
		goto bj
	}
	aI = 0
	aJ = b6
I:
	fV = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = b4
	if a8 == 0 {
		goto J
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fW {
		goto J
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fX
	if fX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if K == 0 {
		goto K
	}
	fY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fY {
		goto K
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fZ
	if fZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if J == 0 {
		goto L
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f0 {
		goto L
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f1
	if f1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a9 == 0 {
		goto M
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f2 {
		goto M
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f3
	if f3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
M:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f4
	ba = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ba == f4 {
		goto N
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f5 {
		goto N
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f6
	if f6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f7
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bb == f7 {
		goto O
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f8 {
		goto O
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ga
	if aI == ga {
		r = H
		s = l
		k = n
		t = o
		u = p
		E = aJ
		goto c
	}
	bc = H
	bd = aI
	be = l
	bf = n
	bg = o
	bh = p
	bi = aJ
	goto ao
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	az = l0
	aN = b
	goto g
ap:
	if 1073741823 < b0 {
		aF = aZ
		goto j
	}
	e5 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e5
	if e5 != 0 {
		aF = aZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aF = aZ
	goto j
e:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ek {
		el = bU
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ek + 1
	iF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	el = iF
bk:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = em
	iG = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[39])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if eo == em {
		goto bl
	}
	iI = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, bV, en)
	a = m.M
	y = iI
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	ep = 530
	if y == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = ep
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iK = m.G36
	iL = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[40])))
	if eq != iK {
		goto bn
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bW&1 == 0 {
		goto bo
	}
	iM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	z = iM
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if z == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = ep
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey
	iW = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[39])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if eA == ey {
		goto bp
	}
	iY = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, bX, ez, z)
	a = m.M
	eB = iY
bq:
	if 0 <= eB {
		goto br
	}
	bc = l1
	bd = z
	be = D
	bf = h
	bg = w
	bh = x
	bi = 530
	goto ao
ar:
	hY = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[39])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if ds == 0 {
		goto bs
	}
	h0 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, bL, dr)
	a = m.M
	aT = h0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	if aT != 0 {
		goto bu
	}
	l = d
	n = e
	o = f
	p = g
	A = 521
	goto b
p:
	i = l1
	j = 518
	goto a
bv:
	hW = m.G4
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	m.Env.PyErr_SetObject(m, hX, cj)
	a = m.M
	goto p
l:
	bK = 518
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		i = l1
		j = bK
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		i = l1
		j = bK
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	i = l1
	j = bK
	goto a
bw:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetObject(m, hV, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ad = S
	goto l
a5:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dm
	if l2 == dm {
		goto p
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dn {
		aF = dl
		goto j
	}
	do = dn + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = do
	bZ = l2
	b0 = do
	aZ = dl
	goto ap
a4:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if l2 == 0 {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk
	cd = l2
	ce = dk
	goto ae
a3:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bv
	hS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bv
	bH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bv
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hS
	if l2 == 0 {
		G = l1
		ax = bH
		N = bI
		O = bJ
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < di {
		al = l1
		F = l2
		aK = bH
		L = dh
		U = bI
		V = bJ
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = di + 1
	al = l1
	F = l2
	aK = bH
	L = dh
	U = bI
	V = bJ
	goto B
a2:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hm
	df = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hm
	if l2 != 0 {
		D = dg
		h = de
		w = dd
		x = df
		goto e
	}
	l = dg
	n = de
	o = dd
	p = df
	A = 527
	goto b
a1:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hl
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hl
	if l2 != 0 {
		D = dc
		h = da
		w = c9
		x = db
		goto e
	}
	l = dc
	n = da
	o = c9
	p = db
	A = 525
	goto b
a0:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hk = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hk
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hk
	if l2 != 0 {
		d = c8
		e = c6
		f = c5
		g = c7
		goto ar
	}
	r = l1
	s = c8
	k = c6
	t = c5
	u = c7
	E = 519
	goto c
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cN {
		goto as
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = cO
	if cO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bD = hM
bx:
	ab = *(*int32)(unsafe.Add(a, uint32(bD)))
	if ab == 0 {
		goto by
	}
	hN = m.G5
	if ab != hN {
		goto bz
	}
by:
	cP = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if cP != 0 {
		bD = cP
		goto bx
	}
	bE = 0
	aB = bE
	aC = bE
	aD = bE
bA:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS + 1
bB:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ap = m.Env.PyObject_VectorcallMethod(m, hQ, b+8, int32(-2147483647), cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto at
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	cX = 519
	if ap == cW {
		r = l1
		s = aB
		k = aa
		t = aC
		u = aD
		E = cX
		goto c
	}
	cY = Fn10450(m, l0, ap, b+44)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		goto au
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c0
	if c0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	if cY == 1 {
		goto bC
	}
	if cY != 0 {
		r = l1
		s = aB
		k = aa
		t = aC
		u = aD
		E = cX
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < c1 {
		goto av
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = c2
	if c2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	d = aB
	e = aa
	f = aC
	g = aD
	goto ar
aw:
	if 1073741823 < bB {
		aa = aR
		goto q
	}
	cM = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cM
	if cM != 0 {
		aa = aR
		goto q
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aa = aR
	goto q
aZ:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hL
	if l2 == 0 {
		ad = bz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cK {
		aa = bz
		goto q
	}
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = cL
	bA = l2
	bB = cL
	aR = bz
	goto aw
aY:
	hx = m.G5
	if l2 == hx {
		goto bD
	}
	cf = 511
	if l2 == 0 {
		i = l1
		j = cf
		goto a
	}
	hy = m.G1
	hz = m.G10
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	m.Env.PyErr_SetString(m, hA, hy+79133)
	a = m.M
	i = l1
	j = cf
	goto a
bD:
	hB = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[42])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if ch == 0 {
		goto bE
	}
	hD = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, bw, cg)
	a = m.M
	R = hD
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R != 0 {
		goto bG
	}
	ay = l0
	aL = l1
	W = b
	aM = 518
	goto h
bE:
	hE = m.Env.PyObject_GetAttr(m, bw, cg)
	a = m.M
	R = hE
	goto bF
bG:
	hF = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[43])))
	X = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if X == 0 {
		goto bv
	}
	hG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hG)+136))
	if ck != 0 {
		goto bH
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		S = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cl + 1
	S = X
ax:
	hH = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	co = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[44])))
	Y = m.Env.X_PyType_Lookup(m, cn, co)
	a = m.M
	if Y == 0 {
		goto bw
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+136))
	if cq != 0 {
		goto bI
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = Y
	cs = cp
bK:
	hJ = m.G43
	if cs == hJ {
		goto bL
	}
	aA = Z
	an = 0
	cx = b + 12
	cy = -2147483648
bM:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = Fn10269(m, aA, cx, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	if an == cz {
		goto P
	}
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
	cC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cC {
		goto ay
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cD
	if cD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cE
	if ao == cE {
		ad = S
		goto l
	}
	cF = Fn10450(m, l0, ao, b+44)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cG {
		goto az
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if cF == 1 {
		goto bN
	}
	if cF != 0 {
		ad = S
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = by
	bB = hK
	aR = S
	goto aw
bH:
	cm = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, X, R, ci)
	a = m.M
	if cm == 0 {
		goto p
	}
	S = cm
	goto ax
bI:
	aO = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, Y, R, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	if aO == 0 {
		ad = S
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	Z = aO
	cs = hI
	goto bK
bL:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ct {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ct + 1
bO:
	cu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cu {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cu + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto aA
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aA:
	aA = aP
	an = bx
	cx = b + 8
	cy = 1
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
bz:
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
bQ:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR + 1
bR:
	hO = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	aB = ab
	aC = bF
	aD = hO
	goto bA
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
bs:
	h1 = m.Env.PyObject_GetAttr(m, bL, dr)
	a = m.M
	aT = h1
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	h2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[39])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	du = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if du == 0 {
		goto bS
	}
	h4 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, bM, dt)
	a = m.M
	v = h4
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	bN = 522
	if v == 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h6 = m.G36
	h7 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[40])))
	if dv != h6 {
		goto bU
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if bO&1 == 0 {
		goto bV
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	ar = aq
bX:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	ii = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[39])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ij)+76))
	if dF == dD {
		goto bY
	}
	ik = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, bP, dE, ar)
	a = m.M
	dG = ik
bZ:
	if dG < 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dH {
		goto aC
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dI
	if dI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	im = m.G36
	in = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[40])))
	if dJ != im {
		goto b0
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bQ&1 == 0 {
		goto b1
	}
	dK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dK {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dK + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	aE = as
b3:
	ix = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[45])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dQ == 0 {
		goto b4
	}
	iz = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, bR, dP)
	a = m.M
	ag = iz
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	dR = 523
	if ag == 0 {
		l = d
		n = e
		o = f
		p = g
		A = dR
		goto b
	}
	dS = Fn10512(m, aE, ag)
	a = m.M
	if dS < 0 {
		l = d
		n = e
		o = f
		p = g
		A = dR
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dT {
		goto aD
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dU
	if dU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto aE
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if dS == 0 {
		goto b6
	}
	if 1073741823 < aU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
b7:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dX
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	at = m.Env.PyObject_VectorcallMethod(m, iC, b+8, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d0
	d1 = 525
	if at == d0 {
		l = d
		n = e
		o = f
		p = g
		A = d1
		goto b
	}
	d2 = Fn10450(m, l0, at, b+44)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d3 {
		goto aG
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d4
	if d4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if d2 == 1 {
		goto b8
	}
	if d2 != 0 {
		l = d
		n = e
		o = f
		p = g
		A = d1
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < d5 {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = d6
	if d6 != 0 {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	ej = bS
b9:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	D = d
	h = e
	w = f
	x = g
	goto e
bS:
	h5 = m.Env.PyObject_GetAttr(m, bM, dt)
	a = m.M
	v = h5
	goto bT
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	if ae == 0 {
		l = d
		n = e
		o = f
		p = g
		A = bN
		goto b
	}
	ar = ae
	goto bX
ca:
	dz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if dx != 0 {
		goto cb
	}
	dA = dz
cc:
	ih = m.Env.PyLong_FromLong(m, dA+1)
	a = m.M
	ae = ih
	goto m
bU:
	id = m.G35
	if dv != id {
		goto cd
	}
	kk = *(*float64)(unsafe.Add(a, uint32(v)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(kk, float64(1)))
	a = m.M
	ae = ie
	goto m
bV:
	dx = bO & 2
	dy = int32(uint32(bO) >> 3)
	if dy == 1 {
		goto ca
	}
	if dy != 2 {
		goto ce
	}
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(v)+16)))
	kd = int64(*(*uint32)(unsafe.Add(a, uint32(v)+12)))
	hn = kc<<30 | kd
	if dx != 0 {
		goto cf
	}
	ho = hn
cg:
	h8 = m.Env.PyLong_FromLongLong(m, ho+1)
	a = m.M
	ae = h8
	goto m
ce:
	h9 = m.G36
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, v, aq)
	a = m.M
	ae = ic
	goto m
cf:
	ho = 0 - hn
	goto cg
cd:
	ig = m.Env.PyNumber_InPlaceAdd(m, v, aq)
	a = m.M
	ae = ig
	goto m
cb:
	dA = 0 - dz
	goto cc
bY:
	il = m.Env.PyObject_SetAttr(m, bP, dE, ar)
	a = m.M
	dG = il
	goto bZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	if af != 0 {
		aE = af
		goto b3
	}
	l = d
	n = e
	o = f
	p = g
	A = 523
	goto b
ch:
	dN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dL != 0 {
		goto ci
	}
	dO = dN
cj:
	iw = m.Env.PyLong_FromLong(m, dO+1)
	a = m.M
	af = iw
	goto n
b0:
	it = m.G35
	if dJ != it {
		goto ck
	}
	kl = *(*float64)(unsafe.Add(a, uint32(T)+8))
	iu = m.Env.PyFloat_FromDouble(m, base.F64_add(kl, float64(1)))
	a = m.M
	af = iu
	goto n
b1:
	dL = bQ & 2
	dM = int32(uint32(bQ) >> 3)
	if dM == 1 {
		goto ch
	}
	if dM != 2 {
		goto cl
	}
	ke = int64(*(*uint32)(unsafe.Add(a, uint32(T)+16)))
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(T)+12)))
	hp = ke<<30 | kf
	if dL != 0 {
		goto cm
	}
	hq = hp
cn:
	io = m.Env.PyLong_FromLongLong(m, hq+1)
	a = m.M
	af = io
	goto n
cl:
	ip = m.G36
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+48))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, T, as)
	a = m.M
	af = is
	goto n
cm:
	hq = 0 - hp
	goto cn
ck:
	iv = m.Env.PyNumber_Add(m, T, as)
	a = m.M
	af = iv
	goto n
ci:
	dO = 0 - dN
	goto cj
b4:
	iA = m.Env.PyObject_GetAttr(m, bR, dP)
	a = m.M
	ag = iA
	goto b5
b6:
	if 1073741823 < aU {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aU + 1
co:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d9
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	au = m.Env.PyObject_VectorcallMethod(m, iE, b+8, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aH:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	ed = 527
	if au == ec {
		l = d
		n = e
		o = f
		p = g
		A = ed
		goto b
	}
	ee = Fn10450(m, l0, au, b+44)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if ee == 1 {
		goto cp
	}
	if ee != 0 {
		l = d
		n = e
		o = f
		p = g
		A = ed
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eh {
		D = d
		h = e
		w = f
		x = g
		goto e
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ei
	if ei == 0 {
		ej = bT
		goto b9
	}
	D = d
	h = e
	w = f
	x = g
	goto e
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d7 {
		goto S
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d8
	if d8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn10291(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
bl:
	iJ = m.Env.PyObject_GetAttr(m, bV, en)
	a = m.M
	y = iJ
	goto bm
cq:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if es != 0 {
		goto cr
	}
	ev = eu
cs:
	iV = m.Env.PyLong_FromLong(m, ev+-1)
	a = m.M
	z = iV
	goto k
bn:
	iS = m.G35
	if eq != iS {
		goto ct
	}
	km = *(*float64)(unsafe.Add(a, uint32(y)+8))
	iT = m.Env.PyFloat_FromDouble(m, base.F64_add(km, float64(-1)))
	a = m.M
	z = iT
	goto k
bo:
	es = bW & 2
	et = int32(uint32(bW) >> 3)
	if et == 1 {
		goto cq
	}
	if et != 2 {
		goto cu
	}
	kg = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	hr = kg<<30 | kh
	if es != 0 {
		goto cv
	}
	hs = hr
cw:
	iN = m.Env.PyLong_FromLongLong(m, hs+-1)
	a = m.M
	z = iN
	goto k
cu:
	iO = m.G36
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+48))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iR = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, y, er)
	a = m.M
	z = iR
	goto k
cv:
	hs = 0 - hr
	goto cw
ct:
	iU = m.Env.PyNumber_InPlaceSubtract(m, y, er)
	a = m.M
	z = iU
	goto k
cr:
	ev = 0 - eu
	goto cs
bp:
	iZ = m.Env.PyObject_SetAttr(m, bX, ez, z)
	a = m.M
	eB = iZ
	goto bq
br:
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aJ
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eE {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE + 1
cx:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eF
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	aW = m.Env.PyObject_VectorcallMethod(m, i1, b+8, int32(-2147483647), eF)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eG {
		goto aK
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH
	if eH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if aW == 0 {
		r = l1
		s = D
		k = h
		t = w
		u = x
		E = 532
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eI {
		goto aL
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eJ
	if eJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = el
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eL
	if aX == eL {
		goto T
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eM {
		goto T
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eN
	if eN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if w == 0 {
		goto U
	}
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eP
	if eP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if x == 0 {
		goto V
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eS
	if h == eS {
		aF = bY
		goto j
	}
	i2 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[38])))
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(i3)+64))
	if eU != 0 {
		goto cy
	}
	i4 = m.Env.PyObject_Call(m, h, eT, int32(0))
	a = m.M
	ai = i4
aM:
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eW {
		goto aN
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eX
	if eX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aN:
	eY = 518
	if ai == 0 {
		i = l1
		j = eY
		goto a
	}
	eZ = Fn10450(m, l0, ai, b+44)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	if eZ == 1 {
		goto cz
	}
	if eZ != 0 {
		i = l1
		j = eY
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(e2)))
	bZ = e2
	b0 = jb
	aZ = bY
	goto ap
cy:
	i5 = m.G1
	i6 = m.Env.Py_EnterRecursiveCall(m, i5+19531)
	a = m.M
	if i6 != 0 {
		goto aP
	}
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, h, eT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eV != 0 {
		ai = eV
		goto aM
	}
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 != 0 {
		goto aP
	}
	i8 = m.G1
	i9 = m.G12
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	m.Env.PyErr_SetString(m, ja, i8+56327)
	a = m.M
aP:
	ai = 0
	goto aM
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto W
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto d
bf:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fi {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fi + 1
cA:
	aG = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if aG != 0 {
		goto cB
	}
	b3 = 0
aQ:
	J = b3
	K = b2
	b4 = I
	goto bg
cB:
	fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fj {
		b3 = aG
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fj + 1
	b3 = aG
	goto aQ
bh:
	jg = m.Env.PyObject_GetAttr(m, b5, fl)
	a = m.M
	q = jg
	goto bi
bj:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jh = m.G36
	ji = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[40])))
	if fn != jh {
		goto cC
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if b7&1 == 0 {
		goto cD
	}
	jj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	C = jj
o:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	if C == 0 {
		aI = q
		aJ = b6
		goto I
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ft {
		goto aR
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fu
	if fu != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fv
	jt = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if fx == fv {
		goto cE
	}
	jv = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, b8, fw, C)
	a = m.M
	fy = jv
cF:
	fz = 0
	if fy < fz {
		aI = fz
		aJ = b6
		goto I
	}
	fA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aS:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	fC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fC {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = fC + 1
cG:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	aH = m.Env.PyObject_VectorcallMethod(m, jy, b+8, int32(-2147483647), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	fD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fD {
		goto aT
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fE
	if fE != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if aH != 0 {
		goto cH
	}
	aI = b9
	aJ = 532
	goto I
cI:
	fr = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if fp != 0 {
		goto cJ
	}
	fs = fr
cK:
	js = m.Env.PyLong_FromLong(m, fs+-1)
	a = m.M
	C = js
	goto o
cC:
	jp = m.G35
	if fn != jp {
		goto cL
	}
	kn = *(*float64)(unsafe.Add(a, uint32(q)+8))
	jq = m.Env.PyFloat_FromDouble(m, base.F64_add(kn, float64(-1)))
	a = m.M
	C = jq
	goto o
cD:
	fp = b7 & 2
	fq = int32(uint32(b7) >> 3)
	if fq == 1 {
		goto cI
	}
	if fq != 2 {
		goto cM
	}
	ki = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	kj = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	ht = ki<<30 | kj
	if fp != 0 {
		goto cN
	}
	hu = ht
cO:
	jk = m.Env.PyLong_FromLongLong(m, hu+-1)
	a = m.M
	C = jk
	goto o
cM:
	jl = m.G36
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+48))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+4))
	jo = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, q, fo)
	a = m.M
	C = jo
	goto o
cN:
	hu = 0 - ht
	goto cO
cL:
	jr = m.Env.PyNumber_InPlaceSubtract(m, q, fo)
	a = m.M
	C = jr
	goto o
cJ:
	fs = 0 - fr
	goto cK
cE:
	jw = m.Env.PyObject_SetAttr(m, b8, fw, C)
	a = m.M
	fy = jw
	goto cF
cH:
	fF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fF {
		goto aU
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fG
	if fG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	fH = *(*int32)(unsafe.Add(a, uint32(H)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = b4
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI
	if a4 == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	if K == 0 {
		goto Y
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto Y
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if J == 0 {
		goto Z
	}
	fN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fN {
		goto Z
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fO
	if fO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a6 == 0 {
		goto aV
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if jz == av {
		goto aV
	}
	jA = m.Env.PyException_SetTraceback(m, a6, av)
	a = m.M
aV:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = a6
	if a7 == 0 {
		goto aa
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fP {
		goto aa
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fQ
	if fQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aa:
	if a5 == 0 {
		goto ab
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fR {
		goto ab
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fS
	if fS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if av == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	r = H
	s = l
	k = n
	t = o
	u = p
	E = A
	goto c
bc:
	jG = m.G1
	jH = m.Env.Py_EnterRecursiveCall(m, jG+19531)
	a = m.M
	if jH != 0 {
		goto aW
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, k, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		ak = gm
		goto ak
	}
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		goto aW
	}
	jJ = m.G1
	jK = m.G12
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.Env.PyErr_SetString(m, jL, jJ+56327)
	a = m.M
aW:
	ak = 0
	goto ak
bd:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gw
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jO
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	jP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jP
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
ba:
	jU = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	cb = jU
	goto bb
a8:
	j2 = m.G1
	j3 = m.Env.Py_EnterRecursiveCall(m, j2+19531)
	a = m.M
	if j3 != 0 {
		goto aX
	}
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, L, gW, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gY != 0 {
		am = gY
		goto af
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto aX
	}
	j5 = m.G1
	j6 = m.G12
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.Env.PyErr_SetString(m, j7, j5+56327)
	a = m.M
aX:
	am = 0
	goto af
a9:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g6 {
		goto ad
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g7
	if g7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto d
}
func Fn11309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gK, b, bX, gL, aM, bY, bg, bZ, bh, b0, gM, gN, bi, b1, bj, b2 int32
	var aN, gO, gP, gQ, gR, gS, b3, bk, bl, b4, gT, b5, b6, bm, aa, ab int32
	var gU, gV, gW, gX, b7, c, d, F, b8, bn, gY, gZ, g0, g1, aO, g2 int32
	var b9, g3, ca, g4, cb, g5, g6, O, bo, bp, g7, as, cc, g8, g9, ha int32
	var bq, at, cd, ce, cf, hb, hc, au, cg, ch, aP, hd, he, ac, ci, cj int32
	var aQ, ck, cl, hf, cm, hg, cn, hh, hi, u, co, hj, hk, hl, hm, cp int32
	var cq, cr, cs, ct, br, hn, ho, hp, hq, ad, aR, ae, cu, cv, hr, cw int32
	var hs, cx, ht, hu, Q, cy, cz, bs, hv, cA, hw, hx, hy, hz, af, aS int32
	var ag, cB, cC, hA, hB, hC, hD, cD, cE, cF, cG, cH, cI, hE, cJ, hF int32
	var cK, hG, hH, v, hI, hJ, hK, hL, cL, cM, cN, cO, cP, cQ, hM, aT int32
	var hN, cR, hO, hP, R, cS, hQ, bt, hR, av, cT, cU, hS, hT, hU, cV int32
	var G, hV, cW, hW, cX, hX, hY, S, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, hZ, bu, h0, aw, da, db, h1, h2, h3, dc, H, h4 int32
	var dd, h5, de, h6, h7, D, df, dg, dh, h8, h9, aU, aV, di, dj, dk int32
	var dl, ax, ah, dm, dn, ia, ib, ay, do, dp, dq, dr, ds, dt, du, ic int32
	var dv, id, dw, ie, ig, l, dx, bv, dy, ih, ii, ai, bw, dz, dA, dB int32
	var ij, ik, il, im, in, io, ip, iq, dC, dD, ir, T, is, dE, it, iu int32
	var w, dF, dG, iv, iw, ix, iy, dH, dI, dJ, dK, dL, bx, x, iz, by int32
	var U, iA, dM, bz, dN, bA, dO, iB, P, n, o, iC, dP, iD, dQ, iE int32
	var iF, y, dR, iG, iH, i, dS, bB, dT, dU, dV, dW, aj, bC, dX, iI int32
	var iJ, iK, dY, dZ, d0, d1, iL, az, bD, d2, d3, ak, iM, aW, d4, d5 int32
	var p, d6, d7, d8, d9, iN, iO, iP, iQ, ea, aA, aB, iR, k, iS, V int32
	var iT, z, iU, iV, iW, aC, bE, bF, eb, ec, bG, bH, ed, bI, iX, bJ int32
	var ee, iY, ef, bK, eg, bL, bM, eh, ei, bN, ej, iZ, q, aX, i0, i1 int32
	var i2, i3, aY, ek, W, el, em, en, eo, aZ, ep, eq, er, es, et, eu int32
	var i4, ev, i5, i6, i7, i8, i9, ew, ex, ey, ez, ja, jb, jc, jd, je int32
	var jf, jg, eA, r, eB, eC, eD, jh, ji, a0, eE, eF, eG, eH, jj, eI int32
	var jk, bO, eJ, eK, bP, eL, eM, eN, bQ, eO, eP, eQ, eR, a1, eS, eT int32
	var jl, jm, jn, jo, jp, jq, bR, eU, eV, eW, eX, eY, eZ, a2, al, am int32
	var an, e0, jr, e1, js, e2, e3, e4, e5, e6, e7, aD, aE, e8, a3, e9 int32
	var fa, fb, fc, jt, fd, ju, fe, jv, jw, ff, fg, s, t, fh, jx, fi int32
	var jy, fj, jz, jA, X, fk, bS, jB, fl, jC, fm, jD, jE, ao, jF, jG int32
	var aF, fn, fo, fp, fq, fr, fs, ft, fu, fv, A, j, jH, fw, jI, fx int32
	var jJ, jK, E, fy, jL, jM, fz, a4, fA, jN, fB, jO, jP, jQ, bT, a5 int32
	var fC, fD, bU, fE, fF, jR, fG, jS, fH, jT, jU, bV, fI, ap, aG, Y int32
	var fJ, fK, fL, fM, jV, fN, jW, fO, jX, jY, fP, fQ, fR, fS, fT, bW int32
	var jZ, j0, aH, fU, fV, fW, fX, fY, fZ, f0, f1, f2, aq, f3, f4, f5 int32
	var j1, f6, j2, f7, j3, j4, f8, f9, ga, gb, gc, gd, ge, gf, gg, ar int32
	var aI, I, J, e, f, g, h, j5, gh, aJ, gi, gj, gk, gl, gm, a6 int32
	var Z, a7, a8, a9, gn, gp, gq, gr, ba, gs, gt, gu, K, L, N, gv int32
	var gw, B, C, gx, gy, bb, gz, gA, bc, gB, gC, aK, bd, j6, j7, j8 int32
	var be, gD, gE, bf, gF, gG, gH, aL int32
	var j9, ka, kb, gI, gJ int64
	var kc float64
	_, _ = gQ, j8
	gK = m.G0
	b = gK - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bX = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gL
	j9 = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j9
	if l3 == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto j
	}
	if aM == 0 {
		goto O
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto aP
	case 1:
		goto P
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 71449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 30796
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aN+124823, b)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		goto s
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gF {
		goto s
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gG
	if gG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	gH = m.G1
	Fn11032(m, gH+71180, 1060, gH+933)
	a = m.M
	aL = 0
l:
	m.G0 = b + 112
	return aL
j:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gD {
		goto k
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gE
	if gE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 71449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 30796
	j6 = m.G10
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, bd+124823, b+32)
	a = m.M
	goto j
aS:
	aK = aa + 2
	goto g
aT:
	aK = aa + 3
	goto g
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b8 + 1
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	gZ = m.G38
	if bn == gZ {
		goto n
	}
	if gY&134217728 != 0 {
		goto n
	}
	g0 = m.G38
	g1 = m.Env.PyType_IsSubtype(m, bn, g0)
	a = m.M
	if g1 != 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g2 = m.G82
	if aO == g2 {
		goto n
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
	g3 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[51])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if cb == b9 {
		goto aV
	}
	g5 = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, aO, ca)
	a = m.M
	O = g5
aW:
	bo = 0
	bp = 1063
	if O != 0 {
		goto aX
	}
	e = d
	f = 0
	g = bo
	h = bp
a:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gh = e
	aJ = j5
	gi = f
	gj = g
	gk = h
aY:
	if aJ == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	a6 = gh
	Z = gi
	a7 = gj
	a8 = gk
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == 0 {
		goto v
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gn {
		goto v
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gp
	if gp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gq {
		goto w
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba == 0 {
		goto x
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gs {
		goto x
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gt
	if gt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
x:
	gu = m.G1
	Fn11032(m, gu+71180, a8, gu+933)
	a = m.M
	K = a6
	L = 0
	N = a7
h:
	if N == 0 {
		B = K
		C = L
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		B = K
		C = L
		goto d
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		B = K
		C = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = K
	C = L
d:
	if B == 0 {
		goto y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gx {
		goto y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bc == 0 {
		aL = C
		goto l
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		aL = C
		goto l
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		aL = C
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = C
	goto l
Q:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bm = l2
		goto aZ
	}
	bk = l2
	bl = b + 56 + l2<<2
	b4 = b3
a0:
	gT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if gT == 0 {
		aK = bk
		goto g
	}
	b5 = bk + 1
	b6 = b4 + -1
	if b6 != 0 {
		bk = b5
		bl = bl + 4
		b4 = b6
		goto a0
	}
	bm = b5
aZ:
	if uint32(l2+1) < 3 {
		goto m
	}
	aa = bm
	ab = b + 56 + bm<<2
a1:
	gU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gU == 0 {
		aK = aa
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gV != 0 {
		goto a2
	}
	aK = aa + 1
	goto g
aP:
	gR = m.G1
	gS = Fn11199(m, l3, bY, b+64, b+56, l2, aM, gR+71449)
	a = m.M
	if gS < 0 {
		goto j
	}
	goto Q
O:
	if l2 != 2 {
		goto aR
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b1 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b1 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b2 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	goto m
P:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	gM = m.G1
	gN = Fn11199(m, l3, bY, b+64, b+56, l2, aM, gM+71449)
	a = m.M
	if gN < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto Q
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bZ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bZ + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	goto P
a2:
	gW = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gW == 0 {
		goto aS
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gX == 0 {
		goto aT
	}
	b7 = aa + 4
	if b7 != 2 {
		aa = b7
		ab = ab + 16
		goto a1
	}
	goto m
c:
	a6 = d
	Z = 0
	a7 = I
	a8 = J
	goto u
n:
	hf = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[52])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cn == 0 {
		goto a7
	}
	hh = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	u = hh
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	co = 0
	if u != 0 {
		goto a9
	}
	I = co
	J = 1064
	goto c
aV:
	g6 = m.Env.PyObject_GetAttr(m, aO, ca)
	a = m.M
	O = g6
	goto aW
aX:
	g7 = m.G1
	as = m.Env.PyObject_Repr(m, O)
	a = m.M
	if as == 0 {
		cc = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
		e = d
		f = O
		g = cc
		h = bp
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[53])))
	g9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ha = m.G17
	if g9 != ha {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = as
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto R
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	cf = 1062
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[54])))
	au = m.Env.PyUnicode_Concat(m, hc, at)
	a = m.M
	if au != 0 {
		goto bc
	}
	e = d
	f = 0
	g = bo
	h = cf
	goto a
ba:
	bq = Fn11237(m, as, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	if bq == 0 {
		e = d
		f = O
		g = bo
		h = bp
		goto a
	}
	at = bq
	goto bb
bc:
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	hd = m.G10
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	ac = Fn11037(m, he, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	if ac == 0 {
		e = d
		f = aP
		g = 0
		h = cf
		goto a
	}
	aQ = 0
	Fn11082(m, ac, aQ, aQ, aQ)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = aQ
	J = 1062
	goto c
a7:
	hi = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	u = hi
	goto a8
a9:
	hj = m.G31
	if u == hj {
		goto V
	}
	hk = m.G30
	if u == hk {
		goto V
	}
	hl = m.G5
	if u != hl {
		goto bd
	}
V:
	hm = m.G31
	cr = base.B2i32(u == hm)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if cr == 0 {
		goto bf
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ho
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	ad = Fn11037(m, hq, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	aR = 1065
	if ad == br {
		I = br
		J = aR
		goto c
	}
	ae = 0
	Fn11082(m, ad, ae, ae, ae)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		ar = ae
		aI = aR
		goto o
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		ar = ae
		aI = aR
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = ae
	aI = aR
o:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	I = ar
	J = aI
	goto c
bd:
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if cp <= cq {
		cr = cq
		goto be
	}
	e = d
	f = cp
	g = 0
	h = 1064
	goto a
bf:
	hr = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[56])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cx == 0 {
		goto bg
	}
	ht = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	Q = ht
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	if Q != 0 {
		goto bi
	}
	I = co
	J = 1066
	goto c
bg:
	hu = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	Q = hu
	goto bh
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	hv = m.G5
	if Q == hv {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx
	hy = m.G6
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	af = Fn11037(m, hz, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	aS = 1067
	if af == cA {
		I = bs
		J = aS
		goto c
	}
	ag = 0
	Fn11082(m, af, ag, ag, ag)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		ar = ag
		aI = aS
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		ar = ag
		aI = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	I = ag
	J = aS
	goto c
bj:
	hA = m.G31
	if d == hA {
		goto Y
	}
	hB = m.G30
	if d == hB {
		goto Y
	}
	hC = m.G5
	if d != hC {
		goto bk
	}
Y:
	hD = m.G31
	cF = base.B2i32(d == hD)
bl:
	if cF != 0 {
		goto bm
	}
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		B = d
		C = cG
		goto d
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	B = d
	C = cI
	goto d
bk:
	cD = 0
	cE = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cD <= cE {
		cF = cE
		goto bl
	}
	e = d
	f = cD
	g = 0
	h = 1068
	goto a
bm:
	hE = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[58])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if cK == 0 {
		goto bn
	}
	hG = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	v = hG
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	if v != 0 {
		goto bp
	}
	I = bs
	J = 1071
	goto c
bn:
	hH = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	v = hH
	goto bo
bp:
	hI = m.G31
	if v == hI {
		goto Z
	}
	hJ = m.G30
	if v == hJ {
		goto Z
	}
	hK = m.G5
	if v != hK {
		goto bq
	}
Z:
	hL = m.G31
	cN = base.B2i32(v == hL)
br:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if cN == cQ {
		goto bs
	}
	hN = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[58])))
	if aT == 0 {
		goto bt
	}
	hO = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, cR)
	a = m.M
	R = hO
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	if R != 0 {
		goto bv
	}
	I = 0
	J = 1072
	goto c
bq:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cL <= cM {
		cN = cM
		goto br
	}
	e = d
	f = cL
	g = 0
	h = 1071
	goto a
ab:
	gg = 0
	e = d
	f = gg
	g = gg
	h = 1072
	goto a
ac:
	gf = 0
	e = d
	f = gf
	g = gf
	h = 1073
	goto a
ad:
	f3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f3 {
		goto ae
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f4
	if f4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f5
	j1 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[58])))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j2)+76))
	if f7 == f5 {
		goto bw
	}
	j3 = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, c, f6, aq)
	a = m.M
	f8 = j3
bx:
	f9 = 0
	if f9 <= f8 {
		goto by
	}
	e = d
	f = f9
	g = 0
	h = bv
	goto a
bs:
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[59])))
	if aT == 0 {
		goto bz
	}
	it = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	w = it
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	dF = 1077
	if w != 0 {
		goto bB
	}
	dG = 0
	e = d
	f = dG
	g = dG
	h = dF
	goto a
bt:
	hP = m.Env.PyObject_GetAttr(m, c, cR)
	a = m.M
	R = hP
	goto bu
bv:
	cS = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[60])))
	bt = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[61])))
	hR = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hQ, bt, hR)
	a = m.M
	if av == 0 {
		goto bC
	}
	cT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cT {
		G = av
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cT + 1
	G = av
af:
	hV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[62])))
	hW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if cX == 0 {
		goto bD
	}
	hX = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, G, cW)
	a = m.M
	S = hX
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	cY = 1072
	if S != 0 {
		goto bF
	}
	e = d
	f = G
	g = 0
	h = cY
	goto a
bC:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bG
	}
	hS = m.G11
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_GivenExceptionMatches(m, cU, hT)
	a = m.M
	if hU == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cV = Fn11053(m, bt)
	a = m.M
	if cV == 0 {
		goto ab
	}
	G = cV
	goto af
bD:
	hY = m.Env.PyObject_GetAttr(m, G, cW)
	a = m.M
	S = hY
	goto bE
bF:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	c1 = 0
	c2 = Fn11310(m, R, S)
	a = m.M
	if !(c1 <= c2) {
		e = d
		f = c1
		g = 0
		h = cY
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c3 {
		goto ah
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c4
	if c4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c7
	if c2 == c7 {
		goto p
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	c9 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[60])))
	bu = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[63])))
	h0 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hZ, bu, h0)
	a = m.M
	if aw == c8 {
		goto bH
	}
	da = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < da {
		H = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = da + 1
	H = aw
aj:
	h4 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[64])))
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	de = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if de == 0 {
		goto bI
	}
	h6 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, H, dd)
	a = m.M
	D = h6
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	df = 1073
	if D != 0 {
		goto bK
	}
	e = d
	f = H
	g = 0
	h = df
	goto a
p:
	ic = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[58])))
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(id)+72))
	if dw == 0 {
		goto bL
	}
	ie = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, c, dv)
	a = m.M
	l = ie
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	dx = 0
	bv = 1074
	if l != 0 {
		goto bN
	}
	e = d
	f = dx
	g = 0
	h = bv
	goto a
bH:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bO
	}
	h1 = m.G11
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, db, h2)
	a = m.M
	if h3 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dc = Fn11053(m, bu)
	a = m.M
	if dc == 0 {
		goto ac
	}
	H = dc
	goto aj
bI:
	h7 = m.Env.PyObject_GetAttr(m, H, dd)
	a = m.M
	D = h7
	goto bJ
bK:
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	h8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	h9 = m.G43
	if h8 == h9 {
		goto bP
	}
	ax = D
	ah = 0
	dm = b + 68
	dn = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ib
	ay = Fn11037(m, ax, dm, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ah == 0 {
		goto A
	}
	do = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < do {
		goto A
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dp
	if dp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto al
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ay != 0 {
		goto bR
	}
	e = d
	f = dq
	g = 0
	h = df
	goto a
bP:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < di {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = di + 1
bS:
	dj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dj {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dj + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	dk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dk {
		goto am
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dl
	if dl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	ax = aV
	ah = aU
	dm = b + 64
	dn = 2
	goto bQ
bR:
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto p
bL:
	ig = m.Env.PyObject_GetAttr(m, c, dv)
	a = m.M
	l = ig
	goto bM
bN:
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ih = m.G36
	ii = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[66])))
	if dy != ih {
		goto bU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bw&1 == 0 {
		goto bV
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aq = ai
	goto ad
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	if T != 0 {
		aq = T
		goto ad
	}
	e = d
	f = dx
	g = 0
	h = bv
	goto a
bX:
	dC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dA != 0 {
		goto bY
	}
	dD = dC
bZ:
	ir = m.Env.PyLong_FromLong(m, dD+1)
	a = m.M
	T = ir
	goto i
bU:
	io = m.G35
	if dy != io {
		goto b0
	}
	kc = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ip = m.Env.PyFloat_FromDouble(m, base.F64_add(kc, float64(1)))
	a = m.M
	T = ip
	goto i
bV:
	dA = bw & 2
	dB = int32(uint32(bw) >> 3)
	if dB == 1 {
		goto bX
	}
	if dB != 2 {
		goto b1
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	kb = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	gI = ka<<30 | kb
	if dA != 0 {
		goto b2
	}
	gJ = gI
b3:
	ij = m.Env.PyLong_FromLongLong(m, gJ+1)
	a = m.M
	T = ij
	goto i
b1:
	ik = m.G36
	il = *(*int32)(unsafe.Add(a, uint32(ik)+48))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.T0[im].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	T = in
	goto i
b2:
	gJ = 0 - gI
	goto b3
b0:
	iq = m.Env.PyNumber_InPlaceAdd(m, l, ai)
	a = m.M
	T = iq
	goto i
bY:
	dD = 0 - dC
	goto bZ
bz:
	iu = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	w = iu
	goto bA
bB:
	iv = m.G31
	if w == iv {
		goto an
	}
	iw = m.G30
	if w == iw {
		goto an
	}
	ix = m.G5
	if w != ix {
		goto b4
	}
an:
	iy = m.G31
	dJ = base.B2i32(w == iy)
b5:
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto ao
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dL
	if dL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	if dJ == bx {
		goto b6
	}
	A = bx
	j = d
B:
	jH = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[59])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fx == 0 {
		goto b7
	}
	jJ = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	E = jJ
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	fy = 0
	if E != 0 {
		goto b9
	}
	a6 = j
	Z = fy
	a7 = A
	a8 = 1096
	goto u
b4:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto b5
	}
	e = d
	f = dH
	g = 0
	h = dF
	goto a
b6:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(x)+92))
	by = iz
ca:
	U = *(*int32)(unsafe.Add(a, uint32(by)))
	if U == 0 {
		goto cb
	}
	iA = m.G5
	if U != iA {
		goto cc
	}
cb:
	dM = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if dM != 0 {
		by = dM
		goto ca
	}
	bz = 0
	P = bz
	n = bz
	o = bz
cd:
	iC = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[67])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if dQ == 0 {
		goto ce
	}
	iE = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	y = iE
cf:
	if y == 0 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dR + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	i = m.Env.PyObject_VectorcallMethod(m, iH, b+64, int32(-2147483646), int32(0))
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if dS < 1073741824 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dW
	if i == dW {
		goto ap
	}
	aj = m.Env.PyMemoryView_FromObject(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	bC = 1089
	if aj == 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dX {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dX + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	iI = m.G5
	if i != iI {
		goto cj
	}
	aW = 0
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	p = m.Env.PySequence_GetSlice(m, aj, aW, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p == 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	iN = m.G31
	if p == iN {
		goto at
	}
	iO = m.G30
	if p == iO {
		goto at
	}
	iP = m.G5
	if p != iP {
		goto ck
	}
at:
	iQ = m.G31
	e0 = base.B2i32(p == iQ)
cl:
	if e0 != 0 {
		goto cm
	}
	jr = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < e1 {
		goto cn
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = e1 + 1
cn:
	aD = p
	aE = i
co:
	e8 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = P
	if a3 == 0 {
		goto E
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e9 {
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fa
	if fa != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	fb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fb {
		goto F
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fc
	if fc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	jt = m.G5
	if o == 0 {
		K = aD
		L = jt
		N = aE
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(o)))
	ju = m.G5
	if 1073741823 < fd {
		K = aD
		L = ju
		N = aE
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fe
	jv = m.G5
	if fe != 0 {
		K = aD
		L = jv
		N = aE
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	jw = m.G5
	K = aD
	L = jw
	N = aE
	goto h
cc:
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dN + 1
cp:
	bA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dO + 1
cq:
	iB = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	P = U
	n = bA
	o = iB
	goto cd
ce:
	iF = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	y = iF
	goto cf
e:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cr:
	jx = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[69])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if fj == 0 {
		goto cs
	}
	jz = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	X = jz
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	fk = 0
	bS = 1093
	if X != 0 {
		goto cu
	}
	e = t
	f = fk
	g = s
	h = bS
	goto a
au:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = ff
	t = fg
	goto e
f:
	Fn11034(m, x, n, P, o)
	a = m.M
	e = al
	f = 0
	g = am
	h = an
	goto a
ap:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if aB == aA {
		k = aA
		goto cv
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	k = iR
cv:
	iS = m.G80
	V = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = m.G79
	if k == V {
		W = aB
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(iT)))
	if k == z {
		W = aB
		goto G
	}
	iU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if -1 < iV {
		goto av
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if iW&64 == 0 {
		goto av
	}
	if V == 0 {
		goto cw
	}
	aC = 1
	if k == V {
		q = aC
		goto b
	}
	if k == z {
		q = aC
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bE != 0 {
		goto cx
	}
	bF = k
cy:
	if bF == 0 {
		goto cz
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if eb != V {
		bF = eb
		goto cy
	}
	q = aC
b:
	aX = q
H:
	aY = aB
	ek = aX
cA:
	if ek == 0 {
		goto cB
	}
	W = aY
G:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = el
	if W == el {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto I
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	eo = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = P
	if aZ == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
J:
	if n == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	et = 0
	if o != 0 {
		goto cC
	}
	s = et
	t = d
	goto e
ch:
	bB = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dU = bB
cE:
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto C
cD:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT
	goto cE
cj:
	iJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+87)))
	if iK&1 == 0 {
		goto cF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dZ = int32(uint32(dY) >> 3)
	switch dZ {
	case 0:
		aW = dZ
		goto D
	case 1:
		goto cG
	default:
	}
	iL = m.Env.PyLong_AsSsize_t(m, i)
	a = m.M
	ak = iL
q:
	if ak != -1 {
		aW = ak
		goto D
	}
cH:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM != 0 {
		al = d
		am = i
		an = bC
		goto f
	}
	aW = -1
	goto D
cF:
	az = m.Env.PyNumber_Index(m, i)
	a = m.M
	if az == 0 {
		goto cH
	}
	bD = Fn11311(m, az)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		ak = bD
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d3
	if d3 != 0 {
		ak = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ak = bD
	goto q
cG:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dY&2 != 0 {
		goto cI
	}
	d1 = d0
cJ:
	ak = d1
	goto q
cI:
	d1 = 0 - d0
	goto cJ
ck:
	ea = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ea {
		e0 = ea
		goto cl
	}
	al = p
	am = i
	an = 1090
	goto f
aw:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(eX))) = a2
	*(*int32)(unsafe.Add(a, uint32(eZ))) = a2
	*(*int32)(unsafe.Add(a, uint32(eW))) = a2
	al = d
	am = a2
	an = eY
	goto f
cK:
	eU = eu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eU
	eV = 0
	if eU != 0 {
		s = eV
		t = d
		goto e
	}
	ff = eV
	fg = d
	goto au
cB:
	if aY != 0 {
		goto cL
	}
	ev = 0
cM:
	i5 = m.G76
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.G75
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = Fn11086(m, ev, i8, i6)
	a = m.M
	if i9 == 0 {
		goto cN
	}
	ew = m.G1
	Fn11032(m, ew+71180, 1080, ew+933)
	a = m.M
	ex = b + 108
	ey = b + 100
	ez = b + 104
	Fn11033(m, x, ex, ey, ez)
	a = m.M
	ja = m.Env.PyThreadState_Get(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11078(m, ja, jb, jc, jd)
	a = m.M
	eW = ez
	eX = ey
	eY = 1084
	eZ = ex
	goto aw
av:
	i0 = m.Env.PyErr_GivenExceptionMatches(m, k, V)
	a = m.M
	if i0 == 0 {
		goto cO
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	W = i1
	goto G
cw:
	ef = 1
	if k == z {
		q = ef
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if bK == 0 {
		goto cP
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= eg {
		goto cQ
	}
	aX = 0
	goto H
cz:
	iX = m.G14
	if V == iX {
		q = aC
		goto b
	}
	bJ = k
cR:
	if bJ == 0 {
		goto cS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if ee != z {
		bJ = ee
		goto cR
	}
	q = aC
	goto b
cx:
	ec = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if !(1 <= ec) {
		aX = 0
		goto H
	}
	bG = bE + 16
	bH = ec + -1
cT:
	ed = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = base.B2i32(ed == V) | base.B2i32(ed == z)
	if bI != 0 {
		q = bI
		goto b
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto cT
	}
	q = bI
	goto b
cS:
	iY = m.G14
	aX = base.B2i32(z == iY)
	goto H
cP:
	bN = k
cU:
	if bN == 0 {
		goto cV
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if ej != z {
		bN = ej
		goto cU
	}
	q = ef
	goto b
cQ:
	bL = bK + 16
	bM = eg + -1
cW:
	eh = *(*int32)(unsafe.Add(a, uint32(bL)))
	ei = base.B2i32(eh == z)
	if eh == z {
		q = ei
		goto b
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cW
	}
	q = ei
	goto b
cV:
	iZ = m.G14
	q = base.B2i32(z == iZ)
	goto b
cO:
	i2 = m.Env.PyErr_GivenExceptionMatches(m, k, z)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aY = i3
	ek = i2
	goto cA
cC:
	eu = *(*int32)(unsafe.Add(a, uint32(o)))
	if eu <= 1073741823 {
		goto cK
	}
	s = et
	t = d
	goto e
cL:
	i4 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ev = i4
	goto cM
cN:
	je = m.G70
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = Fn11031(m, x, jf)
	a = m.M
	if jg == 0 {
		al = d
		am = 0
		an = 1080
		goto f
	}
	eA = m.G1
	Fn11032(m, eA+71180, 1080, eA+933)
	a = m.M
	Fn11033(m, x, b+104, b+100, b+108)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eB {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eB + 1
cX:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	eD = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a0 = m.Env.PyObject_VectorcallMethod(m, ji, b+64, int32(-2147483645), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto ax
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if a0 == 0 {
		goto cZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto ay
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ay:
	jj = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < eI {
		goto c0
	}
	jk = m.G5
	*(*int32)(unsafe.Add(a, uint32(jk))) = eI + 1
c0:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eL {
		goto aA
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = eM
	if eM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if eN < 1073741824 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
L:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	aD = d
	aE = eR
	goto co
cZ:
	a1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn11228(m, a1, b+84, b+80, b+76)
	a = m.M
	Fn11033(m, a1, b+96, b+92, b+88)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eS {
		goto aB
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	if eT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11034(m, a1, jl, jm, jn)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11078(m, a1, jo, jp, jq)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	eW = b + 76
	eX = b + 80
	eY = 1086
	eZ = b + 84
	goto aw
c1:
	bQ = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eP = bQ
c3:
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto L
c2:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO
	goto c3
cm:
	if n == 0 {
		goto M
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto M
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e3
	if e3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	if P == 0 {
		goto N
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e4 {
		goto N
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e5
	if e5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	if o == 0 {
		s = i
		t = p
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e6 {
		s = i
		t = p
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e7
	if e7 == 0 {
		ff = i
		fg = p
		goto au
	}
	s = i
	t = p
	goto e
cs:
	jA = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	X = jA
	goto ct
cu:
	jB = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[72])))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fm == 0 {
		goto c4
	}
	jD = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	ao = jD
c5:
	if ao != 0 {
		goto c6
	}
	e = t
	f = fk
	g = s
	h = bS
	goto a
c4:
	jE = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	ao = jE
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fp {
		goto aD
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fq
	if fq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fs {
		goto aE
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ft
	if ft != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aE:
	if aF == 0 {
		e = t
		f = fr
		g = s
		h = bS
		goto a
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		A = s
		j = t
		goto B
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fv
	if fv != 0 {
		A = s
		j = t
		goto B
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	A = s
	j = t
	goto B
b7:
	jK = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	E = jK
	goto b8
b9:
	jL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jM = m.G20
	if jL != jM {
		goto c7
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fz <= a4 {
		goto aF
	}
	if a4 <= fz>>1 {
		goto aF
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fA + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a4 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(jN+a4<<2))) = j
r:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fE {
		goto aG
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fF
	if fF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	jR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[74])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if fH == 0 {
		goto c9
	}
	jT = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	bV = jT
da:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	if bV != 0 {
		goto db
	}
	a6 = j
	Z = fy
	a7 = A
	a8 = 1097
	goto u
aH:
	e = j
	f = f2
	g = A
	h = 1096
	goto a
c7:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	bT = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, jQ, b+64, int32(-2147483646), bT)
	a = m.M
	if a5 == bT {
		f2 = bT
		goto aH
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto r
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto r
aF:
	fB = 0
	jO = m.Env.PyList_Append(m, E, j)
	a = m.M
	if fB <= jO {
		goto r
	}
	f2 = fB
	goto aH
c9:
	jU = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	bV = jU
	goto da
db:
	fI = m.Env.PyObject_Size(m, j)
	a = m.M
	if fI == -1 {
		goto aI
	}
	ap = m.Env.PyLong_FromSsize_t(m, fI)
	a = m.M
	if ap == 0 {
		goto aI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = Fn11312(m, aG, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y != 0 {
		goto dc
	}
	gh = j
	aJ = aG
	gi = ap
	gj = A
	gk = 1097
	goto aY
aI:
	e = j
	f = 0
	g = A
	h = 1097
	goto a
dc:
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	jV = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[74])))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if fO == 0 {
		goto dd
	}
	jX = m.T0[fO].(func(*base.Module, int32, int32, int32) int32)(m, c, fN, Y)
	a = m.M
	fP = jX
de:
	fQ = 0
	if fQ <= fP {
		goto df
	}
	e = j
	f = fQ
	g = A
	h = 1097
	goto a
dd:
	jY = m.Env.PyObject_SetAttr(m, c, fN, Y)
	a = m.M
	fP = jY
	goto de
df:
	fR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fR {
		goto aL
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fS
	if fS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	fT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fT {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fT + 1
dg:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, j0, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fU {
		goto aM
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fV
	if fV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if aH == 0 {
		e = j
		f = bW
		g = A
		h = 1098
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto aN
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fY = m.G5
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < fZ {
		f1 = fY
		goto dh
	}
	f0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f0))) = fZ + 1
	f1 = f0
dh:
	K = j
	L = f1
	N = A
	goto h
bw:
	j4 = m.Env.PyObject_SetAttr(m, c, f6, aq)
	a = m.M
	f8 = j4
	goto bx
by:
	ga = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ga {
		goto aO
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gb
	if gb != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gc = m.G5
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < gd {
		B = d
		C = gc
		goto d
	}
	ge = m.G5
	*(*int32)(unsafe.Add(a, uint32(ge))) = gd + 1
	B = d
	C = ge
	goto d
}
func Fn11318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, hy, b, hz, bn, bo, b9, hA, hB, V, aQ, hC, hD, hE, aR, ca int32
	var c, W, hF, hG, hH, cb, hI, cc, hJ, aS, hK, hL, hM, cd, ce, hN int32
	var v, cf, hO, hP, hQ, hR, cg, ch, ci, cj, ck, hS, hT, bp, hU, hV int32
	var hW, cl, hX, cm, hY, hZ, w, h0, h1, h2, h3, cn, co, cp, cq, cr int32
	var cs, ct, cu, K, h4, bq, X, h5, cv, br, cw, bs, cx, h6, Y, j int32
	var o, h7, cy, h8, cz, h9, ia, d, cA, cB, cC, cD, cE, ib, ic, al int32
	var cF, cG, cH, id, ie, h, cI, cJ, cK, cL, cM, cN, cO, cP, ig, ih int32
	var aT, cQ, cR, cS, cT, cU, cV, cW, am, ii, ij, aU, cX, cY, cZ, c0 int32
	var ik, c1, il, c2, im, in, x, c3, io, ip, iq, ir, c4, c5, c6, c7 int32
	var bt, c8, c9, da, db, dc, dd, L, y, aV, aA, is, f, it, Z, iu int32
	var z, iv, iw, ix, aB, bu, bv, de, df, bw, bx, dg, by, iy, bz, dh int32
	var iz, di, bA, dj, bB, bC, dk, dl, bD, dm, iA, p, aW, iB, iC, iD int32
	var iE, aX, dn, aa, do, dp, dq, iF, g, iG, ab, iH, A, iI, iJ, iK int32
	var aC, bE, bF, dr, ds, bG, bH, dt, bI, iL, bJ, du, iM, dv, bK, dw int32
	var bL, bM, dx, dy, bN, dz, iN, q, aY, iO, iP, dA, dB, dC, an, aZ int32
	var a0, iQ, iR, a1, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, iS, aD, ac, S, iT, dS, iU, iV, iW, iX, iY, bO, dT int32
	var bP, dU, iZ, dV, bQ, dW, i0, i1, bR, dX, k, dY, i2, dZ, i3, d0 int32
	var i4, i5, r, bS, d1, i6, d2, i7, d3, i8, i9, ao, ja, jb, a2, d4 int32
	var d5, d6, d7, d8, d9, bT, ea, eb, jc, ec, jd, ed, je, jf, B, ee int32
	var ef, bU, jg, jh, a3, eg, bV, eh, ei, ej, ek, el, em, en, eo, ji int32
	var ep, jj, jk, eq, er, es, et, jl, jm, a4, a5, eu, ev, ew, ex, jn int32
	var ey, jo, ez, jp, jq, ap, eA, eB, jr, js, eC, jt, eD, ju, jv, C int32
	var eE, eF, jw, jx, eG, a6, eH, bW, eI, eJ, eK, eL, eM, eN, eO, jy int32
	var eP, eQ, eR, jz, eS, a7, eT, eU, eV, eW, eX, eY, e, l, aE, a8 int32
	var eZ, bX, e0, e1, e2, e3, O, bY, jA, e4, e5, bZ, e6, aF, e7, b0 int32
	var e8, aG, aH, e9, fa, fb, fc, a9, fd, fe, ff, fg, fh, fi, aq, ba int32
	var bb, jB, jC, bc, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, ad, ae, af, ag, bd, aI, aJ, fA, fB, fC, jD int32
	var fD, jE, fE, jF, jG, n, b1, fF, jH, fG, jI, fH, jJ, jK, ah, jL int32
	var jM, be, fI, fJ, fK, fL, P, fM, fN, fO, fP, fQ, jN, fR, jO, fS int32
	var jP, jQ, ar, fT, fU, jR, jS, fV, jT, fW, jU, jV, s, fX, fY, jW int32
	var jX, jY, bf, fZ, b2, f0, f1, f2, b3, f3, f4, jZ, f5, j0, f6, j1 int32
	var j2, D, bg, j3, j4, j5, j6, f7, f8, f9, ga, j7, gb, j8, gc, j9 int32
	var ka, E, kb, kc, kd, ke, gd, ge, gf, gg, kf, gh, kg, gi, kh, ki int32
	var ai, b4, kj, kk, aj, gj, gk, kl, gl, km, gm, kn, ko, gn, gp, gq int32
	var gr, gs, kp, kq, kr, gt, aK, gu, gv, gw, gx, ks, gy, kt, gz, ku int32
	var kv, F, gA, kw, kx, ky, kz, gB, gC, gD, gE, gF, gG, kA, gH, kB int32
	var gI, kC, kD, i, bh, b5, gJ, kE, kF, T, kG, gK, kH, gL, kI, kJ int32
	var ak, gM, gN, kK, kL, aL, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, U, g6, g7, g8, t, u, as, at int32
	var G, H, I, J, g9, bi, ha, hb, hc, hd, he, hf, Q, au, av, aw int32
	var hg, hh, b6, b7, aM, hi, hj, aN, bj, hk, hl, hm, hn, bk, ho, hp int32
	var bl, hq, hr, hs, ax, ay, az, ht, hu, R, N, bm, hv, hw, hx, aO int32
	var aP int32
	var kM int64
	_, _, _, _ = hE, hM, iR, jC
	b8 = 0
	hy = m.G0
	b = hy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	hz = m.G1
	kM = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kM
	if l3 == b8 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto g
	}
	if bn == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 62092
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 125401
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, aS+124823, b)
	a = m.M
g:
	hx = m.G1
	Fn11032(m, hx+62043, 1103, hx+933)
	a = m.M
	aO = 0
	aP = b
o:
	m.G0 = aP + 96
	return aO
h:
	bm = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if bm == 0 {
		aO = R
		aP = N
		goto o
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hv {
		aO = R
		aP = N
		goto o
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hw
	if hw != 0 {
		aO = R
		aP = N
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aO = R
	aP = N
	goto o
s:
	if az == 0 {
		R = ax
		N = ay
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ht {
		R = ax
		N = ay
		goto h
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hu
	if hu != 0 {
		R = ax
		N = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	R = ax
	N = ay
	goto h
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	if bj == 0 {
		goto t
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hk {
		goto t
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hl
	if hl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	if aN == 0 {
		goto u
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hm {
		goto u
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hn
	if hn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if bk == 0 {
		goto v
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ho {
		goto v
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hp
	if hp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	bl = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if bl == 0 {
		goto w
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hq {
		goto w
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hr
	if hr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	hs = m.G1
	Fn11032(m, hs+62043, hj, hs+933)
	a = m.M
	ax = 0
	ay = aM
	az = hi
	goto s
x:
	aM = b
	hi = b6
	hj = b7
	aN = 0
	goto ab
i:
	if Q == 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto y
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	aM = b
	hi = au
	hj = av
	aN = aw
	goto ab
ac:
	hW = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[58])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if cm == 0 {
		goto a8
	}
	hY = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, c, cl)
	a = m.M
	w = hY
a9:
	if w != 0 {
		goto ba
	}
	b6 = 0
	b7 = 1105
	goto x
ad:
	cf = 1104
	if v != 0 {
		goto bb
	}
	b6 = 0
	b7 = cf
	goto x
bc:
	hN = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	v = hN
	goto ad
bd:
	if V == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
z:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[78])))
	if hG == W {
		goto ac
	}
	hH = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[59])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cc == 0 {
		goto bc
	}
	hJ = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	v = hJ
	goto ad
Z:
	if l2 != 1 {
		goto a7
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	c = aR
	goto z
aa:
	hA = m.G1
	hB = Fn11199(m, l3, l1+l2<<2, b+56, b+52, l2, bn, hA+62092)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hB < 0 {
		goto bd
	}
	if l2 != 0 {
		c = V
		goto z
	}
	if V != 0 {
		c = V
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 62092
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 125401
	hC = m.G10
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, aQ+124823, b+32)
	a = m.M
	goto g
a6:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	goto aa
bb:
	hO = m.G31
	if v == hO {
		goto ae
	}
	hP = m.G30
	if v == hP {
		goto ae
	}
	hQ = m.G5
	if v != hQ {
		goto bg
	}
ae:
	hR = m.G31
	ci = base.B2i32(v == hR)
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if ci != 0 {
		goto ac
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[79])))
	bp = 0
	hU = m.G23
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	Fn11082(m, hV, hT, bp, bp)
	a = m.M
	b6 = bp
	b7 = cf
	goto x
bg:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cg <= ch {
		ci = ch
		goto bh
	}
	Q = v
	au = 0
	av = 1104
	aw = cg
	goto i
a8:
	hZ = m.Env.PyObject_GetAttr(m, c, cl)
	a = m.M
	w = hZ
	goto a9
ba:
	h0 = m.G31
	if w == h0 {
		goto ag
	}
	h1 = m.G30
	if w == h1 {
		goto ag
	}
	h2 = m.G5
	if w != h2 {
		goto bi
	}
ag:
	h3 = m.G31
	cp = base.B2i32(w == h3)
bj:
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto ah
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if cp == 0 {
		goto bk
	}
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		R = cs
		N = b
		goto h
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	R = cu
	N = b
	goto h
bi:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cn <= co {
		cp = co
		goto bj
	}
	Q = w
	au = 0
	av = 1105
	aw = cn
	goto i
bk:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bq = h4
bl:
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	if X == 0 {
		goto bm
	}
	h5 = m.G5
	if X != h5 {
		goto bn
	}
bm:
	cv = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cv != 0 {
		bq = cv
		goto bl
	}
	br = 0
	Y = br
	j = br
	o = br
bo:
	h7 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[67])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if cz == 0 {
		goto bp
	}
	h9 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	d = h9
bq:
	cA = 1108
	if d != 0 {
		goto br
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	L = cB
	y = cA
l:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aA = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if aA == aV {
		f = aV
		goto bs
	}
	is = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f = is
bs:
	it = m.G80
	Z = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = m.G79
	if f == Z {
		aa = aA
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(iu)))
	if f == z {
		aa = aA
		goto A
	}
	iv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+84))
	if -1 < iw {
		goto ai
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ix&64 == 0 {
		goto ai
	}
	if Z == 0 {
		goto bt
	}
	aB = 1
	if f == Z {
		p = aB
		goto b
	}
	if f == z {
		p = aB
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bu != 0 {
		goto bu
	}
	bv = f
bv:
	if bv == 0 {
		goto bw
	}
	de = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	if de != Z {
		bv = de
		goto bv
	}
	p = aB
b:
	aW = p
B:
	aX = aA
	dn = aW
bx:
	if dn == 0 {
		goto by
	}
	aa = aX
A:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = do
	if aa == do {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	eS = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = Y
	if a7 == 0 {
		goto C
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		goto C
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto D
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if o != 0 {
		goto bz
	}
	U = L
j:
	g6 = m.G5
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < g7 {
		ax = g6
		ay = b
		az = U
		goto s
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = g7 + 1
	ax = g8
	ay = b
	az = U
	goto s
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
bA:
	bs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cx {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cx + 1
bB:
	h6 = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	Y = X
	j = bs
	o = h6
	goto bo
bp:
	ia = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	d = ia
	goto bq
e:
	g9 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = Y
	if bi == 0 {
		goto E
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ha {
		goto E
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hb
	if hb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	hc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hc {
		goto F
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hd
	if hd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if o == 0 {
		Q = G
		au = H
		av = I
		aw = J
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < he {
		Q = G
		au = H
		av = I
		aw = J
		goto i
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hf
	if hf != 0 {
		Q = G
		au = H
		av = I
		aw = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Q = G
	au = H
	av = I
	aw = J
	goto i
k:
	G = as
	H = h
	I = at
	J = 0
	goto e
a:
	G = 0
	H = h
	I = t
	J = u
	goto e
aj:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	U = g5
	goto j
ak:
	fB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fB {
		goto al
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	if fA != 0 {
		goto G
	}
	jD = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[80])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fE == 0 {
		goto bC
	}
	jF = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, c, fD)
	a = m.M
	n = jF
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	b1 = 1124
	if n == 0 {
		as = am
		at = b1
		goto k
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fF + 1
bE:
	jH = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[69])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fH == 0 {
		goto bF
	}
	jJ = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	ah = jJ
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto bH
	}
	G = am
	H = h
	I = b1
	J = n
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cC + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bJ:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, ic, b+56, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto am
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	if al == cH {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, ie, b+56, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto an
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto ao
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto ap
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if h == 0 {
		cS = cM
		cT = cA
		goto bL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aT = m.Env.PyObject_VectorcallMethod(m, ih, b+56, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto aq
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if aT != 0 {
		goto bN
	}
	cS = h
	cT = 1109
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	L = cS
	y = cT
	goto l
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 < 1073741824 {
		goto bO
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	L = c7
	y = 1108
	goto l
bN:
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cU {
		goto ar
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cV
	if cV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bP:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aU = m.Env.PyObject_VectorcallMethod(m, ij, b+56, int32(-2147483647), am)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto as
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if aU == 0 {
		as = am
		at = 1122
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cZ {
		goto at
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c0
	if c0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
at:
	ik = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[59])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if c2 == 0 {
		goto bQ
	}
	im = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	x = im
bR:
	c3 = 1123
	if x == 0 {
		as = am
		at = c3
		goto k
	}
	io = m.G31
	if x == io {
		goto au
	}
	ip = m.G30
	if x == ip {
		goto au
	}
	iq = m.G5
	if x != iq {
		goto bS
	}
au:
	ir = m.G31
	fA = base.B2i32(x == ir)
	goto ak
bQ:
	in = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	x = in
	goto bR
bS:
	c4 = 0
	c5 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c4 <= c5 {
		fA = c5
		goto ak
	}
	G = x
	H = h
	I = c3
	J = c4
	goto e
bO:
	bt = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	da = bt
bU:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	dc = 0
	dd = 1108
	if db != 0 {
		L = dc
		y = dd
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = dc
	y = dd
	goto l
bT:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		L = c8
		y = 1108
		goto l
	}
	da = c9
	goto bU
m:
	G = 0
	H = L
	I = aI
	J = aJ
	goto e
f:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	aI = af
	aJ = bd
	goto m
av:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	ad = fv
	ae = fx
	af = fy
	ag = fz
	goto f
d:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if e == a8 {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eZ {
		goto q
	}
	bX = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		e1 = bX
		goto bV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0
bV:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	e3 = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	O = *(*int32)(unsafe.Add(a, uint32(e3)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(e3))) = bY
	if O == bY {
		goto bW
	}
	jA = m.G5
	if O != jA {
		goto bX
	}
bW:
	if O == 0 {
		goto H
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e4 {
		goto H
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e5
	if e5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	e8 = 0
	aG = e8
	aH = e8
	e9 = bY
bY:
	Fn11033(m, aE, b+80, b+76, b+72)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	fc = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = e9
	if a9 == 0 {
		goto I
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto I
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ff {
		goto J
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fg
	if fg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aG == 0 {
		goto K
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fh {
		goto K
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fi
	if fi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb == 0 {
		goto ax
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if jB == aq {
		goto ax
	}
	jC = m.Env.PyException_SetTraceback(m, bb, aq)
	a = m.M
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = bb
	if bc == 0 {
		goto L
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fj {
		goto L
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
L:
	if ba == 0 {
		goto M
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
M:
	fn = b + 72
	fo = b + 76
	fp = b + 80
	if aq == 0 {
		ad = fn
		ae = fo
		af = l
		ag = fp
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fq {
		ad = fn
		ae = fo
		af = l
		ag = fp
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	fs = b + 72
	ft = b + 76
	fu = b + 80
	if fr != 0 {
		ad = fs
		ae = ft
		af = l
		ag = fu
		goto f
	}
	fv = fs
	fw = aq
	fx = ft
	fy = l
	fz = fu
	goto av
by:
	if aX != 0 {
		goto bZ
	}
	g = 0
b0:
	iG = m.G75
	ab = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = m.G76
	if g == ab {
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(iH)))
	if g == A {
		goto N
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+84))
	if -1 < iJ {
		goto ay
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iK&64 == 0 {
		goto ay
	}
	if ab == 0 {
		goto b1
	}
	aC = 1
	if g == ab {
		q = aC
		goto c
	}
	if g == A {
		q = aC
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bE != 0 {
		goto b2
	}
	bF = g
b3:
	if bF == 0 {
		goto b4
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if dr != ab {
		bF = dr
		goto b3
	}
	q = aC
c:
	aY = q
O:
	dA = aY
b5:
	if dA == 0 {
		goto b6
	}
N:
	dB = m.G1
	Fn11032(m, dB+62043, y, dB+933)
	a = m.M
	Fn11033(m, K, b+92, b+88, b+84)
	a = m.M
	dC = m.Env.PyThreadState_Get(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a0 == 0 {
		goto az
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if iQ == an {
		goto az
	}
	iR = m.Env.PyException_SetTraceback(m, a0, an)
	a = m.M
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = a0
	if a1 == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
P:
	if aZ == 0 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Q:
	dH = 1113
	dI = b + 84
	dJ = b + 88
	dK = b + 92
	if an == 0 {
		ad = dI
		ae = dJ
		af = dH
		ag = dK
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dL {
		ad = dI
		ae = dJ
		af = dH
		ag = dK
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dM
	dN = b + 84
	dO = b + 88
	dP = b + 92
	dQ = 1113
	if dM == 0 {
		fv = dN
		fw = an
		fx = dO
		fy = dQ
		fz = dP
		goto av
	}
	ad = dN
	ae = dO
	af = dQ
	ag = dP
	goto f
ai:
	iB = m.Env.PyErr_GivenExceptionMatches(m, f, Z)
	a = m.M
	if iB == 0 {
		goto b7
	}
	iC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aa = iC
	goto A
bt:
	di = 1
	if f == z {
		p = di
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bA == 0 {
		goto b8
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if 1 <= dj {
		goto b9
	}
	aW = 0
	goto B
bw:
	iy = m.G14
	if Z == iy {
		p = aB
		goto b
	}
	bz = f
ca:
	if bz == 0 {
		goto cb
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dh != z {
		bz = dh
		goto ca
	}
	p = aB
	goto b
bu:
	df = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if !(1 <= df) {
		aW = 0
		goto B
	}
	bw = bu + 16
	bx = df + -1
cc:
	dg = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = base.B2i32(dg == Z) | base.B2i32(dg == z)
	if by != 0 {
		p = by
		goto b
	}
	if bx != 0 {
		bw = bw + 4
		bx = bx + -1
		goto cc
	}
	p = by
	goto b
cb:
	iz = m.G14
	aW = base.B2i32(z == iz)
	goto B
b8:
	bD = f
cd:
	if bD == 0 {
		goto ce
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dm != z {
		bD = dm
		goto cd
	}
	p = di
	goto b
b9:
	bB = bA + 16
	bC = dj + -1
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(bB)))
	dl = base.B2i32(dk == z)
	if dk == z {
		p = dl
		goto b
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto cf
	}
	p = dl
	goto b
ce:
	iA = m.G14
	p = base.B2i32(z == iA)
	goto b
b7:
	iD = m.Env.PyErr_GivenExceptionMatches(m, f, z)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aX = iE
	dn = iD
	goto bx
bZ:
	iF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	g = iF
	goto b0
b6:
	dR = *(*int32)(unsafe.Add(a, uint32(K)+88))
	iS = m.G70
	aD = 0
	if dR == aD {
		aI = y
		aJ = aD
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	S = *(*int32)(unsafe.Add(a, uint32(iS)))
	if ac == S {
		goto R
	}
	iT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(iT)+84))
	if dS&67108864 == 0 {
		goto cg
	}
	iU = Fn11051(m, ac, S)
	a = m.M
	bR = iU
aA:
	if bR == 0 {
		aI = y
		aJ = aD
		goto m
	}
R:
	dX = m.G1
	Fn11032(m, dX+62043, y, dX+933)
	a = m.M
	Fn11033(m, K, b+84, b+88, b+92)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dY + 1
ch:
	i2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[80])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if d0 == 0 {
		goto ci
	}
	i4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	r = i4
cj:
	bS = 1115
	if r != 0 {
		goto ck
	}
	e = 0
	l = bS
	goto d
ay:
	iO = m.Env.PyErr_GivenExceptionMatches(m, g, ab)
	a = m.M
	if iO != 0 {
		goto N
	}
	iP = m.Env.PyErr_GivenExceptionMatches(m, g, A)
	a = m.M
	dA = iP
	goto b5
b1:
	dv = 1
	if g == A {
		q = dv
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bK == 0 {
		goto cl
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= dw {
		goto cm
	}
	aY = 0
	goto O
b4:
	iL = m.G14
	if ab == iL {
		q = aC
		goto c
	}
	bJ = g
cn:
	if bJ == 0 {
		goto co
	}
	du = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if du != A {
		bJ = du
		goto cn
	}
	q = aC
	goto c
b2:
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if !(1 <= ds) {
		aY = 0
		goto O
	}
	bG = bE + 16
	bH = ds + -1
cp:
	dt = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = base.B2i32(dt == ab) | base.B2i32(dt == A)
	if bI != 0 {
		q = bI
		goto c
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto cp
	}
	q = bI
	goto c
co:
	iM = m.G14
	aY = base.B2i32(A == iM)
	goto O
cl:
	bN = g
cq:
	if bN == 0 {
		goto cr
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if dz != A {
		bN = dz
		goto cq
	}
	q = dv
	goto c
cm:
	bL = bK + 16
	bM = dw + -1
cs:
	dx = *(*int32)(unsafe.Add(a, uint32(bL)))
	dy = base.B2i32(dx == A)
	if dx == A {
		q = dy
		goto c
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cs
	}
	q = dy
	goto c
cr:
	iN = m.G14
	q = base.B2i32(A == iN)
	goto c
cg:
	iV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+84))
	if -1 < iW {
		goto r
	}
	if -1 < dS {
		goto r
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if iX&1073741824 == 0 {
		goto r
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if iY&64 == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if bO == 0 {
		goto ct
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if dT < 1 {
		aI = y
		aJ = aD
		goto m
	}
	bP = bO + 16
	dU = dT
cu:
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iZ == S {
		goto R
	}
	dV = dU + -1
	if dV == 0 {
		aI = y
		aJ = aD
		goto m
	}
	bP = bP + 4
	dU = dV
	goto cu
r:
	i1 = m.Env.PyErr_GivenExceptionMatches(m, ac, S)
	a = m.M
	bR = i1
	goto aA
ct:
	bQ = ac
cv:
	if bQ == 0 {
		goto cw
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if dW != S {
		bQ = dW
		goto cv
	}
	goto R
cw:
	i0 = m.G14
	bR = base.B2i32(S == i0)
	goto aA
ci:
	i5 = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	r = i5
	goto cj
ck:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d1 + 1
cx:
	i6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[69])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if d3 == 0 {
		goto cy
	}
	i8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, d2)
	a = m.M
	ao = i8
cz:
	if ao == 0 {
		e = r
		l = bS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	a2 = m.Env.PyObject_VectorcallMethod(m, jb, b+56, int32(-2147483646), int32(0))
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d4 {
		goto aB
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d5
	if d5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		goto aC
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d7
	if d7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto aD
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d9
	if d9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	bT = 0
	if a2 == bT {
		e = bT
		l = bS
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ea {
		goto aE
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eb
	if eb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aE:
	jc = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[59])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ed == 0 {
		goto cA
	}
	je = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	B = je
cB:
	ee = 1116
	if B == 0 {
		e = bT
		l = ee
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ef + 1
cC:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	a3 = m.Env.PyObject_VectorcallMethod(m, jh, b+56, int32(-2147483647), bU)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		goto S
	}
	bV = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		ei = bV
		goto cD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto S
	}
	ei = eh
cD:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	if a3 == 0 {
		e = bU
		l = ee
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aF:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[87])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[74])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ji)+76))
	if ep == 0 {
		goto cE
	}
	jj = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, c, eo, en)
	a = m.M
	eq = jj
cF:
	er = 0
	if er <= eq {
		goto cG
	}
	e = er
	l = 1117
	goto d
cy:
	i9 = m.Env.PyObject_GetAttr(m, c, d2)
	a = m.M
	ao = i9
	goto cz
cA:
	jf = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	B = jf
	goto cB
cE:
	jk = m.Env.PyObject_SetAttr(m, c, eo, en)
	a = m.M
	eq = jk
	goto cF
cG:
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = es + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	et = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a4 = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, jm, b+56, int32(-2147483645), a4)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if a5 == 0 {
		e = a4
		l = 1118
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ew {
		goto aH
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ex
	if ex != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aH:
	jn = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[56])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if ez == 0 {
		goto cI
	}
	jp = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	ap = jp
cJ:
	if ap != 0 {
		goto cK
	}
	e = a4
	l = 1119
	goto d
cI:
	jq = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	ap = jq
	goto cJ
cK:
	eA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aI:
	jr = m.G5
	if ap == jr {
		goto T
	}
	js = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[56])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eD == 0 {
		goto cL
	}
	ju = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	C = ju
cM:
	eE = 1120
	if C == 0 {
		e = a4
		l = eE
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eF + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	eG = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, jx, b+56, int32(-2147483646), eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eH {
		goto U
	}
	bW = eH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		eJ = bW
		goto cO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eI {
		goto U
	}
	eJ = eI
cO:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if a6 == 0 {
		e = eG
		l = eE
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eL {
		goto T
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM
	if eM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11010(m, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	jz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11010(m, jz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eR
	goto p
cL:
	jv = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	C = jv
	goto cM
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(eX <= 1073741823) {
		U = L
		goto j
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eY
	if eY != 0 {
		U = L
		goto j
	}
	g5 = L
	goto aj
bX:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e6 + 1
cP:
	aF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aF != 0 {
		goto cQ
	}
	b0 = 0
aL:
	aG = b0
	aH = bZ
	e9 = O
	goto bY
cQ:
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		b0 = aF
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e7 + 1
	b0 = aF
	goto aL
G:
	if j == 0 {
		goto V
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto V
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if Y == 0 {
		goto W
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g1 {
		goto W
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g2
	if g2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if o == 0 {
		U = h
		goto j
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		U = h
		goto j
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		U = h
		goto j
	}
	g5 = h
	goto aj
bC:
	jG = m.Env.PyObject_GetAttr(m, c, fD)
	a = m.M
	n = jG
	goto bD
bF:
	jK = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	ah = jK
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	be = m.Env.PyObject_VectorcallMethod(m, jM, b+56, int32(-2147483646), int32(0))
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fI {
		goto aM
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fJ
	if fJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	fK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto aO
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fO
	if be == fO {
		t = b1
		u = P
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aP:
	jN = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[56])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fS == 0 {
		goto cR
	}
	jP = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	ar = jP
cS:
	if ar != 0 {
		goto cT
	}
	t = 1125
	u = P
	goto a
cR:
	jQ = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	ar = jQ
	goto cS
cT:
	fT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fT {
		goto aQ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fU
	if fU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	jR = m.G5
	if ar == jR {
		goto X
	}
	jS = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[56])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fW == 0 {
		goto cU
	}
	jU = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	s = jU
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	fX = 1126
	if s == 0 {
		t = fX
		u = P
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fY + 1
cW:
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jW
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	bf = m.Env.PyObject_VectorcallMethod(m, jY, b+56, int32(-2147483646), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if fZ < 1073741824 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
Y:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	if bf == b3 {
		as = b3
		at = fX
		goto k
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f3 {
		goto X
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f4
	if f4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
X:
	jZ = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[90])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if f6 == 0 {
		goto cY
	}
	j1 = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	D = j1
cZ:
	bg = 1128
	if D == 0 {
		t = bg
		u = P
		goto a
	}
	j3 = m.G31
	if D == j3 {
		goto aR
	}
	j4 = m.G30
	if D == j4 {
		goto aR
	}
	j5 = m.G5
	if D != j5 {
		goto c0
	}
aR:
	j6 = m.G31
	f8 = base.B2i32(D == j6)
c1:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f9 {
		goto aS
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ga
	if ga != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aS:
	if f8 == 0 {
		goto aT
	}
	j7 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[58])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gc == 0 {
		goto c2
	}
	j9 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, c, gb)
	a = m.M
	E = j9
c3:
	if E == 0 {
		t = bg
		u = P
		goto a
	}
	kb = m.G31
	if E == kb {
		goto aU
	}
	kc = m.G30
	if E == kc {
		goto aU
	}
	kd = m.G5
	if E != kd {
		goto c4
	}
aU:
	ke = m.G31
	ge = base.B2i32(E == ke)
c5:
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto aV
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	if ge != 0 {
		goto aT
	}
	kf = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[58])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if gi == 0 {
		goto c6
	}
	kh = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	ai = kh
c7:
	b4 = 1129
	if ai == 0 {
		t = b4
		u = P
		goto a
	}
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[66])))
	aj = Fn11215(m, ai, kk, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if aj != 0 {
		goto c8
	}
	G = ai
	H = h
	I = b4
	J = P
	goto e
cU:
	jV = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	s = jV
	goto cV
cX:
	b2 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 == 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f1 = b2
da:
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto Y
c9:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f0 {
		goto Y
	}
	f1 = f0
	goto da
cY:
	j2 = m.Env.PyObject_GetAttr(m, c, f5)
	a = m.M
	D = j2
	goto cZ
c0:
	f7 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f7 < 0 {
		as = D
		at = bg
		goto k
	}
	f8 = f7
	goto c1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto G
aW:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	goto n
aT:
	ks = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[52])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gz == 0 {
		goto db
	}
	ku = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	F = ku
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	gA = 1131
	if F == 0 {
		t = gA
		u = P
		goto a
	}
	kw = m.G31
	if F == kw {
		goto aX
	}
	kx = m.G30
	if F == kx {
		goto aX
	}
	ky = m.G5
	if F != ky {
		goto dd
	}
aX:
	kz = m.G31
	gD = base.B2i32(F == kz)
de:
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto aY
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aY:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gG
	if gD == gG {
		goto G
	}
	kA = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[67])))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if gI == 0 {
		goto df
	}
	kC = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	i = kC
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bh = 1132
	b5 = 0
	if i == b5 {
		t = bh
		u = b5
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gJ + 1
dh:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[91])))
	T = Fn11036(m, kF)
	a = m.M
	if T != 0 {
		goto di
	}
	G = i
	H = h
	I = bh
	J = b5
	goto e
c2:
	ka = m.Env.PyObject_GetAttr(m, c, gb)
	a = m.M
	E = ka
	goto c3
c4:
	gd = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gd < 0 {
		as = E
		at = bg
		goto k
	}
	ge = gd
	goto c5
c6:
	ki = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	ai = ki
	goto c7
c8:
	gj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gj {
		goto aZ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gk
	if gk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aZ:
	kl = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[58])))
	km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(km)+76))
	if gm == 0 {
		goto dj
	}
	kn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, c, gl, aj)
	a = m.M
	gn = kn
dk:
	gp = 0
	if gn < gp {
		t = b4
		u = gp
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a0:
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
dl:
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kp
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	gt = 0
	aK = m.Env.PyObject_VectorcallMethod(m, kr, b+56, int32(-2147483646), gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto a1
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if aK != 0 {
		goto dm
	}
	t = 1130
	u = gt
	goto a
dj:
	ko = m.Env.PyObject_SetAttr(m, c, gl, aj)
	a = m.M
	gn = ko
	goto dk
dm:
	gw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gw {
		goto n
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gx
	if gx == 0 {
		gY = aK
		goto aW
	}
	goto n
db:
	kv = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	F = kv
	goto dc
dd:
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gC < gB {
		t = gA
		u = gB
		goto a
	}
	gD = gC
	goto de
df:
	kD = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	i = kD
	goto dg
di:
	kG = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[93])))
	kH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if gL == 0 {
		goto dn
	}
	kI = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, T, gK)
	a = m.M
	ak = kI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	if ak != 0 {
		goto dp
	}
	G = i
	H = h
	I = bh
	J = T
	goto e
dn:
	kJ = m.Env.PyObject_GetAttr(m, T, gK)
	a = m.M
	ak = kJ
	goto do
dp:
	gM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gM {
		goto a2
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gN
	if gN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aL = m.Env.PyObject_VectorcallMethod(m, kL, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	gO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gO {
		goto a3
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gP
	if gP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gQ {
		goto a4
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gR
	if gR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gV
	if aL == gV {
		t = bh
		u = gS
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gW {
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gX
	if gX != 0 {
		goto n
	}
	gY = aL
	goto aW
}
func Fn12209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ho, b, cS, hp, cT, bY, bZ, cU, b0, cV, b1, hq, hr, cW, a5, cX int32
	var b2, hs, a6, ht, hu, hv, a7, cY, cZ, a8, c0, b3, b4, c1, a9, c2 int32
	var R, k, c, c3, F, c4, hw, hx, hy, al, hz, c5, c6, c7, hA, hB int32
	var hC, ba, c8, c9, da, db, hD, hE, am, b5, dc, dd, de, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, df, dg, hN, an, b6, bb, dh, di, hO, dj, hP int32
	var b7, hQ, av, dk, dl, hR, hS, hT, dm, G, hU, dn, hV, do, hW, hX int32
	var H, aw, dp, dq, hY, hZ, b8, b9, dr, ds, dt, du, ao, ax, dv, dw int32
	var dx, bc, dy, dz, dA, dB, dC, dD, L, dE, h0, h1, h2, h3, dF, bd int32
	var h4, h5, z, dG, dH, h6, h7, h8, h9, dI, dJ, dK, dL, dM, dN, ca int32
	var ia, ib, A, dO, dP, ic, id, ie, ig, dQ, dR, ap, dS, ih, ii, ij int32
	var ik, il, im, in, dT, dU, dV, dW, dX, cb, io, ip, B, dY, dZ, iq int32
	var ir, is, it, d0, d1, d2, d3, d4, be, N, iu, iv, C, d5, d6, d7 int32
	var iw, cc, ix, ay, d8, d9, iy, iz, iA, ea, q, iB, iC, iD, cd, ce int32
	var eb, ec, ed, ee, aq, az, ef, eg, iE, eh, bf, ei, ej, ek, el, cf int32
	var em, en, S, eo, iF, iG, iH, ep, iI, iJ, eq, bg, er, es, et, eu int32
	var ev, ew, ex, ey, bh, iK, iL, T, ez, eA, eB, iM, iN, I, iO, eC int32
	var iP, iQ, iR, cg, iS, iT, ch, ci, eD, eE, eF, eG, cj, eH, eI, aA int32
	var iU, bi, eJ, eK, ck, eL, eM, U, eN, iV, iW, iX, eO, iY, iZ, eP int32
	var bj, eQ, eR, eS, eT, eU, eV, eW, eX, f, O, eY, i0, i1, i2, i3 int32
	var P, i4, eZ, i5, i6, i7, bk, cl, e0, e1, cm, e2, e3, e4, i8, i9 int32
	var ja, cn, e5, e6, aB, e7, co, cp, cq, jb, jc, cr, e8, jd, je, cs int32
	var jf, jg, ct, e9, fa, bl, e, fb, l, fc, jh, ji, jj, jk, jl, jm int32
	var jn, cu, fd, fe, jo, cv, bm, n, cw, ff, jp, d, fg, fh, fi, fj int32
	var fk, jq, jr, D, fl, fm, fn, aC, js, jt, ju, jv, fo, fp, fq, fr int32
	var fs, ft, jw, cx, jx, aD, fu, fv, jy, jz, jA, fw, J, jB, fx, jC int32
	var fy, jD, jE, E, fz, fA, fB, jF, fC, jG, fD, jH, jI, ar, fE, fF int32
	var jJ, jK, cy, fG, jL, jM, jN, fH, jO, fI, jP, jQ, cz, fJ, fK, jR int32
	var jS, cA, fL, fM, fN, fO, jT, fP, fQ, jU, jV, bn, fR, fS, jW, jX int32
	var fT, fU, fV, as, jY, jZ, cB, cC, fW, fX, fY, fZ, at, f0, aE, f1 int32
	var f2, aF, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, o, ge, bo int32
	var gf, j0, j1, gg, j2, j3, cD, g, p, gh, bp, gi, j4, j5, j6, j7 int32
	var gj, j8, gk, j9, ka, r, kb, kc, kd, ke, gl, gm, gn, gp, gq, gr int32
	var gs, kf, kg, au, gt, gu, V, gv, kh, ki, kj, gw, kk, kl, bq, gx int32
	var gy, gz, gA, W, gB, km, kn, ko, gC, kp, kq, br, gD, gE, gF, gG int32
	var bs, bt, bu, gH, gI, aG, aH, aI, aJ, gJ, gK, gL, gM, bv, bw, gN int32
	var gO, cE, gP, gQ, gR, gS, cF, kr, ks, bx, gT, gU, gV, gW, gX, gY int32
	var gZ, cG, cH, cI, by, X, Y, Z, aa, ab, ac, ad, ae, cJ, cK, bz int32
	var cL, cM, cN, cO, cP, cQ, g0, g1, bA, bB, bC, bD, bE, bF, bG, bH int32
	var g2, g3, aK, aL, aM, aN, aO, aP, aQ, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, g4, g5, bQ, bR, bS, bT, bU, bV, af, g6, g7, cR, g8, h, i int32
	var j, s, t, u, v, w, x, g9, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, ha, hb, ag, ah, ai, aj, ak, hc, hd, he, hf, Q int32
	var K, y, hg, hh, bW, hi, hj, bX, hk, hl, a3, a4 int32
	var kt, ku, kv, hm, hn int64
	var kw float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hy, hz, hC, h2, ij, iH, iR, iX, i2, ja, jj, j6, kj, ko
	ho = m.G0
	b = ho - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	cS = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hp
	kt = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kt
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY < 0 {
		goto r
	}
	if bY == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 61098
	hz = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	c5 = al + 6360
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	if l2 < 1 {
		goto a7
	}
	c6 = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	if l2 < 1 {
		goto a9
	}
	c7 = al + 30796
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, al+124823, b)
	a = m.M
g:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ba == 0 {
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	da = m.G1
	Fn11952(m, da+61077, 838, da+1743)
	a = m.M
	a3 = 0
	a4 = b
h:
	m.G0 = a4 + 272
	return a3
e:
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto N
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	bW = *(*int32)(unsafe.Add(a, uint32(y)+248))
	if bW == 0 {
		goto t
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hi {
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hj
	if hj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
t:
	bX = *(*int32)(unsafe.Add(a, uint32(y)+252))
	if bX == 0 {
		a3 = K
		a4 = y
		goto h
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hk {
		a3 = K
		a4 = y
		goto h
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hl
	if hl != 0 {
		a3 = K
		a4 = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	a3 = K
	a4 = y
	goto h
i:
	if ak == 0 {
		goto u
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if aj == 0 {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	he = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < he {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hf
	if hf != 0 {
		Q = ag
		K = ah
		y = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = ag
	K = ah
	y = ai
	goto e
v:
	ha = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ha {
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		goto i
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hb
	if hb != 0 {
		ag = aX
		ah = aY
		ai = aZ
		aj = a0
		ak = a1
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ag = aX
	ah = aY
	ai = aZ
	aj = a0
	ak = a1
	goto i
j:
	if aW == 0 {
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		goto i
	}
	aX = aR
	aY = aS
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	goto v
b:
	g9 = m.G1
	Fn11952(m, g9+61077, x, g9+1743)
	a = m.M
	aR = s
	aS = 0
	aT = t
	aU = u
	aV = v
	aW = w
	goto j
a:
	s = c
	t = b
	u = 0
	v = h
	w = i
	x = j
	goto b
w:
	g8 = 0
	h = g8
	i = g8
	j = cR
	goto a
x:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b6
	if bb == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	hO = m.G5
	if R == hO {
		goto k
	}
	dj = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[97])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[98])))
	hQ = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hP, b7, hQ)
	a = m.M
	if av == 0 {
		goto bb
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		G = av
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
	G = av
O:
	hU = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[99])))
	hV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	do = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if do == 0 {
		goto bc
	}
	hW = m.T0[do].(func(*base.Module, int32, int32) int32)(m, G, dn)
	a = m.M
	H = hW
bd:
	if H != 0 {
		goto be
	}
	aw = 0
	bA = G
	bB = c
	bC = aw
	bD = aw
	bE = 843
	bF = aw
	bG = aw
	bH = aw
bf:
	g2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g2 {
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		aQ = bH
		goto z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g3
	if g3 != 0 {
		aK = bB
		aL = bC
		aM = bD
		aN = bE
		aO = bF
		aP = bG
		aQ = bH
		goto z
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aK = bB
	aL = bC
	aM = bD
	aN = bE
	aO = bF
	aP = bG
	aQ = bH
z:
	if aP == 0 {
		bQ = aK
		bR = b
		bS = aL
		bT = aM
		bU = aN
		bV = aO
		af = aQ
		goto A
	}
	bI = aK
	bJ = b
	bK = aL
	bL = aM
	bM = aN
	bN = aO
	bO = aP
	bP = aQ
bg:
	g4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g4 {
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = bN
		af = bP
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g5
	if g5 != 0 {
		bQ = bI
		bR = bJ
		bS = bK
		bT = bL
		bU = bM
		bV = bN
		af = bP
		goto A
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	bQ = bI
	bR = bJ
	bS = bK
	bT = bL
	bU = bM
	bV = bN
	af = bP
A:
	if af == 0 {
		goto B
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto B
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g7
	if g7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	s = bQ
	t = bR
	u = bV
	v = bT
	w = bS
	x = bU
	goto b
P:
	cR = 840
	goto w
bh:
	db = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hD = m.G36
	hE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[100])))
	if db != hD {
		goto bi
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if b5&1 == 0 {
		goto bj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		b6 = am
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dc + 1
	b6 = am
	goto x
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bk:
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F != 0 {
		goto bh
	}
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4 + 91456
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, c4+77819, b+32)
	a = m.M
	goto P
K:
	switch l2 + -1 {
	case 0:
		b3 = 0
		goto Q
	case 1:
		goto bl
	default:
		goto a4
	}
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if a7 == 0 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cY {
		goto g
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cZ
	if cZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
L:
	b1 = 0
	hq = m.G1
	hr = Fn12121(m, l3, l1+l2<<2, b+256, b1, b+248, l2, bY, hq+61098, b1)
	a = m.M
	if hr < b1 {
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cW != 0 {
		b2 = cW
		goto bm
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cX + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a5
	b2 = a5
bm:
	if l2 != 0 {
		R = b2
		goto l
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hs != 0 {
		R = b2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+240))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a6 + 61098
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6 + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a6 + 125401
	ht = m.G10
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_Format(m, hu, a6+124823, b+224)
	a = m.M
	goto r
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cV + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b0
	goto L
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cU + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bZ
	goto M
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < c1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = c1 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b4
	if b3 != 0 {
		R = b3
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	R = a9
	goto l
bl:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c0 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
	b3 = a8
	goto Q
a5:
	c5 = al + 7330
	goto a6
a7:
	c6 = 1
	goto a8
a9:
	c7 = al + 125401
	goto ba
f:
	if an != 0 {
		b6 = an
		goto x
	}
	goto P
bt:
	df = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dd != 0 {
		goto bu
	}
	dg = df
bv:
	hN = m.Env.PyLong_FromLong(m, dg+1)
	a = m.M
	an = hN
	goto f
bi:
	hK = m.G35
	if db != hK {
		goto bw
	}
	kw = *(*float64)(unsafe.Add(a, uint32(F)+8))
	hL = m.Env.PyFloat_FromDouble(m, base.F64_add(kw, float64(1)))
	a = m.M
	an = hL
	goto f
bj:
	dd = b5 & 2
	de = int32(uint32(b5) >> 3)
	if de == 1 {
		goto bt
	}
	if de != 2 {
		goto bx
	}
	ku = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	kv = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	hm = ku<<30 | kv
	if dd != 0 {
		goto by
	}
	hn = hm
bz:
	hF = m.Env.PyLong_FromLongLong(m, hn+1)
	a = m.M
	an = hF
	goto f
bx:
	hG = m.G36
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+48))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, F, am)
	a = m.M
	an = hJ
	goto f
by:
	hn = 0 - hm
	goto bz
bw:
	hM = m.Env.PyNumber_InPlaceAdd(m, F, am)
	a = m.M
	an = hM
	goto f
bu:
	dg = 0 - df
	goto bv
C:
	cR = 843
	goto w
k:
	L = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if L != 0 {
		goto bA
	}
	dE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE + 36882
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, dE+77819, b+48)
	a = m.M
	cR = 845
	goto w
bb:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bB
	}
	hR = m.G11
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dl, hS)
	a = m.M
	if hT == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	dm = Fn11955(m, b7)
	a = m.M
	if dm == 0 {
		goto C
	}
	G = dm
	goto O
bc:
	hX = m.Env.PyObject_GetAttr(m, G, dn)
	a = m.M
	H = hX
	goto bd
be:
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	hY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hZ = m.G43
	if hY == hZ {
		goto bC
	}
	ao = 0
	ax = H
	dv = b + 260
	dw = -2147483646
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ao
	dx = 0
	bc = Fn11940(m, ax, dv, dw, dx)
	a = m.M
	if ao == dx {
		goto D
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dy {
		goto D
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dz
	if dz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	dA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dA {
		goto S
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dB
	if dB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if bc == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dC {
		goto k
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dD
	if dD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto k
bC:
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dr + 1
bE:
	ds = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ds {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ds + 1
bF:
	dt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dt {
		goto T
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = du
	if du != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	ao = b9
	ax = b8
	dv = b + 256
	dw = 3
	goto bD
bA:
	h3 = m.G5
	if L == h3 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dF + 1
bG:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	z = m.Env.PyObject_VectorcallMethod(m, h5, b+256, int32(-2147483647), bd)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if z != 0 {
		goto bH
	}
	h = 0
	i = bd
	j = 845
	goto a
W:
	g0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g0 {
		goto X
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g1
	if g1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	if cJ == 0 {
		aK = cK
		aL = cL
		aM = cM
		aN = cN
		aO = cO
		aP = cP
		aQ = cQ
		goto z
	}
	bA = cJ
	bB = cK
	bC = cL
	bD = cM
	bE = cN
	bF = cO
	bG = cP
	bH = cQ
	goto bf
c:
	cJ = X
	cK = Y
	bz = Z
	cL = aa
	cM = ab
	cN = ac
	cO = ad
	cP = ae
	cQ = 0
	goto W
E:
	by = 0
	X = by
	Y = c
	Z = cG
	aa = cH
	ab = by
	ac = cI
	ad = by
	ae = by
	goto c
Y:
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		goto Z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	if gP != 0 {
		goto m
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gS + 1
bI:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	bx = m.Env.PyObject_VectorcallMethod(m, ks, b+256, int32(-2147483647), cF)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto aa
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gU
	if gU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if bx != 0 {
		goto bJ
	}
	h = 0
	i = cF
	j = 848
	goto a
bK:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ap != 0 {
		goto bL
	}
	dS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS + 24523
	ih = m.G15
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, dS+77819, b+64)
	a = m.M
	dV = bd
bM:
	h = 0
	i = dV
	j = 851
	goto a
U:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bN:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ca
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	A = m.Env.PyObject_VectorcallMethod(m, ib, b+256, int32(-2147483647), ca)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto ab
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	if A != 0 {
		goto bO
	}
	h = 0
	i = ca
	j = 846
	goto a
bH:
	h6 = m.G31
	if z == h6 {
		goto ac
	}
	h7 = m.G30
	if z == h7 {
		goto ac
	}
	h8 = m.G5
	if z != h8 {
		goto bP
	}
ac:
	h9 = m.G31
	dK = base.B2i32(z == h9)
bQ:
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto ad
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	if dK == 0 {
		goto bK
	}
	goto U
bP:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bQ
	}
	cG = z
	cH = dI
	cI = 845
	goto E
bO:
	ic = m.G31
	if A == ic {
		goto ae
	}
	id = m.G30
	if A == id {
		goto ae
	}
	ie = m.G5
	if A != ie {
		goto bR
	}
ae:
	ig = m.G31
	gP = base.B2i32(A == ig)
	goto Y
bR:
	dQ = 0
	dR = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dQ <= dR {
		gP = dR
		goto Y
	}
	cG = A
	cH = dQ
	cI = 846
	goto E
af:
	if dW != 0 {
		f = 0
		goto ag
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bS:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ip, b+256, int32(-2147483647), cb)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ah
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if B != 0 {
		goto bT
	}
	h = 0
	i = cb
	j = 852
	goto a
bL:
	ik = m.G31
	if ap == ik {
		goto ai
	}
	il = m.G30
	if ap == il {
		goto ai
	}
	im = m.G5
	if ap != im {
		goto bU
	}
ai:
	in = m.G31
	dW = base.B2i32(ap == in)
	goto af
bU:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if dT <= dU {
		dW = dU
		goto af
	}
	dV = dT
	goto bM
F:
	h = cE
	i = C
	j = 858
	goto a
aj:
	h = gO
	i = T
	j = 864
	goto a
ak:
	aR = c
	aS = gN
	aT = b
	aU = 0
	aV = 0
	aW = T
	goto j
n:
	X = 0
	Y = d
	Z = l
	aa = f
	ab = e
	ac = bv
	ad = bw
	ae = aC
	goto c
al:
	bv = 881
	bw = n
	goto n
am:
	cJ = 0
	cK = d
	bz = l
	cL = f
	cM = e
	cN = gM
	cO = n
	cP = aC
	cQ = E
	goto W
o:
	gJ = m.G5
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gK <= 1073741823 {
		goto bV
	}
	aR = aH
	aS = gJ
	aT = b
	aU = aI
	aV = aJ
	aW = aG
	goto j
an:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	aG = gH
	aH = g
	aI = p
	aJ = e
	goto o
p:
	aG = f
	aH = bs
	aI = bt
	aJ = bu
	goto o
bW:
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l != 0 {
		goto bX
	}
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc + 52341
	jh = m.G15
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, fc+77819, b+96)
	a = m.M
	s = c
	t = b
	u = bl
	v = e
	w = f
	x = 873
	goto b
ao:
	fb = 0
	bs = c
	bt = fb
	bu = fb
	goto p
q:
	bl = 0
	e = m.Env.PyList_New(m, bl)
	a = m.M
	if e != 0 {
		goto bW
	}
	s = c
	t = b
	u = bl
	v = 0
	w = f
	x = 871
	goto b
ap:
	if fa == 0 {
		goto ao
	}
	goto q
aq:
	e9 = 0
	if e9 <= ct {
		fa = ct
		goto ap
	}
	h = e9
	i = f
	j = 868
	goto a
ar:
	jf = m.Env.PyObject_RichCompare(m, P, O, int32(2))
	a = m.M
	jg = Fn12140(m, jf)
	a = m.M
	ct = jg
	goto aq
as:
	if aB == 0 {
		goto q
	}
	if aB == 1 {
		goto bY
	}
	e7 = aB<<2 + 8
	co = O + e7
	cp = aB
	cq = P + e7
bZ:
	jb = *(*int32)(unsafe.Add(a, uint32(cq)))
	jc = *(*int32)(unsafe.Add(a, uint32(co)))
	cr = jb - jc
	if uint32(cp) < 2 {
		cs = cr
		goto at
	}
	e8 = -4
	if cr == 0 {
		co = co + e8
		cp = cp + -1
		cq = cq + e8
		goto bZ
	}
	cs = cr
at:
	fa = base.B2i32(cs == 0)
	goto ap
b0:
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e4 + 52341
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, e4+77819, b+192)
	a = m.M
	cn = 858
	e5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e5 {
		h = N
		i = C
		j = cn
		goto a
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e6
	if e6 != 0 {
		h = N
		i = C
		j = cn
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = N
	i = C
	j = cn
	goto a
ag:
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if O != 0 {
		goto b1
	}
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eY + 20792
	i0 = m.G15
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_Format(m, i1, eY+77819, b+80)
	a = m.M
	h = 0
	i = f
	j = 868
	goto a
bT:
	iq = m.G31
	if B == iq {
		goto au
	}
	ir = m.G30
	if B == ir {
		goto au
	}
	is = m.G5
	if B != is {
		goto b2
	}
au:
	it = m.G31
	d2 = base.B2i32(B == it)
b3:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto av
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if d2 == 0 {
		goto b4
	}
	if 1073741823 < be {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
b5:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = N
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	C = m.Env.PyObject_VectorcallMethod(m, iv, b+256, int32(-2147483647), N)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto aw
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if C != 0 {
		goto b6
	}
	h = N
	i = 0
	j = 856
	goto a
b2:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if d0 <= d1 {
		d2 = d1
		goto b3
	}
	cG = B
	cH = d0
	cI = 852
	goto E
b4:
	if 1073741823 < be {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
b7:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bh
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c
	T = m.Env.PyObject_VectorcallMethod(m, iL, b+256, int32(-2147483647), bh)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto ax
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if T != 0 {
		goto b8
	}
	h = bh
	i = 0
	j = 862
	goto a
b6:
	d7 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[97])))
	cc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[105])))
	ix = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iw, cc, ix)
	a = m.M
	if ay == 0 {
		goto b9
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		q = ay
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8 + 1
	q = ay
ay:
	iB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iB == 0 {
		goto b0
	}
	iC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iD = m.G43
	if iC == iD {
		goto ca
	}
	aq = 0
	az = q
	ef = b + 260
	eg = -2147483646
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aq
	iE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iE
	eh = 0
	bf = Fn11940(m, az, ef, eg, eh)
	a = m.M
	if aq == eh {
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ek {
		goto az
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = el
	if el != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
az:
	cf = 0
	if bf == cf {
		cE = cf
		goto F
	}
	em = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < em {
		goto aA
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = en
	if en != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aA:
	S = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if S != 0 {
		goto cc
	}
	eo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eo + 36882
	iF = m.G15
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, eo+77819, b+208)
	a = m.M
	h = cf
	i = C
	j = 859
	goto a
b9:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cd
	}
	iy = m.G11
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, d9, iz)
	a = m.M
	if iA == 0 {
		cE = N
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ea = Fn11955(m, cc)
	a = m.M
	if ea == 0 {
		cE = N
		goto F
	}
	q = ea
	goto ay
ca:
	cd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < eb {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = eb + 1
ce:
	ec = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ec + 1
cf:
	ed = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ed {
		goto aB
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aB:
	aq = ce
	az = cd
	ef = b + 256
	eg = 3
	goto cb
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ep + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = C
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = S
	eq = 0
	bg = m.Env.PyObject_VectorcallMethod(m, iJ, b+256, int32(-2147483646), eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	if bg == 0 {
		h = eq
		i = C
		j = 859
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < et {
		goto aD
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eu
	if eu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aD:
	ev = 0
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if !(ex <= 1073741823) {
		aX = c
		aY = ew
		aZ = b
		a0 = 0
		a1 = ev
		a2 = C
		goto v
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex + 1
	aX = c
	aY = ey
	aZ = b
	a0 = 0
	a1 = ev
	a2 = C
	goto v
b8:
	eB = m.G5
	if T == eB {
		f = eB
		goto ag
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[105])))
	I = Fn11939(m, iN)
	a = m.M
	if I == 0 {
		gO = bh
		goto aj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iO == 0 {
		eC = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC + 52341
		iP = m.G15
		iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
		iR = m.Env.PyErr_Format(m, iQ, eC+77819, b+160)
		a = m.M
		cg = 0
		bI = c
		bJ = b
		bK = T
		bL = cg
		bM = 864
		bN = cg
		bO = I
		bP = cg
		goto bg
	}
	iS = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iT = m.G43
	if iS == iT {
		goto ch
	}
	cj = 0
	eH = b + 260
	eI = -2147483646
	aA = I
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cj
	iU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iU
	bi = Fn11940(m, aA, eH, eI, 0)
	a = m.M
	Fn11915(m, cj)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	ck = 0
	if bi == ck {
		gO = ck
		goto aj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aF:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if U != 0 {
		goto cj
	}
	eN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eN + 36882
	iV = m.G15
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, eN+77819, b+176)
	a = m.M
	eS = ck
ck:
	h = eS
	i = T
	j = 865
	goto a
ch:
	ch = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eD {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eD + 1
cl:
	eE = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eE + 1
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eF {
		goto aG
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eG
	if eG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	cj = ci
	eH = b + 256
	eI = 3
	aA = ch
	goto ci
cn:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto aH
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aH:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		gN = eV
		goto ak
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	gN = eX
	goto ak
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eO {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eO + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = T
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = U
	eP = 0
	bj = m.Env.PyObject_VectorcallMethod(m, iZ, b+256, int32(-2147483646), eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto aI
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eR
	if eR != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	if bj != 0 {
		goto cn
	}
	eS = eP
	goto ck
b1:
	i3 = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != i3 {
		goto cp
	}
	i4 = m.G5
	if P == i4 {
		goto q
	}
	goto ar
cp:
	if P == O {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	i5 = m.G35
	if eZ == i5 {
		i6 = Fn12135(m, P, O)
		a = m.M
		ct = i6
		goto aq
	}
	i7 = m.G36
	if eZ != i7 {
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bk == cl {
		aB = int32(uint32(bk) >> 3)
		goto as
	}
	e0 = 3
	e1 = bk & e0
	if e1 != cl&e0 {
		goto ao
	}
	cm = 0
	e2 = 3
	e3 = int32(uint32(bk) >> (uint(e2) % 32))
	if base.B2i32(e3-int32(uint32(cl)>>(uint(e2)%32)) != cm)&base.B2i32(e1 != 1) == cm {
		aB = e3
		goto as
	}
	bs = c
	bt = cm
	bu = 0
	goto p
bY:
	jd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	je = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cs = jd - je
	goto at
bX:
	jk = m.G5
	if l == jk {
		jl = m.G1
		jm = m.G10
		jn = *(*int32)(unsafe.Add(a, uint32(jm)))
		m.Env.PyErr_SetString(m, jn, jl+82587)
		a = m.M
		s = c
		t = b
		u = bl
		v = e
		w = f
		x = 873
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		fe = cu
		goto cq
	}
	fd = cu + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	fe = fd
cq:
	jo = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= jo {
		goto cr
	}
	cD = fe
	g = c
	p = 0
cs:
	if 1073741823 < cD {
		goto aJ
	}
	gh = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if bp != 0 {
		goto ct
	}
	gi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gi + 36882
	j4 = m.G15
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_Format(m, j5, gi+77819, b+112)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 890
	goto b
cr:
	cv = 0
	bm = c
	n = cv
	cw = cv
	ff = cv
cu:
	jp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = *(*int32)(unsafe.Add(a, uint32(jp+cw)))
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fg + 1
cv:
	fh = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fh {
		goto aK
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fi
	if fi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aK:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fj {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fj + 1
cw:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fk
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	D = m.Env.PyObject_VectorcallMethod(m, jr, b+256, int32(-2147483647), fk)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	fn = 874
	aC = 0
	if D == aC {
		bv = fn
		bw = n
		goto n
	}
	js = m.G31
	if D == js {
		goto aM
	}
	jt = m.G30
	if D == jt {
		goto aM
	}
	ju = m.G5
	if D != ju {
		goto cx
	}
aM:
	jv = m.G31
	fq = base.B2i32(D == jv)
cy:
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	if fq == 0 {
		goto cz
	}
	ft = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[97])))
	cx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[107])))
	jx = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, jw, cx, jx)
	a = m.M
	if aD == 0 {
		goto cA
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fu {
		J = aD
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fu + 1
	J = aD
aO:
	jB = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[108])))
	jC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if fy == 0 {
		goto cB
	}
	jD = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	E = jD
cC:
	fz = 881
	if E != 0 {
		goto cD
	}
	X = J
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fz
	ad = n
	ae = aC
	goto c
cE:
	j3 = *(*int32)(unsafe.Add(a, uint32(l)))
	cD = j3
	g = d
	p = o
	goto cs
cx:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fo <= fp {
		fq = fp
		goto cy
	}
	X = fo
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fn
	ad = n
	ae = D
	goto c
d:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ge <= bo {
		goto aP
	}
	if bo <= ge>>1 {
		goto aP
	}
	gf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gf {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gf + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bo + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(j0+bo<<2))) = o
cG:
	gg = ff + 1
	j2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gg < j2 {
		bm = d
		n = o
		cw = cw + 4
		ff = gg
		goto cu
	}
	goto cE
aQ:
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	o = gc
	goto d
H:
	jY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jZ = m.G43
	if jY == jZ {
		goto cH
	}
	at = 0
	f0 = -2147483647
	aE = E
	f1 = b + 260
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
	f2 = 0
	aF = Fn11940(m, aE, f1, f0, f2)
	a = m.M
	if at == f2 {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	f7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aS:
	if aF != 0 {
		goto cJ
	}
	f9 = 0
	X = f9
	Y = d
	Z = l
	aa = f
	ab = e
	ac = fz
	ad = n
	ae = f9
	goto c
cz:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fK
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	cA = m.Env.PyObject_VectorcallMethod(m, jS, b+256, int32(-2147483647), fK)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	if cA != 0 {
		goto cL
	}
	bv = 885
	bw = n
	goto n
cA:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cM
	}
	jy = m.G11
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_GivenExceptionMatches(m, fv, jz)
	a = m.M
	if jA == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fw = Fn11955(m, cx)
	a = m.M
	if fw == 0 {
		goto al
	}
	J = fw
	goto aO
cB:
	jE = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	E = jE
	goto cC
cD:
	fA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fA {
		goto aU
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fB
	if fB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	jF = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[109])))
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if fD == 0 {
		goto cN
	}
	jH = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	ar = jH
cO:
	if ar != 0 {
		goto cP
	}
	gM = 882
	goto am
cN:
	jI = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	ar = jI
	goto cO
cP:
	fE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fE {
		goto aV
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fF
	if fF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aV:
	jJ = m.G5
	if ar != jJ {
		goto cQ
	}
	jK = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[110])))
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		as = cy
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[110])))
	as = jM
	goto H
cQ:
	jN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[109])))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fI == 0 {
		goto cR
	}
	jP = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, d, fH)
	a = m.M
	cz = jP
cS:
	if cz != 0 {
		as = cz
		goto H
	}
	gM = 883
	goto am
cR:
	jQ = m.Env.PyObject_GetAttr(m, d, fH)
	a = m.M
	cz = jQ
	goto cS
cL:
	if n == 0 {
		goto J
	}
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto J
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	jT = m.G5
	if cA != jT {
		o = cA
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fP {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fP + 1
cT:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fQ
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d
	bn = m.Env.PyObject_VectorcallMethod(m, jV, b+256, int32(-2147483647), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto aW
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	jW = m.G5
	if bn == 0 {
		bv = 887
		bw = jW
		goto n
	}
	jX = m.G5
	fT = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < fT {
		o = bn
		goto d
	}
	fU = m.G5
	fV = fT + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	if fV != 0 {
		o = bn
		goto d
	}
	gc = bn
	gd = fU
	goto aQ
cH:
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fW {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fW + 1
cU:
	fX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fX {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fX + 1
cV:
	fY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fY {
		goto aX
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fZ
	if fZ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	at = cC
	f0 = 2
	aE = cB
	f1 = b + 256
	goto cI
cJ:
	if n == 0 {
		o = aF
		goto d
	}
	ga = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ga {
		o = aF
		goto d
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gb
	if gb != 0 {
		o = aF
		goto d
	}
	gc = aF
	gd = n
	goto aQ
aP:
	j1 = m.Env.PyList_Append(m, e, o)
	a = m.M
	if j1 != -1 {
		goto cG
	}
	X = 0
	Y = d
	Z = l
	aa = f
	ab = e
	ac = 888
	ad = o
	ae = aC
	goto c
ct:
	j7 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[112])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gk == 0 {
		goto cW
	}
	j9 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, bp, gj)
	a = m.M
	r = j9
cX:
	if r != 0 {
		goto cY
	}
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 890
	goto b
cW:
	ka = m.Env.PyObject_GetAttr(m, bp, gj)
	a = m.M
	r = ka
	goto cX
cY:
	kb = m.G31
	if r == kb {
		goto aY
	}
	kc = m.G30
	if r == kc {
		goto aY
	}
	kd = m.G5
	if r != kd {
		goto cZ
	}
aY:
	ke = m.G31
	gn = base.B2i32(r == ke)
c0:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto aZ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	if gn == 0 {
		goto c1
	}
	gr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gr {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gr + 1
c2:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	au = m.Env.PyObject_VectorcallMethod(m, kg, b+256, int32(-2147483647), gs)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gt {
		goto a0
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gu
	if gu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	if au != 0 {
		goto c3
	}
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 894
	goto b
cZ:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if gl <= gm {
		gn = gm
		goto c0
	}
	X = gl
	Y = g
	Z = r
	aa = f
	ab = e
	ac = 890
	ad = p
	ae = 0
	goto c
c1:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		goto c4
	}
	gB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gB + 36882
	km = m.G15
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, gB+77819, b+128)
	a = m.M
	s = g
	t = b
	u = p
	v = e
	w = f
	x = 897
	goto b
c3:
	Fn11915(m, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if V != 0 {
		goto c5
	}
	gv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gv + 36882
	kh = m.G15
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, gv+77819, b+144)
	a = m.M
c6:
	s = g
	t = b
	u = p
	v = e
	w = au
	x = 895
	goto b
c7:
	gz = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gz {
		aG = au
		aH = g
		aI = p
		aJ = e
		goto o
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gA
	if gA != 0 {
		aG = au
		aH = g
		aI = p
		aJ = e
		goto o
	}
	gH = au
	gI = bq
	goto an
c5:
	gw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gw + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = V
	bq = m.Env.PyObject_VectorcallMethod(m, kl, b+256, int32(-2147483646), int32(0))
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto a1
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a1:
	if bq != 0 {
		goto c7
	}
	goto c6
c4:
	gC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gC {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gC + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = W
	br = m.Env.PyObject_VectorcallMethod(m, kq, b+256, int32(-2147483646), int32(0))
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	if br == 0 {
		s = g
		t = b
		u = p
		v = e
		w = f
		x = 897
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gF {
		bs = g
		bt = p
		bu = e
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gG
	if gG == 0 {
		gH = f
		gI = br
		goto an
	}
	bs = g
	bt = p
	bu = e
	goto p
bV:
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = gK + 1
	aR = aH
	aS = gL
	aT = b
	aU = aI
	aV = aJ
	aW = aG
	goto j
m:
	gX = m.G5
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < gY {
		Q = c
		K = gX
		y = b
		goto e
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = gY + 1
	Q = c
	K = gZ
	y = b
	goto e
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gV {
		goto m
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gW
	if gW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto m
}
func Fn13408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gI, b, b1, gJ, bd, be, b2, bf, b3, bg, gK, gL, b4, gM, aN, b5 int32
	var bh, gN, aO, gO, gP, gQ, aP, b6, b7, aQ, b8, bi, bj, b9, gR, aR int32
	var ca, F, c, aj, gS, gT, cb, ak, gU, cc, cd, ce, gV, gW, gX, aS int32
	var cf, cg, ch, ci, bk, gY, gZ, cj, ck, cl, cm, g0, g1, g2, g3, cn int32
	var co, cp, cq, g4, cr, g5, cs, g6, g7, G, g8, g9, ha, hb, ct, cu int32
	var cv, cw, cx, hc, cy, hd, he, f, d, hf, cz, hg, cA, hh, hi, Q int32
	var hj, cB, hk, cC, hl, hm, H, cD, cE, hn, ho, hp, hq, cF, cG, cH int32
	var cI, cJ, hr, aT, hs, aU, ht, hu, R, hv, cK, hw, cL, hx, hy, h int32
	var cM, cN, hz, hA, hB, hC, cO, cP, ad, cQ, cR, hD, cS, hE, cT, hF int32
	var hG, s, cU, cV, cW, hH, bl, hI, aw, cX, cY, hJ, hK, hL, cZ, hM int32
	var hN, S, hO, c0, hP, c1, hQ, hR, I, c2, c3, hS, hT, hU, hV, c4 int32
	var c5, c6, c7, c8, hW, c9, hX, da, hY, hZ, t, aV, db, dc, h0, bm int32
	var h1, ax, dd, de, h2, h3, h4, df, al, h5, h6, J, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, h7, h8, h9, ia, dp, ib, bn, dq, ic, id, dr int32
	var ds, dt, du, bo, ie, ig, ih, ii, am, dv, dw, dx, ay, ij, dy, ik int32
	var dz, il, im, K, dA, dB, in, io, bp, dC, bq, dD, dE, dF, dG, dH int32
	var an, ip, iq, L, dI, dJ, dK, dL, dM, dN, dO, az, br, e, dP, dQ int32
	var dR, ir, is, it, iu, dS, dT, iv, dU, iw, dV, ix, iy, T, iz, dW int32
	var iA, dX, iB, iC, p, bs, iD, iE, iF, iG, iH, iI, iJ, aA, dY, dZ int32
	var d0, iK, bt, d1, d2, U, d3, iL, d4, iM, d5, iN, iO, bu, iP, iQ int32
	var iR, iS, d6, bv, ao, d7, d8, d9, ea, eb, iT, ec, iU, ed, iV, iW int32
	var ee, ef, eg, W, iX, bw, ae, iY, eh, bx, ei, by, ej, iZ, af, u int32
	var v, i0, ek, i1, el, i2, i3, N, em, i4, i5, ap, en, bz, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, X, bA, eB, aq, eC int32
	var ar, eD, V, o, i6, eE, i7, eF, i8, i9, q, ja, jb, jc, jd, eG int32
	var je, eH, bB, eI, eJ, bC, eK, jf, eL, bD, eM, jg, aB, eN, bE, bF int32
	var eO, jh, eP, bG, as, ji, jj, jk, aW, bH, eQ, bI, eR, jl, eS, bJ int32
	var eT, jm, eU, aC, bK, jn, aX, eV, eW, jo, jp, aY, eX, eY, eZ, e0 int32
	var e1, e2, bL, e3, bM, e4, e5, bN, e6, e7, e8, aZ, e9, fa, fb, a0 int32
	var fc, fd, fe, ff, fg, fh, fi, z, ag, jq, jr, js, jt, fj, fk, aD int32
	var fl, a1, fm, fn, fo, fp, aE, fq, fr, r, ah, ju, jv, jw, jx, fs int32
	var ft, fu, fv, jy, fw, fx, jz, jA, jB, jC, fy, fz, jD, fA, jE, fB int32
	var jF, jG, Y, jH, fC, jI, fD, jJ, jK, fE, fF, fG, fH, jL, bO, fI int32
	var jM, jN, jO, fJ, fK, jP, jQ, bP, a2, fL, g, i, fM, jR, jS, fN int32
	var jT, fO, bQ, jU, jV, jW, jX, fP, fQ, jY, jZ, fR, j0, fS, j1, fT int32
	var j2, j3, j4, j5, j6, fU, j7, fV, fW, fX, j8, fY, bR, j9, bS, ka int32
	var fZ, f0, kb, kc, f1, f2, kd, f3, ke, f4, kf, f5, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, O, kr, bT, f6, a3, at, bU, f7, f8 int32
	var f9, ks, ga, kt, gb, ku, kv, gc, gd, ge, gf, gg, gh, au, av, gi int32
	var gj, gk, w, x, y, ai, aF, aG, aH, gl, gm, kw, bV, gn, kx, ky int32
	var gp, gq, j, k, l, n, a4, gr, gs, A, B, C, D, a5, gt, gu int32
	var aI, Z, aJ, aK, a6, gv, gw, gx, gy, gz, bW, bX, a7, kz, a8, bY int32
	var bZ, a9, ba, gA, aa, ab, ac, gB, gC, P, E, bb, gD, gE, bc, gF int32
	var gG, aL, aM int32
	var kA int64
	var gH, b0, kB float64
	_, _, _, _, _ = gQ, gU, gX, jp, ko
	gI = m.G0
	b = gI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b1 = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gJ
	kA = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kA
	if l3 == 0 {
		goto aa
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto w
	}
	if bd == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 92653
	gU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bd
	}
	cc = ak + 6360
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 1 {
		goto bf
	}
	cd = 2
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	if l2 < 1 {
		goto bh
	}
	ce = ak + 30796
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	gV = m.G10
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, ak+124823, b)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	ch = m.G1
	Fn13344(m, ch+92524, 72, ch+1379)
	a = m.M
	aL = 0
	aM = b
p:
	m.G0 = aM + 112
	return aL
e:
	bb = *(*int32)(unsafe.Add(a, uint32(E)+80))
	if bb == 0 {
		goto y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gD {
		goto y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gE
	if gE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bc == 0 {
		aL = P
		aM = E
		goto p
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gF {
		aL = P
		aM = E
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gG
	if gG != 0 {
		aL = P
		aM = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aL = P
	aM = E
	goto p
g:
	if ac == 0 {
		P = aa
		E = ab
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gB {
		P = aa
		E = ab
		goto e
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gC
	if gC != 0 {
		P = aa
		E = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = aa
	E = ab
	goto e
ad:
	if 1073741823 < bZ {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	gA = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gA
	if gA != 0 {
		aa = a8
		ab = a9
		ac = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	aa = a8
	ab = a9
	ac = ba
	goto g
ae:
	if a7 != 0 {
		goto bj
	}
	aa = bW
	ab = b
	ac = bX
	goto g
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		goto z
	}
	gv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gv {
		goto z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gw
	if gw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if Z == 0 {
		goto A
	}
	gx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gx {
		goto A
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gy
	if gy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	gz = m.G1
	Fn13344(m, gz+92524, aJ, gz+1379)
	a = m.M
	bW = 0
	bX = aI
	a7 = aK
	goto ae
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a5 == 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gt {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gu
	if gu != 0 {
		aI = A
		Z = B
		aJ = C
		aK = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	aI = A
	Z = B
	aJ = C
	aK = D
	goto h
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gr {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gs
	if gs != 0 {
		A = j
		B = k
		C = l
		D = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	A = j
	B = k
	C = l
	D = n
	goto c
af:
	gq = 0
	j = gq
	k = aj
	l = gp
	n = gq
	goto a
bk:
	if cb == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
bm:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	cj = m.Env.PyObject_VectorcallMethod(m, gZ, b+88, int32(-2147483647), bk)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cj != 0 {
		P = cj
		E = b
		goto e
	}
	cm = 0
	A = cm
	B = bk
	C = 74
	D = cm
	goto c
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[117])))
	cb = Fn13409(m, F, gT)
	a = m.M
	if aj <= cb {
		goto bk
	}
	gp = 73
	goto af
aa:
	switch l2 + -1 {
	case 0:
		bi = 0
		goto ah
	case 1:
		goto bn
	default:
		goto bc
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aP == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto o
ab:
	bg = 0
	gK = m.G1
	gL = Fn13391(m, l3, l1+l2<<2, b+88, bg, b+80, l2, bd, gK+92653, bg)
	a = m.M
	if gL < bg {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b4 != 0 {
		bh = b4
		goto bo
	}
	gM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[118])))
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b5 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	bh = aN
bo:
	if l2 != 0 {
		F = bh
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gN != 0 {
		F = bh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 92653
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 125401
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aO+124823, b+48)
	a = m.M
	goto w
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b3 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b3 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	goto ab
bb:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	goto ac
ah:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	if bi != 0 {
		F = bi
		goto q
	}
	gR = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[118])))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	F = aR
	goto q
bn:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b8 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	bi = aQ
	goto ah
bd:
	cc = ak + 7330
	goto be
bf:
	cd = 1
	goto bg
bh:
	ce = ak + 125401
	goto bi
bl:
	g0 = m.G31
	if F == g0 {
		goto ai
	}
	g1 = m.G30
	if F == g1 {
		goto ai
	}
	g2 = m.G5
	if F != g2 {
		goto bv
	}
ai:
	g3 = m.G31
	cq = base.B2i32(F == g3)
bw:
	if cq == 0 {
		goto aj
	}
	g4 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[119])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if cs == 0 {
		goto bx
	}
	g6 = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, cr)
	a = m.M
	G = g6
by:
	if G != 0 {
		goto bz
	}
	gp = 76
	goto af
bv:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if cn <= co {
		cq = co
		goto bw
	}
	cp = 0
	j = cp
	k = cp
	l = 76
	n = cn
	goto a
aj:
	kw = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[120])))
	gn = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gn {
		P = bV
		E = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gn + 1
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[120])))
	P = ky
	E = b
	goto e
bx:
	g7 = m.Env.PyObject_GetAttr(m, c, cr)
	a = m.M
	G = g7
	goto by
bz:
	g8 = m.G31
	if G == g8 {
		goto ak
	}
	g9 = m.G30
	if G == g9 {
		goto ak
	}
	ha = m.G5
	if G != ha {
		goto bA
	}
ak:
	hb = m.G31
	cv = base.B2i32(G == hb)
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto al
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cv != 0 {
		goto aj
	}
	hc = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cy {
		goto bC
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cy + 1
bC:
	he = m.G5
	f = 0
	d = he
bD:
	hf = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[121])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	if cA == 0 {
		goto bE
	}
	hh = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	Q = hh
bF:
	if Q == 0 {
		goto am
	}
	hj = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[122])))
	hk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if cC == 0 {
		goto bG
	}
	hl = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, Q, cB)
	a = m.M
	H = hl
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	if H != 0 {
		goto bI
	}
	ai = Q
	aF = f
	aG = 82
	aH = d
r:
	gl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gl {
		goto an
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	if gm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	j = aF
	k = aj
	l = aG
	n = aH
	goto a
bA:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bB
	}
	ai = G
	aF = 0
	aG = 76
	aH = ct
	goto r
b:
	j = w
	k = 0
	l = x
	n = y
	goto a
am:
	w = f
	x = 82
	y = d
	goto b
ao:
	w = f
	x = 83
	y = d
	goto b
ap:
	ju = m.G31
	if r == ju {
		goto aq
	}
	jv = m.G30
	if r == jv {
		goto aq
	}
	jw = m.G5
	if r != jw {
		goto bJ
	}
aq:
	jx = m.G31
	fu = base.B2i32(r == jx)
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fu != 0 {
		goto bL
	}
	jy = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[119])))
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if fx == 0 {
		goto bM
	}
	jz = m.G31
	jA = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, c, fw, jz)
	a = m.M
	fy = jA
bN:
	fz = 0
	if fz <= fy {
		goto bO
	}
	au = fz
	av = 107
i:
	j = ah
	k = au
	l = av
	n = r
	goto a
j:
	r = d
	ah = e
	goto ap
B:
	j = e
	k = 0
	l = 88
	n = d
	goto a
bP:
	fl = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = af
	if a1 == 0 {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fm {
		goto C
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	fo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fo {
		goto D
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fp
	if fp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aE = 0
	if v == aE {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		j = e
		k = aE
		l = aD
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	k = aE
	l = aD
	n = d
	goto a
bE:
	hi = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	Q = hi
	goto bF
bG:
	hm = m.Env.PyObject_GetAttr(m, Q, cB)
	a = m.M
	H = hm
	goto bH
bI:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ar:
	hn = m.G31
	if H == hn {
		goto as
	}
	ho = m.G30
	if H == ho {
		goto as
	}
	hp = m.G5
	if H != hp {
		goto bQ
	}
as:
	hq = m.G31
	cG = base.B2i32(H == hq)
bR:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto at
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	hr = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[121])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if cG == cJ {
		goto bS
	}
	if aU == 0 {
		goto bT
	}
	ht = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	R = ht
bU:
	if R == 0 {
		goto ao
	}
	hv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[123])))
	hw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if cL == 0 {
		goto bV
	}
	hx = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, R, cK)
	a = m.M
	h = hx
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if h != 0 {
		goto bX
	}
	ai = R
	aF = f
	aG = 83
	aH = d
	goto r
bQ:
	cF = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if cF < 0 {
		goto am
	}
	cG = cF
	goto bR
au:
	goto bP
k:
	jq = m.G31
	if z == jq {
		goto av
	}
	jr = m.G30
	if z == jr {
		goto av
	}
	js = m.G5
	if z != js {
		goto bY
	}
av:
	jt = m.G31
	fk = base.B2i32(z == jt)
bZ:
	if fk == 0 {
		f = ag
		d = z
		goto bD
	}
	r = z
	ah = ag
	goto ap
f:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	if f == dP {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ir = m.G31
	if e == ir {
		goto aw
	}
	is = m.G30
	if e == is {
		goto aw
	}
	it = m.G5
	if e != it {
		goto b0
	}
aw:
	iu = m.G31
	dT = base.B2i32(e == iu)
b1:
	if dT == 0 {
		goto j
	}
	iv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[124])))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dV == 0 {
		goto b2
	}
	ix = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	T = ix
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto b4
	}
	A = e
	B = 0
	C = 88
	D = d
	goto c
ax:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = br
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	L = m.Env.PyObject_VectorcallMethod(m, iq, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto ay
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ay:
	dK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if L == dO {
		w = f
		x = cU
		y = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	e = L
	goto f
bS:
	if aU == 0 {
		goto b6
	}
	hM = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	S = hM
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	if S == 0 {
		goto aB
	}
	hO = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[126])))
	hP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if c1 == 0 {
		goto b8
	}
	hQ = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, S, c0)
	a = m.M
	I = hQ
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto ca
	}
	A = f
	B = 0
	C = 96
	D = d
	goto c
bT:
	hu = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	R = hu
	goto bU
bV:
	hy = m.Env.PyObject_GetAttr(m, R, cK)
	a = m.M
	h = hy
	goto bW
bX:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		goto aC
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	hz = m.G31
	if h == hz {
		goto aD
	}
	hA = m.G30
	if h == hA {
		goto aD
	}
	hB = m.G5
	if h != hB {
		goto cb
	}
aD:
	hC = m.G31
	cP = base.B2i32(h == hC)
cc:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if cP != 0 {
		goto cd
	}
	if 1073741823 < ad {
		goto aE
	}
	cQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	hD = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[127])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if cT == cR {
		goto ce
	}
	hF = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	s = hF
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	cU = 84
	if s != 0 {
		goto cg
	}
	w = f
	x = cU
	y = d
	goto b
cb:
	cO = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cO < 0 {
		goto ao
	}
	cP = cO
	goto cc
cg:
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
ch:
	cW = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[128])))
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[129])))
	hI = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hH, bl, hI)
	a = m.M
	if aw == 0 {
		goto ci
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cX {
		an = aw
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cX + 1
	an = aw
	goto F
cd:
	if ad < 1073741824 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	e = h
	goto f
ce:
	hG = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	s = hG
	goto cf
cj:
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if ad == 1073741823 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad == 0 {
		br = h
		goto ax
	}
	e = h
	goto f
ci:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto aF
	}
	hJ = m.G11
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, cY, hK)
	a = m.M
	if hL != 0 {
		goto ck
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
aF:
	cZ = Fn13346(m, bl)
	a = m.M
	if cZ != 0 {
		an = cZ
		goto F
	}
	ai = s
	aF = f
	aG = 84
	aH = d
	goto r
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
b6:
	hN = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	S = hN
	goto b7
aB:
	w = f
	x = 96
	y = d
	goto b
b8:
	hR = m.Env.PyObject_GetAttr(m, S, c0)
	a = m.M
	I = hR
	goto b9
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto aG
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	hS = m.G31
	if I == hS {
		goto aH
	}
	hT = m.G30
	if I == hT {
		goto aH
	}
	hU = m.G5
	if I != hU {
		goto cl
	}
aH:
	hV = m.G31
	c5 = base.B2i32(I == hV)
cm:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto aI
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aI:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	if c5 == c8 {
		goto cn
	}
	hW = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[127])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if da == 0 {
		goto co
	}
	hY = m.T0[da].(func(*base.Module, int32, int32) int32)(m, c, c9)
	a = m.M
	t = hY
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aV = 97
	if t == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	db = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < db {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = db + 1
cq:
	dc = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[128])))
	bm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[129])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bm, h1)
	a = m.M
	if ax == 0 {
		goto cr
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		al = ax
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd + 1
	al = ax
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = m.Env.PyObject_VectorcallMethod(m, h6, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	dg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dg {
		goto aK
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dh
	if dh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < di {
		goto aL
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dj
	if dj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto aM
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	if J == dm {
		w = f
		x = aV
		y = d
		goto b
	}
	if f == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h7 = m.G31
	if J == h7 {
		goto aN
	}
	h8 = m.G30
	if J == h8 {
		goto aN
	}
	h9 = m.G5
	if J != h9 {
		goto cs
	}
aN:
	ia = m.G31
	du = base.B2i32(J == ia)
ct:
	if du == 0 {
		goto cu
	}
	ay = J
cv:
	ij = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[121])))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dz == 0 {
		goto cw
	}
	il = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	K = il
cx:
	dA = 103
	if K == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dB {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = dB + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bp = m.Env.PyObject_VectorcallMethod(m, io, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if dC < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if bp == 0 {
		w = ay
		x = dA
		y = d
		goto b
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto aO
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = bp
	ag = ay
	goto k
cl:
	c4 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if c4 < 0 {
		goto aB
	}
	c5 = c4
	goto cm
cn:
	ib = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[120])))
	dq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dq {
		dr = bn
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dq + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[120])))
	dr = id
cA:
	if f == 0 {
		goto I
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		goto I
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	ay = dr
	goto cv
co:
	hZ = m.Env.PyObject_GetAttr(m, c, c9)
	a = m.M
	t = hZ
	goto cp
cr:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto cB
	}
	h2 = m.G11
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, de, h3)
	a = m.M
	if h4 == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	df = Fn13346(m, bm)
	a = m.M
	if df == 0 {
		w = f
		x = aV
		y = d
		goto b
	}
	al = df
	goto aJ
cs:
	dp = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if 0 <= dp {
		du = dp
		goto ct
	}
	j = J
	k = 0
	l = 98
	n = d
	goto a
cu:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ig
	ih = m.G74
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	am = Fn13347(m, ii, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if am == 0 {
		aI = J
		Z = bo
		aJ = 99
		aK = d
		goto h
	}
	Fn13392(m, am)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto aP
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx
	A = J
	B = dx
	C = 99
	D = d
	goto c
cw:
	im = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	K = im
	goto cx
cz:
	bq = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dE = bq
cD:
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto H
cC:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD
	goto cD
b5:
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if az == 1073741823 {
		e = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az
	if az != 0 {
		e = L
		goto f
	}
	br = L
	goto ax
b0:
	dS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dS {
		dT = dS
		goto b1
	}
	j = e
	k = 0
	l = 85
	n = d
	goto a
b2:
	iy = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	T = iy
	goto b3
b4:
	iz = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[132])))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if dX == 0 {
		goto cE
	}
	iB = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, c, dW)
	a = m.M
	p = iB
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	bs = 89
	if p != 0 {
		goto cG
	}
	j = e
	k = 0
	l = bs
	n = d
	goto a
cE:
	iC = m.Env.PyObject_GetAttr(m, c, dW)
	a = m.M
	p = iC
	goto cF
cG:
	iD = m.G5
	if p == iD {
		iE = m.G1
		iF = m.G10
		iG = *(*int32)(unsafe.Add(a, uint32(iF)))
		m.Env.PyErr_SetString(m, iG, iE+77715)
		a = m.M
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iI = m.G9
	if iH != iI {
		goto cH
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if iJ != 1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	U = p
s:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	iL = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[133])))
	iM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(iM)+64))
	if d5 == d3 {
		goto cJ
	}
	iN = m.G1
	iO = m.Env.Py_EnterRecursiveCall(m, iN+19531)
	a = m.M
	if iO != 0 {
		goto J
	}
	bu = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, T, d4, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu == 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	ao = bu
cL:
	d7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d7 {
		goto aQ
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d8
	if d8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto aR
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aR:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eb
	iT = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[121])))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iU)+76))
	if ed == eb {
		goto cM
	}
	iV = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, ao)
	a = m.M
	ee = iV
cN:
	if ee < 0 {
		goto B
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ef {
		goto aS
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eg
	if eg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	W = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(W)+92))
	bw = iX
cO:
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ae == 0 {
		goto cP
	}
	iY = m.G5
	if ae != iY {
		goto cQ
	}
cP:
	eh = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if eh != 0 {
		bw = eh
		goto cO
	}
	bx = 0
	af = bx
	u = bx
	v = bx
cR:
	i0 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[121])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if el == 0 {
		goto cS
	}
	i2 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	N = i2
cT:
	if N == 0 {
		goto aT
	}
	em = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < em {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = em + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ap = m.Env.PyObject_VectorcallMethod(m, i5, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if en < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
K:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = er
	if ap == er {
		goto aT
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto aU
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eu
	if u == eu {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ev {
		goto L
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ew
	if ew != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	if af == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	if v != 0 {
		goto cW
	}
	z = ap
	ag = e
	goto k
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d0
	iK = m.G9
	bt = Fn13347(m, iK, b+92, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	if bt == d0 {
		goto B
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d1 {
		goto aV
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d2
	if d2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	U = bt
	goto s
cI:
	aA = m.Env.PyDict_Copy(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA == 0 {
		j = e
		k = 0
		l = bs
		n = d
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(dY <= 1073741823) {
		U = aA
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dZ
	if dZ != 0 {
		U = aA
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	U = aA
	goto s
cJ:
	bv = m.Env.PyObject_Call(m, T, d4, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	if bv == 0 {
		goto B
	}
	ao = bv
	goto cL
J:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	j = e
	k = d6
	l = 88
	n = d
	goto a
cK:
	iP = m.Env.PyErr_Occurred(m)
	a = m.M
	if iP != 0 {
		goto J
	}
	iQ = m.G1
	iR = m.G12
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+56327)
	a = m.M
	goto J
cM:
	iW = m.Env.PyObject_SetAttr(m, c, ec, ao)
	a = m.M
	ee = iW
	goto cN
cQ:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei + 1
cX:
	by = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ej {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ej + 1
cY:
	iZ = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	af = ae
	u = by
	v = iZ
	goto cR
cS:
	i3 = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	N = i3
	goto cT
aT:
	X = *(*int32)(unsafe.Add(a, uint32(W)+88))
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if X != 0 {
		goto cZ
	}
	eB = 0
	V = eB
	o = eB
N:
	i6 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[134])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eF == 0 {
		goto c0
	}
	i8 = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	q = i8
c1:
	if q != 0 {
		goto c2
	}
	aD = 92
	goto au
cV:
	bz = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz == 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ep = bz
c4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto K
c3:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto K
	}
	ep = eo
	goto c4
cW:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(ez <= 1073741823) {
		z = ap
		ag = e
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eA
	if eA != 0 {
		z = ap
		ag = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = ap
	ag = e
	goto k
cZ:
	aq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC + 1
c5:
	ar = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar == 0 {
		V = 0
		o = aq
		goto N
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		V = ar
		o = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eD + 1
	V = ar
	o = aq
	goto N
c0:
	i9 = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	q = i9
	goto c1
c2:
	if o == q {
		aX = 1
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+84))
	if -1 < jb {
		goto O
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if jc&64 == 0 {
		goto O
	}
	jd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jd)+84))
	if -1 < eG {
		goto aW
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if je&64 == 0 {
		goto aW
	}
	eH = 1
	if o == q {
		aB = eH
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bB == 0 {
		goto c6
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if eJ < 1 {
		aB = eI
		goto l
	}
	bC = bB + 16
	eK = eJ
c7:
	jf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if jf == q {
		goto c8
	}
	eL = eK + -1
	if eL == 0 {
		aB = eI
		goto l
	}
	bC = bC + 4
	eK = eL
	goto c7
t:
	eV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	if X == 0 {
		goto aY
	}
	jo = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if jo == V {
		goto aY
	}
	jp = m.Env.PyException_SetTraceback(m, X, V)
	a = m.M
aY:
	aY = *(*int32)(unsafe.Add(a, uint32(W)+88))
	*(*int32)(unsafe.Add(a, uint32(W)+88)) = X
	if aY == 0 {
		goto P
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eX {
		goto P
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eY
	if eY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if o == 0 {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	if V == 0 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e1 {
		goto R
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e2
	if e2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
R:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if aX != 0 {
		goto c9
	}
	aD = 91
	goto au
O:
	jn = m.Env.PyErr_GivenExceptionMatches(m, o, q)
	a = m.M
	aX = jn
	goto t
aW:
	if eG&67108864 == 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= bE {
		goto da
	}
	bK = 0
aZ:
	aX = bK
	goto t
a0:
	aX = eN
	goto t
l:
	eN = aB
	goto a0
c6:
	bD = o
db:
	if bD == 0 {
		goto dc
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if eM != q {
		bD = eM
		goto db
	}
	aB = eH
	goto l
c8:
	eN = 1
	goto a0
dc:
	jg = m.G14
	aB = base.B2i32(q == jg)
	goto l
da:
	bF = q + 16
	eO = bE
dd:
	jh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if o == jh {
		goto de
	}
	eP = eO + -1
	if eP != 0 {
		bF = bF + 4
		eO = eP
		goto dd
	}
	bG = 0
df:
	as = *(*int32)(unsafe.Add(a, uint32(q+16+bG<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(as)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	if -1 < jj {
		goto m
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if jk&64 == 0 {
		goto m
	}
	aW = 1
	if o == as {
		aC = aW
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if bH == 0 {
		goto dg
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if eQ < 1 {
		goto m
	}
	bI = bH + 16
	eR = eQ
dh:
	jl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if jl == as {
		aC = aW
		goto n
	}
	eS = eR + -1
	if eS == 0 {
		goto m
	}
	bI = bI + 4
	eR = eS
	goto dh
de:
	bK = 1
	goto aZ
n:
	bK = aC
	goto aZ
di:
	aC = 0
	goto n
m:
	eU = bG + 1
	if eU != bE {
		bG = eU
		goto df
	}
	goto di
dg:
	bJ = o
dj:
	if bJ == 0 {
		goto dk
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if eT != as {
		bJ = eT
		goto dj
	}
	aC = aW
	goto n
dk:
	jm = m.G14
	if as == jm {
		aC = aW
		goto n
	}
	goto m
c9:
	e3 = m.G1
	Fn13344(m, e3+92524, 91, e3+1379)
	a = m.M
	Fn13406(m, W, b+104, b+108, b+100)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto a1
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e6 {
		goto a2
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = e7
	if e7 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a2:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e8
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aZ == e8 {
		goto S
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto S
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
S:
	fb = *(*int32)(unsafe.Add(a, uint32(W)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = af
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fc
	if a0 == fc {
		goto T
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto T
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	if u == 0 {
		goto U
	}
	ff = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ff {
		goto U
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fg
	if fg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v == 0 {
		goto j
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fh {
		goto j
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fi
	if fi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto j
bY:
	fj = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if 0 <= fj {
		fk = fj
		goto bZ
	}
	w = ag
	x = 104
	y = z
	goto b
a3:
	A = ah
	B = gj
	C = gk
	D = r
	goto c
a4:
	bW = gi
	bX = ah
	a7 = r
	goto ae
a5:
	w = ah
	x = a2
	y = r
	goto b
bJ:
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if fs <= ft {
		fu = ft
		goto bK
	}
	au = fs
	av = 106
	goto i
bL:
	jO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[135])))
	fK = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if fK == 0 {
		goto dl
	}
	jP = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	bP = jP
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	if bP != 0 {
		goto dn
	}
	gj = 0
	gk = 110
	goto a3
bM:
	jB = m.G31
	jC = m.Env.PyObject_SetAttr(m, c, fw, jB)
	a = m.M
	fy = jC
	goto bN
bO:
	jD = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[135])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fB == 0 {
		goto do
	}
	jF = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, c, fA)
	a = m.M
	Y = jF
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	if Y != 0 {
		goto dq
	}
	gj = 0
	gk = 108
	goto a3
do:
	jG = m.Env.PyObject_GetAttr(m, c, fA)
	a = m.M
	Y = jG
	goto dp
dq:
	jH = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[136])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(jI)+76))
	if fD == 0 {
		goto dr
	}
	jJ = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, c, fC, Y)
	a = m.M
	fE = jJ
ds:
	fF = 0
	if fF <= fE {
		goto dt
	}
	au = fF
	av = 108
	goto i
dr:
	jK = m.Env.PyObject_SetAttr(m, c, fC, Y)
	a = m.M
	fE = jK
	goto ds
dt:
	fG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fG {
		goto a6
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fH
	if fH != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jL = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[120])))
	fI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fI {
		gi = bO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fI + 1
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[120])))
	gi = jN
	goto a4
dl:
	jQ = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	bP = jQ
	goto dm
dn:
	a2 = 110
	fL = m.Env.PyObject_Size(m, r)
	a = m.M
	if fL == -1 {
		goto a5
	}
	g = m.Env.PyLong_FromSsize_t(m, fL)
	a = m.M
	if g == 0 {
		goto a5
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jR = m.G35
	if fM != jR {
		goto du
	}
	jS = m.G5
	if g == jS {
		goto dv
	}
	fN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fN) {
		goto dw
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fO = jT * (1 - fN&3)
	if fO != 0 {
		goto dx
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bQ < 1073741824 {
		bT = bQ
		goto V
	}
	a3 = bQ
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	at = i
	bU = a3
dy:
	if 1073741823 < bU {
		goto a7
	}
	f7 = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f7
	if f7 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f8 {
		goto a8
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f9
	if f9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a8:
	ks = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[135])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kt)+76))
	if gb == 0 {
		goto dz
	}
	ku = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, c, ga, at)
	a = m.M
	gc = ku
dA:
	gd = 0
	if gc < gd {
		au = gd
		av = a2
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if gg <= 1073741823 {
		goto dB
	}
	aa = r
	ab = b
	ac = ah
	goto g
V:
	f6 = bT + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	a3 = f6
	goto W
d:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O == 0 {
		au = g
		av = a2
		goto i
	}
	kr = *(*int32)(unsafe.Add(a, uint32(i)))
	at = O
	bU = kr
	goto dy
dC:
	kq = m.Env.PyLong_FromSsize_t(m, fY+fV)
	a = m.M
	O = kq
	goto d
dD:
	kp = m.Env.PyNumber_InPlaceAdd(m, i, g)
	a = m.M
	O = kp
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	au = g
	av = a2
	goto i
du:
	j5 = m.G36
	if fM != j5 {
		goto dD
	}
	j6 = m.G5
	if g == j6 {
		goto Y
	}
	fU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 15 < uint32(fU) {
		goto dE
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fV = j7 * (1 - fU&3)
	if fV != 0 {
		goto dF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fW {
		O = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fW + 1
	O = g
	goto d
dv:
	jW = m.G5
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if fP == 0 {
		goto u
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto u
	}
	jY = m.G41
	jZ = m.G5
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, i, jZ)
	a = m.M
	if jY != fR {
		O = fR
		goto d
	}
	j0 = m.G41
	fS = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < fS {
		goto u
	}
	j1 = m.G41
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = fT
	if fT != 0 {
		goto u
	}
	j2 = m.G41
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
u:
	j3 = m.G1
	j4 = m.G5
	Fn13412(m, i, j4, j3+124780, 1)
	a = m.M
	goto X
Z:
	kB = *(*float64)(unsafe.Add(a, uint32(i)+8))
	jV = m.Env.PyFloat_FromDouble(m, base.F64_add(b0, kB))
	a = m.M
	O = jV
	goto d
dw:
	gH = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(gH, float64(-1)) != 0 {
		b0 = gH
		goto Z
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU != 0 {
		goto X
	}
	b0 = float64(-1)
	goto Z
dx:
	b0 = base.F64_convert_i32_s(fO)
	goto Z
Y:
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kc)+48))
	if f1 == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if f2 == 0 {
		goto v
	}
	kd = m.G41
	f3 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	if kd != f3 {
		O = f3
		goto d
	}
	ke = m.G41
	f4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < f4 {
		goto v
	}
	kf = m.G41
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = f5
	if f5 != 0 {
		goto v
	}
	kg = m.G41
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 15659
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	kj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ki
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 88
	km = m.G10
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, kl+125184, b+32)
	a = m.M
	goto X
ba:
	ka = m.G36
	fZ = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	if fZ == 0 {
		goto Y
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if f0 == 0 {
		goto Y
	}
	kb = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, i, g)
	a = m.M
	O = kb
	goto d
dE:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if j9&1 == 0 {
		goto ba
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if bS < 1073741824 {
		bT = bS
		goto V
	}
	a3 = bS
	goto W
dF:
	fX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fX) {
		goto ba
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fY = j8 * (1 - fX&3)
	if fY != 0 {
		goto dC
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bR {
		a3 = bR
		goto W
	}
	bT = bR
	goto V
dz:
	kv = m.Env.PyObject_SetAttr(m, c, ga, at)
	a = m.M
	gc = kv
	goto dA
dB:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	a8 = r
	bY = r
	bZ = gh
	a9 = b
	ba = ah
	goto ad
bj:
	kz = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = bW
	bY = a7
	bZ = kz
	a9 = b
	ba = bX
	goto ad
}
