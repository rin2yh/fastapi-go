//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p61"
	"unsafe"
)

func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, fw, b, bP, aD, bQ, a1, bR, a2, bS, a3, bT, fx, fy, a4, bU int32
	var a5, bV, a6, bW, aE, fz, fA, fB, fC, fD, bX, bY, a7, a8, fE, a9 int32
	var ba, O, P, fF, fG, fH, fI, bZ, j, bb, b0, bc, bd, be, fJ, fK int32
	var b1, b2, fL, bf, aF, b3, c, fM, A, fN, b4, fO, Z, bg, b5, bh int32
	var b6, b7, b8, b9, aa, ca, bi, bj, bk, fP, fQ, bl, cb, fR, fS, fT int32
	var fU, bm, fV, fW, ab, cc, aG, cd, fX, k, fY, ce, fZ, bn, f0, cf int32
	var l, f1, f2, f3, f4, f5, aH, cg, ch, f6, ac, bo, ci, bp, cj, ck int32
	var cl, cm, ad, cn, bq, br, bs, f7, f8, bt, co, f9, ga, ae, gb, gc int32
	var af, cp, aI, cq, cr, gd, ge, gf, gg, ag, cs, ct, g, cu, cv, cw int32
	var gh, bu, gi, ah, cx, cy, gj, gk, gl, cz, n, gm, cA, gn, cB, gp int32
	var gq, o, cC, cD, gr, gs, bv, bw, cE, cF, cG, cH, cI, ai, Q, cJ int32
	var d, cK, cL, cM, cN, aj, gt, cO, gu, gv, bx, cP, gw, cQ, p, gx int32
	var gy, gz, gA, gB, aJ, cR, cS, gC, cT, gD, aK, by, cU, cV, cW, cX int32
	var cY, ak, cZ, bz, bA, bB, gE, gF, c0, c1, gG, bC, c2, gH, c3, q int32
	var gI, gJ, gK, gL, gM, aL, c4, c5, gN, gO, gP, gQ, gR, c6, gS, gT int32
	var gU, gV, gW, c7, gX, gY, gZ, g0, r, g1, g2, g3, g4, g5, aM, c8 int32
	var c9, bD, bE, w, g6, g7, f, da, db, dc, g8, bF, g9, al, dd, de int32
	var ha, hb, hc, df, s, hd, dg, he, dh, hf, hg, t, di, dj, dk, hh int32
	var hi, bG, bH, dl, dm, dn, do, dp, R, am, dq, B, dr, ds, dt, du int32
	var dv, u, hj, hk, hl, hm, hn, bI, dw, dx, dy, dz, dA, dB, dC, dD int32
	var ho, bJ, hp, an, dE, dF, hq, hr, hs, dG, C, dH, dI, dJ, ht, dK int32
	var aN, hu, hv, hw, dL, h, hx, hy, S, dM, D, dN, dO, hz, dP, aO int32
	var hA, hB, hC, dQ, x, dR, dS, dT, hD, hE, dU, hF, hG, dV, dW, dX int32
	var dY, dZ, ao, d0, d1, d2, d3, hH, hI, ap, d4, d5, d6, d7, d8, d9 int32
	var ea, hJ, bK, hK, aq, eb, ec, hL, hM, hN, ed, E, ee, ef, eg, hO int32
	var eh, aP, hP, hQ, hR, ei, i, hS, hT, T, ej, F, ek, el, hU, em int32
	var aQ, hV, hW, hX, en, y, eo, ep, eq, hY, hZ, er, h0, h1, es, et int32
	var eu, ev, ew, ar, ex, ey, ez, eA, h2, h3, as, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, h4, bL, h5, at, eK, eL, h6, h7, h8, eM, G, h9 int32
	var eN, eO, eP, ia, bM, ib, au, eQ, eR, ic, id, ie, eS, H, ig, eT int32
	var eU, eV, eW, eX, e, eY, U, I, V, W, eZ, e0, J, K, L, e1 int32
	var e2, av, aw, e3, e4, e5, ax, X, bN, e6, e7, e8, e9, fa, v, N int32
	var fb, fc, fd, z, fe, ff, aR, aS, fg, aT, ay, fh, fi, aU, fj, fk int32
	var aV, fl, fm, aW, fn, fo, az, aX, ih, ii, ij, aY, fp, fq, aZ, fr int32
	var fs, a0, ft, fu, fv, aA int32
	var ik, il int64
	var Y, im, in, aB, aC float64
	_, _ = fB, ij
	bO = 0
	fw = m.G0
	b = fw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bP = m.G1
	ik = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = il
	if l3 == bO {
		goto K
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto l
	}
	if aD == 0 {
		goto K
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 44571
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 26280
	fz = m.G26
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aE+98397, b)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == 0 {
		goto t
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fr {
		goto t
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fs
	if fs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a0 == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	fv = m.G1
	Fn363(m, fv+44563, 178, fv+2861)
	a = m.M
	aA = 0
n:
	m.G0 = b + 96
	return aA
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aY == 0 {
		goto m
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto m
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX + 44571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX + 26280
	ih = m.G26
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_Format(m, ii, aX+98397, b+32)
	a = m.M
	goto l
aU:
	az = P + 2
	goto i
aV:
	az = P + 3
	goto i
aW:
	az = l2 + a8
	goto i
o:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		bc = bb
		goto aX
	}
	b0 = bb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	bc = b0
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fK = m.G11
	if fJ != fK {
		goto aY
	}
	if bc <= 1073741823 {
		goto aZ
	}
	c = j
v:
	fM = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[2])))
	fN = m.G5
	if A == fN {
		goto N
	}
	if A == c {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G11
	if b4 != fO {
		goto a0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z != bg {
		goto a1
	}
	aa = int32(uint32(Z) >> 3)
a2:
	if aa == 0 {
		goto w
	}
	if aa == 1 {
		goto a3
	}
	ca = aa<<2 + 8
	bi = aa
	bj = c + ca
	bk = A + ca
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(bk)))
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = fP - fQ
	if uint32(bi) < 2 {
		ab = bl
		goto O
	}
	cb = -4
	if bl == 0 {
		bi = bi + -1
		bj = bj + cb
		bk = bk + cb
		goto a4
	}
	ab = bl
O:
	if ab == 0 {
		goto w
	}
	if Z&2 != 0 {
		goto a5
	}
	cc = ab
a6:
	aG = cc
x:
	cd = base.B2i32(aG < 1)
a7:
	if cd == 0 {
		goto j
	}
w:
	fX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[3])))
	fY = m.G5
	if k == fY {
		goto P
	}
	if c == k {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = m.G12
	if ce != fZ {
		goto a8
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(bn) {
		goto a9
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if base.F64_le(Y, base.F64_convert_i32_s(f0*(1-bn&3))) != 0 {
		goto d
	}
j:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ge
	gf = m.G39
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	ag = Fn362(m, gg, b+84, -2147483647)
	a = m.M
	if ag == cr {
		goto y
	}
	Fn404(m, ag, 0)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		goto y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
y:
	aR = c
	aS = 182
z:
	fg = m.G1
	Fn363(m, fg+44563, aS, fg+2861)
	a = m.M
	aT = aR
	ay = 0
ba:
	fh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fh {
		goto Q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fi
	if fi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fj {
		goto A
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	if fk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto B
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fl {
		goto B
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fm
	if fm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aW == 0 {
		aA = ay
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fn {
		aA = ay
		goto n
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fo
	if fo != 0 {
		aA = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aA = ay
	goto n
R:
	bX = 3
	bY = l2 & bX
	if bY == bX {
		ba = l2
		goto bb
	}
	a7 = b + 56 + l2<<2
	a8 = 0
bc:
	fE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if fE == 0 {
		goto aW
	}
	a9 = a8 + 1
	if bY^a9 != 3 {
		a7 = a7 + 4
		a8 = a9
		goto bc
	}
	ba = l2 + a9
bb:
	if uint32(l2) < 3 {
		goto o
	}
	O = b + 56 + ba<<2
	P = ba
bd:
	fF = *(*int32)(unsafe.Add(a, uint32(O)))
	if fF == 0 {
		az = P
		goto i
	}
	fG = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fG != 0 {
		goto be
	}
	az = P + 1
	goto i
aR:
	fC = m.G1
	fD = Fn403(m, l3, bQ, b+80, b+56, l2, aD, fC+44571)
	a = m.M
	if fD < 0 {
		goto l
	}
	goto R
K:
	if l2 != 3 {
		goto aT
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bU {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bU + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bW {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bW + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	goto o
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bT + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	fx = m.G1
	fy = Fn403(m, l3, bQ, b+80, b+56, l2, aD, fx+44571)
	a = m.M
	if fy < 0 {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto R
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bS {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bS + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	goto L
aS:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bR {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bR + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	goto M
be:
	fH = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fH == 0 {
		goto aU
	}
	fI = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fI == 0 {
		goto aV
	}
	bZ = P + 4
	if bZ != 3 {
		O = O + 16
		P = bZ
		goto bd
	}
	goto o
S:
	if 1073741823 < bf {
		c = aF
		goto v
	}
	b3 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b3
	if b3 != 0 {
		c = aF
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = aF
	goto v
aY:
	b2 = m.Env.PyNumber_Long(m, j)
	a = m.M
	if b2 != 0 {
		goto bl
	}
	aR = j
	aS = 180
	goto z
aZ:
	b1 = bc + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	bf = b1
	aF = j
	goto S
bl:
	fL = *(*int32)(unsafe.Add(a, uint32(j)))
	bf = fL
	aF = b2
	goto S
d:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g != 0 {
		goto bm
	}
	aR = c
	aS = 183
	goto z
C:
	aR = c
	aS = 181
	goto z
a3:
	fV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = fV - fW
	goto O
T:
	if 0 <= bm {
		cd = bm
		goto a7
	}
	goto C
N:
	fT = m.Env.PyObject_RichCompare(m, A, c, int32(1))
	a = m.M
	fU = Fn420(m, fT)
	a = m.M
	bm = fU
	goto T
a0:
	fR = m.G12
	if b4 != fR {
		goto N
	}
	fS = Fn438(m, A, c)
	a = m.M
	bm = fS
	goto T
a1:
	b5 = 3
	bh = Z & b5
	b6 = bg & b5
	if !(uint32(bh) <= uint32(b6)) {
		aG = -1
		goto x
	}
	if !(uint32(b6) <= uint32(bh)) {
		aG = 1
		goto x
	}
	b7 = 3
	b8 = int32(uint32(Z) >> (uint(b7) % 32))
	b9 = (b8 - int32(uint32(bg)>>(uint(b7)%32))) * (1 - bh)
	if b9 != 0 {
		aG = b9
		goto x
	}
	aa = b8
	goto a2
a5:
	cc = 0 - ab
	goto a6
U:
	if cq != 0 {
		goto d
	}
	goto j
p:
	cq = base.B2i32(aI < 1)
	goto U
D:
	if af == 0 {
		goto d
	}
	if ac&2 != 0 {
		goto bn
	}
	cp = af
bo:
	aI = cp
	goto p
bp:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = gb - gc
	goto D
q:
	if ae < 0 {
		goto C
	}
	cq = ae
	goto U
P:
	f9 = m.Env.PyObject_RichCompare(m, c, k, int32(1))
	a = m.M
	ga = Fn420(m, f9)
	a = m.M
	ae = ga
	goto q
a8:
	f6 = m.G11
	if ce != f6 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ac != bo {
		goto bq
	}
	ad = int32(uint32(ac) >> 3)
br:
	if ad == 0 {
		goto d
	}
	if ad == 1 {
		goto bp
	}
	cn = ad<<2 + 8
	bq = ad
	br = k + cn
	bs = c + cn
bs:
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	f8 = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = f7 - f8
	if uint32(bq) < 2 {
		af = bt
		goto D
	}
	co = -4
	if bt == 0 {
		bq = bq + -1
		br = br + co
		bs = bs + co
		goto bs
	}
	af = bt
	goto D
a9:
	if uint64(base.I64_reinterpret_f64(Y)<<1) < 18437736874454810624 {
		goto bt
	}
	if base.F64_le(Y, float64(0)) != 0 {
		goto d
	}
	goto j
bt:
	cf = bn & 3
	if base.F64_ge(Y, float64(0)) == 0 {
		goto bu
	}
	if 1 < uint32(cf) {
		goto j
	}
	if base.F64_lt(Y, float64(1.073741824e+09)) != 0 {
		goto d
	}
bv:
	l = m.Env.PyObject_RichCompare(m, c, k, int32(1))
	a = m.M
	if l == 0 {
		goto C
	}
	f1 = m.G33
	if l == f1 {
		goto V
	}
	f2 = m.G34
	if l == f2 {
		goto V
	}
	f3 = m.G5
	if l != f3 {
		goto bw
	}
V:
	f4 = m.G33
	aH = base.B2i32(l == f4)
bx:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		ae = aH
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		ae = aH
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ae = aH
	goto q
bu:
	if cf == 0 {
		goto d
	}
	if base.F64_gt(Y, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto bv
bw:
	f5 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aH = f5
	goto bx
bq:
	ci = 3
	bp = ac & ci
	cj = bo & ci
	if !(uint32(bp) <= uint32(cj)) {
		aI = -1
		goto p
	}
	if !(uint32(cj) <= uint32(bp)) {
		aI = 1
		goto p
	}
	ck = 3
	cl = int32(uint32(ac) >> (uint(ck) % 32))
	cm = (cl - int32(uint32(bo)>>(uint(ck)%32))) * (1 - bp)
	if cm != 0 {
		aI = cm
		goto p
	}
	ad = cl
	goto br
bn:
	cp = 0 - af
	goto bo
bm:
	cu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = be
	cv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cv {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cv + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bd
	cw = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[5])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[6])))
	gi = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bu, gi)
	a = m.M
	if ah == 0 {
		goto bA
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cx {
		n = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx + 1
	n = ah
W:
	gm = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[7])))
	gn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cB == 0 {
		goto bB
	}
	gp = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = gp
bC:
	if o != 0 {
		goto bD
	}
	J = n
	K = 0
	L = 184
r:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		av = K
		aw = L
		goto E
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		av = K
		aw = L
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	av = K
	aw = L
E:
	if av != 0 {
		e4 = av
		e5 = aw
		goto X
	}
	e3 = m.G1
	Fn363(m, e3+44563, aw, e3+2861)
	a = m.M
	z = 0
e:
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	aT = c
	ay = z
	goto ba
f:
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto Z
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fc
	if fc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	fd = m.G1
	Fn363(m, fd+44563, N, fd+2861)
	a = m.M
	z = 0
	goto e
s:
	v = d
	N = 184
	goto f
F:
	e6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < e6 {
		goto aa
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e7
	if e7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aa:
	if X == 0 {
		goto G
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e8 {
		goto G
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e9
	if e9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	fa = m.G1
	Fn363(m, fa+44563, bN, fa+2861)
	a = m.M
	z = 0
	goto e
X:
	ax = e4
	X = 0
	bN = e5
	goto F
k:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	if U == 0 {
		av = V
		aw = W
		goto E
	}
	J = U
	K = V
	L = W
	goto r
a:
	eY = m.G1
	Fn363(m, eY+44563, e, eY+2861)
	a = m.M
	z = 0
	goto e
bA:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ac
	}
	gj = m.G8
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cy, gk)
	a = m.M
	if gl != 0 {
		goto bE
	}
	e = 184
	goto a
ac:
	cz = Fn369(m, bu)
	a = m.M
	if cz != 0 {
		n = cz
		goto W
	}
	e = 184
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bB:
	gq = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = gq
	goto bC
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gs = m.G32
	if gr == gs {
		goto bF
	}
	cI = b + 84
	ai = o
	Q = 0
	cJ = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	d = Fn362(m, ai, cI, cJ)
	a = m.M
	if Q == 0 {
		goto H
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ae:
	if d != 0 {
		goto bH
	}
	e = 184
	goto a
bF:
	bv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cE + 1
bI:
	cF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cF {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cF + 1
bJ:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	cI = b + 80
	ai = bv
	Q = bw
	cJ = 2
	goto bG
bH:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G12
	if aj != gt {
		goto bK
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = m.G12
	if cO != gu {
		goto bL
	}
	im = *(*float64)(unsafe.Add(a, uint32(d)+8))
	in = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(im, in) != 0 {
		goto c
	}
	f = 1
b:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if f == 0 {
		goto ah
	}
	dc = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[5])))
	bF = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[8])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, g8, bF, g9)
	a = m.M
	if al == 0 {
		goto bM
	}
	dd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dd {
		s = al
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dd + 1
	s = al
ai:
	hd = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[7])))
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dh == 0 {
		goto bN
	}
	hf = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, s, dg)
	a = m.M
	t = hf
bO:
	if t != 0 {
		goto bP
	}
	di = 0
	U = di
	I = s
	V = di
	W = 185
	goto k
c:
	f = 0
	goto b
bQ:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = base.B2i32(g6-g7 == 0)
	goto b
g:
	if w < 0 {
		goto s
	}
	f = w
	goto b
I:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	w = bD
	goto g
h:
	r = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if r == 0 {
		goto s
	}
	g1 = m.G33
	if r == g1 {
		goto aj
	}
	g2 = m.G34
	if r == g2 {
		goto aj
	}
	g3 = m.G5
	if r != g3 {
		goto bR
	}
aj:
	g4 = m.G33
	aM = base.B2i32(r == g4)
bS:
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c8 {
		w = aM
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	if c9 != 0 {
		w = aM
		goto g
	}
	bD = aM
	bE = r
	goto I
bK:
	gC = m.G11
	if aj != gC {
		goto bT
	}
	if d == c {
		f = 1
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gD = m.G11
	if cT != gD {
		goto bU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != by {
		goto bV
	}
	ak = int32(uint32(aK) >> 3)
bW:
	if ak == 0 {
		f = 1
		goto b
	}
	if ak == 1 {
		goto bQ
	}
	cZ = ak<<2 + 8
	bz = d + cZ
	bA = ak
	bB = c + cZ
bX:
	gE = *(*int32)(unsafe.Add(a, uint32(bz)))
	gF = *(*int32)(unsafe.Add(a, uint32(bB)))
	c0 = gE - gF
	if uint32(bA) < 2 {
		goto bY
	}
	c1 = -4
	if c0 == 0 {
		bz = bz + c1
		bA = bA + -1
		bB = bB + c1
		goto bX
	}
bY:
	f = base.B2i32(c0 == 0)
	goto b
bL:
	gv = m.G11
	if cO != gv {
		goto h
	}
	aB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bx) {
		goto bZ
	}
	cP = 1
	gw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aB, base.F64_convert_i32_s(gw*(cP-bx&3))) != 0 {
		goto c
	}
	f = cP
	goto b
bZ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aB)<<1) {
		goto c
	}
	cQ = bx & 3
	if base.F64_ge(aB, float64(0)) == 0 {
		goto b0
	}
	if 1 < uint32(cQ) {
		goto c
	}
	if base.F64_lt(aB, float64(1.073741824e+09)) != 0 {
		goto c
	}
b1:
	p = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if p == 0 {
		goto s
	}
	gx = m.G33
	if p == gx {
		goto ak
	}
	gy = m.G34
	if p == gy {
		goto ak
	}
	gz = m.G5
	if p != gz {
		goto b2
	}
ak:
	gA = m.G33
	aJ = base.B2i32(p == gA)
b3:
	cR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cR {
		w = aJ
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cS
	if cS == 0 {
		bD = aJ
		bE = p
		goto I
	}
	w = aJ
	goto g
b0:
	if cQ == 0 {
		goto c
	}
	if base.F64_gt(aB, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b1
b2:
	gB = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aJ = gB
	goto b3
bT:
	gN = m.G15
	if aj != gN {
		goto b4
	}
	if d != c {
		goto b5
	}
	f = 1
	goto b
bU:
	gG = m.G12
	if cT != gG {
		goto h
	}
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto b6
	}
	c2 = 1
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(aC, base.F64_convert_i32_s(gH*(c2-bC&3))) != 0 {
		f = c2
		goto b
	}
	goto c
bV:
	cU = 3
	cV = aK & cU
	if cV != by&cU {
		f = 0
		goto b
	}
	cW = 0
	cX = 3
	cY = int32(uint32(aK) >> (uint(cX) % 32))
	if base.B2i32(cY-int32(uint32(by)>>(uint(cX)%32)) != cW)&base.B2i32(cV != 1) != 0 {
		f = cW
		goto b
	}
	ak = cY
	goto bW
b6:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aC)<<1) {
		goto c
	}
	c3 = bC & 3
	if base.F64_ge(aC, float64(0)) == 0 {
		goto b7
	}
	if 1 < uint32(c3) {
		goto c
	}
	if base.F64_lt(aC, float64(1.073741824e+09)) != 0 {
		goto c
	}
b8:
	q = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if q == 0 {
		goto s
	}
	gI = m.G33
	if q == gI {
		goto al
	}
	gJ = m.G34
	if q == gJ {
		goto al
	}
	gK = m.G5
	if q != gK {
		goto b9
	}
al:
	gL = m.G33
	aL = base.B2i32(q == gL)
ca:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		w = aL
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 == 0 {
		bD = aL
		bE = q
		goto I
	}
	w = aL
	goto g
b7:
	if c3 == 0 {
		goto c
	}
	if base.F64_gt(aC, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b8
b9:
	gM = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aL = gM
	goto ca
b4:
	gR = m.G17
	if aj != gR {
		goto cb
	}
	if d != c {
		goto cc
	}
	f = 1
	goto b
b5:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G15
	if gO != gP {
		goto h
	}
	gQ = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	f = base.B2i32(gQ != 0)
	goto b
cb:
	gW = m.G25
	if aj != gW {
		goto h
	}
	if d != c {
		goto cd
	}
	f = 1
	goto b
cc:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = m.G17
	if c6 == gS {
		gT = Fn439(m, d, c)
		a = m.M
		f = gT
		goto b
	}
	gU = m.G25
	if c6 != gU {
		goto h
	}
	gV = Fn440(m, d, c)
	a = m.M
	f = gV
	goto b
cd:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gX = m.G25
	if c7 == gX {
		gY = Fn441(m, d, c)
		a = m.M
		f = gY
		goto b
	}
	gZ = m.G17
	if c7 != gZ {
		goto h
	}
	g0 = Fn442(m, d, c)
	a = m.M
	f = g0
	goto b
bR:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aM = g5
	goto bS
ah:
	dD = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[5])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[6])))
	hp = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bJ, hp)
	a = m.M
	if an == 0 {
		goto ce
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		C = an
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dE + 1
	C = an
am:
	dH = m.Env.PySequence_Contains(m, C, g)
	a = m.M
	if 0 <= dH {
		goto cf
	}
	v = C
	N = 187
	goto f
bM:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto an
	}
	ha = m.G8
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_GivenExceptionMatches(m, de, hb)
	a = m.M
	if hc != 0 {
		goto cg
	}
	e = 185
	goto a
an:
	df = Fn369(m, bF)
	a = m.M
	if df != 0 {
		s = df
		goto ai
	}
	e = 185
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bN:
	hg = m.Env.PyObject_GetAttr(m, s, dg)
	a = m.M
	t = hg
	goto bO
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	hh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hi = m.G32
	if hh == hi {
		goto ch
	}
	dp = b + 84
	R = 0
	am = t
	dq = -2147483647
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	B = Fn362(m, am, dp, dq)
	a = m.M
	if R == 0 {
		goto J
	}
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto J
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ap:
	if B != 0 {
		goto cj
	}
	e = 185
	goto a
ch:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dl {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dl + 1
ck:
	dm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dm {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dm + 1
cl:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	dp = b + 80
	R = bH
	am = bG
	dq = 2
	goto ci
cj:
	dv = 185
	u = m.Env.PyObject_RichCompare(m, B, g, int32(2))
	a = m.M
	if u == 0 {
		v = B
		N = dv
		goto f
	}
	hj = m.G33
	if u == hj {
		goto ar
	}
	hk = m.G34
	if u == hk {
		goto ar
	}
	hl = m.G5
	if u != hl {
		goto cm
	}
ar:
	hm = m.G33
	bI = base.B2i32(u == hm)
cn:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto as
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	if bI < 0 {
		v = B
		N = dv
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto at
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
at:
	if bI == 0 {
		goto ah
	}
	dA = m.G5
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < dB {
		z = dA
		goto e
	}
	dC = m.G5
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB + 1
	z = dC
	goto e
cm:
	hn = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bI = hn
	goto cn
ce:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto au
	}
	hq = m.G8
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, dF, hr)
	a = m.M
	if hs != 0 {
		goto co
	}
	e = 187
	goto a
au:
	dG = Fn369(m, bJ)
	a = m.M
	if dG != 0 {
		C = dG
		goto am
	}
	e = 187
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
cf:
	dI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	if dH != 1 {
		goto cp
	}
	ht = m.G1
	dK = 189
	aN = m.Env.PyObject_Str(m, g)
	a = m.M
	if aN == 0 {
		e = dK
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[9])))
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hw = m.G15
	if hv == hw {
		h = aN
		goto cq
	}
	dL = Fn424(m, aN, hu)
	a = m.M
	if dL == 0 {
		e = dK
		goto a
	}
	h = dL
cq:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[6])))
	S = Fn361(m, hy)
	a = m.M
	if S != 0 {
		goto cr
	}
	e4 = h
	e5 = 189
	goto X
cs:
	eJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[5])))
	bL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[6])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h4, bL, h5)
	a = m.M
	if at == 0 {
		goto ct
	}
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eK {
		G = at
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eK + 1
	G = at
aw:
	h9 = m.Env.PyObject_SetItem(m, G, g, c)
	a = m.M
	if 0 <= h9 {
		goto cu
	}
	v = G
	N = 193
	goto f
ax:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	e = eI
	goto a
cp:
	ea = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[5])))
	bK = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[8])))
	hK = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bK, hK)
	a = m.M
	if aq == 0 {
		goto cv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eb {
		E = aq
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eb + 1
	E = aq
ay:
	ee = m.Env.PySequence_Contains(m, E, c)
	a = m.M
	if 0 <= ee {
		goto cw
	}
	v = E
	N = 190
	goto f
cr:
	dM = 0
	D = Fn443(m, S, g)
	a = m.M
	if D == 0 {
		U = dM
		I = S
		V = h
		W = 189
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	hz = m.G1
	dP = 189
	aO = m.Env.PyObject_Str(m, D)
	a = m.M
	if aO == 0 {
		ax = h
		X = D
		bN = dP
		goto F
	}
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[9])))
	hB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hC = m.G15
	if hB == hC {
		x = aO
		goto cx
	}
	dQ = Fn424(m, aO, hA)
	a = m.M
	if dQ == 0 {
		ax = h
		X = D
		bN = dP
		goto F
	}
	x = dQ
cx:
	dR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dR {
		goto aA
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dS
	if dS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	dT = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	hF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dW = 25
	dX = 31
	dY = 2
	dZ = 7
	ao = Fn425(m, b+80, 4, hF+hG+37, dV<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dV)>>(uint(dY)%32))&dZ|(dU<<(uint(dW)%32)>>(uint(dX)%32)+int32(uint32(dU)>>(uint(dY)%32))&dZ))
	a = m.M
	if ao == 0 {
		U = dM
		I = x
		V = h
		W = 188
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto aB
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	d2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d2 {
		goto aC
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d3
	if d3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	hH = m.G39
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ap = Fn362(m, hI, b+76, -2147483647)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	d6 = 188
	if ap == 0 {
		e = d6
		goto a
	}
	Fn404(m, ap, 0)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		e = d6
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	d9 = 188
	if d8 == 0 {
		eH = ap
		eI = d9
		goto ax
	}
	e = d9
	goto a
cv:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto aE
	}
	hL = m.G8
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, ec, hM)
	a = m.M
	if hN != 0 {
		goto cy
	}
	e = 190
	goto a
aE:
	ed = Fn369(m, bK)
	a = m.M
	if ed != 0 {
		E = ed
		goto ay
	}
	e = 190
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cw:
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aF:
	if ee != 1 {
		goto cs
	}
	hO = m.G1
	eh = 192
	aP = m.Env.PyObject_Str(m, c)
	a = m.M
	if aP == 0 {
		e = eh
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[9])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hR = m.G15
	if hQ == hR {
		i = aP
		goto cz
	}
	ei = Fn424(m, aP, hP)
	a = m.M
	if ei == 0 {
		e = eh
		goto a
	}
	i = ei
cz:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[8])))
	T = Fn361(m, hT)
	a = m.M
	if T == 0 {
		J = i
		K = 0
		L = 192
		goto r
	}
	ej = 0
	F = Fn443(m, T, c)
	a = m.M
	if F == 0 {
		U = i
		I = T
		V = ej
		W = 192
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ek {
		goto aG
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	if el != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	hU = m.G1
	em = 192
	aQ = m.Env.PyObject_Str(m, F)
	a = m.M
	if aQ == 0 {
		J = i
		K = F
		L = em
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[9])))
	hW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hX = m.G15
	if hW == hX {
		y = aQ
		goto aH
	}
	en = Fn424(m, aQ, hV)
	a = m.M
	if en != 0 {
		y = en
		goto aH
	}
	J = i
	K = F
	L = em
	goto r
aH:
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto aI
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ep
	if ep != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	eq = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	er = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	h0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = 25
	eu = 31
	ev = 2
	ew = 7
	ar = Fn425(m, b+80, 4, h0+h1+32, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
	a = m.M
	if ar == 0 {
		U = i
		I = y
		V = ej
		W = 191
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	ez = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ez {
		goto aK
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eA
	if eA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	h2 = m.G39
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	as = Fn362(m, h3, b+76, -2147483647)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto aL
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aL:
	eD = 191
	if as == 0 {
		e = eD
		goto a
	}
	Fn404(m, as, 0)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eE {
		e = eD
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eF
	eG = 191
	if eF != 0 {
		e = eG
		goto a
	}
	eH = as
	eI = eG
	goto ax
ct:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto aM
	}
	h6 = m.G8
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, eL, h7)
	a = m.M
	if h8 != 0 {
		goto cA
	}
	e = 193
	goto a
aM:
	eM = Fn369(m, bL)
	a = m.M
	if eM != 0 {
		G = eM
		goto aw
	}
	e = 193
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cu:
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		goto aN
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	eP = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[5])))
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[8])))
	ib = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bM, ib)
	a = m.M
	if au == 0 {
		goto cB
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		H = au
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eQ + 1
	H = au
aO:
	ig = m.Env.PyObject_SetItem(m, H, c, g)
	a = m.M
	if 0 <= ig {
		goto cC
	}
	v = H
	N = 194
	goto f
cB:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto aP
	}
	ic = m.G8
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, eR, id)
	a = m.M
	if ie != 0 {
		goto cD
	}
	e = 194
	goto a
aP:
	eS = Fn369(m, bM)
	a = m.M
	if eS != 0 {
		H = eS
		goto aO
	}
	e = 194
	goto a
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cC:
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eT {
		goto aQ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eU
	if eU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		z = eV
		goto e
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	z = eX
	goto e
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hM, b, dk, hN, cm, cn, dl, co, dm, cp, hO, hP, dn, hQ, bk, do int32
	var cq, hR, bl, hS, hT, hU, bm, dp, dq, bn, dr, cr, cs, ds, hV, bo int32
	var dt, p, du, hW, hX, ct, hY, an, dv, T, hZ, dw, dx, dy, h0, h1 int32
	var h2, bp, dz, dA, dB, dC, h3, h4, h5, dD, w, h6, h7, cu, cv, dE int32
	var dF, dG, dH, U, dI, ao, dJ, dK, V, dL, dM, dN, dO, H, s, dP int32
	var dQ, dR, c, W, dS, h8, h9, dT, dU, dV, bq, ap, ia, dW, B, k int32
	var br, cw, bs, g, h, i, x, j, ib, ic, dX, id, cx, dY, cy, dZ int32
	var cz, d0, cA, d1, d2, ie, ig, ih, bt, d3, d4, q, d5, d6, ii, aq int32
	var d7, d8, C, l, ij, cB, d9, ik, il, bu, n, ea, eb, im, ec, ed int32
	var ee, ar, in, ef, bv, d, cC, as, cD, at, cE, cF, cG, eg, cH, io int32
	var D, eh, ei, ej, ek, el, em, en, ip, iq, X, cI, eo, ep, eq, ir int32
	var is, it, iu, iv, iw, ix, iy, er, es, iz, Y, Z, et, eu, ev, iA int32
	var iB, aa, cJ, ew, ex, ey, iC, iD, iE, iF, iG, iH, iI, iJ, ez, eA int32
	var iK, ab, I, iL, eB, eC, eD, iM, bw, au, av, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, iN, iO, eN, eO, bx, iP, eP, aw, eQ, r, cK, y int32
	var z, iQ, iR, eR, iS, cL, eS, cM, eT, eU, cN, cO, eV, eW, iT, iU int32
	var iV, by, eX, eY, eZ, bz, e, e0, e1, iW, e2, iX, e3, iY, iZ, J int32
	var K, e4, e5, i0, e6, i1, e7, i2, i3, e8, e9, fa, fb, i4, fc, i5 int32
	var fd, i6, i7, L, fe, cP, N, ff, fg, i8, fh, i9, fi, ja, jb, fj int32
	var fk, fl, fm, jc, fn, jd, fo, je, jf, O, P, fp, fq, jg, fr, jh int32
	var fs, ji, jj, ft, fu, fv, fw, cQ, cR, cS, cT, cU, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, ac, ax, ad, ae, ay, fH, cV, f, bA, fI int32
	var jk, jl, fJ, fK, bB, fL, jm, cW, bC, fM, jn, cX, bD, fN, jo, cY int32
	var bE, fO, jp, fP, cZ, fQ, fR, az, jq, jr, js, jt, c0, fS, fT, fU int32
	var ju, jv, jw, bF, fV, bG, fW, bH, fX, bI, fY, c1, fZ, f0, f1, f2 int32
	var f3, f4, c2, aA, aB, aC, aD, aE, f5, f6, o, f7, f8, jx, jy, af int32
	var E, bJ, jz, c3, F, f9, jA, Q, jB, ag, jC, aF, jD, jE, ga, gb int32
	var gc, gd, ge, gf, gg, gh, t, u, R, v, A, gi, gj, gk, gl, gm int32
	var gn, gp, gq, gr, gs, gt, jF, jG, bK, gu, gv, bL, gw, gx, gy, jH int32
	var jI, bM, gz, gA, gB, gC, gD, jJ, jK, bN, gE, gF, gG, gH, gI, c4 int32
	var ah, aG, ai, aj, aH, gJ, gK, jL, jM, jN, jO, jP, c5, gL, gM, gN int32
	var gO, gP, gQ, gR, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, gS, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, c6, c7, c8, bY int32
	var ak, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gT, gU, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, aV, aW, al, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, am, dj, gV, gW, gX, gY, gZ, g0, aX, g1, g2 int32
	var g3, g4, aY, g5, g6, g7, g8, aZ, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, G, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var hn, a9, ba, bb, S, bc, bd, be, bf, bg, bh, ho, hp, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, ck, hE, hF, cl, hG int32
	var hH, bi, bj int32
	var jQ, jR, jS, hI, hJ, jT, jU, hK, hL int64
	var jV, jW float64
	_, _, _, _, _, _ = hU, hZ, h2, jt, jw, jP
	hM = m.G0
	b = hM - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	dk = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hN
	jQ = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jQ
	if l3 == 0 {
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm < 0 {
		goto m
	}
	if cm == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 41556
	hZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aU
	}
	dw = T + 7019
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	if l2 < 1 {
		goto aW
	}
	dx = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	if l2 < 1 {
		goto aY
	}
	dy = T + 26280
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	h0 = m.G26
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, T+98397, b)
	a = m.M
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bp == 0 {
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dz {
		goto n
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dA
	if dA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	dB = m.G1
	Fn508(m, dB+41552, 862, dB+2099)
	a = m.M
	bi = 0
	bj = b
f:
	m.G0 = bj + 128
	return bi
X:
	if bf == 0 {
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ho {
		goto o
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hp
	if hp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
o:
	if bb == 0 {
		goto p
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hq {
		goto p
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hr
	if hr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
p:
	if bg == 0 {
		goto q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto q
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	if be == 0 {
		goto r
	}
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hu {
		goto r
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hv
	if hv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
r:
	if bd == 0 {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hw {
		goto s
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hx
	if hx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
s:
	if bc == 0 {
		goto t
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hy {
		goto t
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hz
	if hz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
t:
	if a9 == 0 {
		goto u
	}
	hA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hA {
		goto u
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hB
	if hB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
u:
	if bh == 0 {
		goto v
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hC {
		goto v
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hD
	if hD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(S)+120))
	if ck == 0 {
		goto w
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hE {
		goto w
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hF
	if hF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
w:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+124))
	if cl == 0 {
		bi = ba
		bj = S
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hG {
		bi = ba
		bj = S
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hH
	if hH != 0 {
		bi = ba
		bj = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bi = ba
	bj = S
	goto f
a:
	hn = m.G1
	Fn508(m, hn+41552, a6, hn+2099)
	a = m.M
	a9 = a0
	ba = 0
	bb = a1
	S = b
	bc = a2
	bd = a3
	be = a4
	bf = a5
	bg = a7
	bh = a8
	goto X
x:
	G = 0
	a0 = G
	a1 = G
	a2 = G
	a3 = G
	a4 = G
	a5 = G
	a6 = 863
	a7 = G
	a8 = G
	goto a
y:
	h6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h7 = m.G32
	if h6 == h7 {
		goto a0
	}
	U = 0
	dI = b + 108
	ao = w
	dJ = -2147483647
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	dK = 0
	V = Fn492(m, ao, dI, dJ, dK)
	a = m.M
	if U == dK {
		goto z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dL {
		goto z
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dM
	if dM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto Y
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	if V == 0 {
		goto x
	}
	H = m.Env.PySet_New(m, V)
	a = m.M
	if H != 0 {
		goto a2
	}
	s = 0
	bY = s
	ak = V
	bZ = s
	b0 = s
	b1 = s
	b2 = s
	b3 = 863
	b4 = s
	b5 = s
	b6 = s
	b7 = s
	b8 = s
A:
	gT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	b9 = bY
	ca = bZ
	cb = b0
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b6
	ci = b7
	cj = b8
aa:
	aV = 0
	if b9 == aV {
		aX = ca
		g1 = cb
		g2 = cc
		g3 = cd
		g4 = ce
		aY = cf
		g5 = cg
		g6 = ch
		g7 = ci
		g8 = cj
		aZ = aV
		goto a3
	}
	aW = b9
	al = aV
	c9 = cg
	da = ca
	db = cb
	dc = cc
	dd = cd
	de = ce
	df = cf
	dg = ch
	dh = ci
	di = cj
	am = aV
	dj = aV
ab:
	gV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gV {
		goto ac
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gW
	if gW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	if am == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if al == 0 {
		goto C
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gZ {
		goto C
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g0
	if g0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	aX = da
	g1 = db
	g2 = dc
	g3 = dd
	g4 = de
	aY = df
	g5 = c9
	g6 = dg
	g7 = dh
	g8 = di
	aZ = dj
a3:
	if aX == 0 {
		goto D
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < g9 {
		goto D
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ha
	if ha != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aY == 0 {
		goto E
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hb {
		goto E
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hc
	if hc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hd {
		goto F
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he
	if he != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	hf = g7
	hg = g1
	hh = g2
	hi = g3
	hj = g4
	hk = g5
	hl = g6
	hm = g8
a4:
	a0 = hf
	a1 = hk
	a2 = hg
	a3 = hh
	a4 = hi
	a5 = H
	a6 = hj
	a7 = hl
	a8 = hm
	goto a
a5:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto a6
	}
	h3 = m.G8
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, dC, h4)
	a = m.M
	if h5 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	dD = Fn509(m, ct)
	a = m.M
	if dD == 0 {
		goto x
	}
	w = dD
	goto y
g:
	du = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hX = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[16])))
	ct = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[17])))
	hY = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hX, ct, hY)
	a = m.M
	if an == 0 {
		goto a5
	}
	dv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dv {
		w = an
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dv + 1
	w = an
	goto y
U:
	switch l2 + -1 {
	case 0:
		cr = 0
		goto ad
	case 1:
		goto a7
	default:
		goto aT
	}
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dq
	if dq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto e
V:
	cp = 0
	hO = m.G1
	hP = Fn641(m, l3, l1+l2<<2, b+104, cp, b+120, l2, cm, hO+41556, cp)
	a = m.M
	if hP < cp {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dn != 0 {
		cq = dn
		goto a8
	}
	hQ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[18])))
	do = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < do {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = do + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	cq = bk
a8:
	if l2 != 0 {
		p = cq
		goto g
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hR != 0 {
		p = cq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl + 41556
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl + 99017
	hS = m.G26
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = m.Env.PyErr_Format(m, hT, bl+98397, b+80)
	a = m.M
	goto m
W:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dm + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	goto V
aS:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dl {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dl + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	goto W
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ds {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ds + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	if cr != 0 {
		p = cr
		goto g
	}
	hV = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[18])))
	dt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dt {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dt + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	p = bo
	goto g
a7:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dr {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dr + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	cr = bn
	goto ad
aU:
	dw = T + 7679
	goto aV
aW:
	dx = 1
	goto aX
aY:
	dy = T + 99017
	goto aZ
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dE {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dE + 1
bf:
	dF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dF {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dF + 1
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dG {
		goto ae
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dH
	if dH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	U = cv
	dI = b + 104
	ao = cu
	dJ = 2
	goto a1
a2:
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto af
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	dR = 0
	c = m.Env.PySet_New(m, H)
	a = m.M
	if c == 0 {
		W = 0
		a0 = W
		a1 = W
		a2 = W
		a3 = W
		a4 = W
		a5 = H
		a6 = 864
		a7 = W
		a8 = dR
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h8 = m.G22
	if dS == h8 {
		goto bh
	}
	h9 = m.G16
	if dS != h9 {
		goto bi
	}
bh:
	dT = 0
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		k = p
		br = dT
		cw = dT
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dU + 1
	dV = 0
	k = p
	br = dV
	cw = dV
ag:
	bs = 0
	g = bs
	h = bs
	i = bs
	x = cw
	j = bs
G:
	if br != 0 {
		goto bj
	}
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G22
	dX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ib != ic {
		goto bk
	}
	if dX <= x {
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(id+x<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if dY < 1073741824 {
		cz = cx
		d0 = dY
		goto ah
	}
	cA = cx
ai:
	f = cA
	bA = x + 1
bl:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jk = m.G16
	if fI == jk {
		goto bm
	}
	jl = m.G22
	if fI != jl {
		goto bn
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fJ != 5 {
		az = fJ
		goto aj
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fL {
		cW = fK
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fL + 1
	jm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cW = jm
bo:
	bC = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fM {
		cX = cW
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fM + 1
	jn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cX = jn
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fN {
		cY = cX
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fN + 1
	jo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cY = jo
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fO {
		fP = cY
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fO + 1
	jp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fP = jp
br:
	cZ = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fQ <= 1073741823 {
		f0 = fQ
		f1 = bB
		f2 = bC
		f3 = bE
		f4 = bD
		c2 = cZ
		goto ak
	}
	aA = bB
	aB = bC
	aC = bE
	aD = bD
	aE = cZ
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		t = aA
		u = aB
		R = aC
		v = aD
		A = aE
		goto i
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 == 0 {
		gc = f
		gd = aA
		ge = aB
		gf = aC
		gg = aD
		gh = aE
		goto am
	}
	t = aA
	u = aB
	R = aC
	v = aD
	A = aE
i:
	if j == 0 {
		goto H
	}
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gj
	if gj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gk {
		goto I
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gl
	if gl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if h == 0 {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto K
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	if gq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bK = m.Env.PyObject_VectorcallMethod(m, jG, b+104, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto ao
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if bK != 0 {
		goto bt
	}
	bL = 0
	bO = k
	bP = bL
	bQ = bL
	bR = A
	bS = v
	bT = u
	bU = 866
	bV = bL
	bW = t
	bX = bL
L:
	gS = 0
	aI = bO
	aJ = bP
	aK = c
	aL = bQ
	aM = bR
	aN = bS
	aO = bT
	aP = bU
	aQ = bV
	aR = bW
	aS = gS
	aT = gS
	aU = bX
j:
	aW = aI
	al = aJ
	c9 = aK
	da = aL
	db = aM
	dc = aN
	dd = aO
	de = aP
	df = aQ
	dg = aR
	dh = aS
	di = aT
	am = aU
	dj = 0
	goto ab
M:
	c8 = 0
	bY = k
	ak = f
	bZ = c6
	b0 = g
	b1 = h
	b2 = i
	b3 = c7
	b4 = c8
	b5 = c
	b6 = j
	b7 = c8
	b8 = c8
	goto A
bi:
	bq = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bq == 0 {
		ap = 0
		a0 = ap
		a1 = c
		a2 = ap
		a3 = ap
		a4 = ap
		a5 = H
		a6 = 865
		a7 = ap
		a8 = dR
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ia)+112))
	if dW != 0 {
		k = bq
		br = dW
		cw = -1
		goto ag
	}
	B = 0
	bO = bq
	bP = B
	bQ = B
	bR = B
	bS = B
	bT = B
	bU = 865
	bV = B
	bW = B
	bX = B
	goto L
bu:
	bO = k
	bP = aj
	bQ = ah
	bR = g
	bS = h
	bT = i
	bU = 865
	bV = c5
	bW = j
	bX = ai
	goto L
ap:
	gQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gQ {
		goto aq
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gR
	if gR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aq:
	aW = k
	al = gO
	c9 = c
	da = gL
	db = g
	dc = h
	dd = i
	de = 865
	df = gM
	dg = j
	dh = 0
	di = 0
	am = gN
	dj = gP
	goto ab
b:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto ar
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	jL = Fn512(m)
	a = m.M
	if jL != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	jM = m.G1
	jN = m.G39
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, jM+49410, b+64)
	a = m.M
bv:
	c5 = 0
	if E == c5 {
		goto bu
	}
	gL = ah
	gM = c5
	gN = ai
	gO = aj
	gP = 0
	goto ap
bw:
	c4 = 0
	b9 = k
	ca = 0
	cb = A
	cc = v
	cd = u
	ce = gI
	cf = c4
	cg = c
	ch = t
	ci = c4
	cj = c4
	goto aa
h:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	q = m.Env.PySequence_List(m, c)
	a = m.M
	if q != 0 {
		goto bx
	}
	d5 = 0
	a0 = d5
	a1 = c
	a2 = g
	a3 = h
	a4 = i
	a5 = H
	a6 = 869
	a7 = j
	a8 = d5
	goto a
bj:
	d1 = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if d1 != 0 {
		f = d1
		bA = x
		goto bl
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto h
	}
	ie = m.G37
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = Fn507(m, d2, ig)
	a = m.M
	if ih != 0 {
		goto by
	}
	bt = 0
	bO = k
	bP = bt
	bQ = bt
	bR = g
	bS = h
	bT = i
	bU = 865
	bV = bt
	bW = j
	bX = bt
	goto L
ah:
	*(*int32)(unsafe.Add(a, uint32(cz))) = d0 + 1
	cA = cz
	goto ai
bk:
	if dX <= x {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k+16+x<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dZ {
		cA = cy
		goto ai
	}
	cz = cy
	d0 = dZ
	goto ah
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bx:
	d6 = 0
	ii = m.Env.PyList_Sort(m, q)
	a = m.M
	if !(d6 <= ii) {
		aq = 0
		aI = q
		aJ = aq
		aK = c
		aL = aq
		aM = g
		aN = h
		aO = i
		aP = 869
		aQ = aq
		aR = j
		aS = aq
		aT = aq
		aU = d6
		goto j
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	C = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == C {
		ac = C
		ax = C
		ad = C
		ae = C
		ay = C
		goto k
	}
	ij = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[20])))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		bu = cB
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[20])))
	bu = il
bz:
	n = m.Env.PySequence_List(m, q)
	a = m.M
	if n != 0 {
		goto bA
	}
	ea = 0
	ec = ea
	ed = ea
bB:
	ee = 0
	ac = bu
	ax = ee
	ad = ec
	ae = ed
	ay = ee
k:
	Fn467(m, ax)
	a = m.M
	Fn467(m, ay)
	a = m.M
	fH = 870
	cV = 0
	if ac == cV {
		b9 = l
		ca = ad
		cb = g
		cc = h
		cd = i
		ce = fH
		cf = ae
		cg = q
		ch = j
		ci = C
		cj = cV
		goto aa
	}
	bY = l
	ak = ac
	bZ = ad
	b0 = g
	b1 = h
	b2 = i
	b3 = fH
	b4 = ae
	b5 = q
	b6 = j
	b7 = C
	b8 = cV
	goto A
bC:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
	if ar == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	in = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= in {
		goto bD
	}
	ef = 0
	bw = bu
	au = ef
	av = ef
bE:
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eE {
		goto au
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	if eF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	eG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eG {
		goto av
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eH
	if eH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
av:
	if au == 0 {
		goto O
	}
	eI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eI {
		goto O
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eJ
	if eJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	if av == 0 {
		goto P
	}
	eK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eK {
		goto P
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eL
	if eL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	eM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iN = m.G22
	if eM == iN {
		goto bF
	}
	iO = m.G16
	if eM != iO {
		goto bG
	}
bF:
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		eO = 0
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eN + 1
	eO = 0
bH:
	eQ = 0
	r = p
	cK = eO
bI:
	y = eQ
	z = 0
Q:
	if cK != 0 {
		goto bJ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iR = m.G22
	eR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if iQ != iR {
		goto bK
	}
	if eR <= y {
		goto l
	}
	iS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(iS+y<<2)))
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if eS < 1073741824 {
		eU = eS
		cN = cL
		goto aw
	}
	cO = cL
ax:
	bz = y + 1
	e = cO
bL:
	if z == 0 {
		goto R
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	iW = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[21])))
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if e3 == 0 {
		goto bM
	}
	iY = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, e, e2)
	a = m.M
	J = iY
bN:
	if J != 0 {
		goto bO
	}
	cT = 872
	cU = 0
ay:
	fx = 0
	fy = fx
	fz = fx
	fA = cT
	fB = cU
bP:
	aI = r
	aJ = fy
	aK = q
	aL = fz
	aM = g
	aN = h
	aO = i
	aP = fA
	aQ = 0
	aR = j
	aS = l
	aT = e
	aU = fB
	goto j
bA:
	eb = 0
	im = m.Env.PyList_Sort(m, n)
	a = m.M
	if eb <= im {
		goto bC
	}
	ec = eb
	ed = n
	goto bB
bD:
	bv = 0
	cC = bu
	cD = bv
	cE = bv
	cG = bv
	cH = bv
	d = cC
	as = cD
	at = cE
	cF = cG
	eg = cH
bQ:
	io = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = *(*int32)(unsafe.Add(a, uint32(io+cF)))
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eh + 1
bR:
	if at == 0 {
		goto S
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bS:
	if as == 0 {
		goto T
	}
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ip = m.G11
	iq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[22])))
	if en != ip {
		goto bT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI&1 == 0 {
		goto bU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eo {
		Z = X
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eo + 1
	Z = X
az:
	et = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aA:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = m.G11
	iB = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[22])))
	if ev != iA {
		goto bV
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cJ&1 == 0 {
		goto bW
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ew {
		I = aa
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ew + 1
	I = aa
aB:
	iL = m.Env.PyDict_SetItem(m, l, D, I)
	a = m.M
	if iL == 0 {
		goto bX
	}
	ac = Z
	ax = d
	ad = n
	ae = I
	ay = D
	goto k
bY:
	bw = Z
	au = d
	av = D
	goto bE
c:
	if Y != 0 {
		Z = Y
		goto az
	}
	ac = d
	ax = d
	ad = n
	ae = 0
	ay = D
	goto k
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ep != 0 {
		goto b0
	}
	es = er
b1:
	iz = m.Env.PyLong_FromLong(m, es+1)
	a = m.M
	Y = iz
	goto c
bT:
	iw = m.G12
	if en != iw {
		goto b2
	}
	jV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ix = m.Env.PyFloat_FromDouble(m, base.F64_add(jV, float64(1)))
	a = m.M
	Y = ix
	goto c
bU:
	ep = cI & 2
	eq = int32(uint32(cI) >> 3)
	if eq == 1 {
		goto bZ
	}
	if eq != 2 {
		goto b3
	}
	jR = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jS = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hI = jR<<30 | jS
	if ep != 0 {
		goto b4
	}
	hJ = hI
b5:
	ir = m.Env.PyLong_FromLongLong(m, hJ+1)
	a = m.M
	Y = ir
	goto c
b3:
	is = m.G11
	it = *(*int32)(unsafe.Add(a, uint32(is)+48))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	Y = iv
	goto c
b4:
	hJ = 0 - hI
	goto b5
b2:
	iy = m.Env.PyNumber_Add(m, d, X)
	a = m.M
	Y = iy
	goto c
b0:
	es = 0 - er
	goto b1
d:
	if ab != 0 {
		I = ab
		goto aB
	}
	ac = Z
	ax = d
	ad = n
	ae = 0
	ay = D
	goto k
b6:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ex != 0 {
		goto b7
	}
	eA = ez
b8:
	iK = m.Env.PyLong_FromLong(m, eA+1)
	a = m.M
	ab = iK
	goto d
bV:
	iH = m.G12
	if ev != iH {
		goto b9
	}
	jW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	iI = m.Env.PyFloat_FromDouble(m, base.F64_add(jW, float64(1)))
	a = m.M
	ab = iI
	goto d
bW:
	ex = cJ & 2
	ey = int32(uint32(cJ) >> 3)
	if ey == 1 {
		goto b6
	}
	if ey != 2 {
		goto ca
	}
	jT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	hK = jT<<30 | jU
	if ex != 0 {
		goto cb
	}
	hL = hK
cc:
	iC = m.Env.PyLong_FromLongLong(m, hL+1)
	a = m.M
	ab = iC
	goto d
ca:
	iD = m.G11
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+48))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	ab = iG
	goto d
cb:
	hL = 0 - hK
	goto cc
b9:
	iJ = m.Env.PyNumber_Add(m, d, aa)
	a = m.M
	ab = iJ
	goto d
b7:
	eA = 0 - ez
	goto b8
bX:
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	eD = eg + 1
	iM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eD < iM {
		cC = Z
		cD = d
		cE = D
		cG = cF + 4
		cH = eD
		d = cC
		as = cD
		at = cE
		cF = cG
		eg = cH
		goto bQ
	}
	goto bY
bG:
	bx = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bx == 0 {
		hf = l
		hg = g
		hh = h
		hi = i
		hj = 871
		hk = q
		hl = j
		hm = 0
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(iP)+112))
	if eP != 0 {
		eQ = -1
		r = bx
		cK = eP
		goto bI
	}
	aw = 0
	aI = bx
	aJ = aw
	aK = q
	aL = aw
	aM = g
	aN = h
	aO = i
	aP = 871
	aQ = aw
	aR = j
	aS = l
	aT = aw
	aU = aw
	goto j
aD:
	bY = r
	ak = fE
	bZ = fF
	b0 = g
	b1 = h
	b2 = i
	b3 = fG
	b4 = 0
	b5 = q
	b6 = j
	b7 = l
	b8 = e
	goto A
aE:
	fE = fC
	fF = 0
	fG = fD
	goto aD
cd:
	fy = 0
	fz = cQ
	fA = cR
	fB = cS
	goto bP
l:
	eX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eX {
		goto aF
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eY
	if eY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aF:
	eZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eZ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eZ + 1
ce:
	a9 = l
	ba = l
	bb = q
	S = b
	bc = g
	bd = h
	be = i
	bf = H
	bg = j
	bh = z
	goto X
bJ:
	eV = m.T0[cK].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if eV != 0 {
		bz = y
		e = eV
		goto bL
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	iT = m.G37
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn507(m, eW, iU)
	a = m.M
	if iV != 0 {
		goto cf
	}
	by = 0
	aI = r
	aJ = by
	aK = q
	aL = by
	aM = g
	aN = h
	aO = i
	aP = 871
	aQ = by
	aR = j
	aS = l
	aT = z
	aU = by
	goto j
aw:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eU + 1
	cO = cN
	goto ax
bK:
	if eR <= y {
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r+16+y<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eT {
		cO = cM
		goto ax
	}
	eU = eT
	cN = cM
	goto aw
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bM:
	iZ = m.Env.PyObject_GetAttr(m, e, e2)
	a = m.M
	J = iZ
	goto bN
bO:
	K = Fn491(m, l, J)
	a = m.M
	if K == 0 {
		fC = J
		fD = 872
		goto aE
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto aG
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	i0 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[23])))
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(i1)+76))
	if e7 == 0 {
		goto cg
	}
	i2 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, e, e6, K)
	a = m.M
	e8 = i2
ch:
	e9 = 0
	if e9 <= e8 {
		goto ci
	}
	cQ = K
	cR = 872
	cS = e9
aH:
	goto cd
cg:
	i3 = m.Env.PyObject_SetAttr(m, e, e6, K)
	a = m.M
	e8 = i3
	goto ch
ci:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aI
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	i4 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[24])))
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+72))
	if fd == 0 {
		goto cj
	}
	i6 = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, e, fc)
	a = m.M
	L = i6
ck:
	fe = 873
	cP = 0
	if L == cP {
		cT = fe
		cU = cP
		goto ay
	}
	N = Fn491(m, l, L)
	a = m.M
	if N == 0 {
		cQ = L
		cR = fe
		cS = cP
		goto aH
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aJ:
	i8 = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[25])))
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(i9)+76))
	if fi == 0 {
		goto cl
	}
	ja = m.T0[fi].(func(*base.Module, int32, int32, int32) int32)(m, e, fh, N)
	a = m.M
	fj = ja
cm:
	fk = 0
	if fk <= fj {
		goto cn
	}
	fE = N
	fF = fk
	fG = 873
	goto aD
cj:
	i7 = m.Env.PyObject_GetAttr(m, e, fc)
	a = m.M
	L = i7
	goto ck
cl:
	jb = m.Env.PyObject_SetAttr(m, e, fh, N)
	a = m.M
	fj = jb
	goto cm
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aK
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aK:
	jc = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[26])))
	jd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fo == 0 {
		goto co
	}
	je = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, e, fn)
	a = m.M
	O = je
cp:
	if O != 0 {
		goto cq
	}
	cT = 874
	cU = 0
	goto ay
co:
	jf = m.Env.PyObject_GetAttr(m, e, fn)
	a = m.M
	O = jf
	goto cp
cq:
	P = Fn491(m, l, O)
	a = m.M
	if P == 0 {
		fC = O
		fD = 874
		goto aE
	}
	fp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fp {
		goto aL
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fq
	if fq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	jg = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[27])))
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(jh)+76))
	if fs == 0 {
		goto cr
	}
	ji = m.T0[fs].(func(*base.Module, int32, int32, int32) int32)(m, e, fr, P)
	a = m.M
	ft = ji
cs:
	fu = 0
	if fu <= ft {
		goto ct
	}
	cQ = P
	cR = 874
	cS = fu
	goto aH
cr:
	jj = m.Env.PyObject_SetAttr(m, e, fr, P)
	a = m.M
	ft = jj
	goto cs
ct:
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		y = bz
		z = e
		goto Q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw != 0 {
		y = bz
		z = e
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	y = bz
	z = e
	goto Q
am:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	t = gd
	u = ge
	R = gf
	v = gg
	A = gh
	goto i
cu:
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		goto aM
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aM:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(jy)+112))
	E = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if E != 0 {
		goto cv
	}
	bJ = 0
	ah = bJ
	aG = jx + 26280
	ai = bJ
	aj = bJ
	aH = bJ
	goto b
aN:
	c6 = 0
	c7 = 865
	goto M
bn:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if o != 0 {
		goto cu
	}
	goto aN
ak:
	*(*int32)(unsafe.Add(a, uint32(c2))) = f0 + 1
	aA = f1
	aB = f2
	aC = f3
	aD = f4
	aE = c2
	goto al
cw:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fV {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fV + 1
cx:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fW {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fW + 1
cy:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fX {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fX + 1
cz:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fY + 1
cA:
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= fZ {
		aA = bF
		aB = bG
		aC = bI
		aD = bH
		aE = c1
		goto al
	}
	f0 = fZ
	f1 = bF
	f2 = bG
	f3 = bI
	f4 = bH
	c2 = c1
	goto ak
aj:
	if az < 6 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	jq = m.G1
	jr = m.G39
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+98481, b+32)
	a = m.M
	goto aN
bm:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fR == 5 {
		goto cw
	}
	az = fR
	goto aj
cB:
	c0 = 0
	fS = 865
	if az < c0 {
		c6 = c0
		c7 = fS
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	fT = m.G1
	if az == 1 {
		goto cC
	}
	fU = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fT + fU
	ju = m.G39
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fT+49410, b+48)
	a = m.M
	c6 = c0
	c7 = fS
	goto M
cC:
	fU = 99017
	goto cD
cv:
	jz = m.G1
	c3 = 0
	F = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if F == 0 {
		f9 = 0
		ah = c3
		aG = jz + 99017
		ai = f9
		aj = f9
		aH = 1
		goto b
	}
	jA = m.G1
	Q = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if Q == 0 {
		ah = c3
		aG = jA + 26280
		ai = F
		aj = 0
		aH = 2
		goto b
	}
	jB = m.G1
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ag == 0 {
		ah = c3
		aG = jB + 26280
		ai = F
		aj = Q
		aH = 3
		goto b
	}
	jC = m.G1
	aF = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aF == 0 {
		ah = ag
		aG = jC + 26280
		ai = F
		aj = Q
		aH = 4
		goto b
	}
	jD = m.T0[af].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	jE = Fn639(m, jD, 5)
	a = m.M
	if !(0 <= jE) {
		gL = ag
		gM = aF
		gN = F
		gO = Q
		gP = o
		goto ap
	}
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ga {
		t = E
		u = F
		R = ag
		v = Q
		A = aF
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gb
	if gb != 0 {
		t = E
		u = F
		R = ag
		v = Q
		A = aF
		goto i
	}
	gc = o
	gd = E
	ge = F
	gf = ag
	gg = Q
	gh = aF
	goto am
bt:
	gw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gw {
		goto aO
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx
	if gx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aO:
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bM = m.Env.PyObject_VectorcallMethod(m, jI, b+104, int32(-2147483646), int32(0))
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto aP
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	if bM != 0 {
		goto cF
	}
	gI = 867
cG:
	goto bw
cF:
	gB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aQ:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gD + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bN = m.Env.PyObject_VectorcallMethod(m, jK, b+104, int32(-2147483646), int32(0))
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	if bN == 0 {
		gI = 868
		goto cG
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gG {
		g = A
		h = v
		i = u
		x = bA
		j = t
		goto G
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gH
	if gH != 0 {
		g = A
		h = v
		i = u
		x = bA
		j = t
		goto G
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	g = A
	h = v
	i = u
	x = bA
	j = t
	goto G
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fq, b, P, fr, ar, aP, aQ, bH, aR, bI, aS, bJ, aT, bK, aU, bL int32
	var aV, bM, aW, bN, aX, bO, aY, bP, aZ, bQ, a0, fs, ft, bR, fu, as int32
	var bS, Q, bT, fv, bU, fw, bV, R, bW, fx, bX, fy, bY, S, bZ, fz int32
	var b0, fA, b1, T, b2, fB, b3, fC, b4, U, b5, fD, b6, fE, b7, V int32
	var fF, a1, fG, a2, fH, a3, fI, a4, b8, a5, b9, a6, ca, a7, cb, a8 int32
	var cc, a9, cd, ba, ce, bb, cf, bc, cg, bd, ch, ci, fJ, at, cj, be int32
	var ck, fK, cl, fL, cm, bf, cn, fM, co, fN, cp, bg, cq, fO, cr, fP int32
	var cs, bh, ct, fQ, cu, fR, cv, bi, cw, fS, cx, fT, cy, Z, fU, cz int32
	var cA, fV, fW, fX, d, C, D, E, F, G, fY, fZ, h, c, cB, cC int32
	var f0, bj, f1, aa, cD, cE, f2, f3, f4, cF, n, f5, f6, bk, bl, cG int32
	var cH, cI, cJ, ab, W, cK, cL, au, cM, cN, cO, cP, cQ, cR, f7, ac int32
	var f8, f9, bm, ga, gb, gc, gd, cS, o, ge, gf, gg, gh, gi, bn, cT int32
	var cU, cV, cW, gj, bo, gk, ad, cX, cY, gl, gm, gn, cZ, gp, ae, gq int32
	var gr, bp, gs, gt, gu, gv, c0, p, gw, gx, gy, gz, gA, bq, c1, c2 int32
	var c3, c4, gB, br, gC, af, c5, c6, gD, gE, gF, c7, gG, ag, gH, gI int32
	var bs, gJ, gK, gL, gM, c8, q, gN, gO, gP, gQ, gR, bt, c9, da, db int32
	var dc, dd, gS, gT, av, de, df, dg, dh, bu, di, aw, gU, ah, gV, gW int32
	var bv, gX, gY, gZ, g0, dj, r, g1, g2, g3, g4, g5, bw, dk, dl, dm int32
	var g6, g7, g8, dn, do, dp, ai, dq, g9, dr, ha, ds, hb, hc, i, hd int32
	var dt, he, du, bx, hf, hg, dv, hh, hi, hj, hk, dw, ax, dx, dy, dz int32
	var dA, s, t, dB, dC, u, hl, dD, hm, dE, hn, ho, v, dF, dG, hp int32
	var hq, by, bz, dH, dI, dJ, dK, X, H, dL, dM, hr, dN, hs, I, dO int32
	var k, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, ht, hu int32
	var ay, d2, d3, d4, d5, w, hv, d6, hw, d7, hx, hy, j, d8, d9, hz int32
	var ea, hA, eb, hB, hC, x, hD, ec, hE, ed, hF, hG, y, ee, ef, hH int32
	var hI, az, J, eg, eh, ei, ej, hJ, ek, bA, hK, el, em, K, aj, ak int32
	var en, eo, l, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, hL int32
	var hM, aA, eB, eC, eD, eE, aB, aC, g, eF, hN, hO, aD, eG, eH, eI int32
	var eJ, hP, hQ, hR, eK, hS, bB, hT, al, eL, eM, hU, hV, hW, eN, z int32
	var hX, hY, bC, bD, eO, eP, eQ, eR, Y, eS, am, eT, aE, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, aF, an, ao, aG, e7, e8 int32
	var aH, aI, aJ, L, N, O, e9, fa, A, B, fb, fc, fd, fe, e, f int32
	var ff, ap, bE, fg, fh, bF, aK, fi, fj, fk, aL, aM, hZ, h0, h1, aN int32
	var bG, aO, fl, fm, fn, fo, fp int32
	var aq, h2, h3, h4, h5, h6 int64
	_, _, _ = fU, fX, h1
	fq = m.G0
	b = fq - 160
	m.G0 = b
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	h2 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h6
	if l3 == 0 {
		goto A
	}
	ar = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < ar {
		aN = ar
		goto m
	}
	if aP == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 9098
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 26280
	fU = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aP
	}
	cz = Z + 7019
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if l2 < 4 {
		goto aR
	}
	cA = 10
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	fV = m.G26
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, Z+98397, b)
	a = m.M
	aN = 0
m:
	bG = aN
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(b+112+bG)))
	if aO == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	fn = bG + 4
	if fn != 40 {
		bG = fn
		goto aT
	}
	fo = m.G1
	Fn1886(m, fo+9077, 220, fo+2462)
	a = m.M
	fp = 0
aU:
	m.G0 = b + 160
	return fp
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 9098
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM + 26280
	hZ = m.G26
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, aM+98397, b+32)
	a = m.M
	aN = ar
	goto m
c:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[35])))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[36])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bj, f1)
	a = m.M
	if aa == 0 {
		goto aW
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		n = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD + 1
	n = aa
L:
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G32
	if f5 == f6 {
		goto aX
	}
	ab = n
	W = 0
	cK = b + 64 | 4
	cL = -2147483644
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	au = Fn1885(m, ab, cK, cL)
	a = m.M
	if W == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto M
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	if au != 0 {
		goto aZ
	}
	e = c
	f = 223
a:
	ff = m.G1
	Fn1886(m, ff+9077, f, ff+2462)
	a = m.M
	ap = e
	bE = 0
N:
	fg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	bF = 0
a0:
	aK = *(*int32)(unsafe.Add(a, uint32(b+112+bF)))
	if aK == 0 {
		goto p
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fi {
		goto p
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj
	if fj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	fk = bF + 4
	if fk != 40 {
		bF = fk
		goto a0
	}
	fp = bE
	goto aU
A:
	switch l2 + -4 {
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
		goto a1
	default:
		goto aO
	}
B:
	a0 = 0
	fs = m.G1
	ft = Fn1932(m, l3, l1+l2<<2, b+64, a0, b+112, l2, aP, fs+9098, a0)
	a = m.M
	if ft < a0 {
		aN = ar
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bR != 0 {
		Q = bR
		goto a2
	}
	fu = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[34])))
	bS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	Q = as
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bT != 0 {
		R = bT
		goto a4
	}
	fv = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < bU {
		goto a5
	}
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(fw))) = bU + 1
a5:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bV
	R = bV
a4:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bW != 0 {
		S = bW
		goto a6
	}
	fx = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < bX {
		goto a7
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = bX + 1
a7:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	S = bY
a6:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bZ != 0 {
		T = bZ
		goto a8
	}
	fz = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b0 {
		goto a9
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b0 + 1
a9:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	T = b1
a8:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b2 != 0 {
		U = b2
		goto ba
	}
	fB = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < b3 {
		goto bb
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = b3 + 1
bb:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b4
	U = b4
ba:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b5 != 0 {
		V = b5
		goto bc
	}
	fD = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < b6 {
		goto bd
	}
	fE = m.G5
	*(*int32)(unsafe.Add(a, uint32(fE))) = b6 + 1
bd:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	V = b7
bc:
	if 3 < uint32(l2) {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fF != 0 {
		goto be
	}
	aL = l2
	goto f
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bQ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bQ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	goto B
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bP {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bP + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	goto C
E:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bO + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	goto D
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bN {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bN + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	goto E
G:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bM {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	goto F
H:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bL + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	goto G
I:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aT
	goto H
J:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bJ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bJ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	goto I
K:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bI {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bI + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	goto J
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aQ
	goto K
be:
	a1 = l2 + 1
	if a1 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b+112+a1<<2)))
	if fG == 0 {
		aL = a1
		goto f
	}
	a2 = l2 + 2
	if a2 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b+112+a2<<2)))
	if fH == 0 {
		aL = a2
		goto f
	}
	a3 = l2 + 3
	if a3 == 4 {
		d = Q
		C = V
		D = R
		E = S
		F = T
		G = U
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b+112+a3<<2)))
	if fI == 0 {
		aL = a3
		goto f
	}
	d = Q
	C = V
	D = R
	E = S
	F = T
	G = U
	goto c
P:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ce {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ce + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cg + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ch {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ch + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	ci = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ci != 0 {
		be = ci
		goto bt
	}
	fJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[34])))
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	be = at
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ck != 0 {
		bf = ck
		goto bv
	}
	fK = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cl {
		goto bw
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cl + 1
bw:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm
	bf = cm
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cn != 0 {
		bg = cn
		goto bx
	}
	fM = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < co {
		goto by
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = co + 1
by:
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	bg = cp
bx:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq != 0 {
		bh = cq
		goto bz
	}
	fO = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < cr {
		goto bA
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = cr + 1
bA:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	bh = cs
bz:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ct != 0 {
		bi = ct
		goto bB
	}
	fQ = m.G5
	cu = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < cu {
		goto bC
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = cu + 1
bC:
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv
	bi = cv
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cw != 0 {
		d = be
		C = cw
		D = bf
		E = bg
		F = bh
		G = bi
		goto c
	}
	fS = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cx {
		goto bD
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = cx + 1
bD:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cy
	d = be
	C = cy
	D = bf
	E = bg
	F = bh
	G = bi
	goto c
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cd + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	goto P
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cc {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	goto Q
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cb {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cb + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	goto R
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ca {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ca + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	goto S
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b9 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b9 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	goto T
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b8 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	goto U
aP:
	cz = Z + 7679
	goto aQ
aR:
	cA = 4
	goto aS
aW:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto V
	}
	f2 = m.G8
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cE, f3)
	a = m.M
	if f4 != 0 {
		goto bK
	}
	e = c
	f = 223
	goto a
V:
	cF = Fn1892(m, bj)
	a = m.M
	if cF != 0 {
		n = cF
		goto L
	}
	e = c
	f = 223
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aX:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cG + 1
bL:
	cH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cH + 1
bM:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ab = bk
	W = bl
	cK = b + 64
	cL = 5
	goto aY
aZ:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cQ {
		goto X
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cR
	if cR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	f7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[34])))
	f8 = m.G5
	if ac != f8 {
		goto bN
	}
	f9 = m.G5
	if d != f9 {
		goto g
	}
q:
	cW = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[35])))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[37])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ad == 0 {
		goto bO
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		w = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cX + 1
	w = ad
Y:
	hv = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[38])))
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if d7 == 0 {
		goto bP
	}
	hx = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, w, d6)
	a = m.M
	j = hx
bQ:
	if j != 0 {
		goto bR
	}
	e5 = w
	e6 = 0
bS:
	aF = e5
	an = 225
	ao = e6
bT:
	aG = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		aH = aG
		aI = an
		aJ = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	if ao != 0 {
		L = aG
		N = an
		O = ao
		goto e
	}
	A = aG
	B = an
h:
	if A == 0 {
		e = c
		f = B
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		e = c
		f = B
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		e = c
		f = B
		goto a
	}
	fd = A
	fe = B
bU:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	e = c
	f = fe
	goto a
e:
	e9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e9 {
		A = L
		B = N
		goto h
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fa
	if fa != 0 {
		A = L
		B = N
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	A = L
	B = N
	goto h
r:
	if aJ == 0 {
		A = aH
		B = aI
		goto h
	}
	L = aH
	N = aI
	O = aJ
	goto e
s:
	e = g
	f = 239
	goto a
bV:
	L = y
	N = 225
	O = j
	goto e
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e3 {
		goto Z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e4
	if e4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	L = y
	N = 225
	O = az
	goto e
b:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eF + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aD = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483646), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if aD != 0 {
		goto bY
	}
	e = g
	f = 237
	goto a
i:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	g = aC
	goto b
bZ:
	gp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[40])))
	gq = m.G5
	if ae != gq {
		goto b0
	}
	gr = m.G5
	if d != gr {
		goto j
	}
t:
	c4 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[35])))
	br = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[37])))
	gC = *(*int32)(unsafe.Add(a, uint32(br)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gB, br, gC)
	a = m.M
	if af == 0 {
		goto b1
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c5 {
		u = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c5 + 1
	u = af
ab:
	hl = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[41])))
	hm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dE == 0 {
		goto b2
	}
	hn = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, u, dD)
	a = m.M
	v = hn
b3:
	if v != 0 {
		goto b4
	}
	aF = u
	an = 231
	ao = 0
	goto bT
ac:
	if cV == 0 {
		goto bZ
	}
	goto q
g:
	cS = 224
	o = m.Env.PyObject_RichCompare(m, d, ac, int32(2))
	a = m.M
	if o == 0 {
		e = c
		f = cS
		goto a
	}
	ge = m.G33
	if o == ge {
		goto ad
	}
	gf = m.G34
	if o == gf {
		goto ad
	}
	gg = m.G5
	if o != gg {
		goto b5
	}
ad:
	gh = m.G33
	bn = base.B2i32(o == gh)
b6:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ae:
	if bn < 0 {
		e = c
		f = cS
		goto a
	}
	cV = bn
	goto ac
bN:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G12
	if bm == ga {
		goto g
	}
	gb = m.G11
	if bm != gb {
		goto b7
	}
	if d == ac {
		goto q
	}
	goto g
b7:
	gc = m.G15
	if bm != gc {
		goto g
	}
	if d == ac {
		goto q
	}
	gd = m.Env.PyUnicode_Equal(m, d, ac)
	a = m.M
	cV = base.B2i32(gd != 0)
	goto ac
b5:
	gi = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bn = gi
	goto b6
bO:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	gl = m.G8
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cY, gm)
	a = m.M
	if gn != 0 {
		goto b8
	}
	e = c
	f = 225
	goto a
af:
	cZ = Fn1892(m, bo)
	a = m.M
	if cZ != 0 {
		w = cZ
		goto Y
	}
	e = c
	f = 225
	goto a
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
b9:
	gG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[42])))
	gH = m.G5
	if ag != gH {
		goto ca
	}
	gI = m.G5
	if d != gI {
		goto k
	}
u:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dc + 1
cb:
	dd = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gT, b+64, int32(-2147483646), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto ag
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if av != 0 {
		goto cc
	}
	e = c
	f = 234
	goto a
ah:
	if c3 == 0 {
		goto b9
	}
	goto t
j:
	c0 = 227
	p = m.Env.PyObject_RichCompare(m, d, ae, int32(2))
	a = m.M
	if p == 0 {
		e = c
		f = c0
		goto a
	}
	gw = m.G33
	if p == gw {
		goto ai
	}
	gx = m.G34
	if p == gx {
		goto ai
	}
	gy = m.G5
	if p != gy {
		goto cd
	}
ai:
	gz = m.G33
	bq = base.B2i32(p == gz)
ce:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c1 {
		goto aj
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c2
	if c2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	if bq < 0 {
		e = c
		f = c0
		goto a
	}
	c3 = bq
	goto ah
b0:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G12
	if bp == gs {
		goto j
	}
	gt = m.G11
	if bp != gt {
		goto cf
	}
	if d == ae {
		goto t
	}
	goto j
cf:
	gu = m.G15
	if bp != gu {
		goto j
	}
	if d == ae {
		goto t
	}
	gv = m.Env.PyUnicode_Equal(m, d, ae)
	a = m.M
	c3 = base.B2i32(gv != 0)
	goto ah
cd:
	gA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bq = gA
	goto ce
b1:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto ak
	}
	gD = m.G8
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c6, gE)
	a = m.M
	if gF != 0 {
		goto cg
	}
	e = c
	f = 231
	goto a
ak:
	c7 = Fn1892(m, br)
	a = m.M
	if c7 != 0 {
		u = c7
		goto ab
	}
	e = c
	f = 231
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ch:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		aw = bu
		goto ci
	}
	di = bu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	aw = di
ci:
	gU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[45])))
	gV = m.G5
	if ah != gV {
		goto cj
	}
	gW = m.G5
	if d != gW {
		goto l
	}
	ai = aw
v:
	if 1073741823 < ai {
		goto w
	}
	dq = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g9 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[44])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if ds == 0 {
		goto ck
	}
	hb = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, c, dr)
	a = m.M
	i = hb
cl:
	if i != 0 {
		goto cm
	}
	e = c
	f = 236
	goto a
al:
	if db == 0 {
		goto ch
	}
	goto u
k:
	c8 = 233
	q = m.Env.PyObject_RichCompare(m, d, ag, int32(2))
	a = m.M
	if q == 0 {
		e = c
		f = c8
		goto a
	}
	gN = m.G33
	if q == gN {
		goto am
	}
	gO = m.G34
	if q == gO {
		goto am
	}
	gP = m.G5
	if q != gP {
		goto cn
	}
am:
	gQ = m.G33
	bt = base.B2i32(q == gQ)
co:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c9 {
		goto an
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = da
	if da != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if bt < 0 {
		e = c
		f = c8
		goto a
	}
	db = bt
	goto al
ca:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gJ = m.G12
	if bs == gJ {
		goto k
	}
	gK = m.G11
	if bs != gK {
		goto cp
	}
	if d == ag {
		goto u
	}
	goto k
cp:
	gL = m.G15
	if bs != gL {
		goto k
	}
	if d == ag {
		goto u
	}
	gM = m.Env.PyUnicode_Equal(m, d, ag)
	a = m.M
	db = base.B2i32(gM != 0)
	goto al
cn:
	gR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	bt = gR
	goto co
cc:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		g = av
		goto b
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh == 0 {
		aB = c
		aC = av
		goto i
	}
	g = av
	goto b
d:
	dB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dB {
		e = c
		f = t
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dC
	if dC == 0 {
		fd = s
		fe = t
		goto bU
	}
	e = c
	f = t
	goto a
ao:
	if dm == 0 {
		goto cq
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = g6
	goto v
l:
	dj = 235
	r = m.Env.PyObject_RichCompare(m, d, ah, int32(2))
	a = m.M
	if r != 0 {
		goto cr
	}
	s = d
	t = dj
	goto d
cj:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G12
	if bv == gX {
		goto l
	}
	gY = m.G11
	if bv != gY {
		goto cs
	}
	if d == ah {
		ai = aw
		goto v
	}
	goto l
cs:
	gZ = m.G15
	if bv != gZ {
		goto l
	}
	if d == ah {
		ai = aw
		goto v
	}
	g0 = m.Env.PyUnicode_Equal(m, d, ah)
	a = m.M
	dm = base.B2i32(g0 != 0)
	goto ao
cr:
	g1 = m.G33
	if r == g1 {
		goto ap
	}
	g2 = m.G34
	if r == g2 {
		goto ap
	}
	g3 = m.G5
	if r != g3 {
		goto ct
	}
ap:
	g4 = m.G33
	bw = base.B2i32(r == g4)
cu:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	if 0 <= bw {
		dm = bw
		goto ao
	}
	s = d
	t = dj
	goto d
ct:
	g5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	bw = g5
	goto cu
cq:
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[46])))
	dn = Fn1951(m, d, g8)
	a = m.M
	if !(0 <= dn) {
		s = d
		t = 235
		goto d
	}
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
	if dn != 0 {
		goto w
	}
	g = c
	goto b
ck:
	hc = m.Env.PyObject_GetAttr(m, c, dr)
	a = m.M
	i = hc
	goto cl
cm:
	hd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[47])))
	he = *(*int32)(unsafe.Add(a, uint32(i)+4))
	du = *(*int32)(unsafe.Add(a, uint32(he)+64))
	if du == 0 {
		goto cv
	}
	bx = 236
	hf = m.G1
	hg = m.Env.Py_EnterRecursiveCall(m, hf+12836)
	a = m.M
	if hg != 0 {
		s = i
		t = bx
		goto d
	}
	dv = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, i, dt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dv != 0 {
		ax = dv
		goto as
	}
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		s = i
		t = bx
		goto d
	}
	hi = m.G1
	hj = m.G28
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+47128)
	a = m.M
	s = i
	t = bx
	goto d
as:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto at
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		g = ax
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		g = ax
		goto b
	}
	aB = c
	aC = ax
	goto i
cv:
	dw = m.Env.PyObject_Call(m, i, dt, int32(0))
	a = m.M
	if dw != 0 {
		ax = dw
		goto as
	}
	s = i
	t = 236
	goto d
b2:
	ho = m.Env.PyObject_GetAttr(m, u, dD)
	a = m.M
	v = ho
	goto b3
b4:
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	hp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hq = m.G32
	if hp == hq {
		goto cw
	}
	X = v
	H = 0
	dL = b + 64 | 4
	dM = -2147483647
cx:
	hr = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hr
	dN = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	hs = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[48])))
	if I == 0 {
		dW = X
		dX = H
		goto cy
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
cz:
	k = m.Env.PyObject_Vectorcall(m, X, dL, dM, I)
	a = m.M
	if H == 0 {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	dT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dT {
		goto aw
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dU
	if dU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aw:
	if k != 0 {
		goto cA
	}
	dV = 0
	dW = dV
	dX = dV
cy:
	aH = dW
	aI = 231
	aJ = dX
	goto r
cw:
	by = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dH {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dH + 1
cB:
	dI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dI {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dI + 1
cC:
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	X = by
	H = bz
	dL = b + 64
	dM = 2
	goto cx
cA:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d0 + 1
cD:
	d1 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ay = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if ay == 0 {
		e = k
		f = 232
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		g = ay
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 == 0 {
		aB = k
		aC = ay
		goto i
	}
	g = ay
	goto b
bP:
	hy = m.Env.PyObject_GetAttr(m, w, d6)
	a = m.M
	j = hy
	goto bQ
bR:
	d8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d8 {
		goto aA
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d9
	if d9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hz = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[49])))
	hA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eb == 0 {
		goto cE
	}
	hB = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	x = hB
cF:
	if x != 0 {
		goto cG
	}
	L = 0
	N = 225
	O = j
	goto e
cE:
	hC = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	x = hC
	goto cF
cG:
	hD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[50])))
	hE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hE)+72))
	if ed == 0 {
		goto cH
	}
	hF = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, x, ec)
	a = m.M
	y = hF
cI:
	if y == 0 {
		e5 = x
		e6 = j
		goto bS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ee {
		goto aB
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ef
	if ef != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	hH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hI = m.G32
	if hH != hI {
		goto cJ
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eg + 1
cK:
	eh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eh + 1
cL:
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto aC
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ej
	if ej != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	hJ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[51])))
	if ek == 0 {
		goto bW
	}
	em = b + 64
	K = ek
	aj = az
	ak = J
	en = 2
cM:
	eo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eo {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eo + 1
cN:
	l = m.Env.PyObject_Vectorcall(m, aj, em, en, K)
	a = m.M
	if ak == 0 {
		goto y
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto aD
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aE
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto aF
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	if l != 0 {
		goto cO
	}
	e = c
	f = 225
	goto a
cH:
	hG = m.Env.PyObject_GetAttr(m, x, ec)
	a = m.M
	y = hG
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	hK = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[51])))
	if el == bA {
		goto bV
	}
	em = b + 68
	K = el
	aj = j
	ak = bA
	en = -2147483647
	goto cM
cO:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aG
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ez + 1
cP:
	eA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aA = m.Env.PyObject_VectorcallMethod(m, hM, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto aH
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	if aA == 0 {
		e = l
		f = 226
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eD {
		g = aA
		goto b
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eE
	if eE != 0 {
		g = aA
		goto b
	}
	aB = l
	aC = aA
	goto i
bY:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aI
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aI:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[52])))
	hR = m.Env.PyObject_SetItem(m, h, hQ, d)
	a = m.M
	if !(0 <= hR) {
		e = g
		f = 238
		goto a
	}
	eK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[35])))
	bB = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[53])))
	hT = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bB, hT)
	a = m.M
	if al == 0 {
		goto cQ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eL {
		z = al
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eL + 1
	z = al
aJ:
	hX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hY = m.G32
	if hX == hY {
		goto cR
	}
	Y = 0
	eS = b + 64 | 4
	am = z
	eT = -2147483643
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aE = Fn1885(m, am, eS, eT)
	a = m.M
	if Y == 0 {
		goto z
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto aK
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aK:
	if aE == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eY {
		goto aL
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eZ
	if eZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aL:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 <= 1073741823 {
		goto cT
	}
	ap = g
	bE = e0
	goto N
cQ:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto cU
	}
	hU = m.G8
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eM, hV)
	a = m.M
	if hW == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	eN = Fn1892(m, bB)
	a = m.M
	if eN == 0 {
		goto s
	}
	z = eN
	goto aJ
cR:
	bC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eO {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eO + 1
cV:
	eP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eP {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eP + 1
cW:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto aM
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aM:
	Y = bD
	eS = b + 64
	am = bC
	eT = 6
	goto cS
cT:
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	ap = g
	bE = e2
	goto N
}
func Fn3031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hz, b, b5, hA, bG, dj, b6, dk, b7, dl, b8, dm, b9, dn, ca, hB int32
	var hC, cb, do, cc, dp, cd, dq, ce, dr, bH, hD, hE, hF, cf, hG, hH int32
	var ds, dt, cg, du, ch, hI, dv, dw, ci, av, aw, hJ, hK, hL, hM, dx int32
	var dy, c, u, dz, dA, dB, aG, cj, hN, hO, r, dC, dD, hP, aH, hQ int32
	var hR, ck, hS, hT, hU, dE, B, dF, hV, hW, hX, hY, hZ, cl, dG, dH int32
	var dI, h0, aI, dJ, dK, dL, bI, h1, h2, q, dM, dN, S, dO, x, dP int32
	var dQ, dR, dS, dT, dU, h3, ax, dV, h4, h5, dW, E, dX, dY, cm, dZ int32
	var h6, h7, d0, h8, h9, ia, ib, ay, d1, ic, id, aJ, d2, d3, cn, d4 int32
	var d5, d6, y, az, aA, aB, aC, j, k, e, co, cp, cq, cr, cs, ct int32
	var f, ie, d7, ig, d8, ih, ii, s, d9, ij, ik, ea, eb, ec, bJ, il int32
	var ed, ee, cu, im, cv, bK, bL, bM, ef, bN, h, aK, eg, l, v, n int32
	var in, io, eh, ip, cw, ei, cx, ej, cy, ek, cz, el, em, iq, ir, is int32
	var en, eo, it, cA, ep, iu, z, iv, eq, er, iw, ix, T, iy, iz, cB int32
	var cC, es, et, eu, ev, U, ew, aD, ex, iA, V, ey, o, ez, eA, eB int32
	var eC, eD, eE, eF, eG, cD, eH, eI, eJ, iB, eK, iC, eL, iD, iE, eM int32
	var iF, eN, iG, eO, iH, iI, F, iJ, eP, iK, eQ, iL, iM, eR, eS, eT int32
	var eU, G, eV, iN, iO, eW, iP, eX, iQ, iR, eY, eZ, e0, e1, e2, W int32
	var iS, e3, iT, e4, iU, iV, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, C, iW, fg, iX, fh, iY, iZ, fi, i0, i1, aE, fj, i2, i3, i4 int32
	var fk, fl, i5, fm, fn, i6, i7, bO, fo, fp, fq, fr, fs, ft, fu, fv int32
	var cE, cF, cG, cH, X, Y, p, aF, fw, i8, i9, fx, fy, bP, fz, ja int32
	var fA, cI, fB, fC, aL, jb, jc, jd, je, cJ, fD, fE, fF, jf, jg, jh int32
	var bQ, fG, cK, fH, cL, fI, fJ, aM, aN, fK, fL, t, fM, fN, ji, cM int32
	var Z, aO, fO, jj, jk, fP, fQ, fR, fS, fT, i, d, fU, fV, fW, fX int32
	var fY, fZ, jl, jm, A, f0, f1, f2, f3, f4, f5, jn, jo, w, f6, cN int32
	var f7, f8, f9, jp, jq, jr, js, cO, ga, gb, cP, gc, gd, ge, g, gf int32
	var gg, gh, bR, gi, jt, ju, gj, gk, gl, bS, gm, jv, jw, gn, gp, gq int32
	var gr, gs, gt, bT, gu, gv, gw, jx, gx, gy, jy, jz, jA, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, gz, c4, c5, c6, c7 int32
	var c8, gA, gB, gC, gD, gE, gF, gG, gH, bU, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, gI, gJ, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, gK, gL int32
	var H, I, J, K, L, N, O, P, Q, R, c9, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, gM, gN, al, am, an, ao, ap, aq, ar, as int32
	var at, au, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var da, db, dc, dd, de, df, dg, dh, di, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, g2, bw, bx, D, by, bz, bA, bB, bV, bC, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bW, hh, hi, bX, hj, hk int32
	var bY, hl, hm, bZ, hn, ho, bD, b0, jB, jC, jD, b1, hp, hq, b2, hr int32
	var hs, b3, ht, hu, b4, hv, hw, hx, bE, bF int32
	var hy, jE, jF int64
	_, _, _, _, _, _ = hF, ib, je, jh, jA, jD
	hz = m.G0
	b = hz - 176
	m.G0 = b
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	b5 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hA
	jE = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jF
	if l3 == 0 {
		goto S
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto h
	}
	if bG == 0 {
		goto S
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aQ
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto aR
	default:
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH + 7893
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH + 26280
	hD = m.G26
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, bH+98397, b+64)
	a = m.M
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b2 == 0 {
		goto t
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hr {
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hs
	if hs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b3 == 0 {
		goto u
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ht {
		goto u
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hu
	if hu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b4 == 0 {
		goto v
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hv {
		goto v
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hw
	if hw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
v:
	hx = m.G1
	Fn2814(m, hx+7870, 1147, hx+3024)
	a = m.M
	bE = b
	bF = 0
j:
	m.G0 = bE + 176
	return bF
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b1 == 0 {
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hp {
		goto i
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hq
	if hq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	b0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0 + 7893
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0 + 26280
	jB = m.G26
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = m.Env.PyErr_Format(m, jC, b0+98397, b+96)
	a = m.M
	goto h
aT:
	bD = aw + 2
	goto c
aU:
	bD = aw + 3
	goto c
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	u = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dz + 1
aV:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
aW:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cj
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	r = m.Env.PyObject_VectorcallMethod(m, hO, b+128, int32(-2147483647), cj)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if r != 0 {
		goto aX
	}
	az = cj
	aA = 1148
	aB = u
	aC = 0
d:
	co = 0
	cp = az
	cq = aA
	cr = aB
	cs = aC
X:
	cY = co
	cZ = 0
	c0 = cp
	c1 = cq
	c2 = cr
	c3 = cs
Y:
	gz = 0
	bn = cY
	bo = gz
	bp = b
	bq = cZ
	br = gz
	bs = c0
	bt = c1
	bu = c2
	bv = c3
l:
	g2 = m.G1
	Fn2814(m, g2+7870, bt, g2+3024)
	a = m.M
	bw = bn
	bx = bo
	D = bp
	by = bq
	bz = br
	bA = 0
	bB = bs
	bV = bu
	bC = bv
aY:
	if bB == 0 {
		goto w
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g3 {
		goto w
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g4
	if g4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto x
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bw == 0 {
		goto y
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < g7 {
		goto y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g8
	if g8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
y:
	if by == 0 {
		goto z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < g9 {
		goto z
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ha
	if ha != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	if bz == 0 {
		goto A
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hb {
		goto A
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hc
	if hc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
A:
	if bx == 0 {
		goto B
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hd {
		goto B
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = he
	if he != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
B:
	hf = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hf {
		goto Z
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hg
	if hg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(D)+160))
	if bW == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
C:
	bX = *(*int32)(unsafe.Add(a, uint32(D)+164))
	if bX == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(D)+168))
	if bY == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if bZ == 0 {
		bE = D
		bF = bA
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hn {
		bE = D
		bF = bA
		goto j
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ho
	if ho != 0 {
		bE = D
		bF = bA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bE = D
	bF = bA
	goto j
aa:
	ds = 0
	dt = (ds - l2) & 3
	if dt == ds {
		ci = l2
		goto aZ
	}
	cg = b + 160 + l2<<2
	du = dt
	ch = l2
a0:
	hI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if hI == 0 {
		bD = ch
		goto c
	}
	dv = ch + 1
	dw = du + -1
	if dw != 0 {
		cg = cg + 4
		du = dw
		ch = dv
		goto a0
	}
	ci = dv
aZ:
	if uint32(l2+-1) < 3 {
		goto k
	}
	av = b + 160 + ci<<2
	aw = ci
a1:
	hJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if hJ == 0 {
		bD = aw
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if hK != 0 {
		goto a2
	}
	bD = aw + 1
	goto c
aQ:
	cf = 0
	hG = m.G1
	hH = Fn2916(m, l3, dj, b+128, cf, b+160, l2, bG, hG+7893, cf)
	a = m.M
	if hH < cf {
		goto h
	}
	goto aa
S:
	if l2 != 4 {
		goto aS
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < do {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = do + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dp + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dr {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dr + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	goto k
T:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dn {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dn + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b9
	ca = 0
	hB = m.G1
	hC = Fn2916(m, l3, dj, b+128, ca, b+160, l2, bG, hB+7893, ca)
	a = m.M
	if hC < ca {
		goto h
	}
	if 3 < uint32(l2) {
		goto k
	}
	goto aa
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dm + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b8
	goto T
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dl + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	goto U
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dk {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dk + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	goto V
a2:
	hL = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if hL == 0 {
		goto aT
	}
	hM = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if hM == 0 {
		goto aU
	}
	dx = 4
	dy = aw + dx
	if dy != dx {
		av = av + 16
		aw = dy
		goto a1
	}
	goto k
F:
	bn = dh
	bo = di
	bp = db
	bq = da
	br = dc
	bs = dd
	bt = de
	bu = df
	bv = dg
	goto l
ab:
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	da = gS
	db = gT
	dc = gU
	dd = gV
	de = gW
	df = gX
	dg = gY
	dh = g0
	di = g1
	goto F
m:
	if ar == 0 {
		goto G
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gO {
		goto G
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gP
	if gP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if as == 0 {
		da = al
		db = b
		dc = am
		dd = an
		de = ao
		df = ap
		dg = aq
		dh = at
		di = au
		goto F
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gQ {
		da = al
		db = b
		dc = am
		dd = an
		de = ao
		df = ap
		dg = aq
		dh = at
		di = au
		goto F
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gR
	if gR != 0 {
		bn = at
		bo = au
		bp = b
		bq = al
		br = am
		bs = an
		bt = ao
		bu = ap
		bv = aq
		goto l
	}
	gS = al
	gT = b
	gU = am
	gV = an
	gW = ao
	gX = ap
	gY = aq
	gZ = as
	g0 = at
	g1 = au
	goto ab
H:
	gM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gM {
		al = bc
		am = bd
		an = bf
		ao = bg
		ap = bh
		aq = bi
		ar = bj
		as = bk
		at = bl
		au = bm
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gN
	if gN != 0 {
		al = bc
		am = bd
		an = bf
		ao = bg
		ap = bh
		aq = bi
		ar = bj
		as = bk
		at = bl
		au = bm
		goto m
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	al = bc
	am = bd
	an = bf
	ao = bg
	ap = bh
	aq = bi
	ar = bj
	as = bk
	at = bl
	au = bm
	goto m
a:
	c9 = 0
	if J == c9 {
		al = H
		am = I
		an = K
		ao = L
		ap = N
		aq = O
		ar = P
		as = Q
		at = R
		au = c9
		goto m
	}
	bc = H
	bd = I
	be = J
	bf = K
	bg = L
	bh = N
	bi = O
	bj = P
	bk = Q
	bl = R
	bm = c9
	goto H
e:
	gK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gK {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		goto a
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gL
	if gL != 0 {
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = ag
		O = ah
		P = ai
		Q = aj
		R = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = ab
	I = ac
	J = ad
	K = ae
	L = af
	N = ag
	O = ah
	P = ai
	Q = aj
	R = ak
	goto a
n:
	if a1 == 0 {
		H = a2
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a8
		P = a9
		Q = ba
		R = bb
		goto a
	}
	aa = a1
	ab = a2
	ac = a3
	ad = a4
	ae = a5
	af = a6
	ag = a7
	ah = a8
	ai = a9
	aj = ba
	ak = bb
	goto e
I:
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		a1 = aP
		a2 = aQ
		a3 = aS
		a4 = aT
		a5 = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		a1 = aP
		a2 = aQ
		a3 = aS
		a4 = aT
		a5 = aU
		a6 = aV
		a7 = aW
		a8 = aX
		a9 = aY
		ba = aZ
		bb = a0
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	a1 = aP
	a2 = aQ
	a3 = aS
	a4 = aT
	a5 = aU
	a6 = aV
	a7 = aW
	a8 = aX
	a9 = aY
	ba = aZ
	bb = a0
	goto n
ac:
	bU = 0
	aP = bU
	aQ = gA
	aR = gB
	aS = gC
	aT = bU
	aU = gD
	aV = gE
	aW = gF
	aX = gG
	aY = bU
	aZ = bU
	a0 = gH
	goto I
J:
	c8 = 0
	gA = c8
	gB = c4
	gC = c8
	gD = c5
	gE = c6
	gF = u
	gG = c7
	gH = c8
	goto ac
bb:
	ct = 0
	f = m.Env.PyList_New(m, ct)
	a = m.M
	if f != 0 {
		goto bc
	}
	cY = 0
	cZ = ct
	c0 = j
	c1 = 1155
	c2 = k
	c3 = e
	goto Y
ad:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto bb
	}
	co = 0
	cp = j
	cq = 1154
	cr = k
	cs = 0
	goto X
aX:
	hP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[58])))
	hQ = m.G5
	if aH != hQ {
		goto bd
	}
	hR = m.G5
	if r != hR {
		goto o
	}
	aI = 1
p:
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if aI != 0 {
		goto be
	}
	j = 0
	k = u
	goto ad
bf:
	h0 = m.Env.PyUnicode_Equal(m, r, aH)
	a = m.M
	aI = base.B2i32(h0 != 0)
	goto p
o:
	dE = 1148
	B = m.Env.PyObject_RichCompare(m, r, aH, int32(2))
	a = m.M
	if B != 0 {
		goto bg
	}
	dF = 0
	c4 = r
	c5 = dF
	c6 = dE
	c7 = dF
	goto J
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hS = m.G12
	if ck == hS {
		goto o
	}
	hT = m.G11
	if ck != hT {
		goto bh
	}
	if r != aH {
		goto o
	}
	aI = 1
	goto p
bh:
	hU = m.G15
	if ck != hU {
		goto o
	}
	if r != aH {
		goto bf
	}
	aI = 1
	goto p
bg:
	hV = m.G33
	if B == hV {
		goto af
	}
	hW = m.G34
	if B == hW {
		goto af
	}
	hX = m.G5
	if B != hX {
		goto bi
	}
af:
	hY = m.G33
	cl = base.B2i32(B == hY)
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	dI = 0
	if dI <= cl {
		aI = cl
		goto p
	}
	c4 = r
	c5 = 0
	c6 = dE
	c7 = dI
	goto J
bi:
	hZ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cl = hZ
	goto bj
be:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dL + 1
bk:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	q = m.Env.PyObject_VectorcallMethod(m, h2, b+128, int32(-2147483647), bI)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	if q == 0 {
		az = 0
		aA = 1149
		aB = u
		aC = bI
		goto d
	}
	S = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if S == 0 {
		az = q
		aA = 1150
		aB = u
		aC = bI
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aG
	x = m.Env.PyNumber_Add(m, u, S)
	a = m.M
	if x == 0 {
		c4 = S
		c5 = q
		c6 = 1150
		c7 = 0
		goto J
	}
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto aj
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	dT = 0
	dU = m.Env.PySequence_Contains(m, x, q)
	a = m.M
	if !(dT <= dU) {
		az = q
		aA = 1151
		aB = x
		aC = dT
		goto d
	}
	if dU != 1 {
		j = q
		k = x
		goto ad
	}
	h3 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[60])))
	dV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	dW = 0
	E = m.Env.PyObject_VectorcallMethod(m, h5, b+128, int32(-2147483645), dW)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dX {
		goto ak
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	if dY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ak:
	cm = 1152
	if E == 0 {
		az = q
		aA = cm
		aB = x
		aC = dW
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h6 = m.G15
	if dZ == h6 {
		goto bn
	}
	h7 = m.G5
	if E != h7 {
		d0 = m.G1
		h8 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = d0 + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = h8
		h9 = m.G26
		ia = *(*int32)(unsafe.Add(a, uint32(h9)))
		ib = m.Env.PyErr_Format(m, ia, d0+26051, b+48)
		a = m.M
		ay = 0
		H = ay
		I = ay
		J = E
		K = q
		L = 1152
		N = x
		O = ay
		P = ay
		Q = ay
		R = ay
		goto a
	}
bn:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	ic = m.G39
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	aJ = Fn2806(m, id, b+132, -2147483647)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto al
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	if aJ == 0 {
		az = q
		aA = cm
		aB = x
		aC = d1
		goto d
	}
	cn = 0
	Fn2849(m, aJ, cn, cn)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(d4 <= 1073741823) {
		co = cn
		cp = q
		cq = cm
		cr = x
		cs = 0
		goto X
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	d6 = 1152
	y = 0
	if d5 != 0 {
		bn = y
		bo = y
		bp = b
		bq = y
		br = y
		bs = q
		bt = d6
		bu = x
		bv = y
		goto l
	}
	gS = y
	gT = b
	gU = y
	gV = q
	gW = d6
	gX = x
	gY = y
	gZ = aJ
	g0 = y
	g1 = y
	goto ab
bc:
	ie = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[62])))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if d8 == 0 {
		goto bo
	}
	ih = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	s = ih
bp:
	if s != 0 {
		goto bq
	}
	cY = f
	cZ = ct
	c0 = j
	c1 = 1156
	c2 = k
	c3 = e
	goto Y
bo:
	ii = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	s = ii
	goto bp
bq:
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ij = m.G22
	if d9 == ij {
		goto br
	}
	ik = m.G16
	if d9 != ik {
		goto bs
	}
br:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if ea <= 1073741823 {
		goto bt
	}
	bN = 0
	h = s
	aK = 0
K:
	eg = 0
	l = eg
	v = bN
	n = eg
f:
	if aK != 0 {
		goto bu
	}
	in = *(*int32)(unsafe.Add(a, uint32(h)+4))
	io = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if in != io {
		goto bv
	}
	if eh <= v {
		goto q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ip+v<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ei < 1073741824 {
		cy = cw
		ek = ei
		goto am
	}
	cz = cw
an:
	p = cz
	aF = v + 1
bw:
	fw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i8 = m.G16
	if fw == i8 {
		goto bx
	}
	i9 = m.G22
	if fw != i9 {
		goto by
	}
	fx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fx != 2 {
		aL = fx
		goto ao
	}
	fy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fz {
		fA = fy
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fz + 1
	ja = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fA = ja
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if fB <= 1073741823 {
		cL = cI
		fI = bP
		fJ = fB
		goto ap
	}
	aM = cI
	aN = bP
aq:
	fK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fK {
		i = aM
		d = aN
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fL
	if fL == 0 {
		fR = p
		fS = aM
		fT = aN
		goto ar
	}
	i = aM
	d = aN
r:
	if l == 0 {
		goto L
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fU {
		goto L
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fV
	if fV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	if n == 0 {
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fW {
		goto M
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fX
	if fX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
bA:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fZ
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	A = m.Env.PyObject_VectorcallMethod(m, jm, b+128, int32(-2147483647), fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto as
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	f2 = 1157
	f3 = 0
	if A == f3 {
		bT = f2
		goto N
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = f4 + 1
bB:
	f5 = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	w = m.Env.PyObject_VectorcallMethod(m, jo, b+128, int32(-2147483646), int32(0))
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f6 {
		goto O
	}
	cN = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		f8 = cN
		goto bC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto O
	}
	f8 = f7
bC:
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f9
	if f9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if w == 0 {
		bT = f2
		goto N
	}
	jp = m.G33
	if w == jp {
		goto at
	}
	jq = m.G34
	if w == jq {
		goto at
	}
	jr = m.G5
	if w != jr {
		goto bD
	}
at:
	js = m.G33
	gc = base.B2i32(w == js)
bE:
	gd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gd {
		goto au
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ge
	if ge != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if gc == 0 {
		goto bF
	}
	if g != 0 {
		goto bG
	}
	bT = 1158
N:
	H = d
	I = i
	J = h
	K = j
	L = bT
	N = k
	O = e
	P = f3
	Q = 0
	R = f
	goto a
av:
	if 1073741823 < cv {
		bN = bK
		h = bL
		aK = bM
		goto K
	}
	ef = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		bN = bK
		h = bL
		aK = bM
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bN = bK
	h = bL
	aK = bM
	goto K
bs:
	bJ = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if bJ != 0 {
		goto bH
	}
	ee = 0
bI:
	cu = 0
	aa = s
	ab = cu
	ac = cu
	ad = ee
	ae = j
	af = 1156
	ag = k
	ah = e
	ai = 0
	aj = cu
	ak = f
	goto e
bt:
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	ec = 0
	cv = eb
	bK = ec
	bL = s
	bM = ec
	goto av
bJ:
	im = *(*int32)(unsafe.Add(a, uint32(s)))
	cv = im
	bK = -1
	bL = bJ
	bM = ed
	goto av
bH:
	il = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if ed != 0 {
		goto bJ
	}
	ee = bJ
	goto bI
P:
	aa = p
	ab = l
	ac = n
	ad = h
	ae = j
	af = cW
	ag = k
	ah = e
	ai = cX
	aj = 0
	ak = f
	goto e
aw:
	cV = 0
	if cR == cV {
		a1 = cQ
		a2 = l
		a3 = n
		a4 = cS
		a5 = j
		a6 = cT
		a7 = k
		a8 = e
		a9 = cU
		ba = cV
		bb = f
		goto n
	}
	aP = cQ
	aQ = l
	aR = cR
	aS = n
	aT = cS
	aU = j
	aV = cT
	aW = k
	aX = e
	aY = cU
	aZ = cV
	a0 = f
	goto I
ax:
	gv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	jx = Fn2951(m)
	a = m.M
	if jx != 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gu
	gx = m.G1
	if Z != 0 {
		goto bL
	}
	gy = 26280
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gx + gy
	jy = m.G39
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = m.Env.PyErr_Format(m, jz, gx+49410, b+32)
	a = m.M
bK:
	cQ = 0
	cR = Z
	cS = h
	cT = 1156
	cU = 0
	goto aw
b:
	bn = f
	bo = X
	bp = b
	bq = l
	br = n
	bs = j
	bt = Y
	bu = k
	bv = e
	goto l
Q:
	bc = l
	bd = n
	be = cF
	bf = j
	bg = cG
	bh = k
	bi = e
	bj = 0
	bk = cH
	bl = f
	bm = cE
	goto H
g:
	iW = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[62])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iX)+76))
	if fh == 0 {
		goto bN
	}
	iY = m.T0[fh].(func(*base.Module, int32, int32, int32) int32)(m, c, fg, e)
	a = m.M
	fi = iY
bO:
	if 0 <= fi {
		goto bP
	}
	X = C
	Y = 1169
	goto b
az:
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	C = fe
	goto g
bQ:
	fb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fb {
		C = 0
		goto g
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fc
	fd = 0
	if fc != 0 {
		C = fd
		goto g
	}
	fe = fd
	ff = W
	goto az
aA:
	fa = 0
	bc = l
	bd = n
	be = e7
	bf = j
	bg = e8
	bh = k
	bi = e
	bj = fa
	bk = fa
	bl = f
	bm = e9
	goto H
q:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < en {
		goto aB
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	it = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if it == 0 {
		goto bR
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ep {
		z = cA
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ep + 1
	iu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = iu
bS:
	iv = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[66])))
	er = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if er == 0 {
		goto bT
	}
	iw = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	T = iw
bU:
	if T != 0 {
		goto bV
	}
	gA = l
	gB = z
	gC = n
	gD = j
	gE = 1163
	gF = k
	gG = e
	gH = f
	goto ac
bu:
	el = m.T0[aK].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if el != 0 {
		p = el
		aF = v
		goto bw
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto q
	}
	iq = m.G37
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = Fn2838(m, em, ir)
	a = m.M
	if is != 0 {
		goto bW
	}
	e7 = h
	e8 = 1156
	e9 = 0
	goto aA
am:
	*(*int32)(unsafe.Add(a, uint32(cy))) = ek + 1
	cz = cy
	goto an
bv:
	if eh <= v {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	ej = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ej {
		cz = cx
		goto an
	}
	cy = cx
	ek = ej
	goto am
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bR:
	e2 = 0
	W = m.Env.PyList_New(m, e2)
	a = m.M
	if W != 0 {
		goto bX
	}
	X = e2
	Y = 1168
	goto b
bT:
	ix = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	T = ix
	goto bU
bV:
	iy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iz = m.G32
	if iy == iz {
		goto bY
	}
	U = 0
	ew = -2147483648
	aD = z
	ex = b + 132
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	iA = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[67])))
	if V == 0 {
		eH = U
		eI = aD
		eJ = T
		goto b0
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ey + 1
b1:
	o = m.Env.PyObject_Vectorcall(m, aD, ex, ew, V)
	a = m.M
	if U == 0 {
		goto R
	}
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	eB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto aD
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	if o != 0 {
		goto b2
	}
	cD = 0
	eH = cD
	eI = cD
	eJ = cD
b0:
	cQ = eH
	cR = eI
	cS = 0
	cT = 1163
	cU = eJ
	goto aw
bY:
	cB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+12))
	es = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < es {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = es + 1
b3:
	et = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < et {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = et + 1
b4:
	eu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eu {
		goto aF
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ev
	if ev != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	U = cC
	ew = 1
	aD = cB
	ex = b + 128
	goto bZ
b2:
	iB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[62])))
	iC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eL == 0 {
		goto b5
	}
	iD = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, o, eK, f)
	a = m.M
	eM = iD
b6:
	if 0 <= eM {
		goto b7
	}
	X = o
	Y = 1164
	goto b
b5:
	iE = m.Env.PyObject_SetAttr(m, o, eK, f)
	a = m.M
	eM = iE
	goto b6
b7:
	iF = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[68])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eO == 0 {
		goto b8
	}
	iH = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, c, eN)
	a = m.M
	F = iH
b9:
	if F != 0 {
		goto ca
	}
	X = o
	Y = 1165
	goto b
b8:
	iI = m.Env.PyObject_GetAttr(m, c, eN)
	a = m.M
	F = iI
	goto b9
ca:
	iJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[68])))
	iK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iK)+76))
	if eQ == 0 {
		goto cb
	}
	iL = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, o, eP, F)
	a = m.M
	eR = iL
cc:
	eS = 0
	if eS <= eR {
		goto cd
	}
	cE = o
	cF = F
	cG = 1165
	cH = eS
	goto Q
cb:
	iM = m.Env.PyObject_SetAttr(m, o, eP, F)
	a = m.M
	eR = iM
	goto cc
cd:
	eT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eT {
		goto aG
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eU
	if eU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aG:
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		X = o
		Y = 1166
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eV {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eV + 1
ce:
	iN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(iN))) = o
	iO = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[68])))
	iP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iP)+76))
	if eX == 0 {
		goto cf
	}
	iQ = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, c, eW, G)
	a = m.M
	eY = iQ
cg:
	eZ = 0
	if eZ <= eY {
		goto ch
	}
	cE = o
	cF = G
	cG = 1166
	cH = eZ
	goto Q
cf:
	iR = m.Env.PyObject_SetAttr(m, c, eW, G)
	a = m.M
	eY = iR
	goto cg
ch:
	e0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e0 {
		C = o
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e1
	if e1 == 0 {
		fe = o
		ff = G
		goto az
	}
	C = o
	goto g
bX:
	iS = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[68])))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(iT)+76))
	if e4 == 0 {
		goto ci
	}
	iU = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, W)
	a = m.M
	e5 = iU
cj:
	e6 = 0
	if e6 <= e5 {
		goto bQ
	}
	e7 = W
	e8 = 1168
	e9 = e6
	goto aA
ci:
	iV = m.Env.PyObject_SetAttr(m, c, e3, W)
	a = m.M
	e5 = iV
	goto cj
bN:
	iZ = m.Env.PyObject_SetAttr(m, c, fg, e)
	a = m.M
	fi = iZ
	goto bO
bP:
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[69])))
	aE = m.Env.PyNumber_Add(m, i1, aG)
	a = m.M
	if aE == 0 {
		X = C
		Y = 1170
		goto b
	}
	fj = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[70])))
	i4 = m.Env.PyObject_SetItem(m, c, i3, aE)
	a = m.M
	if !(fj <= i4) {
		cE = C
		cF = aE
		cG = 1170
		cH = fj
		goto Q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fk {
		goto aH
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fl
	if fl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	i5 = m.G5
	if dB == i5 {
		goto s
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dB
	fn = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bO = m.Env.PyObject_VectorcallMethod(m, i7, b+128, int32(-2147483645), int32(0))
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if bO != 0 {
		goto cl
	}
	X = C
	Y = 1172
	goto b
s:
	fs = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ft {
		fv = fs
		goto cm
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft + 1
	fv = fu
cm:
	bw = f
	bx = C
	D = b
	by = l
	bz = n
	bA = fv
	bB = j
	bV = k
	bC = e
	goto aY
cl:
	fq = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fq {
		goto s
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fr
	if fr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto s
ar:
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	i = fS
	d = fT
	goto r
cn:
	fM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fM {
		goto aJ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	ji = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ji)+112))
	Z = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if Z != 0 {
		goto co
	}
	gu = 0
	goto ax
aK:
	cW = 1156
	cX = 0
	goto P
by:
	t = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if t != 0 {
		goto cn
	}
	goto aK
ap:
	*(*int32)(unsafe.Add(a, uint32(cL))) = fJ + 1
	aM = cL
	aN = fI
	goto aq
cp:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fG {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fG + 1
cq:
	cK = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741824 <= fH {
		aM = cK
		aN = bQ
		goto aq
	}
	cL = cK
	fI = bQ
	fJ = fH
	goto ap
ao:
	if aL < 3 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	jb = m.G1
	jc = m.G39
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_Format(m, jd, jb+98481, b)
	a = m.M
	goto aK
bx:
	fC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if fC == 2 {
		goto cp
	}
	aL = fC
	goto ao
cr:
	cJ = 0
	fD = 1156
	if aL < cJ {
		cW = fD
		cX = cJ
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	fE = m.G1
	if aL == 1 {
		goto cs
	}
	fF = 26280
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fE + fF
	jf = m.G39
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, fE+49410, b+16)
	a = m.M
	cW = fD
	cX = cJ
	goto P
cs:
	fF = 99017
	goto ct
co:
	aO = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aO == 0 {
		gu = 1
		goto ax
	}
	fO = 0
	jj = m.T0[cM].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	jk = Fn2950(m, jj, 2)
	a = m.M
	if !(fO <= jk) {
		aP = fO
		aQ = l
		aR = Z
		aS = n
		aT = h
		aU = j
		aV = 1156
		aW = k
		aX = e
		aY = aO
		aZ = t
		a0 = f
		goto I
	}
	fP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fP {
		i = aO
		d = Z
		goto r
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fQ
	if fQ != 0 {
		i = aO
		d = Z
		goto r
	}
	fR = t
	fS = aO
	fT = Z
	goto ar
bD:
	cO = 0
	ga = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cO <= ga {
		gc = ga
		goto bE
	}
	gb = 1157
	cP = 0
	if w == cP {
		H = d
		I = i
		J = h
		K = j
		L = gb
		N = k
		O = e
		P = cP
		Q = cO
		R = f
		goto a
	}
	aa = w
	ab = d
	ac = i
	ad = h
	ae = j
	af = gb
	ag = k
	ah = e
	ai = cP
	aj = cO
	ak = f
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = d
	v = aF
	n = i
	goto f
aM:
	gs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gs {
		l = d
		v = aF
		n = i
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gt
	if gt != 0 {
		l = d
		v = aF
		n = i
		goto f
	}
	goto aL
aN:
	gr = 0
	aa = g
	ab = d
	ac = i
	ad = h
	ae = j
	af = gq
	ag = k
	ah = e
	ai = gr
	aj = gr
	ak = f
	goto e
bF:
	if g != 0 {
		goto cu
	}
	bT = 1160
	goto N
bG:
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	gg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gg {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gg + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	gh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gh <= bR {
		goto aO
	}
	if bR <= gh>>1 {
		goto aO
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gi + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bR + 1
	jt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(jt+bR<<2))) = g
	goto aM
aO:
	ju = m.Env.PyList_Append(m, f, g)
	a = m.M
	if ju != -1 {
		goto aM
	}
	gq = 1158
	goto aN
cu:
	gj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gj {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gj + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	gk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gk + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = i
	gl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gl <= bS {
		goto aP
	}
	if bS <= gl>>1 {
		goto aP
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gm + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bS + 1
	jv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(jv+bS<<2))) = g
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gn {
		l = d
		v = aF
		n = i
		goto f
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gp
	if gp != 0 {
		l = d
		v = aF
		n = i
		goto f
	}
	goto aL
aP:
	jw = m.Env.PyList_Append(m, e, g)
	a = m.M
	if jw != -1 {
		goto cB
	}
	gq = 1160
	goto aN
bL:
	gy = 99017
	goto bM
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, fG, b, c, fH, fI, bY, a5, fJ, fK, fL, fM, fN, fO, bZ, a6 int32
	var fP, b0, fQ, fR, F, b1, b2, b3, b4, fS, fT, fU, b5, a7, a8, b6 int32
	var fV, fW, b7, a9, fX, b8, fY, fZ, q, f0, f1, f2, f3, b9, ca, R int32
	var i, S, cb, ah, T, ai, aj, ak, f4, f5, f6, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, f7, co, f8, cp, f9, cq, d, cr, ga int32
	var gb, gc, cs, gd, ge, j, gf, gg, l, gh, gi, r, gj, gk, v, gl int32
	var gm, gn, gp, gq, gr, gs, gt, ct, cu, cv, cw, cx, cy, cz, cA, ba int32
	var gu, gv, w, gw, gx, cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, cJ int32
	var cK, cL, cM, bd, al, cN, cO, gy, n, cP, cQ, gz, gA, gB, gC, cR int32
	var cS, cT, cU, cV, U, cW, be, gD, gE, x, gF, gG, bf, bg, cX, cY int32
	var cZ, c0, am, bh, c1, c2, gH, an, c3, c4, c5, gI, gJ, aF, aG, c6 int32
	var c7, c8, c9, V, da, bi, gK, gL, y, gM, db, gN, dc, gO, gP, W int32
	var dd, de, gQ, gR, df, aH, dg, dh, di, dj, gS, gT, gU, aI, ao, ap int32
	var aJ, aK, aL, aM, aN, aO, aP, aq, ar, as, at, au, av, bj, bk, dk int32
	var dl, G, gV, gW, gX, gY, gZ, g0, g1, X, dm, dn, do, bl, g2, dp int32
	var bm, bn, bo, aw, s, dq, dr, ds, dt, g3, g4, g5, g6, g7, bp, du int32
	var dv, g8, bq, g9, ha, dw, hb, hc, hd, he, Y, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, hf, dI, hg, br, hh, dJ, hi, hj, t, dK int32
	var hk, hl, hm, hn, dL, bs, dM, dN, dO, z, bt, ho, dP, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, Z, H, I, bu, hB, dQ, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, ax, A, hO, hP, dR int32
	var hQ, hR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, d0, d1, d2, hS, hT int32
	var hU, hV, d3, d4, hW, d5, bv, hX, d6, hY, hZ, e, d7, J, bw, h0 int32
	var d8, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, ay, ab, id int32
	var ie, ac, d9, ea, ig, eb, ih, K, ec, ii, ij, u, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, az, aA, ik, en, eo, L, il, ep, eq, im int32
	var in, er, ad, io, es, et, N, eu, ev, ew, aQ, ip, ex, O, iq, aR int32
	var bx, ey, ez, eA, eB, ae, aB, eC, eD, by, bz, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, bA, P, ir, eM, bB, eN, bC, eO, is, it, eP, eQ, eR int32
	var eS, bD, Q, iu, eT, bE, eU, bF, eV, iv, eW, eX, eY, iw, eZ, ix int32
	var aS, e0, e1, iy, iz, iA, bG, bH, e2, e3, bI, e4, aT, aU, B, C int32
	var D, E, aV, e5, e6, aW, aX, aY, aZ, e7, e8, o, p, f, a0, e9 int32
	var fa, fb, fc, a1, fd, fe, iB, ff, fg, iC, g, iD, h, iE, iF, iG int32
	var iH, fh, iI, fi, bJ, fj, bK, bL, fk, fl, bM, fm, iJ, aC, fn, bN int32
	var bO, fo, iK, fp, bP, af, iL, iM, iN, a2, bQ, fq, bR, fr, iO, fs int32
	var bS, ft, iP, fu, aD, bT, iQ, bU, a3, fv, fw, a4, fx, fy, fz, iR int32
	var iS, ag, aE, fA, fB, iT, iU, fC, fD, fE, fF, bV, bW int32
	var bX int64
	k = 0
	fG = m.G0
	b = fG - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fH {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		bW = k
	}
N:
	m.G0 = b + 96
	return bW
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6829(m, l0)
	a = m.M
	bW = bV
	goto N
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a0 == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	iB = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if iB == 0 {
		goto aO
	}
	ff = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+88))
	if fg != 0 {
		goto aP
	}
	g = 0
aQ:
	iD = m.G37
	h = *(*int32)(unsafe.Add(a, uint32(iD)))
	if g == h {
		goto aR
	}
	iE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+84))
	if -1 < iF {
		goto r
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iG&64 == 0 {
		goto r
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < fh {
		goto O
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if iI&64 == 0 {
		goto O
	}
	fi = 1
	if g == h {
		aC = fi
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bJ == 0 {
		goto aS
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if 1 <= fj {
		goto aT
	}
	fn = 0
aU:
	bU = fn
P:
	if bU == 0 {
		goto d
	}
aR:
	Fn6910(m, ff, b+16, b+92, b+88)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fz + 43988
	iR = m.G6
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	ag = m.Env.PyObject_CallFunction(m, iS, fz+26280, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag != 0 {
		goto aV
	}
	if aE == 0 {
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto d
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fB
	if fB == 0 {
		fE = aE
		goto Q
	}
d:
	fF = m.G1
	Fn6819(m, fF+44145, p, fF+2739)
	a = m.M
aO:
	bV = 0
	goto n
R:
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		o = aW
		p = aY
		f = aZ
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		o = aW
		p = aY
		f = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = aW
	p = aY
	f = aZ
	goto a
c:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if C == 0 {
		o = B
		p = D
		f = E
		goto a
	}
	aW = B
	aX = C
	aY = D
	aZ = E
	goto R
j:
	B = l1
	C = 0
	D = aT
	E = aU
	goto c
v:
	e4 = 0
	B = l1
	C = e4
	D = bI
	E = e4
	goto c
w:
	io = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	et = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[73])))
	N = m.Env.X_PyType_Lookup(m, es, et)
	a = m.M
	if N == 0 {
		goto aW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+136))
	if ev != 0 {
		goto aX
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ew + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ex = eu
	O = N
aZ:
	iq = m.G32
	if ex == iq {
		goto a0
	}
	ae = 0
	aB = O
	eC = b + 20
	eD = -2147483648
a1:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	bz = Fn6813(m, aB, eC, eD, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	if ae == by {
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto x
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	if bz == eI {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = eL
a2:
	P = *(*int32)(unsafe.Add(a, uint32(bA)))
	if P == 0 {
		goto a3
	}
	ir = m.G5
	if P != ir {
		goto a4
	}
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if eM != 0 {
		bA = eM
		goto a2
	}
	bB = 0
	eP = bB
	eQ = eL
	eR = bB
	eS = bB
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bD = eQ
a6:
	Q = *(*int32)(unsafe.Add(a, uint32(bD)))
	if Q == 0 {
		goto a7
	}
	iu = m.G5
	if Q != iu {
		goto a8
	}
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if eT != 0 {
		bD = eT
		goto a6
	}
	bE = 0
	eW = bE
	eX = bE
	eY = bE
a9:
	iw = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < eZ {
		goto ba
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = eZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	iy = m.G5
	bW = iy
	goto N
U:
	bI = 221
	goto v
bb:
	ik = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[74])))
	L = m.Env.X_PyType_Lookup(m, en, eo)
	a = m.M
	if L == 0 {
		goto bc
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(il)+136))
	if ep != 0 {
		goto bd
	}
	eq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eq {
		ad = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eq + 1
	ad = L
	goto w
f:
	B = l1
	C = az
	D = aA
	E = 0
	goto c
V:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[75])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto be
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, bv, d5)
	a = m.M
	e = hY
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e != 0 {
		goto bg
	}
	o = l1
	p = 221
	f = a8
	goto a
W:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto X
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH
	hf = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[76])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dJ == dH {
		goto bh
	}
	hi = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, br, dI)
	a = m.M
	t = hi
bi:
	dK = 0
	if t != 0 {
		goto bj
	}
	az = dK
	aA = 219
	goto f
aN:
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cb
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bX
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bX
	if l2 != 0 {
		goto bk
	}
	ak = 0
	Fn6803(m, ak)
	a = m.M
	Fn6803(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn6803(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	f4 = m.G8
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn6909(m, l1, f5)
	a = m.M
	if f6 != 0 {
		goto bl
	}
	X = l1
	dm = 0
	dn = cb
	do = 228
bm:
	Fn6913(m, X, ah, aj, ai)
	a = m.M
	Fn6803(m, dm)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	Fn6803(m, dn)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn6803(m, g2)
	a = m.M
	dp = m.G1
	Fn6819(m, dp+44122, do, dp+2739)
	a = m.M
	Fn6910(m, X, b+84, b+68, b+64)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	aw = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aw == bl {
		goto A
	}
	s = Fn6852(m, i, aw, 0)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	if s == 0 {
		goto A
	}
	g3 = m.G33
	if s == g3 {
		goto aa
	}
	g4 = m.G34
	if s == g4 {
		goto aa
	}
	g5 = m.G5
	if s != g5 {
		goto bn
	}
aa:
	g6 = m.G33
	bp = base.B2i32(s == g6)
bo:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto ab
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if bp < 0 {
		goto A
	}
	if bp != 0 {
		goto bp
	}
	g8 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6841(m, g8, bm, bn, bo)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
A:
	Fn6913(m, X, R, S, T)
	a = m.M
	B = X
	C = 0
	D = 221
	E = bl
	goto c
aM:
	fI = m.G5
	if l2 == fI {
		goto bq
	}
	bY = 208
	a5 = 0
	if l2 == a5 {
		aT = bY
		aU = a5
		goto j
	}
	fJ = m.G1
	fK = m.G26
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+35711)
	a = m.M
	aT = bY
	aU = a5
	goto j
bq:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[77])))
	if fN == 0 {
		goto ac
	}
	fO = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[75])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if b0 == 0 {
		goto br
	}
	fQ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, a6, bZ)
	a = m.M
	F = fQ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	b1 = 215
	if F != 0 {
		goto bt
	}
	o = l1
	p = b1
	f = 0
	goto a
ac:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = 0
	if a7 != 0 {
		goto bu
	}
	o = l1
	p = 216
	f = a8
	goto a
br:
	fR = m.Env.PyObject_GetAttr(m, a6, bZ)
	a = m.M
	F = fR
	goto bs
bt:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	fS = m.G5
	if F != fS {
		goto ac
	}
	fT = m.G42
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b5 = 0
	Fn6851(m, fU, b5, b5)
	a = m.M
	o = l1
	p = b1
	f = b4
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = m.G5
	if b6 == fV {
		goto V
	}
	fW = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[78])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if b8 == 0 {
		goto bv
	}
	fY = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, a9, b7)
	a = m.M
	q = fY
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q != 0 {
		goto bx
	}
	o = l1
	p = 218
	f = a8
	goto a
bv:
	fZ = m.Env.PyObject_GetAttr(m, a9, b7)
	a = m.M
	q = fZ
	goto bw
bx:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[78])))
	f3 = m.Env.PyObject_GetOptionalAttr(m, f1, f2, b+16)
	a = m.M
	if f3 != 0 {
		goto by
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b9 + 1
bz:
	dE = q
	goto W
by:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ca != 0 {
		dE = ca
		goto W
	}
	bI = 218
	goto v
g:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		bV = dB
		goto n
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	bV = dD
	goto n
bp:
	Fn6803(m, bm)
	a = m.M
	Fn6803(m, bn)
	a = m.M
	Fn6803(m, bo)
	a = m.M
	Fn6913(m, X, R, S, T)
	a = m.M
	goto g
B:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if Y == 0 {
		goto U
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	if dA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
bA:
	g9 = m.G1
	ha = m.Env.Py_EnterRecursiveCall(m, g9+12836)
	a = m.M
	if ha != 0 {
		goto af
	}
	dw = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, i, co, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		Y = dw
		goto B
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto af
	}
	hc = m.G1
	hd = m.G28
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.Env.PyErr_SetString(m, he, hc+47128)
	a = m.M
af:
	Y = 0
	goto B
bl:
	cq = m.G1
	Fn6819(m, cq+44122, 228, cq+2739)
	a = m.M
	Fn6910(m, l1, b+64, b+68, b+84)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[79])))
	cs = Fn6911(m, gb, gc)
	a = m.M
	if 0 <= cs {
		goto bC
	}
	ao = d
	ap = 230
k:
	aJ = 0
	aK = ao
	aL = ap
C:
	aM = aJ
	aN = aK
	aO = aL
	aP = 0
D:
	aq = aM
	ar = aN
	as = aO
	at = aP
	au = 0
l:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	Fn6803(m, aq)
	a = m.M
	Fn6803(m, bj)
	a = m.M
	Fn6803(m, bj)
	a = m.M
	Fn6803(m, au)
	a = m.M
	Fn6803(m, at)
	a = m.M
	Fn6912(m, av, b+48, b+44, b+40)
	a = m.M
	Fn6910(m, av, b+60, b+56, b+52)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	gV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6913(m, av, gV, gW, gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn6841(m, av, gY, gZ, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = av
	dm = g1
	dn = ar
	do = as
	goto bm
bk:
	if ah == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if ai == 0 {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto H
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if S == 0 {
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto I
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if T == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if i == 0 {
		goto g
	}
	f7 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[80])))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if cp != 0 {
		goto bA
	}
	f9 = m.Env.PyObject_Call(m, i, co, int32(0))
	a = m.M
	Y = f9
	goto B
bC:
	if cs != 0 {
		goto ah
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[81])))
	j = Fn6812(m, ge)
	a = m.M
	if j != 0 {
		goto bD
	}
	ao = d
	ap = 234
	goto k
b:
	gS = m.Env.PyThreadState_Get(m)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6841(m, gS, gT, d, gU)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	ao = aI
	ap = 244
	goto k
ah:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cW + 1
bE:
	be = 242
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[82])))
	x = Fn6812(m, gE)
	a = m.M
	if x == 0 {
		aJ = U
		aK = d
		aL = be
		goto C
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gG = m.G32
	if gF == gG {
		goto bF
	}
	am = x
	bh = 0
	c1 = b + 20
	c2 = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	gH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH
	an = Fn6813(m, am, c1, c2, 0)
	a = m.M
	Fn6803(m, bh)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if an == 0 {
		aJ = U
		aK = d
		aL = be
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	c5 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	aF = 0
	aG = m.Env.PyObject_VectorcallMethod(m, gJ, b+16, int32(-2147483645), aF)
	a = m.M
	Fn6803(m, U)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	if aG != 0 {
		goto bH
	}
	aM = 0
	aN = d
	aO = be
	aP = aF
	goto D
bD:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[85])))
	l = Fn6812(m, gg)
	a = m.M
	if l == 0 {
		aM = 0
		aN = d
		aO = 235
		aP = j
		goto D
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[86])))
	r = Fn6812(m, gi)
	a = m.M
	if r == 0 {
		aq = 0
		ar = d
		as = 236
		at = j
		au = l
		goto l
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[87])))
	v = Fn6812(m, gk)
	a = m.M
	if v == 0 {
		aq = r
		ar = d
		as = 237
		at = j
		au = l
		goto l
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gm = m.Env.PyObject_IsInstance(m, gl, j)
	a = m.M
	if gm != 0 {
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gp = m.Env.PyObject_IsInstance(m, gn, l)
	a = m.M
	if gp != 0 {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = m.Env.PyObject_IsInstance(m, gq, r)
	a = m.M
	if gr != 0 {
		goto K
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gt = m.Env.PyObject_IsInstance(m, gs, v)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto al
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto am
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	if gt != 0 {
		goto b
	}
	ba = 240
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[88])))
	w = Fn6812(m, gv)
	a = m.M
	if w == 0 {
		ao = d
		ap = ba
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G32
	if gw == gx {
		goto bI
	}
	bd = 0
	al = w
	cN = -2147483647
	cO = b + 20
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gy
	n = Fn6813(m, al, cO, cN, 0)
	a = m.M
	Fn6803(m, bd)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	if n == 0 {
		ao = d
		ap = ba
		goto k
	}
	gz = m.G33
	if n == gz {
		goto ap
	}
	gA = m.G34
	if n == gA {
		goto ap
	}
	gB = m.G5
	if n != gB {
		goto bK
	}
ap:
	gC = m.G33
	cT = base.B2i32(n == gC)
bL:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto aq
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if cT != 0 {
		goto b
	}
	goto ah
bI:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bM:
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cK {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cK + 1
bN:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	bd = bc
	al = bb
	cN = 2
	cO = b + 16
	goto bJ
K:
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto as
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto at
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto au
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
bK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cS < cR {
		aM = cR
		aN = d
		aO = ba
		aP = n
		goto D
	}
	cT = cS
	goto bL
bF:
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bP:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto av
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	am = bf
	bh = bg
	c1 = b + 16
	c2 = 2
	goto bG
bH:
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c8 {
		goto aw
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c9
	if c9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = da + 1
bQ:
	bi = 243
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[89])))
	y = Fn6812(m, gL)
	a = m.M
	if y == 0 {
		aq = 0
		ar = d
		as = bi
		at = aF
		au = V
		goto l
	}
	gM = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[90])))
	gN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dc == 0 {
		goto bR
	}
	gO = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, y, db)
	a = m.M
	W = gO
bS:
	if W == 0 {
		aq = y
		ar = d
		as = bi
		at = aF
		au = V
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		goto ax
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	df = 0
	aH = m.Env.PyObject_VectorcallMethod(m, gR, b+16, int32(-2147483646), df)
	a = m.M
	Fn6803(m, V)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if aH == 0 {
		aJ = df
		aK = d
		aL = bi
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < di {
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dj
	if dj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto b
bR:
	gP = m.Env.PyObject_GetAttr(m, y, db)
	a = m.M
	W = gP
	goto bS
bn:
	g7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bp = g7
	goto bo
bh:
	hj = m.Env.PyObject_GetAttr(m, br, dI)
	a = m.M
	t = hj
	goto bi
bj:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[76])))
	hn = m.Env.PyObject_GetOptionalAttr(m, hl, hm, b+16)
	a = m.M
	if hn != 0 {
		goto bT
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dL {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dL + 1
bU:
	dM = t
bV:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ho = m.G15
	if bt != ho {
		goto bW
	}
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if dP < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	H = z
bY:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hB = m.G15
	if bu != hB {
		goto bZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		A = I
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ + 1
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = hC
L:
	if ax != 0 {
		A = ax
		goto aA
	}
	az = dK
	aA = 220
	goto f
bT:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bs != 0 {
		dM = bs
		goto bV
	}
	aW = l1
	aX = t
	aY = 219
	aZ = 0
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z != 0 {
		H = Z
		goto bY
	}
	o = l1
	p = 220
	f = 0
	goto a
bW:
	hq = m.G11
	if bt != hq {
		goto b0
	}
	hr = m.G11
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+44))
	ht = m.T0[hs].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	Z = ht
	goto m
bX:
	*(*int32)(unsafe.Add(a, uint32(z))) = dP + 1
	hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = hp
	goto m
b0:
	hu = m.G12
	if bt == hu {
		hv = m.G12
		hw = *(*int32)(unsafe.Add(a, uint32(hv)+44))
		hx = m.T0[hw].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		Z = hx
		goto m
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[92])))
	hA = m.Env.PyObject_Format(m, z, hz)
	a = m.M
	Z = hA
	goto m
aA:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	dR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	hQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dT = 25
	dU = 31
	dV = 2
	dW = 7
	aa = Fn6903(m, b+72, hQ+hR+1, dS<<(uint(dT)%32)>>(uint(dU)%32)+int32(uint32(dS)>>(uint(dV)%32))&dW|(dR<<(uint(dT)%32)>>(uint(dU)%32)+int32(uint32(dR)>>(uint(dV)%32))&dW))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	dX = 220
	if aa != 0 {
		goto b1
	}
	B = l1
	C = A
	D = dX
	E = 0
	goto c
bZ:
	hD = m.G11
	if bu == hD {
		hE = m.G11
		hF = *(*int32)(unsafe.Add(a, uint32(hE)+44))
		hG = m.T0[hF].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ax = hG
		goto L
	}
	hH = m.G12
	if bu == hH {
		hI = m.G12
		hJ = *(*int32)(unsafe.Add(a, uint32(hI)+44))
		hK = m.T0[hJ].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ax = hK
		goto L
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[92])))
	hN = m.Env.PyObject_Format(m, I, hM)
	a = m.M
	ax = hN
	goto L
b1:
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		goto aB
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ
	if dZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto aC
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[94])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, aa)
	a = m.M
	if hV < 0 {
		az = d0
		aA = dX
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d3 {
		goto aD
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d4
	if d4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto V
be:
	hZ = m.Env.PyObject_GetAttr(m, bv, d5)
	a = m.M
	e = hZ
	goto bf
bg:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
b2:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h0 = m.G15
	if bw != h0 {
		goto b3
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		ab = J
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = h1
M:
	if ay != 0 {
		ab = ay
		goto aE
	}
	az = e
	aA = 222
	goto f
aE:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[95])))
	ac = m.Env.PyUnicode_Concat(m, ie, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if ac != 0 {
		goto b4
	}
	B = l1
	C = e
	D = 222
	E = ab
	goto c
b3:
	h2 = m.G11
	if bw == h2 {
		h3 = m.G11
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		ay = h5
		goto M
	}
	h6 = m.G12
	if bw == h6 {
		h7 = m.G12
		h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
		h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		ay = h9
		goto M
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[92])))
	ic = m.Env.PyObject_Format(m, J, ib)
	a = m.M
	ay = ic
	goto M
b4:
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig
	eb = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ih = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[96])))
	if K == 0 {
		em = e
		goto b5
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ec + 1
b6:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[97])))
	u = m.Env.PyObject_VectorcallMethod(m, ij, b+16, int32(-2147483646), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto aG
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	if u != 0 {
		goto bb
	}
	em = el
b5:
	az = em
	aA = 221
	goto f
bd:
	er = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, L, u, en)
	a = m.M
	if er != 0 {
		ad = er
		goto w
	}
	goto U
bc:
	im = m.G4
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	m.Env.PyErr_SetObject(m, in, eo)
	a = m.M
	bI = 221
	goto v
y:
	bG = 221
	bH = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		aT = bG
		aU = bH
		goto j
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		aT = bG
		aU = bH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	B = l1
	C = 0
	D = bG
	E = bH
	goto c
aW:
	iz = m.G4
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetObject(m, iA, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto y
aX:
	aQ = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, N, u, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		goto y
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ex = ip
	O = aQ
	goto aZ
a0:
	aR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ey {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ey + 1
b7:
	ez = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ez {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ez + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	ae = bx
	aB = aR
	eC = b + 16
	eD = 1
	goto a1
a4:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eN + 1
b9:
	bC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO + 1
ca:
	is = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eP = P
	eQ = it
	eR = bC
	eS = is
	goto a5
a8:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eU + 1
cb:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eV + 1
cc:
	iv = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	eW = bF
	eX = Q
	eY = iv
	goto a9
aP:
	iC = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	g = iC
	goto aQ
r:
	iQ = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bU = iQ
	goto P
O:
	if fh&67108864 == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bN {
		goto cd
	}
	bT = 0
aL:
	bU = bT
	goto P
e:
	fn = aC
	goto aU
aS:
	bM = g
ce:
	if bM == 0 {
		goto cf
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if fm != h {
		bM = fm
		goto ce
	}
	aC = fi
	goto e
aT:
	bK = bJ + 16
	bL = fj + -1
cg:
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	fl = base.B2i32(fk == h)
	if fk == h {
		aC = fl
		goto e
	}
	if bL != 0 {
		bK = bK + 4
		bL = bL + -1
		goto cg
	}
	aC = fl
	goto e
cf:
	iJ = m.G30
	aC = base.B2i32(h == iJ)
	goto e
cd:
	bO = h + 16
	fo = bN
ch:
	iK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if g == iK {
		goto ci
	}
	fp = fo + -1
	if fp != 0 {
		bO = bO + 4
		fo = fp
		goto ch
	}
	bP = 0
cj:
	af = *(*int32)(unsafe.Add(a, uint32(h+16+bP<<2)))
	iL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if -1 < iM {
		goto h
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if iN&64 == 0 {
		goto h
	}
	a2 = 1
	if g == af {
		aD = a2
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bQ == 0 {
		goto ck
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if fq < 1 {
		goto h
	}
	bR = bQ + 16
	fr = fq
cl:
	iO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if iO == af {
		aD = a2
		goto i
	}
	fs = fr + -1
	if fs == 0 {
		goto h
	}
	bR = bR + 4
	fr = fs
	goto cl
ci:
	bT = 1
	goto aL
i:
	bT = aD
	goto aL
cm:
	aD = 0
	goto i
h:
	fu = bP + 1
	if fu != bN {
		bP = fu
		goto cj
	}
	goto cm
ck:
	bS = g
cn:
	if bS == 0 {
		goto co
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	if ft != af {
		bS = ft
		goto cn
	}
	aD = a2
	goto i
co:
	iP = m.G30
	if af == iP {
		aD = a2
		goto i
	}
	goto h
Q:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	goto d
aV:
	m.Env.PyException_SetCause(m, ag, aE)
	a = m.M
	iT = m.G6
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, ag)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fC {
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fD
	if fD != 0 {
		goto d
	}
	fE = ag
	goto Q
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, bh, fR, aF, bO, bi, bP, bj, bQ, bk, bR, bl, bS, fS, fT int32
	var bm, bT, bn, bU, bo, bV, bp, bW, aG, fU, fV, fW, fX, fY, bX, bY int32
	var bq, bZ, br, fZ, b0, b1, bs, P, Q, f0, f1, f2, f3, b2, b3, e int32
	var b4, r, b5, c, b6, f4, bt, f5, af, b7, b8, f6, f7, f8, b9, s int32
	var f9, ga, bu, bv, ca, cb, cc, cd, ag, R, ce, cf, d, cg, ch, ci int32
	var cj, ck, gb, bw, gc, ah, cl, cm, gd, ge, gf, cn, t, gg, gh, bx int32
	var by, co, cp, cq, cr, cs, ai, S, ct, p, cu, cv, cw, cx, cy, gi int32
	var gj, gk, gl, cz, cA, cB, cC, cD, cE, bz, gm, cF, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, aH, gz, cG, gA, cH, gB, gC, gD, gE int32
	var cI, cJ, cK, gF, gG, aj, ak, cL, cM, bA, bB, cN, cO, aI, v, A int32
	var aJ, cP, B, cQ, cR, cS, cT, gH, cU, gI, cV, gJ, gK, cW, cX, cY int32
	var cZ, c0, gL, gM, al, am, c1, c2, bC, bD, c3, c4, aK, w, C, aL int32
	var c5, D, c6, c7, c8, c9, gN, da, gO, db, gP, gQ, dc, dd, de, df int32
	var gR, dg, gS, dh, gT, gU, u, gV, di, gW, dj, gX, gY, x, dk, dl int32
	var gZ, dm, g0, dn, g1, g2, do, dp, dq, dr, ds, g3, bE, g4, an, dt int32
	var du, g5, g6, g7, dv, o, g8, dw, g9, dx, ha, hb, E, dy, dz, bF int32
	var hc, dA, hd, dB, he, hf, T, dC, hg, hh, bG, bH, dD, dE, dF, dG int32
	var dH, ao, U, dI, g, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, V int32
	var dT, dU, dV, dW, hi, hj, ap, aq, dX, dY, bI, bJ, dZ, d0, F, ar int32
	var aM, aN, q, d1, d2, d3, d4, d5, hk, hl, aO, d6, bK, d7, d8, d9 int32
	var ea, eb, n, hm, ec, hn, ed, ho, hp, ee, ef, eg, hq, hr, f, eh int32
	var ei, ej, ek, hs, el, ht, em, hu, hv, k, en, eo, ep, hw, hx, as int32
	var hy, hz, at, eq, er, es, et, eu, hA, hB, aP, ev, ew, ex, ey, ez int32
	var eA, eB, eC, hC, eD, hD, eE, hE, hF, l, eF, eG, eH, hG, hH, au int32
	var hI, hJ, av, eI, eJ, eK, eL, hK, hL, aQ, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, hM, eU, hN, hO, aR, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var aS, e4, e5, e6, aT, aU, aV, e7, aw, aW, aX, aY, aZ, a0, e8, e9 int32
	var fa, W, X, Y, G, Z, aa, ab, fb, fc, H, hP, hQ, ax, bL, fd int32
	var fe, ff, hR, hS, ay, fg, fh, a1, az, fi, fj, a2, a3, a4, a5, a6 int32
	var a7, fk, fl, I, J, K, L, N, fm, fn, aA, aB, y, aC, fo, fp int32
	var fq, h, i, j, fr, bM, bN, ac, ad, ae, fs, ft, fu, fv, z, O int32
	var fw, fx, a8, fy, fz, a9, fA, fB, ba, fC, fD, bb, fE, fF, aD, bc int32
	var hT, hU, hV, bd, fG, fH, be, fI, fJ, bf, fK, fL, bg, fM, fN, fO int32
	var aE int32
	var fP, hW, hX int64
	_, _ = fW, hV
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	bh = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	hW = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	if l3 == 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto e
	}
	if aF == 0 {
		goto H
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 67200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 26280
	fU = m.G26
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aG+98397, b)
	a = m.M
f:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if be == 0 {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fI {
		goto m
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fJ
	if fJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bg == 0 {
		goto o
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fM {
		goto o
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fN
	if fN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	fO = m.G1
	Fn8772(m, fO+67190, 139, fO+3194)
	a = m.M
	aE = 0
g:
	m.G0 = b + 112
	return aE
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bd == 0 {
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fG {
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fH
	if fH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc + 67200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + 26280
	hT = m.G26
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bc+98397, b+32)
	a = m.M
	goto e
aM:
	aD = Q + 2
	goto b
aN:
	aD = Q + 3
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aO:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[101])))
	bt = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[102])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bt, f5)
	a = m.M
	if af == 0 {
		goto aP
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		s = af
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	s = af
L:
	f9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ga = m.G32
	if f9 == ga {
		goto aQ
	}
	ag = s
	R = 0
	ce = b + 68
	cf = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	d = Fn8777(m, ag, ce, cf)
	a = m.M
	if R == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	if d == 0 {
		goto q
	}
	ck = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[101])))
	bw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[103])))
	gc = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gb, bw, gc)
	a = m.M
	if ah == 0 {
		goto aS
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		t = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl + 1
	t = ah
N:
	gg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gh = m.G32
	if gg == gh {
		goto aT
	}
	cs = b + 68
	ai = t
	S = 0
	ct = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	p = Fn8777(m, ai, cs, ct)
	a = m.M
	if S == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto O
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	cy = 0
	if p != 0 {
		goto aV
	}
	h = 141
	i = e
	j = cy
a:
	fr = m.G1
	Fn8772(m, fr+67190, h, fr+3194)
	a = m.M
	bM = i
	bN = j
P:
	ac = 0
	ad = bM
	ae = bN
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto R
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	if ft != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if ae == 0 {
		z = ac
		O = ad
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fu {
		z = ac
		O = ad
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fv
	if fv != 0 {
		z = ac
		O = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	z = ac
	O = ad
i:
	fw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fx
	if fx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto u
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto u
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		aE = z
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		aE = z
		goto g
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		aE = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aE = z
	goto g
T:
	bX = 0
	bY = (bX - l2) & 3
	if bY == bX {
		bs = l2
		goto aW
	}
	bq = b + 96 + l2<<2
	bZ = bY
	br = l2
aX:
	fZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fZ == 0 {
		aD = br
		goto b
	}
	b0 = br + 1
	b1 = bZ + -1
	if b1 != 0 {
		bq = bq + 4
		bZ = b1
		br = b0
		goto aX
	}
	bs = b0
aW:
	if uint32(l2+-1) < 3 {
		goto h
	}
	P = b + 96 + bs<<2
	Q = bs
aY:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if f0 == 0 {
		aD = Q
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if f1 != 0 {
		goto aZ
	}
	aD = Q + 1
	goto b
aJ:
	fX = m.G1
	fY = Fn8873(m, l3, bO, b+64, b+96, l2, aF, fX+67200)
	a = m.M
	if fY < 0 {
		goto e
	}
	goto T
H:
	if l2 != 4 {
		goto aL
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bT + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bV + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bW {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bW + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto h
I:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	fS = m.G1
	fT = Fn8873(m, l3, bO, b+64, b+96, l2, aF, fS+67200)
	a = m.M
	if fT < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto T
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bR + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto I
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bQ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bQ + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	goto J
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto K
aZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if f2 == 0 {
		goto aM
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if f3 == 0 {
		goto aN
	}
	b2 = 4
	b3 = Q + b2
	if b3 != b2 {
		P = P + 16
		Q = b3
		goto aY
	}
	goto h
U:
	h = 141
	i = e
	j = 0
	goto a
c:
	if y == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	fq = m.G1
	Fn8772(m, fq+67190, aC, fq+3194)
	a = m.M
	bM = aA
	bN = aB
	goto P
j:
	if I == 0 {
		aA = J
		aB = K
		y = L
		aC = N
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fm {
		aA = J
		aB = K
		y = L
		aC = N
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fn
	if fn != 0 {
		aA = J
		aB = K
		y = L
		aC = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aA = J
	aB = K
	y = L
	aC = N
	goto c
V:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fk {
		I = a2
		J = a3
		K = a4
		L = a6
		N = a7
		goto j
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl
	if fl != 0 {
		I = a2
		J = a3
		K = a4
		L = a6
		N = a7
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	I = a2
	J = a3
	K = a4
	L = a6
	N = a7
	goto j
w:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[104])))
	ax = m.Env.PyUnicode_Concat(m, hQ, H)
	a = m.M
	if ax != 0 {
		goto a8
	}
	bL = 0
	a2 = bL
	a3 = e
	a4 = bL
	a5 = H
	a6 = bL
	a7 = 142
	goto V
d:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if Z == 0 {
		I = W
		J = X
		K = Y
		L = aa
		N = ab
		goto j
	}
	a2 = W
	a3 = X
	a4 = Y
	a5 = Z
	a6 = aa
	a7 = ab
	goto V
x:
	e8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e8 {
		goto X
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e9
	if e9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
X:
	if aX != 0 {
		goto a9
	}
	aA = aW
	aB = aY
	y = aZ
	aC = a0
	goto c
k:
	e7 = 0
	aw = aT
	aW = e
	aX = e7
	aY = aU
	aZ = e7
	a0 = aV
	goto x
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if cC == 0 {
		goto ba
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gm = m.G15
	if bz != gm {
		goto bb
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		H = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cF + 1
	H = r
	goto w
q:
	cB = m.G1
	Fn8772(m, cB+67190, 140, cB+3194)
	a = m.M
	z = 0
	O = e
	goto i
aP:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto bc
	}
	f6 = m.G8
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b8, f7)
	a = m.M
	if f8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b9 = Fn8784(m, bt)
	a = m.M
	if b9 == 0 {
		goto q
	}
	s = b9
	goto L
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cb + 1
be:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ag = bu
	R = bv
	ce = b + 64
	cf = 2
	goto aR
aS:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bf
	}
	gd = m.G8
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, cm, ge)
	a = m.M
	if gf == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cn = Fn8784(m, bw)
	a = m.M
	if cn == 0 {
		goto U
	}
	t = cn
	goto N
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	co = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < co {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = co + 1
bg:
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cp + 1
bh:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	cs = b + 64
	ai = bx
	S = by
	ct = 2
	goto aU
aV:
	gi = m.G33
	if p == gi {
		goto ac
	}
	gj = m.G34
	if p == gj {
		goto ac
	}
	gk = m.G5
	if p != gk {
		goto bi
	}
ac:
	gl = m.G33
	cC = base.B2i32(p == gl)
	goto Y
bi:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cz <= cA {
		cC = cA
		goto Y
	}
	aT = p
	aU = cz
	aV = 141
	goto k
ba:
	gz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[105])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cH == 0 {
		goto bj
	}
	gB = m.G5
	gC = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, gB)
	a = m.M
	cI = gC
bk:
	cJ = 0
	if cJ <= cI {
		goto bl
	}
	h = 144
	i = e
	j = cJ
	goto a
bb:
	gn = m.G11
	if bz != gn {
		goto bm
	}
	gp = m.G11
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aH = gr
ad:
	if aH != 0 {
		H = aH
		goto w
	}
	h = 142
	i = e
	j = cy
	goto a
bm:
	gs = m.G12
	if bz == gs {
		gt = m.G12
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		aH = gv
		goto ad
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[106])))
	gy = m.Env.PyObject_Format(m, r, gx)
	a = m.M
	aH = gy
	goto ad
bj:
	gD = m.G5
	gE = m.Env.PyObject_SetAttr(m, c, cG, gD)
	a = m.M
	cI = gE
	goto bk
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cK + 1
bn:
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G32
	if gF == gG {
		goto bo
	}
	aI = b + 68
	v = 0
	A = d
	aJ = -2147483648
y:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	B = Fn8777(m, A, aI, aJ)
	a = m.M
	if v == cP {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if B != 0 {
		goto bp
	}
	h = 145
	i = e
	j = 0
	goto a
bo:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL + 1
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cM {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM + 1
br:
	bA = 1
	bB = b + 64
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		aI = bB
		v = ak
		A = aj
		aJ = bA
		goto y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		aI = bB
		v = ak
		A = aj
		aJ = bA
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aI = bB
	v = ak
	A = aj
	aJ = bA
	goto y
bp:
	gH = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[107])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cV == 0 {
		goto bs
	}
	gJ = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, c, cU, B)
	a = m.M
	cW = gJ
bt:
	cX = 0
	if cX <= cW {
		goto bu
	}
	aT = B
	aU = cX
	aV = 145
	goto k
bs:
	gK = m.Env.PyObject_SetAttr(m, c, cU, B)
	a = m.M
	cW = gK
	goto bt
bu:
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto af
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bv:
	gL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gM = m.G32
	if gL == gM {
		goto bw
	}
	aK = b + 68
	w = 0
	C = d
	aL = -2147483648
A:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	D = Fn8777(m, C, aK, aL)
	a = m.M
	if w == c5 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto ag
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if D != 0 {
		goto bx
	}
	h = 146
	i = e
	j = 0
	goto a
bw:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c1 + 1
by:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c2 + 1
bz:
	bC = 1
	bD = b + 64
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		aK = bD
		w = am
		C = al
		aL = bC
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		aK = bD
		w = am
		C = al
		aL = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aK = bD
	w = am
	C = al
	aL = bC
	goto A
bx:
	gN = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[108])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if db == 0 {
		goto bA
	}
	gP = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c, da, D)
	a = m.M
	dc = gP
bB:
	dd = 0
	if dd <= dc {
		goto bC
	}
	aT = D
	aU = dd
	aV = 146
	goto k
bA:
	gQ = m.Env.PyObject_SetAttr(m, c, da, D)
	a = m.M
	dc = gQ
	goto bB
bC:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	gR = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[108])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dh == 0 {
		goto bD
	}
	gT = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	u = gT
bE:
	if u != 0 {
		goto bF
	}
	h = 147
	i = e
	j = 0
	goto a
bD:
	gU = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	u = gU
	goto bE
bF:
	gV = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[109])))
	gW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dj == 0 {
		goto bG
	}
	gX = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, u, di)
	a = m.M
	x = gX
bH:
	if x != 0 {
		goto bI
	}
	aT = u
	aU = 0
	aV = 147
	goto k
bG:
	gY = m.Env.PyObject_GetAttr(m, u, di)
	a = m.M
	x = gY
	goto bH
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	gZ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[109])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if dn == 0 {
		goto bJ
	}
	g1 = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, c, dm, x)
	a = m.M
	do = g1
bK:
	dp = 0
	if dp <= do {
		goto bL
	}
	e2 = 147
	e3 = dp
	aS = x
bM:
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e4 {
		goto aj
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e5
	if e5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	e6 = m.G1
	Fn8772(m, e6+67190, e2, e6+3194)
	a = m.M
	bM = e
	bN = e3
	goto P
bJ:
	g2 = m.Env.PyObject_SetAttr(m, c, dm, x)
	a = m.M
	do = g2
	goto bK
bL:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	ds = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[101])))
	bE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[110])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if an == 0 {
		goto bN
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		o = an
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	o = an
al:
	g8 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[108])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dx == 0 {
		goto bO
	}
	ha = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	E = ha
bP:
	dy = 0
	dz = 149
	if E != 0 {
		goto bQ
	}
	bF = 0
	W = bF
	X = e
	Y = bF
	G = o
	Z = bF
	aa = dy
	ab = dz
	goto d
C:
	h = 149
	i = e
	j = 0
	goto a
bN:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bR
	}
	g5 = m.G8
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, du, g6)
	a = m.M
	if g7 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dv = Fn8784(m, bE)
	a = m.M
	if dv == 0 {
		goto C
	}
	o = dv
	goto al
bO:
	hb = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	E = hb
	goto bP
bQ:
	hc = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[111])))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dB == 0 {
		goto bS
	}
	he = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	T = he
bT:
	if T != 0 {
		goto bU
	}
	dC = 0
	W = dC
	X = e
	Y = dC
	G = o
	Z = E
	aa = dy
	ab = dz
	goto d
bS:
	hf = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	T = hf
	goto bT
bU:
	hg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hh = m.G32
	if hg == hh {
		goto bV
	}
	dH = b + 68
	ao = o
	U = 0
	dI = -2147483646
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	g = Fn8777(m, ao, dH, dI)
	a = m.M
	if U == 0 {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	if g == 0 {
		goto C
	}
	dR = 150
	dS = m.Env.PyObject_Size(m, e)
	a = m.M
	if dS == -1 {
		h = dR
		i = e
		j = g
		goto a
	}
	V = m.Env.PyLong_FromSsize_t(m, dS)
	a = m.M
	if V == 0 {
		h = dR
		i = e
		j = g
		goto a
	}
	dT = Fn8890(m, V, g)
	a = m.M
	if 0 <= dT {
		goto bX
	}
	e2 = 150
	e3 = g
	aS = V
	goto bM
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dD {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dD + 1
bY:
	dE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dE + 1
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dF {
		goto ap
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dG
	if dG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	dH = b + 64
	ao = bG
	U = bH
	dI = 3
	goto bW
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	if dT != 0 {
		goto b0
	}
	n = e
E:
	hm = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[112])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hn)+76))
	if ed == 0 {
		goto b1
	}
	ho = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, g)
	a = m.M
	ee = ho
b2:
	if 0 <= ee {
		goto b3
	}
	h = 153
	i = n
	j = g
	goto a
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dW + 1
b4:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hj = m.G32
	if hi == hj {
		goto b5
	}
	F = d
	ar = 0
	aM = b + 68
	aN = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	q = Fn8777(m, F, aM, aN)
	a = m.M
	Fn8758(m, ar)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	d3 = 151
	if q == 0 {
		h = d3
		i = e
		j = g
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d4 + 1
b6:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aO = m.Env.PyObject_VectorcallMethod(m, hl, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		goto G
	}
	bK = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		d8 = bK
		goto b7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7
b7:
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d9
	if d9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if aO == 0 {
		h = d3
		i = e
		j = g
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		n = aO
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		n = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = aO
	goto E
b5:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX + 1
b8:
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dY {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dY + 1
b9:
	bI = 2
	bJ = b + 64
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		F = ap
		ar = aq
		aM = bJ
		aN = bI
		goto F
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		F = ap
		ar = aq
		aM = bJ
		aN = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = ap
	ar = aq
	aM = bJ
	aN = bI
	goto F
b1:
	hp = m.Env.PyObject_SetAttr(m, c, ec, g)
	a = m.M
	ee = hp
	goto b2
b3:
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ef + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	eg = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	f = m.Env.PyObject_VectorcallMethod(m, hr, b+64, int32(-2147483645), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if f == 0 {
		h = 155
		i = n
		j = g
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	hs = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[107])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if em == 0 {
		goto cb
	}
	hu = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	k = hu
cc:
	if k != 0 {
		goto cd
	}
	h = 156
	i = f
	j = g
	goto a
cb:
	hv = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	k = hv
	goto cc
cd:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = en + 1
ce:
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eo + 1
cf:
	ep = 156
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[116])))
	as = Fn8770(m, hx)
	a = m.M
	if as == 0 {
		W = k
		X = f
		Y = g
		G = k
		Z = f
		aa = 0
		ab = ep
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	at = m.Env.PyObject_VectorcallMethod(m, hz, b+64, int32(-2147483646), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto av
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	if at == 0 {
		eu = 0
		W = k
		X = f
		Y = g
		G = k
		Z = eu
		aa = eu
		ab = ep
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aP = m.Env.PyObject_VectorcallMethod(m, hB, b+64, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ax:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto ay
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	if aP == 0 {
		h = 156
		i = f
		j = g
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto az
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
az:
	hC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[108])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eE == 0 {
		goto cg
	}
	hE = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, c, eD)
	a = m.M
	l = hE
ch:
	if l != 0 {
		goto ci
	}
	h = 157
	i = f
	j = g
	goto a
cg:
	hF = m.Env.PyObject_GetAttr(m, c, eD)
	a = m.M
	l = hF
	goto ch
ci:
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eF + 1
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eG + 1
ck:
	eH = 157
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[119])))
	au = Fn8770(m, hH)
	a = m.M
	if au == 0 {
		aw = l
		aW = f
		aX = l
		aY = g
		aZ = f
		a0 = eH
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	av = m.Env.PyObject_VectorcallMethod(m, hJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	eK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eK {
		goto aB
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	if av == 0 {
		aw = l
		aW = f
		aX = l
		aY = g
		aZ = 0
		a0 = eH
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aQ = m.Env.PyObject_VectorcallMethod(m, hL, b+64, int32(-2147483646), int32(0))
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eM {
		goto aC
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	if eN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	eO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	if aQ == 0 {
		h = 157
		i = f
		j = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aF:
	hM = m.G5
	if b5 == hM {
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aR = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aG
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if aR != 0 {
		goto cm
	}
	h = 159
	i = f
	j = g
	goto a
l:
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		ac = eZ
		ad = f
		ae = g
		goto Q
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	ac = e1
	ad = f
	ae = g
	goto Q
cm:
	eX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eX {
		goto l
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eY
	if eY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto l
a9:
	fa = 0
	W = fa
	X = aW
	Y = aY
	G = aX
	Z = fa
	aa = aZ
	ab = a0
	goto d
a8:
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	hR = m.G39
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ay = Fn8777(m, hS, b+68, -2147483647)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fg {
		goto aI
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fh
	if fh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	a1 = 142
	if ay == 0 {
		h = a1
		i = e
		j = ff
		goto a
	}
	az = 0
	Fn8818(m, ay, az, az)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fi {
		h = a1
		i = e
		j = az
		goto a
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fj
	if fj != 0 {
		h = a1
		i = e
		j = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = a1
	i = e
	j = az
	goto a
}
func Fn8900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, gm, b, cr, a8, cs, bR, ct, bS, cu, bT, cv, gn, gp, bU, cw int32
	var bV, cx, bW, cy, a9, gq, gr, gs, gt, gu, cz, cA, bX, bY, gv, bZ int32
	var b0, P, Q, gw, gx, gy, gz, cB, f, cC, s, gA, b1, gB, gC, gD int32
	var gE, gF, cD, b2, gG, cE, gH, gI, B, gJ, cF, ba, gK, gL, gM, cG int32
	var R, cH, cI, gN, gO, ag, ah, cJ, cK, gP, gQ, ai, cL, cM, bb, cN int32
	var cO, cP, cQ, gR, b3, gS, aj, cR, cS, gT, gU, gV, cT, t, gW, gX int32
	var b4, b5, cU, cV, cW, cX, ak, cY, S, cZ, e, c0, c1, c2, c3, c4 int32
	var gY, b6, gZ, al, c5, c6, g0, g1, g2, c7, u, g3, g4, b7, b8, c8 int32
	var c9, da, db, am, dc, T, dd, q, de, df, dg, dh, di, g5, g6, g7 int32
	var g8, dj, dk, dl, dm, dn, do, b9, g9, dp, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, bc, dq, hl, hm, an, ao, dr, ds, ca, cb, dt int32
	var du, bd, w, C, be, dv, c, dw, dx, dy, dz, dA, hn, ho, ap, aq int32
	var dB, dC, cc, cd, dD, dE, x, D, bf, bg, dF, d, dG, dH, dI, dJ int32
	var ce, dK, hp, cf, hq, ar, dL, dM, hr, hs, ht, dN, p, dO, hu, cg int32
	var hv, as, dP, dQ, hw, hx, hy, dR, v, hz, dS, hA, dT, hB, hC, U int32
	var dU, dV, dW, hD, hE, ch, ci, dX, dY, dZ, d0, at, V, d1, d2, h int32
	var d3, d4, d5, d6, d7, d8, d9, ea, W, eb, ec, ed, ee, hF, hG, au int32
	var av, ef, eg, cj, ck, eh, ei, y, bh, bi, E, r, ej, ek, el, em int32
	var en, eo, ep, hH, hI, bj, eq, cl, er, es, et, eu, ev, o, ew, ex int32
	var hJ, hK, g, ey, ez, eA, eB, eC, eD, eE, hL, cm, hM, aw, eF, eG int32
	var hN, hO, hP, eH, X, hQ, hR, ax, eI, eJ, eK, eL, hS, hT, bk, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, hU, hV, ay, hW, hX, az, eV, eW int32
	var eX, eY, eZ, hY, hZ, bl, e0, e1, e2, e3, e4, e5, e6, h0, h1, bm int32
	var e7, e8, e9, fa, fb, fc, fd, h2, h3, aA, fe, ff, h4, h5, bn, fg int32
	var fh, fi, fj, fk, fl, fm, fn, h6, h7, fo, fp, fq, aB, bo, bp, bq int32
	var br, bs, fr, fs, F, h8, h9, aC, aD, bt, bu, bv, aE, bw, bx, by int32
	var bz, ft, fu, fv, fw, fx, ia, ib, aF, fy, fz, fA, cn, fB, fC, bA int32
	var fD, fE, fF, fG, fH, fI, G, H, fJ, i, j, k, l, n, fK, z int32
	var fL, fM, fN, fO, fP, fQ, fR, co, aG, aH, aI, Y, aJ, aK, aL, aM int32
	var aN, fS, fT, bB, bC, bD, bE, bF, bG, bH, bI, fU, fV, Z, aa, ab int32
	var ac, ad, ae, af, aO, aP, aQ, aR, aS, aT, aU, fW, fX, aV, aW, aX int32
	var aY, aZ, bJ, fY, cp, a0, a1, a2, a3, a4, a5, fZ, f0, I, J, K int32
	var L, N, f1, f2, f3, f4, f5, f6, O, A, f7, f8, bK, f9, ga, bL int32
	var gb, gc, bM, gd, ge, a6, bN, ic, id, ie, bO, gf, gg, bP, gh, gi int32
	var bQ, gj, gk, gl, a7 int32
	var ig, ih int64
	_, _ = gs, ie
	cq = 0
	gm = m.G0
	b = gm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cr = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ih
	if l3 == cq {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8 < 0 {
		goto f
	}
	if a8 == 0 {
		goto I
	}
	cs = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a9 + 49593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9 + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9 + 26280
	gq = m.G26
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, a9+98397, b)
	a = m.M
g:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bP == 0 {
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gh {
		goto o
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gi
	if gi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
o:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == 0 {
		goto p
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gj {
		goto p
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gk
	if gk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
p:
	gl = m.G1
	Fn8772(m, gl+49588, 276, gl+3194)
	a = m.M
	a7 = 0
h:
	m.G0 = b + 96
	return a7
f:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bO == 0 {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gg
	if gg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 49593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN + 26280
	ic = m.G26
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bN+98397, b+32)
	a = m.M
	goto f
aW:
	a6 = Q + 2
	goto d
aX:
	a6 = Q + 3
	goto d
aY:
	a6 = l2 + bY
	goto d
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cC {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cC + 1
aZ:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b1)+84))
	gC = m.G25
	if b1 == gC {
		goto q
	}
	if gB&134217728 != 0 {
		goto q
	}
	gD = m.G25
	gE = m.Env.PyType_IsSubtype(m, b1, gD)
	a = m.M
	if gE != 0 {
		goto q
	}
	gF = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[122])))
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if cE == 0 {
		goto a0
	}
	gH = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, b2, cD)
	a = m.M
	B = gH
a1:
	if B != 0 {
		goto a2
	}
	z = 279
b:
	fL = m.G1
	Fn8772(m, fL+49588, z, fL+3194)
	a = m.M
	O = f
	A = 0
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f7 {
		goto L
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f8
	if f8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bK == 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f9 {
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ga
	if ga != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bL == 0 {
		goto s
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gb {
		goto s
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gc
	if gc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bM == 0 {
		a7 = A
		goto h
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gd {
		a7 = A
		goto h
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ge
	if ge != 0 {
		a7 = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	a7 = A
	goto h
M:
	cz = 3
	cA = l2 & cz
	if cA == cz {
		b0 = l2
		goto a3
	}
	bX = b + 80 + l2<<2
	bY = 0
a4:
	gv = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gv == 0 {
		goto aY
	}
	bZ = bY + 1
	if cA^bZ != 3 {
		bX = bX + 4
		bY = bZ
		goto a4
	}
	b0 = l2 + bZ
a3:
	if uint32(l2) < 3 {
		goto i
	}
	P = b + 80 + b0<<2
	Q = b0
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(P)))
	if gw == 0 {
		a6 = Q
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if gx != 0 {
		goto a6
	}
	a6 = Q + 1
	goto d
aT:
	gt = m.G1
	gu = Fn8873(m, l3, cs, b+64, b+80, l2, a8, gt+49593)
	a = m.M
	if gu < 0 {
		goto f
	}
	goto M
I:
	if l2 != 3 {
		goto aV
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cw {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cw + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cx {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cx + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cy + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	goto i
J:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cv {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cv + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	gn = m.G1
	gp = Fn8873(m, l3, cs, b+64, b+80, l2, a8, gn+49593)
	a = m.M
	if gp < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto M
K:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cu + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	goto J
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ct {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ct + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	goto K
a6:
	gy = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if gy == 0 {
		goto aW
	}
	gz = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if gz == 0 {
		goto aX
	}
	cB = Q + 4
	if cB != 3 {
		P = P + 16
		Q = cB
		goto a5
	}
	goto i
k:
	if I == 0 {
		goto t
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto t
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f2
	if f2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if L == 0 {
		goto u
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f3 {
		goto u
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f4
	if f4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	if N == 0 {
		O = J
		A = K
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		O = J
		A = K
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		O = J
		A = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = J
	A = K
	goto j
v:
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fZ {
		I = a0
		J = a1
		K = a3
		L = a4
		N = a5
		goto k
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f0
	if f0 != 0 {
		I = a0
		J = a1
		K = a3
		L = a4
		N = a5
		goto k
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	I = a0
	J = a1
	K = a3
	L = a4
	N = a5
	goto k
l:
	fY = m.G1
	Fn8772(m, fY+49588, bJ, fY+3194)
	a = m.M
	cp = 0
	if aX == cp {
		I = aV
		J = aW
		K = cp
		L = aY
		N = aZ
		goto k
	}
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = cp
	a4 = aY
	a5 = aZ
	goto v
w:
	fW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fW {
		aV = aO
		aW = aP
		aX = aQ
		aY = aR
		aZ = aS
		bJ = aT
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fX
	if fX != 0 {
		aV = aO
		aW = aP
		aX = aQ
		aY = aR
		aZ = aS
		bJ = aT
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aV = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
	bJ = aT
	goto l
e:
	if af == 0 {
		aV = Z
		aW = aa
		aX = ab
		aY = ac
		aZ = ad
		bJ = ae
		goto l
	}
	aO = Z
	aP = aa
	aQ = ab
	aR = ac
	aS = ad
	aT = ae
	aU = af
	goto w
N:
	fU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fU {
		Z = bB
		aa = bC
		ab = bD
		ac = bF
		ad = bG
		ae = bH
		af = bI
		goto e
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fV
	if fV != 0 {
		Z = bB
		aa = bC
		ab = bD
		ac = bF
		ad = bG
		ae = bH
		af = bI
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	Z = bB
	aa = bC
	ab = bD
	ac = bF
	ad = bG
	ae = bH
	af = bI
	goto e
m:
	fS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fS {
		goto O
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fT
	if fT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	if aJ == 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aK
		ad = aL
		ae = aM
		af = aN
		goto e
	}
	bB = aG
	bC = aH
	bD = aI
	bE = aJ
	bF = aK
	bG = aL
	bH = aM
	bI = aN
	goto N
P:
	co = 0
	aG = fN
	aH = f
	aI = fO
	Y = fP
	aJ = co
	aK = fQ
	aL = co
	aM = fR
	aN = co
	goto m
Q:
	fM = 0
	fN = fM
	fO = cF
	fP = B
	fQ = fM
	fR = 279
	goto P
q:
	cQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[101])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[102])))
	gS = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gR, b3, gS)
	a = m.M
	if aj == 0 {
		goto bd
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		t = aj
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cR + 1
	t = aj
R:
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gX = m.G32
	if gW == gX {
		goto be
	}
	ak = t
	cY = b + 68
	S = 0
	cZ = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	e = Fn8777(m, ak, cY, cZ)
	a = m.M
	if S == 0 {
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		goto S
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
S:
	if e != 0 {
		goto bg
	}
	z = 280
	goto b
a0:
	gI = m.Env.PyObject_GetAttr(m, b2, cD)
	a = m.M
	B = gI
	goto a1
a2:
	gJ = m.G1
	cF = 0
	ba = m.Env.PyObject_Repr(m, B)
	a = m.M
	if ba == cF {
		goto Q
	}
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[106])))
	gL = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gM = m.G15
	if gL == gM {
		R = ba
		goto bh
	}
	cG = Fn8885(m, ba, gK)
	a = m.M
	if cG == 0 {
		goto Q
	}
	R = cG
bh:
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cH {
		goto T
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cI
	if cI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[123])))
	ag = m.Env.PyUnicode_Concat(m, gO, R)
	a = m.M
	if ag == 0 {
		ah = 0
		bB = ah
		bC = f
		bD = ah
		bE = R
		bF = ah
		bG = ah
		bH = 278
		bI = ah
		goto N
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cJ {
		goto U
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cK
	if cK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	gP = m.G26
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	ai = Fn8777(m, gQ, b+68, -2147483647)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
V:
	bb = 278
	if ai == 0 {
		z = bb
		goto b
	}
	cN = 0
	Fn8818(m, ai, cN, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		z = bb
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		z = bb
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	z = bb
	goto b
bd:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto W
	}
	gT = m.G8
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cS, gU)
	a = m.M
	if gV != 0 {
		goto bi
	}
	z = 280
	goto b
W:
	cT = Fn8784(m, b3)
	a = m.M
	if cT != 0 {
		t = cT
		goto R
	}
	z = 280
	goto b
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = cU + 1
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < cV {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = cV + 1
bk:
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cW {
		goto X
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	if cX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ak = b4
	cY = b + 64
	S = b5
	cZ = 2
	goto bf
bg:
	c4 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[101])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[103])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gY, b6, gZ)
	a = m.M
	if al == 0 {
		goto bl
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		u = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c5 + 1
	u = al
Y:
	g3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bm
	}
	am = u
	dc = b + 68
	T = 0
	dd = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn8777(m, am, dc, dd)
	a = m.M
	if T == 0 {
		goto y
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto Z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Z:
	di = 0
	if q != 0 {
		goto bo
	}
	G = di
	H = 281
c:
	fJ = 0
	i = G
	j = f
	k = fJ
	l = fJ
	n = H
a:
	fK = m.G1
	Fn8772(m, fK+49588, n, fK+3194)
	a = m.M
	a0 = i
	a1 = j
	a2 = e
	a3 = 0
	a4 = k
	a5 = l
	goto v
aa:
	G = 0
	H = 281
	goto c
bl:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bp
	}
	g0 = m.G8
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, c6, g1)
	a = m.M
	if g2 == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	c7 = Fn8784(m, b6)
	a = m.M
	if c7 == 0 {
		goto aa
	}
	u = c7
	goto Y
bm:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < c8 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = c8 + 1
bq:
	c9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < c9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = c9 + 1
br:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto ab
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	am = b7
	dc = b + 64
	T = b8
	dd = 2
	goto bn
bo:
	g5 = m.G33
	if q == g5 {
		goto ac
	}
	g6 = m.G34
	if q == g6 {
		goto ac
	}
	g7 = m.G5
	if q != g7 {
		goto bs
	}
ac:
	g8 = m.G33
	dm = base.B2i32(q == g8)
bt:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dn {
		goto ad
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = do
	if do != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	if dm == 0 {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g9 = m.G15
	if b9 != g9 {
		goto bv
	}
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dp {
		F = s
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dp + 1
	F = s
ae:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[104])))
	aC = m.Env.PyUnicode_Concat(m, h9, F)
	a = m.M
	if aC != 0 {
		goto bw
	}
	aD = 0
	bt = aD
	bu = f
	bv = aD
	aE = F
	bw = aD
	bx = aD
	by = 282
	bz = aD
af:
	ft = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ft {
		goto ag
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fu
	if fu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ag:
	if bv == 0 {
		Z = bt
		aa = bu
		ab = e
		ac = bw
		ad = bx
		ae = by
		af = bz
		goto e
	}
	aG = bt
	aH = bu
	aI = e
	Y = bv
	aJ = 0
	aK = bw
	aL = bx
	aM = by
	aN = bz
	goto m
ah:
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	i = fE
	j = f
	k = fG
	l = fH
	n = fI
	goto a
bw:
	fv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fv {
		goto ai
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fw
	if fw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	ia = m.G39
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	aF = Fn8777(m, ib, b+68, -2147483647)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto aj
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fz
	if fz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	fA = 282
	if aF == 0 {
		G = fx
		H = fA
		goto c
	}
	cn = 0
	Fn8818(m, aF, cn, cn)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fB {
		G = cn
		H = fA
		goto c
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fC
	bA = 0
	fD = 282
	if fC != 0 {
		G = bA
		H = fD
		goto c
	}
	fE = bA
	fF = aF
	fG = bA
	fH = bA
	fI = fD
	goto ah
ak:
	fr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fr {
		i = bo
		j = f
		k = bq
		l = br
		n = bs
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fs
	if fs == 0 {
		fE = bo
		fF = bp
		fG = bq
		fH = br
		fI = bs
		goto ah
	}
	i = bo
	j = f
	k = bq
	l = br
	n = bs
	goto a
bs:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dj <= dk {
		dm = dk
		goto bt
	}
	dl = 0
	bo = dl
	bp = q
	bq = dj
	br = dl
	bs = 281
	goto ak
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dq + 1
bx:
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hm = m.G32
	if hl == hm {
		goto by
	}
	bd = b + 68
	w = 0
	C = e
	be = -2147483648
z:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	c = Fn8777(m, C, bd, be)
	a = m.M
	if w == dv {
		goto A
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dw {
		goto A
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dx
	if dx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto al
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dz
	if dz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
al:
	if c != 0 {
		goto bz
	}
	G = 0
	H = 283
	goto c
bv:
	ha = m.G11
	if b9 != ha {
		goto bA
	}
	hb = m.G11
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
	hd = m.T0[hc].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bc = hd
am:
	if bc != 0 {
		F = bc
		goto ae
	}
	G = di
	H = 282
	goto c
bA:
	he = m.G12
	if b9 == he {
		hf = m.G12
		hg = *(*int32)(unsafe.Add(a, uint32(hf)+44))
		hh = m.T0[hg].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bc = hh
		goto am
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[106])))
	hk = m.Env.PyObject_Format(m, s, hj)
	a = m.M
	bc = hk
	goto am
by:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dr + 1
bB:
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ds + 1
bC:
	ca = 1
	cb = b + 64
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		bd = cb
		w = ao
		C = an
		be = ca
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		bd = cb
		w = ao
		C = an
		be = ca
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bd = cb
	w = ao
	C = an
	be = ca
	goto z
bz:
	dA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dA + 1
bD:
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = m.G32
	if hn == ho {
		goto bE
	}
	x = 0
	D = e
	bf = b + 68
	bg = -2147483648
B:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	d = Fn8777(m, D, bf, bg)
	a = m.M
	if x == dF {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	dI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	ce = 0
	if d != 0 {
		goto bF
	}
	i = c
	j = f
	k = 0
	l = ce
	n = 284
	goto a
bE:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB + 1
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC + 1
bH:
	cc = 1
	cd = b + 64
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		x = aq
		D = ap
		bf = cd
		bg = cc
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dE
	if dE != 0 {
		x = aq
		D = ap
		bf = cd
		bg = cc
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	x = aq
	D = ap
	bf = cd
	bg = cc
	goto B
bF:
	dK = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[101])))
	cf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[110])))
	hq = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hp, cf, hq)
	a = m.M
	if ar == 0 {
		goto bI
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dL {
		p = ar
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dL + 1
	p = ar
ao:
	dO = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[101])))
	cg = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[124])))
	hv = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hu, cg, hv)
	a = m.M
	if as == 0 {
		goto bJ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dP {
		v = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dP + 1
	v = as
ap:
	hz = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[111])))
	hA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dT == 0 {
		goto bK
	}
	hB = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, v, dS)
	a = m.M
	U = hB
bL:
	if U != 0 {
		goto bM
	}
	dU = 0
	bt = c
	bu = f
	bv = p
	aE = v
	bw = d
	bx = dU
	by = 285
	bz = dU
	goto af
bI:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto aq
	}
	hr = m.G8
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dM, hs)
	a = m.M
	if ht != 0 {
		goto bN
	}
	i = c
	j = f
	k = d
	l = ce
	n = 285
	goto a
aq:
	dN = Fn8784(m, cf)
	a = m.M
	if dN != 0 {
		p = dN
		goto ao
	}
	i = c
	j = f
	k = d
	l = ce
	n = 285
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	fN = c
	fO = e
	fP = p
	fQ = d
	fR = 285
	goto P
bJ:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bO
	}
	hw = m.G8
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, dQ, hx)
	a = m.M
	if hy == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dR = Fn8784(m, cg)
	a = m.M
	if dR == 0 {
		goto ar
	}
	v = dR
	goto ap
bK:
	hC = m.Env.PyObject_GetAttr(m, v, dS)
	a = m.M
	U = hC
	goto bL
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dV {
		goto as
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dW
	if dW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	hD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hE = m.G32
	if hD == hE {
		goto bP
	}
	at = p
	V = 0
	d1 = b + 68
	d2 = -2147483646
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	h = Fn8777(m, at, d1, d2)
	a = m.M
	if V == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	d5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	d7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d7 {
		goto au
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d8
	if d8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	if h != 0 {
		goto bR
	}
	i = c
	j = f
	k = d
	l = 0
	n = 285
	goto a
bP:
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dX + 1
bS:
	dY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dY + 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
av:
	at = ch
	V = ci
	d1 = b + 64
	d2 = 3
	goto bQ
bR:
	d9 = 286
	ea = m.Env.PyObject_Size(m, f)
	a = m.M
	if ea == -1 {
		i = c
		j = f
		k = d
		l = h
		n = d9
		goto a
	}
	W = m.Env.PyLong_FromSsize_t(m, ea)
	a = m.M
	if W == 0 {
		i = c
		j = f
		k = d
		l = h
		n = d9
		goto a
	}
	eb = Fn8890(m, W, h)
	a = m.M
	if !(0 <= eb) {
		bo = c
		bp = W
		bq = d
		br = h
		bs = 286
		goto ak
	}
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto aw
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	if eb != 0 {
		goto bU
	}
	o = f
E:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ex = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483645), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ey {
		goto ax
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ez
	if ez != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	if g != 0 {
		goto bW
	}
	i = c
	j = o
	k = d
	l = h
	n = 288
	goto a
bU:
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ee {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ee + 1
bX:
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = m.G32
	if hF == hG {
		goto bY
	}
	y = 0
	bh = b + 68
	bi = -2147483647
	E = e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn8777(m, E, bh, bi)
	a = m.M
	if y == 0 {
		goto G
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto G
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto ay
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	en = 287
	if r == 0 {
		i = c
		j = f
		k = d
		l = h
		n = en
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eo + 1
bZ:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ep
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eq {
		goto H
	}
	cl = eq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	if cl != 0 {
		es = cl
		goto b0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < er {
		goto H
	}
	es = er
b0:
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if bj == 0 {
		i = c
		j = f
		k = d
		l = h
		n = en
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		o = bj
		goto E
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev != 0 {
		o = bj
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = bj
	goto E
bY:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ef + 1
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eg {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eg + 1
b2:
	cj = 2
	ck = b + 64
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eh {
		y = av
		bh = ck
		bi = cj
		E = au
		goto F
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ei
	if ei != 0 {
		y = av
		bh = ck
		bi = cj
		E = au
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = av
	bh = ck
	bi = cj
	E = au
	goto F
bW:
	eA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eA {
		goto az
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eB
	if eB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
b3:
	eD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eD + 1
b4:
	eE = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[101])))
	cm = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[119])))
	hM = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hL, cm, hM)
	a = m.M
	if aw == 0 {
		goto b5
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eF {
		X = aw
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eF + 1
	X = aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ax = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto aB
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aB:
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aC
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	if ax != 0 {
		goto b6
	}
	aO = c
	aP = g
	aQ = e
	aR = d
	aS = h
	aT = 289
	aU = c
	goto w
aD:
	bt = c
	bu = g
	bv = 0
	aE = g
	bw = d
	bx = h
	by = 289
	bz = c
	goto af
b5:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b7
	}
	hN = m.G8
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, eG, hO)
	a = m.M
	if hP == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eH = Fn8784(m, cm)
	a = m.M
	if eH == 0 {
		goto aD
	}
	X = eH
	goto aA
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, hT, b+64, int32(-2147483646), int32(0))
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto aF
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	if eP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if bk != 0 {
		goto b8
	}
	aB = 289
n:
	i = c
	j = g
	k = d
	l = h
	n = aB
	goto a
b8:
	eQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eQ {
		goto aG
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eR
	if eR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eS {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eS + 1
b9:
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eT + 1
ca:
	eU = 290
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[116])))
	ay = Fn8770(m, hV)
	a = m.M
	if ay == 0 {
		aG = c
		aH = g
		aI = e
		Y = d
		aJ = g
		aK = d
		aL = h
		aM = eU
		aN = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	az = m.Env.PyObject_VectorcallMethod(m, hX, b+64, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eV {
		goto aH
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eW
	if eW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aI:
	if az == 0 {
		eZ = 0
		aG = c
		aH = g
		aI = e
		Y = d
		aJ = eZ
		aK = d
		aL = h
		aM = eU
		aN = eZ
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bl = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e0 {
		goto aJ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e1
	if e1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto aK
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	if bl == 0 {
		aB = 290
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e4 {
		goto aL
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5
	if e5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e6 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gA
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, h1, b+64, int32(-2147483646), int32(0))
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto aM
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	if e8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	if bm == 0 {
		aB = 291
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e9 {
		goto aN
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fa
	if fa != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aN:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fb {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fb + 1
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fc + 1
cd:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, h3, b+64, int32(-2147483647), fd)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto aO
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ff
	if ff != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	if aA == 0 {
		aO = c
		aP = g
		aQ = e
		aR = d
		aS = h
		aT = 292
		aU = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bn = m.Env.PyObject_VectorcallMethod(m, h5, b+64, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto aP
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fh
	if fh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		goto aQ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fj
	if fj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	if bn == 0 {
		aB = 292
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fk {
		goto aR
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fl
	if fl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fm + 1
ce:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fn
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fo = m.Env.PyObject_VectorcallMethod(m, h7, b+64, int32(-2147483647), fn)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto aS
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	if fo != 0 {
		a0 = c
		a1 = g
		a2 = e
		a3 = fo
		a4 = d
		a5 = h
		goto v
	}
	aB = 293
	goto n
}
func Fn9275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, cs, gc, aU, ct, bz, cu, bA, cv, bB, gd, ge, bC, cw, bD int32
	var cx, aV, gf, gg, gh, bE, gi, gj, cy, bF, bG, cz, gk, cA, cB, bH int32
	var S, T, gl, gm, gn, gp, cC, cD, d, U, gq, bI, gr, ag, cE, cF int32
	var gs, gt, gu, cG, v, cH, cI, cJ, cK, cL, gv, cM, cN, bJ, aW, cO int32
	var e, cP, cQ, ah, gw, cR, gx, cS, gy, gz, s, cT, cU, gA, gB, f int32
	var cV, bK, cW, cX, cY, cZ, c0, q, gC, c1, c2, gD, ai, bL, c3, bM int32
	var c4, c5, c6, c7, aj, c8, bN, bO, bP, gE, gF, bQ, c9, gG, gH, gI int32
	var gJ, bR, da, db, gK, gL, ak, dc, aX, al, dd, de, df, dg, dh, r int32
	var gM, bS, di, gN, am, bT, dj, bU, dk, dl, dm, dn, an, do, bV, bW int32
	var bX, gO, gP, bY, dp, gQ, gR, gS, gT, bZ, dq, gU, gV, ao, dr, aY int32
	var ap, ds, dt, gW, gX, w, du, dv, V, b0, aq, dw, dx, gY, gZ, b1 int32
	var b2, dy, dz, dA, dB, ar, dC, b3, dD, as, dE, dF, dG, dH, dI, b4 int32
	var b5, dJ, dK, b6, dL, dM, g0, b7, g1, at, dN, dO, g2, g3, g4, dP int32
	var y, g5, dQ, g6, dR, g7, g8, z, dS, dT, g9, ha, b8, b9, dU, dV int32
	var dW, dX, dY, W, au, dZ, d0, c, d1, d2, d3, d4, d5, d6, d7, hb int32
	var d8, hc, d9, hd, he, A, hf, ea, hg, eb, ca, hh, hi, cb, ec, hj int32
	var hk, hl, hm, ed, ee, aZ, ef, eg, eh, ei, h, E, B, ej, ek, el int32
	var hn, em, en, cc, a0, eo, g, ep, eq, av, er, es, et, ho, eu, hp int32
	var ev, hq, hr, t, ew, ex, hs, ht, aw, ey, cd, ez, eA, eB, hu, hv int32
	var a1, eC, eD, eE, eF, eG, eH, eI, eJ, hw, hx, i, eK, eL, ax, hy int32
	var eM, hz, hA, hB, hC, ce, eN, hD, ay, cf, eO, cg, eP, eQ, eR, eS int32
	var az, eT, ch, ci, cj, hE, hF, ck, eU, hG, hH, hI, hJ, hK, eV, hL int32
	var hM, eW, hN, hO, hP, hQ, hR, eX, hS, hT, hU, hV, C, hW, hX, hY int32
	var hZ, h0, a2, eY, eZ, X, h1, h2, aA, e0, a3, o, e1, e2, e3, e4 int32
	var h3, h4, e5, e6, e7, p, e8, e9, fa, fb, h5, h6, Y, fc, fd, fe int32
	var ff, fg, h7, h8, u, fh, cl, h9, ia, F, fi, fj, cm, fk, cn, ib int32
	var ic, Z, fl, fm, aB, fn, fo, id, ie, aC, aD, fp, fq, co, cp, fr int32
	var fs, a4, G, aE, a5, aF, ft, fu, fv, fw, fx, fy, fz, cq, fA, fB int32
	var fC, fD, fE, fF, fG, fH, aG, aH, a6, a7, a8, a9, ba, bb, bc, bd int32
	var aI, be, bf, bg, bh, bi, aa, fI, fJ, fK, fL, bj, bk, bl, bm, bn int32
	var fM, fN, bo, bp, bq, br, bs, fO, fP, j, k, l, n, fQ, ab, H int32
	var ac, ad, ae, af, fR, fS, aJ, aK, aL, aM, aN, fT, fU, aO, aP, aQ int32
	var bt, fV, cr, I, J, K, L, N, fW, fX, O, P, Q, R, fY, fZ int32
	var f0, f1, x, D, bu, f2, f3, bv, f4, f5, aR, bw, ig, ih, ii, bx int32
	var f6, f7, by, f8, f9, ga, aS, aT int32
	var ij int64
	var ik, il float64
	_, _ = gh, ii
	gb = m.G0
	b = gb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	ij = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	if l3 == 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto h
	}
	if aU == 0 {
		goto O
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto P
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 70247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 26280
	gf = m.G26
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aV+98397, b)
	a = m.M
i:
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by == 0 {
		goto u
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto u
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	ga = m.G1
	Fn9099(m, ga+70222, 670, ga+1117)
	a = m.M
	aS = b
	aT = 0
j:
	m.G0 = aS + 80
	return aT
h:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f6 {
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f7
	if f7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 70247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw + 26280
	ig = m.G26
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, bw+98397, b+32)
	a = m.M
	goto h
aR:
	aR = S + 2
	goto d
aS:
	aR = S + 3
	goto d
k:
	cD = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[127])))
	bI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[128])))
	gr = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bI, gr)
	a = m.M
	if ag == 0 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		v = ag
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE + 1
	v = ag
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cH + 1
aU:
	cI = 0
	cJ = Fn9276(m, v, d)
	a = m.M
	if cI <= cJ {
		goto aV
	}
	cK = 0
	ab = cI
	H = v
	ac = d
	ad = cK
	ae = cK
	af = 677
l:
	fR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fR {
		goto R
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fS
	if fS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if ac == 0 {
		aO = ab
		aP = ad
		aQ = ae
		bt = af
		goto v
	}
	aJ = ab
	aK = ac
	aL = ad
	aM = ae
	aN = af
S:
	fT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fT {
		aO = aJ
		aP = aL
		aQ = aM
		bt = aN
		goto v
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fU
	if fU != 0 {
		aO = aJ
		aP = aL
		aQ = aM
		bt = aN
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aO = aJ
	aP = aL
	aQ = aM
	bt = aN
v:
	fV = m.G1
	Fn9099(m, fV+70222, bt, fV+1117)
	a = m.M
	cr = 0
	if aO == cr {
		O = b
		P = aP
		Q = aQ
		R = cr
		goto w
	}
	I = aO
	J = b
	K = aP
	L = aQ
	N = cr
m:
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		O = J
		P = K
		Q = L
		R = N
		goto w
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		O = J
		P = K
		Q = L
		R = N
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	O = J
	P = K
	Q = L
	R = N
w:
	if Q == 0 {
		goto x
	}
	fY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fY {
		goto x
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ
	if fZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if P == 0 {
		x = O
		D = R
		goto n
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		x = O
		D = R
		goto n
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		x = O
		D = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	x = O
	D = R
n:
	bu = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bu == 0 {
		goto y
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f2 {
		goto y
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f3
	if f3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	bv = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if bv == 0 {
		aS = x
		aT = D
		goto j
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		aS = x
		aT = D
		goto j
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		aS = x
		aT = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aS = x
	aT = D
	goto j
T:
	cy = (2 - l2) & 3
	if cy == 0 {
		bH = l2
		goto aW
	}
	bF = l2
	bG = b + 56 + l2<<2
	cz = cy
aX:
	gk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gk == 0 {
		aR = bF
		goto d
	}
	cA = bF + 1
	cB = cz + -1
	if cB != 0 {
		bF = cA
		bG = bG + 4
		cz = cB
		goto aX
	}
	bH = cA
aW:
	if uint32(l2+1) < 3 {
		goto k
	}
	S = bH
	T = b + 56 + bH<<2
aY:
	gl = *(*int32)(unsafe.Add(a, uint32(T)))
	if gl == 0 {
		aR = S
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if gm != 0 {
		goto aZ
	}
	aR = S + 1
	goto d
aO:
	bE = 0
	gi = m.G1
	gj = Fn9199(m, l3, ct, b+64, bE, b+56, l2, aU, gi+70247, bE)
	a = m.M
	if gj < bE {
		goto h
	}
	goto T
O:
	if l2 != 2 {
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cw + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cx + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto k
P:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = 0
	gd = m.G1
	ge = Fn9199(m, l3, ct, b+64, bB, b+56, l2, aU, gd+70247, bB)
	a = m.M
	if ge < bB {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto T
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cu + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	goto P
aZ:
	gn = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if gn == 0 {
		goto aR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if gp == 0 {
		goto aS
	}
	cC = S + 4
	if cC != 2 {
		S = cC
		T = T + 16
		goto aY
	}
	goto k
a:
	fQ = m.G1
	Fn9099(m, fQ+70222, n, fQ+1117)
	a = m.M
	I = j
	J = b
	K = k
	L = l
	N = cT
	goto m
U:
	fP = 0
	j = e
	k = fP
	l = fP
	n = 678
	goto a
e:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if al == 0 {
		goto a4
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = df + 1
a5:
	I = e
	J = b
	K = 0
	L = f
	N = f
	goto m
o:
	al = int32(uint32(aX^-1) >> 31)
	goto e
z:
	if ak != 0 {
		goto a6
	}
	al = 1
	goto e
a7:
	gK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = gK - gL
	goto z
W:
	db = m.G1
	Fn9099(m, db+70222, 677, db+1117)
	a = m.M
	x = b
	D = 0
	goto n
aT:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto a8
	}
	gs = m.G8
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cF, gt)
	a = m.M
	if gu == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cG = Fn9102(m, bI)
	a = m.M
	if cG == 0 {
		goto W
	}
	v = cG
	goto Q
aV:
	if cJ == 0 {
		goto a9
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cL + 1
ba:
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = gv
	aW = v
bb:
	if 1073741823 < bJ {
		e = aW
		goto A
	}
	cO = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		e = aW
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aW
A:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
	if ah == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	gw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[129])))
	gx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cS == 0 {
		goto bc
	}
	gy = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, U, cR)
	a = m.M
	s = gy
bd:
	cT = 0
	if s == cT {
		goto U
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = m.Env.PyObject_VectorcallMethod(m, gB, b+64, int32(-2147483646), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto C
	}
	bK = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		cX = bK
		goto bf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW
bf:
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if f == 0 {
		goto U
	}
	cZ = 679
	c0 = m.Env.PyObject_Size(m, f)
	a = m.M
	if c0 != -1 {
		goto bg
	}
	j = e
	k = 0
	l = f
	n = cZ
	goto a
a9:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		e = d
		goto A
	}
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	bJ = cN
	aW = d
	goto bb
bc:
	gz = m.Env.PyObject_GetAttr(m, U, cR)
	a = m.M
	s = gz
	goto bd
bg:
	q = m.Env.PyLong_FromSsize_t(m, c0)
	a = m.M
	if q == 0 {
		j = e
		k = 0
		l = f
		n = cZ
		goto a
	}
	gC = m.G5
	if q == gC {
		goto Y
	}
	c1 = 1
	if q == d {
		al = c1
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gD = m.G11
	if c2 != gD {
		goto bh
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai != bL {
		goto bi
	}
	aj = int32(uint32(ai) >> 3)
bj:
	if aj == 0 {
		al = c1
		goto e
	}
	if aj == 1 {
		goto a7
	}
	c8 = aj<<2 + 8
	bN = aj
	bO = q + c8
	bP = d + c8
bk:
	gE = *(*int32)(unsafe.Add(a, uint32(bO)))
	gF = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = gE - gF
	if uint32(bN) < 2 {
		ak = bQ
		goto z
	}
	c9 = -4
	if bQ == 0 {
		bN = bN + -1
		bO = bO + c9
		bP = bP + c9
		goto bk
	}
	ak = bQ
	goto z
Z:
	da = 0
	if da <= bR {
		al = bR
		goto e
	}
	ab = e
	H = q
	ac = 0
	ad = da
	ae = f
	af = 679
	goto l
Y:
	gI = m.Env.PyObject_RichCompare(m, q, d, int32(5))
	a = m.M
	gJ = Fn9218(m, gI)
	a = m.M
	bR = gJ
	goto Z
bh:
	gG = m.G12
	if c2 != gG {
		goto Y
	}
	gH = Fn9277(m, q, d)
	a = m.M
	bR = gH
	goto Z
bi:
	c3 = 3
	bM = ai & c3
	c4 = bL & c3
	if !(uint32(bM) <= uint32(c4)) {
		aX = -1
		goto o
	}
	if !(uint32(c4) <= uint32(bM)) {
		aX = 1
		goto o
	}
	c5 = 3
	c6 = int32(uint32(ai) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bL)>>(uint(c5)%32))) * (1 - bM)
	if c7 != 0 {
		aX = c7
		goto o
	}
	aj = c6
	goto bj
a6:
	if ai&2 != 0 {
		goto bl
	}
	dc = ak
bm:
	aX = dc
	goto o
bl:
	dc = 0 - ak
	goto bm
a4:
	dg = 681
	dh = m.Env.PyObject_Size(m, f)
	a = m.M
	if dh == -1 {
		j = e
		k = 0
		l = f
		n = dg
		goto a
	}
	r = m.Env.PyLong_FromSsize_t(m, dh)
	a = m.M
	if r == 0 {
		j = e
		k = 0
		l = f
		n = dg
		goto a
	}
	gM = m.G5
	if r == gM {
		goto aa
	}
	bS = 0
	if r == e {
		ap = bS
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gN = m.G11
	if di != gN {
		goto bn
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if am != bT {
		goto bo
	}
	an = int32(uint32(am) >> 3)
bp:
	if an == 0 {
		ap = bS
		goto p
	}
	if an == 1 {
		goto bq
	}
	do = an<<2 + 8
	bV = an
	bW = r + do
	bX = e + do
br:
	gO = *(*int32)(unsafe.Add(a, uint32(bW)))
	gP = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = gO - gP
	if uint32(bV) < 2 {
		ao = bY
		goto ab
	}
	dp = -4
	if bY == 0 {
		bV = bV + -1
		bW = bW + dp
		bX = bX + dp
		goto br
	}
	ao = bY
ab:
	if ao == 0 {
		ap = bS
		goto p
	}
	if am&2 != 0 {
		goto bs
	}
	dr = ao
bt:
	aY = dr
D:
	ap = int32(uint32(aY) >> 31)
p:
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto ac
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if ap == 0 {
		goto bu
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[131])))
	w = Fn9080(m, gX)
	a = m.M
	if w != 0 {
		goto bv
	}
	j = e
	k = 0
	l = f
	n = 682
	goto a
bq:
	gU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = gU - gV
	goto ab
ad:
	dq = 0
	if dq <= bZ {
		ap = bZ
		goto p
	}
	ab = e
	H = r
	ac = 0
	ad = dq
	ae = f
	af = 681
	goto l
aa:
	gS = m.Env.PyObject_RichCompare(m, r, e, int32(0))
	a = m.M
	gT = Fn9218(m, gS)
	a = m.M
	bZ = gT
	goto ad
bn:
	gQ = m.G12
	if di != gQ {
		goto aa
	}
	gR = Fn9278(m, r, e)
	a = m.M
	bZ = gR
	goto ad
bo:
	dj = 3
	bU = am & dj
	dk = bT & dj
	if !(uint32(bU) <= uint32(dk)) {
		aY = -1
		goto D
	}
	if !(uint32(dk) <= uint32(bU)) {
		aY = 1
		goto D
	}
	dl = 3
	dm = int32(uint32(am) >> (uint(dl) % 32))
	dn = (dm - int32(uint32(bT)>>(uint(dl)%32))) * (1 - bU)
	if dn != 0 {
		aY = dn
		goto D
	}
	an = dm
	goto bp
bs:
	dr = 0 - ao
	goto bt
q:
	fO = m.G1
	Fn9099(m, fO+70222, bs, fO+1117)
	a = m.M
	I = bo
	J = bp
	K = bq
	L = br
	N = 0
	goto m
ae:
	fM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fM {
		bo = bj
		bp = b
		bq = bl
		br = bm
		bs = bn
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fN
	if fN != 0 {
		bo = bj
		bp = b
		bq = bl
		br = bm
		bs = bn
		goto q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bo = bj
	bp = b
	bq = bl
	br = bm
	bs = bn
	goto q
E:
	fI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fI {
		goto af
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fJ
	if fJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
af:
	if aa == 0 {
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fK {
		goto F
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fL
	if fL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if bf == 0 {
		bo = be
		bp = b
		bq = bg
		br = bh
		bs = bi
		goto q
	}
	bj = be
	bk = bf
	bl = bg
	bm = bh
	bn = bi
	goto ae
r:
	aI = a8
	be = a9
	bf = 0
	bg = ba
	bh = bb
	bi = bc
	aa = bd
	goto E
ag:
	a8 = w
	a9 = e
	ba = 0
	bb = f
	bc = du
	bd = 0
	goto r
ah:
	j = e
	k = 0
	l = f
	n = 684
	goto a
s:
	ab = e
	H = A
	ac = 0
	ad = a6
	ae = c
	af = a7
	goto l
ai:
	a8 = c
	a9 = h
	ba = g
	bb = c
	bc = 690
	bd = ew
	goto r
f:
	j = h
	k = aG
	l = c
	n = aH
	goto a
aj:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	j = fD
	k = fF
	l = fG
	n = fH
	goto a
bu:
	dM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[127])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[132])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b7, g1)
	a = m.M
	if at == 0 {
		goto bw
	}
	dN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dN {
		y = at
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dN + 1
	y = at
ak:
	g5 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[133])))
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dR == 0 {
		goto bx
	}
	g7 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, y, dQ)
	a = m.M
	z = g7
by:
	if z != 0 {
		goto bz
	}
	bj = e
	bk = y
	bl = 0
	bm = f
	bn = 684
	goto ae
bv:
	du = 682
	dv = m.Env.PyObject_Size(m, f)
	a = m.M
	if dv == -1 {
		goto ag
	}
	V = m.Env.PyLong_FromSsize_t(m, dv)
	a = m.M
	if V == 0 {
		goto ag
	}
	b0 = 0
	aq = Fn9253(m, d, V, b0)
	a = m.M
	if aq == b0 {
		a8 = w
		a9 = e
		ba = b0
		bb = f
		bc = du
		bd = V
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	gY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gZ = m.G32
	if gY == gZ {
		goto bA
	}
	ar = w
	dC = b + 68
	b3 = 0
	dD = -2147483646
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	as = Fn9083(m, ar, dC, dD, 0)
	a = m.M
	Fn9066(m, b3)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	dI = 682
	b4 = 0
	if as == b4 {
		j = e
		k = b4
		l = f
		n = dI
		goto a
	}
	b5 = 0
	Fn9136(m, as, b5, b5, b5)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dJ {
		j = e
		k = b4
		l = f
		n = dI
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dK
	b6 = 0
	dL = 682
	if dK == b6 {
		fD = e
		fE = as
		fF = b6
		fG = f
		fH = dL
		goto aj
	}
	j = e
	k = b6
	l = f
	n = dL
	goto a
bA:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dy {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dy + 1
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dz + 1
bD:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	ar = b1
	dC = b + 64
	b3 = b2
	dD = 3
	goto bB
bw:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bE
	}
	g2 = m.G8
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dO, g3)
	a = m.M
	if g4 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dP = Fn9102(m, b7)
	a = m.M
	if dP == 0 {
		goto ah
	}
	y = dP
	goto ak
bx:
	g8 = m.Env.PyObject_GetAttr(m, y, dQ)
	a = m.M
	z = g8
	goto by
bz:
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	g9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ha = m.G32
	if g9 == ha {
		goto bF
	}
	dY = b + 68
	W = 0
	au = z
	dZ = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	d0 = 0
	c = Fn9083(m, au, dY, dZ, d0)
	a = m.M
	if W == d0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	d5 = 0
	if c != 0 {
		goto bH
	}
	j = e
	k = d5
	l = f
	n = 684
	goto a
bF:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dU + 1
bI:
	dV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dV {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dV + 1
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dY = b + 64
	W = b9
	au = b8
	dZ = 2
	goto bG
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	hb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[134])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if d9 == 0 {
		goto bK
	}
	hd = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	A = hd
bL:
	if A != 0 {
		goto bM
	}
	j = e
	k = d5
	l = c
	n = 685
	goto a
bK:
	he = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	A = he
	goto bL
bM:
	hf = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[135])))
	hg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	if eb == 0 {
		goto bN
	}
	ca = 685
	hh = m.G1
	hi = m.Env.Py_EnterRecursiveCall(m, hh+12836)
	a = m.M
	if hi == 0 {
		goto bO
	}
	a6 = 0
	a7 = ca
	goto s
at:
	ef = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ef {
		goto au
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eg
	if eg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	eh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eh {
		goto av
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ei
	if ei != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
av:
	h = e
	E = 0
bP:
	B = Fn9262(m, d, h, 0)
	a = m.M
	if B != 0 {
		goto bQ
	}
	aG = E
	aH = 689
	goto f
bN:
	ed = 0
	ee = m.Env.PyObject_Call(m, A, ea, ed)
	a = m.M
	if ee != 0 {
		aZ = ee
		goto at
	}
	a6 = ed
	a7 = 685
	goto s
bO:
	cb = 0
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, A, ea, cb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ec != 0 {
		aZ = ec
		goto at
	}
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj != 0 {
		a6 = cb
		a7 = ca
		goto s
	}
	hk = m.G1
	hl = m.G28
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	m.Env.PyErr_SetString(m, hm, hk+47128)
	a = m.M
	a6 = cb
	a7 = ca
	goto s
bR:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[131])))
	u = Fn9080(m, h8)
	a = m.M
	if u != 0 {
		goto bS
	}
	j = p
	k = g
	l = c
	n = 695
	goto a
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ej + 1
bT:
	ek = Fn9276(m, B, h)
	a = m.M
	if !(0 <= ek) {
		ab = h
		H = h
		ac = B
		ad = E
		ae = c
		af = 689
		goto l
	}
	if ek == 0 {
		goto bU
	}
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = el + 1
bV:
	hn = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = hn
	a0 = B
bW:
	if 1073741823 < cc {
		g = a0
		goto H
	}
	eo = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		g = a0
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = a0
H:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aw:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
	if av == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if E == 0 {
		goto J
	}
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < er {
		goto J
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = es
	if es != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bX:
	ho = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[129])))
	hp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if ev == 0 {
		goto bY
	}
	hq = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, U, eu)
	a = m.M
	t = hq
bZ:
	ew = 0
	if t == ew {
		goto ai
	}
	ex = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ex {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ex + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aw = m.Env.PyObject_VectorcallMethod(m, ht, b+64, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto K
	}
	cd = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		eA = cd
		goto b1
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto K
	}
	eA = ez
b1:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	if eB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if aw == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, hv, b+64, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto ax
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if a1 != 0 {
		goto b2
	}
	aG = g
	aH = 690
	goto f
bU:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		g = h
		goto H
	}
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	cc = en
	a0 = h
	goto bW
bY:
	hr = m.Env.PyObject_GetAttr(m, U, eu)
	a = m.M
	t = hr
	goto bZ
b2:
	eG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
az:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eI + 1
b3:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, hx, b+64, int32(-2147483647), eJ)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		goto aA
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if i == 0 {
		aG = g
		aH = 691
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hy = m.G12
	if ax != hy {
		goto b4
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G12
	if eM != hz {
		goto b5
	}
	ik = *(*float64)(unsafe.Add(a, uint32(i)+8))
	il = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(ik, il) == 0 {
		goto b6
	}
	o = 1
b:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	if o == 0 {
		goto b7
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
b8:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e4
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e5 = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483647), e4)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto aC
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if e5 == 0 {
		goto b9
	}
	I = h
	J = b
	K = g
	L = c
	N = e5
	goto m
t:
	o = int32(uint32(a3^-1) >> 31)
	goto b
L:
	if aA == 0 {
		o = ce
		goto b
	}
	if ay&2 != 0 {
		goto ca
	}
	e0 = aA
cb:
	a3 = e0
	goto t
M:
	aJ = h
	aK = i
	aL = g
	aM = c
	aN = 691
	goto S
b6:
	o = 0
	goto b
cc:
	h1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = h1 - h2
	goto L
aD:
	o = int32(uint32(eV^-1) >> 31)
	goto b
g:
	if X < 0 {
		goto M
	}
	o = X
	goto b
c:
	C = m.Env.PyObject_RichCompare(m, i, d, int32(5))
	a = m.M
	if C == 0 {
		goto M
	}
	hW = m.G33
	if C == hW {
		goto aE
	}
	hX = m.G34
	if C == hX {
		goto aE
	}
	hY = m.G5
	if C != hY {
		goto cd
	}
aE:
	hZ = m.G33
	a2 = base.B2i32(C == hZ)
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eY {
		X = a2
		goto g
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		X = a2
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	X = a2
	goto g
b4:
	hC = m.G11
	if ax != hC {
		goto cf
	}
	ce = 1
	if i == d {
		o = ce
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hD = m.G11
	if eN != hD {
		goto cg
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != cf {
		goto ch
	}
	az = int32(uint32(ay) >> 3)
ci:
	if az == 0 {
		o = ce
		goto b
	}
	if az == 1 {
		goto cc
	}
	eT = az << 2
	ch = az
	ci = i + eT + 8
	cj = d + 8 + eT
cj:
	hE = *(*int32)(unsafe.Add(a, uint32(ci)))
	hF = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = hE - hF
	if uint32(ch) < 2 {
		aA = ck
		goto L
	}
	eU = -4
	if ck == 0 {
		ch = ch + -1
		ci = ci + eU
		cj = cj + eU
		goto cj
	}
	aA = ck
	goto L
b5:
	hA = m.G11
	if eM != hA {
		goto c
	}
	hB = Fn9254(m, i, d)
	a = m.M
	X = hB
	goto g
cf:
	hI = m.G15
	if ax != hI {
		goto ck
	}
	if i != d {
		goto cl
	}
	o = 1
	goto b
cg:
	hG = m.G12
	if eN != hG {
		goto c
	}
	hH = Fn9277(m, i, d)
	a = m.M
	X = hH
	goto g
ch:
	eO = 3
	cg = ay & eO
	eP = cf & eO
	if !(uint32(cg) <= uint32(eP)) {
		a3 = -1
		goto t
	}
	if !(uint32(eP) <= uint32(cg)) {
		a3 = 1
		goto t
	}
	eQ = 3
	eR = int32(uint32(ay) >> (uint(eQ) % 32))
	eS = (eR - int32(uint32(cf)>>(uint(eQ)%32))) * (1 - cg)
	if eS != 0 {
		a3 = eS
		goto t
	}
	az = eR
	goto ci
ck:
	hM = m.G17
	if ax != hM {
		goto cm
	}
	if i != d {
		goto cn
	}
	o = 1
	goto b
cl:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hK = m.G15
	if hJ != hK {
		goto c
	}
	eV = m.Env.PyUnicode_Compare(m, i, d)
	a = m.M
	if eV != -1 {
		goto aD
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto aD
	}
	goto M
cm:
	hR = m.G25
	if ax != hR {
		goto c
	}
	if i != d {
		goto co
	}
	o = 1
	goto b
cn:
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hN = m.G17
	if eW == hN {
		hO = Fn9279(m, i, d)
		a = m.M
		o = hO
		goto b
	}
	hP = m.G25
	if eW != hP {
		goto c
	}
	hQ = Fn9280(m, i, d)
	a = m.M
	o = hQ
	goto b
co:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = m.G25
	if eX == hS {
		hT = Fn9281(m, i, d)
		a = m.M
		o = hT
		goto b
	}
	hU = m.G17
	if eX != hU {
		goto c
	}
	hV = Fn9282(m, i, d)
	a = m.M
	o = hV
	goto b
cd:
	h0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	a2 = h0
	goto ce
ca:
	e0 = 0 - aA
	goto cb
b7:
	p = Fn9274(m, h, g, 1)
	a = m.M
	if p != 0 {
		goto cp
	}
	aG = g
	aH = 693
	goto f
b9:
	aG = g
	aH = 692
	goto f
cp:
	e8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
cq:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, h6, b+64, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto aG
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if Y == 0 {
		j = p
		k = g
		l = c
		n = 694
		goto a
	}
	fe = Fn9276(m, Y, p)
	a = m.M
	if !(0 <= fe) {
		aJ = p
		aK = Y
		aL = g
		aM = c
		aN = 694
		goto S
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ff {
		goto aH
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fg
	if fg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	if fe == 0 {
		h = p
		E = g
		goto bP
	}
	goto bR
bS:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cr:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), cl)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto aI
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	cm = 695
	if F == 0 {
		a8 = u
		a9 = p
		ba = g
		bb = c
		bc = cm
		bd = cl
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fk + 1
cs:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, ic, b+64, int32(-2147483647), cn)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aJ
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if Z == 0 {
		aI = u
		be = p
		bf = cn
		bg = g
		bh = c
		bi = cm
		aa = F
		goto E
	}
	aB = Fn9262(m, d, Z, 0)
	a = m.M
	if aB == 0 {
		aI = u
		be = p
		bf = Z
		bg = g
		bh = c
		bi = cm
		aa = F
		goto E
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fn {
		goto aK
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo
	if fo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	id = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ie = m.G32
	if id == ie {
		goto ct
	}
	a4 = -2147483646
	G = u
	aE = 0
	a5 = b + 68
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aF = Fn9083(m, G, a5, a4, 0)
	a = m.M
	Fn9066(m, aE)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ft {
		goto aL
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fu
	if fu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aL:
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fw
	if fw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	fx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fx {
		goto aN
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fy
	if fy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	fz = 695
	if aF != 0 {
		goto cu
	}
	j = p
	k = g
	l = c
	n = fz
	goto a
ct:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp + 1
cv:
	fq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fq {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fq + 1
cw:
	co = 3
	cp = b + 64
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		a4 = co
		G = aC
		aE = aD
		a5 = cp
		goto N
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		a4 = co
		G = aC
		aE = aD
		a5 = cp
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	a4 = co
	G = aC
	aE = aD
	a5 = cp
	goto N
cu:
	cq = 0
	Fn9136(m, aF, cq, cq, cq)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if !(fA <= 1073741823) {
		j = p
		k = g
		l = c
		n = fz
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fB
	fC = 695
	if fB != 0 {
		j = p
		k = g
		l = c
		n = fC
		goto a
	}
	fD = p
	fE = aF
	fF = g
	fG = c
	fH = fC
	goto aj
}
func Fn10511(m *base.Module) int32 {
	a := m.M
	var D, b, p, c, d, E, F, G, H, I, J, K, L, q, k, N int32
	var O, P, Q, R, r, f, S, T, U, V, W, X, s, h, Y, Z int32
	var aa, ab, ac, t, i, ad, ae, af, ag, ah, ai, u, e, aj, ak, al int32
	var am, an, ao, ap, aq, v, g, ar, as, at, au, av, aw, ax, w, j int32
	var ay, az, aA, aB, aC, aD, x, y, z, n, A, o, B, C, l int32
	var aE, aF, aG int64
	D = m.G0
	b = D - 64
	m.G0 = b
	p = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		l = p
		goto b
	}
	d = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	aE = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	q = Fn10524(m, b+28, b+32, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = q
	if q == 0 {
		goto a
	}
	k = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	r = Fn10524(m, b+24, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	aF = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	s = Fn10524(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	aG = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aG
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	t = Fn10524(m, b+16, b+32, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	u = Fn10524(m, b+12, b+32, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	v = Fn10524(m, b+8, b+32, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	w = Fn10524(m, b+4, b+32, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	x = Fn10524(m, b, b+32, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		l = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	l = n
b:
	m.G0 = b + 64
	return l
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		l = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		l = o
		goto b
	}
	C = o
	goto c
}
